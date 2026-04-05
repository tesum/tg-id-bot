# tg-id-bot

A Telegram bot that tells you Telegram IDs — user, chat, and group.

## Commands

| Command | Description |
|---------|-------------|
| `/start` | Show welcome message and list of commands |
| `/id` | Show your user ID and the current chat/group ID |
| `/myid` | Show only your Telegram user ID |
| `/chatid` | Show only the current chat or group ID |

## Setup

```bash
# 1. Clone and enter the repo
git clone https://github.com/tesum/tg-id-bot
cd tg-id-bot

# 2. Set your bot token (from @BotFather)
cp .env.example .env
# Edit .env and set BOT_TOKEN=your_token_here
```

## Run with Docker (recommended)

```bash
docker compose up -d
docker compose logs -f
```

## Run locally

```bash
# With Make
make run

# With Task
task run

# Plain Go
go run ./cmd/bot/
```

## Requirements

- A Telegram bot token from [@BotFather](https://t.me/BotFather)
- Docker & Docker Compose — for containerized run
- Go 1.25+ — for local run
