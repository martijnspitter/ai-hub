# The single entry point for all tooling. Agents and CI use these targets only (AGENTS.md).
# Layout (ADR-0028): the Go module in apps/hub, the web app in apps/web, the API contract in packages/api.
HUB_DIR := apps/hub
GO := go -C $(HUB_DIR)
GO_TOOL := $(GO) tool -modfile=tools/go.mod
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/martijnspitter/ai-hub/apps/hub/internal/platform/buildinfo.version=$(VERSION)
PNPM := pnpm --dir apps/web
PI_BRIDGE := pnpm --dir packages/pi-hub-bridge
API_SPEC := packages/api/openapi.yaml
REDOCLY_CONFIG := packages/api/redocly.yaml
GO_TAGS ?=
COMPOSE := docker compose -f deploy/docker-compose.yml
DEV_DATABASE_URL := postgres://hub:hub@127.0.0.1:55432/hub?sslmode=disable
# Local secrets for `make dev` (e.g. Google sign-in, README): shell-style KEY=value lines, never committed.
HUB_ENV_FILE ?= $(HOME)/.config/ai-hub/hub.env

.DEFAULT_GOAL := help

.PHONY: assets docker db-reset install help setup web-add check lint lint-go lint-web lint-api lint-migrations lint-release gen-check fmt test test-go test-web e2e gen build build-web build-go dist dev dev-web db up down protect-main

help: ## Show targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

setup: ## Install dependencies (pnpm, Playwright browser, Go modules) and git hooks
	git config core.hooksPath .githooks
	pnpm install --frozen-lockfile
	$(PNPM) exec playwright install chromium
	$(GO) mod download
	go -C $(HUB_DIR)/tools mod download
	$(MAKE) assets

web-add: ## Add web dependencies: make web-add PKG="name …" (DEV=1 for devDependencies); justify them in the PR
	@test -n "$(PKG)" || (echo 'usage: make web-add PKG="name …" [DEV=1]' && exit 2)
	$(PNPM) add $(if $(DEV),--save-dev) $(PKG)

# A Go module can't embed files outside it, so the hub embeds copies (#142): the spec (internal/apispec), the hub skill
# (internal/skills) and the pi hub bridge's runtime files (internal/pibridge/bridge, package.json stamped with VERSION).
# They are gitignored build output: every target that builds, tests, lints or generates Go depends on assets.
PI_BRIDGE_EMBED := $(HUB_DIR)/internal/pibridge/bridge
assets: ## Copy the files the hub embeds (spec, hub skill, pi bridge) into apps/hub (cheap: copies only)
	cp $(API_SPEC) $(HUB_DIR)/internal/apispec/openapi.yaml
	mkdir -p $(HUB_DIR)/internal/skills/hub
	cp skills/hub/SKILL.md $(HUB_DIR)/internal/skills/hub/SKILL.md
	rm -rf $(PI_BRIDGE_EMBED)
	mkdir -p $(PI_BRIDGE_EMBED)
	cp -R packages/pi-hub-bridge/README.md packages/pi-hub-bridge/src $(PI_BRIDGE_EMBED)/
	find $(PI_BRIDGE_EMBED)/src \( -name '*.test.ts' -o -name 'test-fixtures.ts' \) -delete
	sed 's/"version": "0\.0\.0"/"version": "$(patsubst v%,%,$(VERSION))"/' packages/pi-hub-bridge/package.json > $(PI_BRIDGE_EMBED)/package.json

check: lint test ## Everything CI runs, except e2e

lint: lint-api lint-go lint-web lint-migrations lint-release ## Lint API description, Go, web, migrations and the release files

lint-go: assets
	$(GO_TOOL) golangci-lint run ./...

lint-web:
	$(PNPM) lint
	$(PI_BRIDGE) lint

lint-api:
	pnpm exec redocly lint hub --config $(REDOCLY_CONFIG)

