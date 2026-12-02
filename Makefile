# The single entry point for all tooling. Agents and CI use these targets only (AGENTS.md).
GO_TOOL := go tool -modfile=tools/go.mod
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/martijnspitter/ai-hub/internal/platform/buildinfo.version=$(VERSION)
PNPM := pnpm --dir web
PI_BRIDGE := pnpm --dir integrations/pi-hub-bridge
GO_TAGS ?=
COMPOSE := docker compose -f deploy/docker-compose.yml
DEV_DATABASE_URL := postgres://hub:hub@127.0.0.1:55432/hub?sslmode=disable
# Local secrets for `make dev` (e.g. Google sign-in, README): shell-style KEY=value lines, never committed.
HUB_ENV_FILE ?= $(HOME)/.config/ai-hub/hub.env

.DEFAULT_GOAL := help

.PHONY: docker db-reset install help setup web-add check lint lint-go lint-web lint-api lint-migrations gen-check fmt test test-go test-web e2e gen build build-web build-go dev dev-web db up down protect-main

help: ## Show targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

setup: ## Install dependencies (pnpm, Playwright browser, Go modules) and git hooks
	git config core.hooksPath .githooks
	pnpm install --frozen-lockfile
	$(PNPM) exec playwright install chromium
	go mod download
	cd tools && go mod download

web-add: ## Add web dependencies: make web-add PKG="name …" (DEV=1 for devDependencies); justify them in the PR
	@test -n "$(PKG)" || (echo 'usage: make web-add PKG="name …" [DEV=1]' && exit 2)
	$(PNPM) add $(if $(DEV),--save-dev) $(PKG)

check: lint test ## Everything CI runs, except e2e

lint: lint-api lint-go lint-web lint-migrations ## Lint API description, Go, web and migrations

lint-go:
	$(GO_TOOL) golangci-lint run ./...

lint-web:
	$(PNPM) lint
	$(PI_BRIDGE) lint

lint-api:
	pnpm exec redocly lint hub

# Migrations are forward-only (ADR-0015): one that is on main may have been applied, so it is never edited, renamed or
# deleted. Compares the working tree with where this branch left $(MIGRATIONS_BASE) (CI needs the history: fetch-depth 0).
MIGRATIONS_BASE ?= origin/main
lint-migrations: ## Fail if a migration on main was changed, or a new one isn't numbered above main's newest
	@changed="$$(git diff --name-only --diff-filter=MDRT --merge-base $(MIGRATIONS_BASE) -- 'migrations/*.sql')" || exit 1; \
	if [ -n "$$changed" ]; then \
		echo "error: migrations already on $(MIGRATIONS_BASE) were changed:"; echo "$$changed" | sed 's/^/  /'; \
		echo "hint: never edit an applied migration; undo the change and add a new migration instead (migrations/README.md)"; \
		exit 1; \
	fi; \
	top="$$(git ls-tree --name-only $(MIGRATIONS_BASE) migrations/ | sed -n 's|^migrations/\([0-9]*\)_.*\.sql$$|\1|p' | sort | tail -1)"; \
	for f in $$(git diff --name-only --diff-filter=A --merge-base $(MIGRATIONS_BASE) -- 'migrations/*.sql'); do \
		n="$$(basename "$$f" | sed 's/_.*//')"; \
		if [ "$$(expr "$$n" \> "$$top")" != 1 ]; then \
			echo "error: $$f is numbered at or below the newest migration on $(MIGRATIONS_BASE) ($$top)"; \
			echo "hint: databases that already ran $$top refuse an older-numbered migration; renumber it above $$top"; \
			exit 1; \
		fi; \
	done

fmt: ## Format Go and web code
	$(GO_TOOL) golangci-lint fmt ./...
	$(PNPM) format
	$(PI_BRIDGE) format

test: test-go test-web ## Unit and integration tests (Go integration tests need Docker)

test-go:
	go test -race ./...

test-web:
	$(PNPM) test
	$(PI_BRIDGE) test

e2e: ## Playwright end-to-end tests
	$(PNPM) e2e

GEN_PATHS := internal/api internal/client web/src/shared/api internal/modules integrations/pi-hub-bridge/src/api

gen: ## Regenerate Go server, Go client and TS types (web, pi bridge) from api/openapi.yaml, and sqlc stores
	$(GO_TOOL) sqlc generate
	$(GO_TOOL) oapi-codegen -config api/oapi-codegen.server.yaml api/openapi.yaml
	$(GO_TOOL) oapi-codegen -config api/oapi-codegen.client.yaml api/openapi.yaml
	pnpm exec openapi-typescript

gen-check: gen ## Fail if generated code is out of date (CI)
	@test -z "$$(git status --porcelain -- $(GEN_PATHS))" || { git status --short -- $(GEN_PATHS); echo "generated code is stale: run 'make gen' and commit"; exit 1; }

build: build-web ## Build web assets and the hub binary, with the web app embedded, into bin/
	$(MAKE) build-go GO_TAGS=webembed

build-web:
	$(PNPM) build

install: ## Install the hub binary into $(go env GOBIN) so agents can call `hub`
	go install -trimpath -ldflags "$(LDFLAGS)" ./cmd/hub
	@command -v hub >/dev/null 2>&1 || echo "note: add $$(go env GOBIN || echo $$(go env GOPATH)/bin) to your PATH to run hub"

# GO_TAGS=webembed embeds web/dist (package web); without it the hub serves a "web app not built" page at /.
build-go:
	go build -trimpath -tags "$(GO_TAGS)" -ldflags "$(LDFLAGS)" -o bin/hub ./cmd/hub

dev: db build-web ## Run hub serve --dev from source with the web app at http://127.0.0.1:8080 (loads $(HUB_ENV_FILE) if it exists)
	@if [ -f "$(HUB_ENV_FILE)" ]; then echo "loading $(HUB_ENV_FILE)"; set -a; . "$(HUB_ENV_FILE)"; set +a; fi; \
	HUB_DATABASE_URL="$(DEV_DATABASE_URL)" go run -tags webembed ./cmd/hub serve --dev

dev-web: ## Run the Vite dev server with hot reload (proxies /v1 to make dev; use dev login there, Google redirects back to :8080)
	$(PNPM) dev

db: ## Start only Postgres (Docker), published on 127.0.0.1:55432
	$(COMPOSE) up -d --wait postgres

docker: ## Build the self-hosting image (web app embedded) as ai-hub:dev
	docker build -f deploy/Dockerfile -t ai-hub:dev .

db-reset: ## DELETE all local hub data (dev database volume) and start fresh Postgres
	$(COMPOSE) down -v
	$(COMPOSE) up -d --wait postgres

up: ## Build and start hub + Postgres in Docker (dev mode), wait until healthy
	$(COMPOSE) up --build -d --wait

down: ## Stop the Docker stack (keeps data)
	$(COMPOSE) down

protect-main: ## Apply the main-branch ruleset on GitHub (needs GitHub Pro or a public repo)
	gh api -X POST repos/{owner}/{repo}/rulesets --input .github/rulesets/protect-main.json
