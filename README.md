# Bedrock Chat App (Go)

A simple web-based chat application written in Go, using [AWS Bedrock](https://aws.amazon.com/bedrock/) to interact with Anthropic's Claude models. The app features a clean HTML template interface and stores messages in memory for the duration of the session.

## Features

- Chat interface powered by Claude via AWS Bedrock
- HTML template rendering
- In-memory message history
- Easy deployment with environment-based configuration

## Prerequisites

- Go 1.20 or newer
- AWS account with access to Bedrock and Claude models
- `.env` file with your AWS credentials

## Installation

1. **Clone the repository:**

   ```bash
   git clone https://github.com/awoodward/bedrocksimplechat.git
   cd bedrocksimplechat
