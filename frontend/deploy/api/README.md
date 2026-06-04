# API container (`api` service)

This repo only documents the golang sidecar: the edge nginx expects:

- Compose service name: **`api`**
- Listening on port **`4000`**
- Dockerfile should include `EXPOSE 4000`

Build and push **`YOUR_REGISTRY/kanasensei-api:LABEL`** from your API repository, then reference that image in `deploy/docker-compose.yml`.

### Postgres (`postgres` service)

- **Host**: `postgres` (Docker Compose DNS)
- **Port**: `5432`
- Compose injects **`DATABASE_URL`** mirroring **`POSTGRES_*`** (`sslmode=disable` on the internal network). Prefer reading **`DATABASE_URL`** in startup, or derive DSN from your own variables.
