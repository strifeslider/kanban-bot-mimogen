# KanBan Bot Service - MimoGen

Telegram and Discord bot integration for KanBan SaaS platform.

## Features

- Telegram bot webhook handler
- Discord bot interactions
- Account linking (platform <-> user)
- Chat session management
- Ticket creation from messages
- Message routing to support service

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/v1/bot/telegram/webhook | Telegram webhook |
| POST | /api/v1/bot/discord/interactions | Discord interactions |
| POST | /api/v1/bot/link | Link account |
| DELETE | /api/v1/bot/link/:platform | Unlink account |
| GET | /api/v1/bot/linked | List linked accounts |

## Tech Stack

- Go 1.22
- Chi Router
- PostgreSQL

---

<details>
<summary><strong>IMPORTANT NOTICE</strong></summary>

<br>

**This repository was entirely generated using [MiMoCode](https://github.com/xiaomi/mimocode) - an AI-powered coding assistant by Xiaomi.**

All code, tests, documentation, and infrastructure configuration in this repository were created through AI-assisted development with MiMoCode.

---

**Этот репозиторий был полностью сгенерирован с помощью [MiMoCode](https://github.com/xiaomi/mimocode) - AI-ассистента для программирования от Xiaomi.**

Весь код, тесты, документация и инфраструктурная конфигурация в этом репозитории были созданы с помощью AI-ассистированной разработки MiMoCode.

</details>
