import dotenv
import os
from openai import OpenAI

class Chatbot:
    def __init__(self, model, systemPrompt):
        self.api_key = os.getenv('GROQ_API_KEY')
        self.messages = [
            {
                'role': 'system',
                'content': systemPrompt
            }
        ]
        self.model = model
        self.client = OpenAI(
            api_key=self.api_key,
            base_url='https://api.groq.com/openai/v1'
        )
        self.input_tokens = 0
        self.output_tokens = 0
    def chat(self, text):
        self.messages.append(
            {
                'role': 'user',
                'content': text
            }
        )
        response = self.client.chat.completions.create(
            model=self.model,
            messages=self.messages,
        )
        self.input_tokens += response.usage.prompt_tokens
        self.output_tokens += response.usage.completion_tokens

        message = response.choices[0].message
        self.messages.append(
            {
                'role': 'assistant',
                'content': message.content,
            }
        )
        return message.content
    def askLoop(self):
        print(f'You are talking to Charlie. type \'q\' to quit. \'usage\' to check the token use.\n')
        while True:
            text = input("< ")
            if text == 'q':
                break
            if text == 'usage':
                print(f'input tokens: {self.input_tokens}, output tokens: {self.output_tokens}')
                continue
            result = self.chat(text)
            print(f'> {result}')


def main():
    try:
        dotenv.load_dotenv()
        bot = Chatbot(
            'openai/gpt-oss-20b',
            'You are a chatbot named Charlie. Always introduce yourself on the first message. Answer the questions straightforward.'
        )
        bot.askLoop()
    except Exception as e:
        print(f"An unexpected error occurred: {e}")

if __name__ == '__main__':
    main()