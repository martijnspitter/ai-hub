# The single entry point for all tooling. Agents and CI use these targets only (AGENTS.md).
GO_TOOL := go tool -modfile=tools/go.mod
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/martijnspitter/ai-hub/internal/platform/buildinfo.version=$(VERSION)
PNPM := pnpm --dir web
COMPOSE := docker compose -f deploy/docker-compose.yml
DEV_DATABASE_URL := postgres://hub:hub@127.0.0.1:55432/hub?sslmode=disable

.DEFAULT_GOAL := help

.PHONY: help setup check lint lint-go lint-web fmt test test-go test-web e2e gen build build-web build-go dev dev-web db up down

help: ## Show targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-10s %s\n", $$1, $$2}'

setup: ## Install dependencies (pnpm, Playwright browser, Go modules)
	pnpm install --frozen-lockfile
	$(PNPM) exec playwright install chromium
	go mod download
	cd tools && go mod download

check: lint test ## Everything CI runs, except e2e

lint: lint-go lint-web ## Lint Go and web

lint-go:
	$(GO_TOOL) golangci-lint run ./...

lint-web:
	$(PNPM) lint

fmt: ## Format Go and web code
	$(GO_TOOL) golangci-lint fmt ./...
	$(PNPM) format

test: test-go test-web ## Unit and integration tests (Go integration tests need Docker)

test-go:
	go test -race ./...

test-web:
	$(PNPM) test

e2e: ## Playwright end-to-end tests
	$(PNPM) e2e

gen: ## Regenerate code from api/openapi.yaml (#3)
	@echo "nothing to generate yet (see #3)"

build: build-web build-go ## Build web assets and the hub binary into bin/

build-web:
	$(PNPM) build

build-go:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/hub ./cmd/hub

dev: db ## Run hub serve --dev from source against Postgres in Docker
	HUB_DATABASE_URL="$(DEV_DATABASE_URL)" go run ./cmd/hub serve --dev

dev-web: ## Run the web dev server
	$(PNPM) dev

db: ## Start only Postgres (Docker), published on 127.0.0.1:55432
	$(COMPOSE) up -d --wait postgres

up: ## Build and start hub + Postgres in Docker (dev mode), wait until healthy
	$(COMPOSE) up --build -d --wait

down: ## Stop the Docker stack (keeps data)
	$(COMPOSE) down