# Migrations are forward-only (ADR-0015): one that is on main may have been applied, so it is never edited, renamed or
# deleted. Compares the working tree with where this branch left $(MIGRATIONS_BASE) (CI needs the history: fetch-depth 0).
MIGRATIONS_BASE ?= origin/main
MIGRATIONS := $(HUB_DIR)/migrations
lint-migrations: ## Fail if a migration on main was changed, or a new one isn't numbered above main's newest
	@changed="$$(git diff --name-only --diff-filter=MDRT --merge-base $(MIGRATIONS_BASE) -- '$(MIGRATIONS)/*.sql')" || exit 1; \
	if [ -n "$$changed" ]; then \
		echo "error: migrations already on $(MIGRATIONS_BASE) were changed:"; echo "$$changed" | sed 's/^/  /'; \
		echo "hint: never edit an applied migration; undo the change and add a new migration instead ($(MIGRATIONS)/README.md)"; \
		exit 1; \
	fi; \
	top="$$(git ls-tree --name-only $(MIGRATIONS_BASE) $(MIGRATIONS)/ | sed -n 's|^$(MIGRATIONS)/\([0-9]*\)_.*\.sql$$|\1|p' | sort | tail -1)"; \
	for f in $$(git diff --name-only --diff-filter=A --merge-base $(MIGRATIONS_BASE) -- '$(MIGRATIONS)/*.sql'); do \
		n="$$(basename "$$f" | sed 's/_.*//')"; \
		if [ "$$(expr "$$n" \> "$$top")" != 1 ]; then \
			echo "error: $$f is numbered at or below the newest migration on $(MIGRATIONS_BASE) ($$top)"; \
			echo "hint: databases that already ran $$top refuse an older-numbered migration; renumber it above $$top"; \
			exit 1; \
		fi; \
	done

# Pinned like the tools in apps/hub/tools/go.mod; `go run …@version` because actionlint's YAML library conflicts with theirs.
ACTIONLINT := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
SHELLCHECK_IMAGE := koalaman/shellcheck:v0.11.0
SHELL_SCRIPTS := deploy/install.sh
lint-release: ## Lint the GitHub workflows (actionlint) and the install script (shellcheck)
	@$(ACTIONLINT)
	@if command -v shellcheck >/dev/null 2>&1; then shellcheck $(SHELL_SCRIPTS); \
	elif command -v docker >/dev/null 2>&1; then docker run --rm --quiet -v "$(CURDIR):/mnt:ro" -w /mnt $(SHELLCHECK_IMAGE) $(SHELL_SCRIPTS); \
	else echo "error: lint-release needs shellcheck"; echo "hint: install shellcheck, or Docker to run $(SHELLCHECK_IMAGE)"; exit 1; fi

fmt: ## Format Go and web code
	$(GO_TOOL) golangci-lint fmt ./...
	$(PNPM) format
	$(PI_BRIDGE) format

test: test-go test-web ## Unit and integration tests (Go integration tests need Docker)

test-go: assets
	$(GO) test -race ./...

test-web:
	$(PNPM) test
	$(PI_BRIDGE) test

e2e: assets ## Playwright end-to-end tests
	$(PNPM) e2e

GEN_PATHS := $(HUB_DIR)/internal/api $(HUB_DIR)/internal/client $(HUB_DIR)/internal/modules apps/web/src/shared/api \
	packages/pi-hub-bridge/src/api

gen: assets ## Regenerate Go server, Go client, TS types (web, pi bridge) and sqlc stores (from the copied spec)
	$(GO_TOOL) sqlc generate
	$(GO_TOOL) oapi-codegen -config oapi-codegen.server.yaml internal/apispec/openapi.yaml
	$(GO_TOOL) oapi-codegen -config oapi-codegen.client.yaml internal/apispec/openapi.yaml
	pnpm exec openapi-typescript --redocly $(REDOCLY_CONFIG)

gen-check: gen ## Fail if generated code is out of date (CI)
	@test -z "$$(git status --porcelain -- $(GEN_PATHS))" || { git status --short -- $(GEN_PATHS); echo "generated code is stale: run 'make gen' and commit"; exit 1; }

