# Production environment files

Split secrets by **service** so each container only receives what it needs.

| File | Copy to (gitignored) | Loaded by |
|------|----------------------|-----------|
| `.env.example` | `deploy/env/.env` | Docker Compose `${VAR}` substitution |
| `postgres.env.example` | `deploy/env/postgres.env` | `postgres` service |
| `api.env.example` | `deploy/env/api.env` | `api` service |
| `frontend.env.example` | `deploy/env/frontend.env` | frontend build / container |

## Setup on the VPS

```bash
cd ~/apps/kanasensei
mkdir -p deploy/env

cp deploy/env/.env.example deploy/env/.env
cp deploy/env/postgres.env.example deploy/env/postgres.env
cp deploy/env/api.env.example deploy/env/api.env
cp deploy/env/frontend.env.example deploy/env/frontend.env

chmod 600 deploy/env/postgres.env deploy/env/api.env
# edit passwords and hosts
nano deploy/env/postgres.env deploy/env/api.env
```

Use the same `DB_PASSWORD` in `api.env` as `POSTGRES_PASSWORD` in `postgres.env` when `DB_USER` matches `POSTGRES_USER`.

## Run

```bash
cp deploy/docker-compose.example.yml docker-compose.yml
docker compose --env-file deploy/env/.env up -d
```

## Rules

- **Never commit** `postgres.env`, `api.env`, or `.env` with real passwords.
- **`api.env`**: `DB_*`, `SMTP_*`, `API_BASE_URL`, `FRONTEND_BASE_URL` — not a Postgres URI in `API_BASE_URL`.
- **`frontend.env`**: only `VITE_*` public URLs — no `DB_PASSWORD` or `SMTP_PASSWORD`.
- **`postgres.env`**: only `POSTGRES_*` — no SMTP.

See also `deploy/docker-compose.example.yml` and the legacy single-file note in `deploy/.env.production.example`.
