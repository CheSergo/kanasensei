# -----------------------------------------------------------------------------
# Hiragana / Kanasensei API — build locally, push image to VPS, run with:
#   docker run -p 4000:4000 -e DB_PASSWORD=... <image>
#
# Sensitive values MUST be supplied at runtime on the host (avoid baking
# DB_PASSWORD into an image layers you publish).
#
# Dockerfile ENV duplicates former config.production.yaml non-secret defaults.
# -----------------------------------------------------------------------------

FROM golang:1.24-alpine AS builder

ARG TARGETARCH=amd64
RUN apk add --no-cache git ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY cmd/ ./cmd/
COPY db/ ./db/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH}" go build -trimpath -ldflags="-s -w" \
    -o /out/api ./cmd/api

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -g 1001 app \
    && adduser -u 1001 -G app -D -s /sbin/nologin app

WORKDIR /srv

COPY --from=builder /out/api /usr/local/bin/api
COPY config/config.production.yaml ./config/config.production.yaml

# Defaults moved from config.production.yaml — override anytime with `-e`/compose.
ENV API_BASE_URL=https://api.kanasensei.ru \
    DB_USER=kanasensei \
    DB_HOST=postgres \
    DB_PORT=5432 \
    DB_NAME=kanasensei_db

# Mandatory at runtime unless you deliberately export it locally when building —
# NEVER commit real passwords inside this file for images you upload.
# Example on VPS:
#   docker run --env-file /root/api.env -p 127.0.0.1:4000:4000 your-registry/kanasensei-api:latest

USER app

EXPOSE 4000

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:4000/v1/healthcheck || exit 1

ENTRYPOINT ["/usr/local/bin/api"]

# CORS: no shell in exec CMD — NEVER wrap origins in quotes (they'd be literal chars and mismatches Origin).
# List site origins where the SPA runs (not the API subdomain). Space-separated inside one `-flag=value` arg.
CMD ["-env", "production", "-port", "4000", "-limiter-enabled=true", "-limiter-rps", "30", "-limiter-burst", "50", "-cors-trusted-origins=https://kanasensei.ru https://www.kanasensei.ru"]
