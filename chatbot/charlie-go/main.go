package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

type Chatbot struct {
	client       openai.Client
	model        string
	messages     []openai.ChatCompletionMessageParamUnion
	inputTokens  int64
	outputTokens int64
}

func NewChatbot(model, systemPrompt string) (*Chatbot, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GROQ_API_KEY environment variable is not set")
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.groq.com/openai/v1"),
	)

	return &Chatbot{
		client: client,
		model:  model,
		messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
		},
	}, nil
}

func (b *Chatbot) Chat(text string) (string, error) {
	b.messages = append(
		b.messages,
		openai.UserMessage(text),
	)

	response, err := b.client.Chat.Completions.New(
		context.Background(),
		openai.ChatCompletionNewParams{
			Model:    openai.ChatModel(b.model),
			Messages: b.messages,
		},
	)
	if err != nil {
		return "", fmt.Errorf("chat completion failed: %w", err)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("the model returned no choices")
	}

	message := response.Choices[0].Message

	b.inputTokens += response.Usage.PromptTokens
	b.outputTokens += response.Usage.CompletionTokens

	b.messages = append(
		b.messages,
		openai.AssistantMessage(message.Content),
	)

	return message.Content, nil
}

func (b *Chatbot) AskLoop() {
	fmt.Println("You are talking to Charlie. Type 'q' to quit. 'usage' to check token use.")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("< ")

		if !scanner.Scan() {
			break
		}

		text := strings.TrimSpace(scanner.Text())

		switch text {
		case "q":
			return
		case "usage":
			fmt.Printf(
				"Input tokens: %d, Output tokens: %d\n",
				b.inputTokens,
				b.outputTokens,
			)
			continue
		case "":
			continue
		}

		result, err := b.Chat(text)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		fmt.Printf("> %s\n", result)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Input error: %v\n", err)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables")
	}

	bot, err := NewChatbot(
		"openai/gpt-oss-20b",
		"You are a chatbot named Charlie. Always introduce yourself on the first message. Answer the questions straightforward.",
	)
	if err != nil {
		log.Fatal(err)
	}

	bot.AskLoop()
}
