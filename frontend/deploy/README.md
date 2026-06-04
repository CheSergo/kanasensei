# Deploy: nginx proxy + SPA + golang API (`kanasensei.ru`)

Stack on Docker network **`kanasensei`**:

| Service       | Role |
|---------------|------|
| `nginx-proxy` | Public **80** + **443**. `kanasensei.ru` → SPA; `api.kanasensei.ru` → golang **:4000**. TLS PEMs under **`deploy/nginx-certs/`**. |
| `frontend`    | Pre-built Vite SPA, nginx-only, **internal** `:80`. |
| `api`         | Pre-built golang app (**:4000**). |
| `postgres`    | **`postgres:16-bookworm`**; ICU Russian sorting (`deploy/postgres/README.md`). Host **`postgres`**, port **5432** internal-only. |

Upstream hostnames **`frontend`** and **`api`** match Compose service names (`deploy/nginx-proxy/conf.d/kanasensei.conf`).

The frontend image is built with `VITE_API_URL=https://api.kanasensei.ru` (override with `--build-arg` if needed).

### Database / API

Compose sets **`DATABASE_URL`** on **`api`** as:

`postgres://USER:PASSWORD@postgres:5432/DBNAME?sslmode=disable`

Copy **`deploy/.env.example`** → **`.env`** next to **`docker-compose.yml`** on the VPS (**`POSTGRES_*`**). Compose reads **`.env` from your shell’s working directory**, so either run commands from that folder **or**:

```bash
docker compose --env-file deploy/.env ...
```

If you push a **`POSTGRES_PASSWORD`** with **`@`** / **`:`** / **`%`**, **`#`**, or spaces, **`DATABASE_URL` in Compose breaks** unless you encode the password; use alphanumeric secrets for simplest ops.

PostgreSQL **`POSTGRES_INITDB_ARGS`** (ICU **`ru-RU`**, **`UTF8`**) applies only when the **`postgres_*`** Compose volume is **empty**. Fixing a broken cluster afterward requires **`docker compose down`**, removing that volume (**data loss**), then **`up`** again (`deploy/postgres/README.md`).

**Migrations** — profile **`migrate`** / **`migrate-down`** (`migrate/migrate:v4.18.3`): SQL files live in **`deploy/db/migrations/`** (`deploy/db/migrations/README.md`). From **`deploy/`**:

```bash
docker compose --profile migrate run --rm db-migrate
docker compose --profile migrate-down run --rm db-migrate-down
```

Implement the API (`pgx`/database/sql) reading **`DATABASE_URL`** or remap to custom env vars in Go.

## Build locally or in CI (not on a small VPS)

From the **repository root**:

```bash
docker build -f deploy/nginx-proxy/Dockerfile -t YOUR_REGISTRY/kanasensei-nginx-proxy:LABEL .
docker build -f deploy/frontend/Dockerfile -t YOUR_REGISTRY/kanasensei-frontend:LABEL .
# API (from your golang repo):
# docker build -t YOUR_REGISTRY/kanasensei-api:LABEL ...
```

Combined build helper:

```bash
chmod +x deploy/push-images.sh
REGISTRY=registry.example.com:5000 TAG=v1.0 ./deploy/push-images.sh
```

Or build images individually:

Edit `docker-compose.dev-build.yml`: set real `image:` tags and `build`/`image` for **api**.

## Publish

```bash
docker push YOUR_REGISTRY/kanasensei-nginx-proxy:LABEL
docker push YOUR_REGISTRY/kanasensei-frontend:LABEL
docker push YOUR_REGISTRY/kanasensei-api:LABEL
```

## Run on VPS (pull only)

1. Copy **`deploy/docker-compose.yml`**, **`deploy/.env.example`**, and prepare **`deploy/nginx-certs/fullchain.pem`** + **`deploy/nginx-certs/privkey.pem`** on the VPS (see **`deploy/nginx-certs/README.md`**); copy **`.env.example`** → **`.env`**, edit **`POSTGRES_*`**, and substitute **`YOUR_REGISTRY/...`** image references.
2. From the folder that contains **`docker-compose.yml`** (and **`.env`**):
   ```bash
   docker compose pull
   docker compose up -d
   ```

Point DNS **`kanasensei.ru`** and **`api.kanasensei.ru`** (and **`www`** if used) at the VPS. **`nginx-proxy`** terminates HTTPS on **443** using your PEM pair (renew certs before expiry). HTTP stays on **80** alongside HTTPS unless you later add redirects only.

### Registration / CORS / 504

If registration fails in the browser with **“blocked by CORS policy”** but other API calls work, check the **Network** tab status code first. A **`504 Gateway Timeout`** from nginx often has **no** `Access-Control-Allow-Origin` header, so DevTools shows CORS instead of timeout.

Typical cause: **`POST /v1/users`** waits on **activation email (SMTP)** and exceeds the proxy timeout.

1. **nginx-proxy** — `deploy/nginx-proxy/conf.d/kanasensei.conf` sets **`proxy_read_timeout 180s`** for the API and adds CORS at the edge so gateway errors are visible in the browser. Rebuild and redeploy **`kanasensei-nginx-proxy`** after changing this file.
2. **API** — verify SMTP env vars and that mail sends quickly; prefer **async** email after user creation so the HTTP response is not blocked.
3. **CORS** — API flag **`-cors-trusted-origins=https://kanasensei.ru https://www.kanasensei.ru`** must include the exact SPA origin (scheme + host, no trailing slash).
