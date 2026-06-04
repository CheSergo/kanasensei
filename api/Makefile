# Local development and migrations. Optional private overrides: see Makefile.local.example
ENV ?= development

HOST ?= localhost
PORT ?= 5432
DB_NAME ?= db_kana_test
DB_USER ?= sensei
DB_USER_PASSWORD ?= admin1230

MIGRATIONS_PATH = db/migrations

# SMTP — leave empty to log activation links only (recommended for local dev)
SMTP_HOST ?=
SMTP_PORT ?= 587
SMTP_USERNAME ?=
SMTP_PASSWORD ?=
# Angle brackets must stay quoted — unquoted < breaks /bin/sh (input redirect).
SMTP_FROM ?= Kana Sensei <noreply@localhost>

DOCKER_IMAGE ?= kanasensei-api:latest
DOCKER_PLATFORM ?= linux/amd64

# Optional file (gitignored): copy from Makefile.local.example
-include Makefile.local

.PHONY: run/api run/api-prod docker-build docker-push migrateup migratedown migrate-version

# Prefix env vars on the go line (dash-safe; no "export ...;" chains).
run/api:
	DB_USER='$(DB_USER)' \
	DB_PASSWORD='$(DB_USER_PASSWORD)' \
	DB_HOST='$(HOST)' \
	DB_PORT='$(PORT)' \
	DB_NAME='$(DB_NAME)' \
	API_BASE_URL='http://localhost:4000' \
	FRONTEND_BASE_URL='http://localhost:5173' \
	SMTP_HOST='$(SMTP_HOST)' \
	SMTP_PORT='$(SMTP_PORT)' \
	SMTP_USERNAME='$(SMTP_USERNAME)' \
	SMTP_PASSWORD='$(SMTP_PASSWORD)' \
	SMTP_FROM='$(SMTP_FROM)' \
	go run ./cmd/api/ -env=$(ENV) -port=4000 -limiter-enabled=false -cors-trusted-origins='http://localhost:5173'

run/api-prod:
	$(MAKE) run/api ENV=production

docker-build:
	docker build --platform $(DOCKER_PLATFORM) -t $(DOCKER_IMAGE) .

docker-push:
	docker push $(DOCKER_IMAGE)

migrateup:
	migrate -path $(MIGRATIONS_PATH) -database "postgresql://$(DB_USER):$(DB_USER_PASSWORD)@$(HOST):$(PORT)/$(DB_NAME)?sslmode=disable" -verbose up $(V)

migratedown:
	migrate -path $(MIGRATIONS_PATH) -database "postgresql://$(DB_USER):$(DB_USER_PASSWORD)@$(HOST):$(PORT)/$(DB_NAME)?sslmode=disable" -verbose down $(V)

migrate-version:
	migrate -path $(MIGRATIONS_PATH) -database "postgresql://$(DB_USER):$(DB_USER_PASSWORD)@$(HOST):$(PORT)/$(DB_NAME)?sslmode=disable" version