build: build-web ## Build web assets and the hub binary, with the web app embedded, into bin/
	$(MAKE) build-go GO_TAGS=webembed

# Also copies apps/web/dist into the hub's webembed package (gitignored), which embeds it with the webembed build tag.
WEBEMBED_DIST := $(HUB_DIR)/internal/webembed/dist
build-web:
	$(PNPM) build
	rm -rf $(WEBEMBED_DIST)
	cp -R apps/web/dist $(WEBEMBED_DIST)

install: assets ## Install the hub binary into $(go env GOBIN) so agents can call `hub`
	$(GO) install -trimpath -ldflags "$(LDFLAGS)" ./cmd/hub
	@command -v hub >/dev/null 2>&1 || echo "note: add $$(go env GOBIN || echo $$(go env GOPATH)/bin) to your PATH to run hub"

# GO_TAGS=webembed embeds the web app that build-web copied into package webembed; without it the hub serves a "web app
# not built" page at /.
build-go: assets
	$(GO) build -trimpath -tags "$(GO_TAGS)" -ldflags "$(LDFLAGS)" -o $(CURDIR)/bin/hub ./cmd/hub

# Release files (.github/workflows/release.yml): hub for each platform (web embedded) as hub_<os>_<arch>.tar.gz, the pi
# bridge stamped with this version, the install script, and checksums.txt (SHA-256) over all of them.
DIST := dist
RELEASE_PLATFORMS := darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
dist: assets build-web ## Build the release files into dist/ (VERSION=vX.Y.Z; default: git describe)
	rm -rf $(DIST)
	mkdir -p $(DIST)/pi-hub-bridge
	@set -e; for p in $(RELEASE_PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; out=$(DIST)/hub_$${os}_$${arch}; \
		echo "hub $(VERSION) for $$os/$$arch"; \
		mkdir -p $$out; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -tags webembed -ldflags "-s -w $(LDFLAGS)" -o $(CURDIR)/$$out/hub ./cmd/hub; \
		cp LICENSE $$out/; \
		tar -C $$out -czf $$out.tar.gz hub LICENSE; \
		rm -r $$out; \
	done
	cp -R packages/pi-hub-bridge/package.json packages/pi-hub-bridge/README.md packages/pi-hub-bridge/src $(DIST)/pi-hub-bridge/
	find $(DIST)/pi-hub-bridge/src \( -name '*.test.ts' -o -name 'test-fixtures.ts' \) -delete
	node -e 'const f=process.argv[1],p=require(f);p.version=process.argv[2];require("fs").writeFileSync(f,JSON.stringify(p,null,"\t")+"\n")' \
		"$(CURDIR)/$(DIST)/pi-hub-bridge/package.json" "$(patsubst v%,%,$(VERSION))"
	tar -C $(DIST) -czf $(DIST)/pi-hub-bridge.tar.gz pi-hub-bridge
	rm -r $(DIST)/pi-hub-bridge
	cp deploy/install.sh $(DIST)/
	cd $(DIST) && shasum -a 256 *.tar.gz install.sh > checksums.txt

dev: assets db build-web ## Run hub serve --dev from source with the web app at http://127.0.0.1:8080 (loads $(HUB_ENV_FILE) if it exists)
	@if [ -f "$(HUB_ENV_FILE)" ]; then echo "loading $(HUB_ENV_FILE)"; set -a; . "$(HUB_ENV_FILE)"; set +a; fi; \
	HUB_DATABASE_URL="$(DEV_DATABASE_URL)" $(GO) run -tags webembed ./cmd/hub serve --dev

dev-web: ## Run the Vite dev server with hot reload (proxies /v1 to make dev; use dev login there, Google redirects back to :8080)
	$(PNPM) dev

db: ## Start only Postgres (Docker), published on 127.0.0.1:55432
	$(COMPOSE) up -d --wait postgres

docker: assets ## Build the self-hosting image (web app embedded) as ai-hub:dev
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
