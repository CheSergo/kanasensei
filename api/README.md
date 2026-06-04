# Kana Sensei API

Go REST backend for [Kana Sensei](../README.md).

## Stack

- **Go 1.24** — `net/http`, [httprouter](https://github.com/julienschmidt/httprouter)
- **PostgreSQL** — `database/sql`, [lib/pq](https://github.com/lib/pq)
- **Auth** — bcrypt passwords, SHA-256 hashed API tokens (activation / access / refresh)
- **Config** — YAML per environment + env overrides ([cleanenv](https://github.com/ilyakaznacheev/cleanenv))
- **Mail** — optional SMTP activation emails ([`internal/mailer`](internal/mailer))

## Project layout

```
api/
├── cmd/api/          # HTTP server, routes, middleware, handlers
├── internal/data/    # Models / repository layer
├── internal/validator/
├── internal/mailer/
├── db/
│   ├── migrations/   # golang-migrate SQL (up/down)
│   └── dbconfig/
├── config/           # config.development.yaml, config.production.yaml
└── deploy/         # Docker Compose & env examples
```

## Commands

```bash
# Run locally (Postgres must be up, migrations applied)
make run/api

# Migrations (set HOST, DB_USER, DB_USER_PASSWORD if not using defaults)
make migrateup
make migratedown V=1

# Docker image
make docker-build
```

Private VPS/SSH workflows: copy [`Makefile.local.example`](Makefile.local.example) → `Makefile.local` (gitignored).

## Configuration

| Source | Purpose |
|--------|---------|
| `config/config.<env>.yaml` | Defaults for `development` / `production` |
| Environment variables | Override secrets and hosts (preferred in production) |

Key env vars: `DB_HOST`, `DB_PASSWORD`, `DB_NAME`, `API_BASE_URL`, `FRONTEND_BASE_URL`, `SMTP_*`.  
Full list: [`db/dbconfig/DBconfig.go`](db/dbconfig/DBconfig.go).

## Docker

```bash
docker build -t kanasensei-api:latest .
docker run --rm -p 4000:4000 \
  -e DB_PASSWORD=changeme \
  -e DB_HOST=host.docker.internal \
  -e DB_NAME=kanasensei_dev \
  -e DB_USER=kanasensei \
  kanasensei-api:latest
```

Production examples: [`deploy/docker-compose.example.yml`](deploy/docker-compose.example.yml), [`deploy/env/README.md`](deploy/env/README.md).

## Module path

```text
github.com/CheSergo/kanasensei/api
```
