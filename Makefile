.PHONY: help install dev dev-api dev-engine dev-web build build-api build-engine build-web \
        test test-engine vet up down logs ps verify clean

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

install: ## Install JS workspace deps
	pnpm install

dev-api: ## Run Go API (reads repo-root .env)
	cd backend && go run ./cmd/server

dev-engine: ## Run Node icon-engine worker (watch)
	pnpm --filter @icon-manager/icon-engine dev

dev-web: ## Run Vite dev server (:5173, proxies /api -> :8080)
	pnpm --filter @icon-manager/frontend dev

build-api: ## Compile Go binary
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/server

build-engine: ## Compile engine TS -> dist
	pnpm --filter @icon-manager/icon-engine build

build-web: ## Typecheck + build frontend
	pnpm --filter @icon-manager/frontend build

build: build-engine build-web ## Build engine + frontend

test-engine: ## Run engine vitest suite
	pnpm --filter @icon-manager/icon-engine test

vet: ## go vet + go test
	cd backend && go vet ./... && go test ./...

up: ## docker compose up --build (api 127.0.0.1:8080 with embedded UI + engine; host nginx proxies/caches)
	docker compose -f deploy/compose.yaml up --build -d

down: ## docker compose down
	docker compose -f deploy/compose.yaml down

logs: ## Tail compose logs
	docker compose -f deploy/compose.yaml logs -f --tail=100

ps: ## compose service status
	docker compose -f deploy/compose.yaml ps

verify: ## Validate an exported IconifyJSON: make verify FILE=data/exports/gokuai/1.0.0/gokuai.json
	pnpm --filter @icon-manager/icon-engine verify-export $(abspath $(FILE))

clean: ## Remove build artifacts
	rm -rf backend/bin frontend/dist icon-engine/dist