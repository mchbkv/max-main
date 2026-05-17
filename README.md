# MAX Chatbot

A full-stack chatbot application for the **MAX messenger** featuring a webhook-based bot backend, a REST API, and an embedded Web App frontend with an exhibit gallery and interactive quests.

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-336791?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)

---

## Features

- **Webhook Bot** — receives messages from the MAX messenger via webhook, responds with inline keyboard menus
- **Web App Frontend** — single-page application served as a MAX Web App (exhibit gallery + quiz system)
- **REST API** — JSON endpoints for exhibits and quests, protected by HMAC-based auth middleware
- **Redis Caching** — exhibit and quest list responses are cached for performance
- **Docker Compose** — one-command deployment with PostgreSQL, Redis, and the Go application
- **Graceful Shutdown** — server handles `SIGINT`/`SIGTERM` and drains in-flight requests

## Architecture

```
┌──────────────────────────────────────────────────────────┐
│                     MAX Messenger                        │
│                  (webhook + web app)                      │
└──────────┬──────────────────────────────┬────────────────┘
           │ POST /api/bot/webhook        │ Web App iframe
           ▼                              ▼
┌──────────────────────────────────────────────────────────┐
│                  Go HTTP Server (Chi)                     │
│                                                          │
│  ┌─────────────┐  ┌──────────────┐  ┌────────────────┐  │
│  │ Bot Handler  │  │ Exhibit API  │  │   Quest API    │  │
│  └──────┬──────┘  └──────┬───────┘  └───────┬────────┘  │
│         │                │                   │           │
│  ┌──────▼────────────────▼───────────────────▼────────┐  │
│  │                 Service Layer                      │  │
│  │         (business logic + Redis cache)             │  │
│  └──────────────────────┬────────────────────────────┘  │
│                         │                                │
│  ┌──────────────────────▼────────────────────────────┐  │
│  │              Repository Layer (sqlx)               │  │
│  └──────────────────────┬────────────────────────────┘  │
└─────────────────────────┼────────────────────────────────┘
                          │
              ┌───────────▼───────────┐
              │     PostgreSQL 15     │
              └───────────────────────┘
```

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go            # Application entry point
├── internal/
│   ├── handler/               # HTTP handlers (bot webhook, exhibits, quests)
│   ├── model/                 # Data models (MAX API types, DB entities)
│   ├── mw/                    # Middleware (HMAC auth)
│   ├── repository/            # Database access layer (PostgreSQL via sqlx)
│   └── service/               # Business logic + Redis caching
├── frontend/
│   ├── index.html             # Web App SPA shell
│   ├── app.js                 # Frontend application logic
│   ├── styles.css             # UI styles (dark theme)
│   └── images/                # Static assets
├── migrations/
│   ├── 001_init.sql           # Users + Exhibits schema
│   └── 002_quests.sql         # Quests + Questions + Progress schema
├── Dockerfile                 # Multi-stage Go build
├── docker-compose.yml         # Full stack: app + PostgreSQL + Redis
├── .env.example               # Environment variable template
├── go.mod
└── go.sum
```

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- *(Optional)* [Go 1.26+](https://go.dev/dl/) if you want to run locally without Docker

## Quick Start

### 1. Clone the repository

```bash
git clone https://github.com/your-username/max-chatbot.git
cd max-chatbot
```

### 2. Configure environment

```bash
cp .env.example .env
```

Open `.env` and fill in your values (see [Environment Variables](#environment-variables)).

### 3. Start with Docker Compose

```bash
docker compose up --build -d
```

This will start:
| Service | Port |
|---------|------|
| App     | `localhost:8080` |
| PostgreSQL | `localhost:5433` |
| Redis   | `localhost:6379` |

### 4. Apply database migrations

Connect to the running PostgreSQL container and run the migration files:

```bash
docker compose exec db psql -U $DB_USER -d $DB_NAME -f /dev/stdin < migrations/001_init.sql
docker compose exec db psql -U $DB_USER -d $DB_NAME -f /dev/stdin < migrations/002_quests.sql
```

### 5. Set up the MAX webhook

Point your MAX bot's webhook URL to:

```
https://your-domain.com/api/bot/webhook
```

For local development, you can use [ngrok](https://ngrok.com/) to expose port 8080:

```bash
ngrok http 8080
```

## Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `DB_USER` | PostgreSQL username | `chatbot_user` |
| `DB_PASSWORD` | PostgreSQL password | `secure_password` |
| `DB_NAME` | PostgreSQL database name | `chatbot_db` |
| `DB_HOST` | Database host | `127.0.0.1` (local) or `db` (Docker) |
| `DB_PORT` | Database port | `5433` |
| `REDIS_ADDR` | Redis address | `localhost:6379` or `redis:6379` |
| `REDIS_PASSWORD` | Redis password | `redis_secret` |
| `SERVER_PORT` | HTTP server port | `8080` |
| `MAX_BOT_TOKEN` | Bot token from MAX API | *(your token)* |

## API Endpoints

### Public

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `POST` | `/api/bot/webhook` | MAX bot webhook receiver |

### Protected (require `Authorization: WebAppData <initData>`)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/exhibits` | List all exhibits (supports `?limit=` and `?offset=`) |
| `GET` | `/api/exhibits/{id}` | Get exhibit by ID |
| `GET` | `/api/quests` | List all quests |
| `GET` | `/api/quests/{id}` | Get quest questions |
| `POST` | `/api/quests/{id}/questions/{questionId}/answer` | Submit an answer |

## Running Locally (without Docker)

```bash
# Start PostgreSQL and Redis manually, then:
cp .env.example .env
# Edit .env with your local DB/Redis credentials

go run ./cmd/server
```

The server starts on `http://localhost:8080`. The frontend is served at the root path.

## Tech Stack

- **Language**: Go 1.26
- **Router**: [chi](https://github.com/go-chi/chi) v5
- **Database**: PostgreSQL 15 via [sqlx](https://github.com/jmoiron/sqlx)
- **Cache**: Redis 7 via [go-redis](https://github.com/redis/go-redis)
- **Auth**: HMAC-SHA256 signature verification (MAX Web App protocol)
- **Frontend**: Vanilla JS SPA with CSS custom properties
- **Deployment**: Docker multi-stage build + Compose

## License

This project is licensed under the [MIT License](LICENSE).
