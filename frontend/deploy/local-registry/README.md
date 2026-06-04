# Local registry on WSL2 (HTTP)

Pull the official **`registry`** image at build time; this repo only overlays `config.yml` and fixes the layer for repeatability.

## Build & run

From the hiragana repo root (or any cwd; adjust `-f`/context):

```bash
docker build -f deploy/local-registry/Dockerfile -t local-registry deploy/local-registry

docker volume create docker-registry-local

docker run -d \
  --name docker-registry-local \
  -p 5000:5000 \
  -v docker-registry-local:/var/lib/registry \
  --restart unless-stopped \
  local-registry
```

Smoke test:

```bash
curl -fsS localhost:5000/v2/
```

## Client: allow plain HTTP (“insecure registry”)

Plain HTTP avoids TLS setup on a LAN-only box. Configure your **Docker daemon** once:

**Docker Desktop (WSL2 backend)** — Docker Desktop UI → Settings → Docker Engine; add JSON field:

```json
{
  "insecure-registries": ["host.docker.internal:5000"]
}
```

(Use your WSL Debian IP or `localhost:5000` if the daemon rejects `host.docker.internal`.)

**Native Docker daemon inside Debian WSL:** edit `/etc/docker/daemon.json` similarly, then restart Docker (`sudo service docker restart`).

## Push / pull examples

Assume WSL Debian host is reachable as `hostname:5000` from Docker’s perspective (often `localhost:5000` from WSL CLI, or your LAN IP):

```bash
docker tag hiragana-frontend:dev localhost:5000/hiragana-frontend:dev
docker push localhost:5000/hiragana-frontend:dev

docker pull localhost:5000/hiragana-frontend:dev
```

For another machine/VPS pulling your home registry, expose **HTTPS** or use a tunnel/VPN; do not advertise raw HTTP `:5000` on the public internet.
