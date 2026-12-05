# 🚀 My Own LLM Gateway

### Host Open-Source Models. Build My Own AI. No More Claude.

I am building my own AI ecosystem using lightweight, open-source Large Language Models (LLMs) and a custom LLM Gateway developed with **Go (Golang)**.

The vision is to move away from expensive proprietary AI APIs, host open-source models on my own infrastructure, and make AI more accessible.

## 🧠 My LLM

My goal is to build and operate my own AI infrastructure.

- Host lightweight open-source language models.
- Run models on self-managed infrastructure.
- Experiment with different LLMs.
- Access models through a unified API.
- Reduce dependency on third-party AI providers.

## 🌍 Open-Source Models

Exploring and experimenting with open-source models:

- [Llama](https://www.llama.com/)
- [Mistral](https://mistral.ai/)
- [Qwen](https://qwen.ai/)
- [Gemma](https://ai.google.dev/gemma)
- [Phi](https://azure.microsoft.com/en-us/products/phi)

## ⚡ My LLM Gateway

A centralized gateway built using Go to communicate with multiple LLMs through a unified interface.

### Architecture

```text
              Client Application
                      |
                      v
                My LLM Gateway
                    (Go)
                      |
                      v
                 Model Router
                      |
          +-----------+-----------+
          |           |           |
          v           v           v
        Llama        Qwen       Mistral
          |           |           |
          +-----------+-----------+
                      |
                      v
                 AI Response
