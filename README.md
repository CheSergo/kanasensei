# Kana Sensei

Personal project: web app for learning Japanese **hiragana**, **katakana**, and vocabulary.  
**Live:** [kanasensei.ru](https://kanasensei.ru) · **API:** [api.kanasensei.ru](https://api.kanasensei.ru)

Monorepo:

| Directory   | Stack | Role |
|------------|-------|------|
| [`api/`](api/) | Go 1.24, PostgreSQL | REST API (`/v1/...`), auth, migrations |
| [`frontend/`](frontend/) | Vue 3, Vite, Pinia, Tailwind | SPA |

## Features

- Public listings for hiragana, katakana, and dictionary words
- User registration, email activation, Bearer token auth + refresh tokens
- Role-based permissions (`admin`, `hiragana:read`, …)
- Personal word lists and named **collections**
- Rate limiting, CORS, graceful shutdown, structured logging (`slog`)
- Docker multi-stage build and Compose-based deployment examples

## Quick start (local)

### Prerequisites

- Go 1.24+
- Node.js 20+ (frontend)
- PostgreSQL 16
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI (for migrations)

### 1. Database

```bash
createdb kanasensei_dev
# Or via psql: CREATE USER kanasensei WITH PASSWORD 'changeme'; CREATE DATABASE kanasensei_dev OWNER kanasensei;
```

### 2. API

```bash
cd api
cp config/config.development.yaml.example config/config.development.yaml  # if needed
make migrateup
make run/api
```

Health check: `curl http://localhost:4000/v1/healthcheck`

Config: `api/config/config.development.yaml` and env vars documented in [`api/db/dbconfig/DBconfig.go`](api/db/dbconfig/DBconfig.go).  
Override DB settings with `DB_HOST`, `DB_PASSWORD`, etc.

### 3. Frontend

```bash
cd frontend
cp .env.example .env.development   # or set VITE_API_URL yourself
npm install
npm run dev
```

Open [http://localhost:5173](http://localhost:5173).

## API overview

Versioned JSON API under `/v1`:

| Area | Examples |
|------|----------|
| Health | `GET /v1/healthcheck` |
| Kana | `GET /v1/hiragana`, `GET /v1/katakana` |
| Auth | `POST /v1/users`, `POST /v1/tokens/authentication`, `POST /v1/tokens/refresh` |
| User | `GET /v1/users/me`, `GET /v1/me/words`, `/v1/collections` |
| Admin | Word CRUD, permissions (Bearer + permission middleware) |

Architecture: handlers in `api/cmd/api`, data access in `api/internal/data`, SQL migrations in `api/db/migrations/`.

See [`api/README.md`](api/README.md) for build, Docker, and production notes.

## Production deploy

- **API:** [`api/Dockerfile`](api/Dockerfile), [`api/deploy/`](api/deploy/)
- **Full stack (nginx + SPA + API + Postgres):** [`frontend/deploy/`](frontend/deploy/)

Copy `deploy/env/*.example` to gitignored `*.env` files and set real secrets on the server — never commit passwords.

## Security

Before publishing or if this repo was ever private with real secrets in history:

1. Rotate **database**, **SMTP**, and **SSH** credentials.
2. Do not commit `Makefile.local`, `deploy/env/api.env`, or production passwords.
3. See [`SECURITY.md`](SECURITY.md).

## License

MIT — see [LICENSE](LICENSE).

## Author

Portfolio / home project by [CheSergo](https://github.com/CheSergo).
