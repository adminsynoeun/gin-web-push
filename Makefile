.PHONY: setup sync-env run build air migrate seed docker-up docker-down test lint tidy

## ── Setup (run once after cloning) ──────────────────────────────────────────
setup:
	@if [ -f .env ]; then \
		echo "⚠️  .env already exists, skipping copy."; \
	else \
		cp .env.example .env && echo "✅  .env created from .env.example. Edit it before running."; \
	fi

## ── Sync .env.example from config/config.go ─────────────────────────────────
sync-env:
	@bash scripts/sync-env.sh

## ── Dev server (standard) ────────────────────────────────────────────────────
run:
	go run cmd/server/main.go

## ── Dev server with Air live reload ─────────────────────────────────────────
air:
	@which air > /dev/null 2>&1 || go install github.com/air-verse/air@latest
	air -c .air.toml

## ── Build ─────────────────────────────────────────────────────────────────────
build:
	go build -ldflags="-s -w" -o bin/server cmd/server/main.go

## ── Dependencies ─────────────────────────────────────────────────────────────
tidy:
	go mod tidy

## ── Migrations (standalone) ──────────────────────────────────────────────────
migrate:
	go run cmd/server/main.go --migrate-only 2>/dev/null || go run cmd/server/main.go

## ── Seeder ───────────────────────────────────────────────────────────────────
seed:
	docker compose -f docker-compose.dev.yml exec app go run cmd/seeder/main.go

## ── Docker ────────────────────────────────────────────────────────────────────
docker-up:
	docker compose -f docker-compose.dev.yml up -d --build

docker-down:
	docker compose -f docker-compose.dev.yml down

docker-logs:
	docker compose -f docker-compose.dev.yml logs -f

## ── Tests ────────────────────────────────────────────────────────────────────
test:
	go test -race -cover ./...

## ── Lint ─────────────────────────────────────────────────────────────────────
lint:
	@which golangci-lint > /dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./...
