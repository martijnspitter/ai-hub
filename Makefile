# The single entry point for all tooling. Agents and CI use these targets only (AGENTS.md).
# Layout (ADR-0028): the Go module in apps/hub, the web app in apps/web, the API contract in packages/api.
HUB_DIR := apps/hub
GO := go -C $(HUB_DIR)
GO_TOOL := $(GO) tool -modfile=tools/go.mod
MODULE := github.com/martijnspitter/ai-hub/apps/hub
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo.version=$(VERSION)
PNPM := pnpm --dir apps/web
API_SPEC := packages/api/openapi.yaml
REDOCLY_CONFIG := packages/api/redocly.yaml
GO_TAGS ?=
COMPOSE := docker compose -f deploy/docker-compose.yml
DEV_DATABASE_URL := postgres://hub:hub@127.0.0.1:55432/hub?sslmode=disable
# Where `make dev` keeps artifact content (HUB_DATA_DIR, ADR-0039): a folder under your data directory, next to the dev
# database's volume. `make db-reset` deletes it with the database.
DEV_DATA_DIR ?= $(or $(XDG_DATA_HOME),$(HOME)/.local/share)/ai-hub/dev
# Local secrets for `make dev` (e.g. Google sign-in, README): shell-style KEY=value lines, never committed.
HUB_ENV_FILE ?= $(HOME)/.config/ai-hub/hub.env

.DEFAULT_GOAL := help

.PHONY: seed preview gen-actions gen-tokens gen-icons assets docker db-reset install help setup web-add check lint lint-go lint-boundaries lint-web lint-api lint-api-compat lint-migrations lint-docs lint-release gen-check fmt test test-go bench test-web e2e e2e-image e2e-baselines-linux e2e-flaky smoke gen build build-web build-go dist release-notes release test-release dev dev-web db up down protect-main review-baseline review-baseline-timings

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

# A Go module can't embed files outside it, so the hub embeds copies (#142): the spec (internal/shared/apispec), the hub
# skill (internal/clients/skills), the hub extension, the commands every hub has (internal/server/hubcommands, #737), and the
# install script the hub serves at /install (internal/server/installscript, #799).
# They are gitignored build output: every target that builds, tests, lints or generates Go depends on assets.
assets: ## Copy the files the hub embeds (spec, hub skill, hub commands, install script) into apps/hub (cheap: copies only)
	cp $(API_SPEC) $(HUB_DIR)/internal/shared/apispec/openapi.yaml
	rm -rf $(HUB_DIR)/internal/clients/skills/hub
	mkdir -p $(HUB_DIR)/internal/clients/skills/hub
	cp -R skills/hub/. $(HUB_DIR)/internal/clients/skills/hub/
	rm -rf $(HUB_DIR)/internal/server/hubcommands/hub
	mkdir -p $(HUB_DIR)/internal/server/hubcommands/hub
	cp -R packages/hub-commands/. $(HUB_DIR)/internal/server/hubcommands/hub/
	cp deploy/install.sh $(HUB_DIR)/internal/server/installscript/install.sh

# What CI's required jobs run, minus what needs a PR or a browser: the roadmap check (needs PR_BODY), e2e (make e2e)
# and the docker image (make docker). gen-check runs last: it rewrites the generated files, then fails on drift.
check: ## Lint, tests, builds, release-script tests and gen-check (CI minus roadmap, e2e, docker)
	$(MAKE) lint test-go test-web test-release build-web build-go
	$(MAKE) gen-check

lint: lint-api lint-api-compat lint-go lint-boundaries lint-web lint-migrations lint-docs lint-release report-new-deps ## Lint API description, Go, web, migrations, the docs and the release files

# golangci-lint (incl. gocognit and dupl, with their exception lists in apps/hub/.golangci.yml), then the guardrails (#436) in
# apps/hub/scripts/guardrails: deadcode (deadcode.allow) and the file-size budget (file-size.allow).
lint-go: assets lint-go-guardrails
	$(GO_TOOL) golangci-lint run ./...

lint-go-guardrails: assets ## Dead code (deadcode.allow) and the Go file-size budget (file-size.allow), #436
	@$(HUB_DIR)/scripts/guardrails/deadcode.sh
	@$(HUB_DIR)/scripts/guardrails/file-size.sh

report-new-deps: ## Print the direct dependencies (Go, web) added since origin/main (information, not a failure)
	@$(HUB_DIR)/scripts/guardrails/new-deps.sh

# ADR-0031: the hub binary (CLI, runner) must not link server code. Fails if the dependency graph of ./cmd/hub
# holds a package under internal/server or the migrations. Test dependencies don't count (go list -deps without -test).
SERVER_PACKAGES := $(MODULE)/internal/server $(MODULE)/migrations
lint-boundaries: assets ## Fail if the hub binary depends on a server package (ADR-0031)
	@bad="$$($(GO) list -deps ./cmd/hub | grep -E '^($(MODULE)/migrations|$(MODULE)/internal/server)(/|$$)' || true)"; \
	if [ -n "$$bad" ]; then \
		echo "error: cmd/hub links server packages (ADR-0031):"; echo "$$bad" | sed 's/^/  /'; \
		echo "hint: server code belongs behind cmd/hub-server; move what both need to internal/shared"; \
		exit 1; \
	fi

lint-web:
	$(PNPM) lint

lint-api:
	pnpm exec redocly lint hub --config $(REDOCLY_CONFIG)

# Breaking API changes (ADR-0032 §5): oasdiff (pinned in tools/go.mod) against the newest v* tag, else where this branch left origin/main (git fetch origin main --tags).
lint-api-compat: ## Fail on a breaking API change unless info.version is bumped
	@$(HUB_DIR)/scripts/api-compat.sh $(GO_TOOL) oasdiff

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

lint-docs: ## Docs drift (#438): relative links and paths, operations, make targets, ADR index, avoided terms in UI copy
	go -C $(HUB_DIR)/tools test ./docscheck
	go -C $(HUB_DIR)/tools run ./docscheck $(CURDIR)

# Pinned like the tools in apps/hub/tools/go.mod; `go run …@version` because actionlint's YAML library conflicts with theirs.
ACTIONLINT := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
SHELLCHECK_IMAGE := koalaman/shellcheck:v0.11.0
# Every tracked shell script, found by .github/scripts/shell-scripts.sh (a *.sh file or a sh/bash shebang). Recursive (`=`):
# only lint-release reads the files, never another target's start.
SHELL_SCRIPTS = $(shell .github/scripts/shell-scripts.sh)
lint-release: ## Lint the GitHub workflows (actionlint) and the install script (shellcheck)
	@$(ACTIONLINT)
	@if command -v shellcheck >/dev/null 2>&1; then shellcheck $(SHELL_SCRIPTS); \
	elif command -v docker >/dev/null 2>&1; then docker run --rm --quiet -v "$(CURDIR):/mnt:ro" -w /mnt $(SHELLCHECK_IMAGE) $(SHELL_SCRIPTS); \
	else echo "error: lint-release needs shellcheck"; echo "hint: install shellcheck, or Docker to run $(SHELLCHECK_IMAGE)"; exit 1; fi

check-roadmap: ## A PR that closes an issue updates docs/ROADMAP.md or says why not (PR_BODY, BASE; CI's roadmap check)
	@.github/scripts/roadmap-check_test.sh
	@git diff --name-only "$${BASE:-origin/main}" HEAD | .github/scripts/roadmap-check.sh

fmt: ## Format Go and web code
	$(GO_TOOL) golangci-lint fmt ./...
	$(PNPM) format

test: test-go test-web test-release ## Unit and integration tests (Go integration tests need Docker)

test-go: assets
	$(GO) test -race $(if $(RUN),-run='$(RUN)') $(if $(COUNT),-count=$(COUNT)) $(if $(TIMEOUT),-timeout=$(TIMEOUT)) $(TESTFLAGS) $(or $(PKG),./...)

golden-events: assets ## Write the missing golden payload schemas of new event types/versions (apps/hub/.../eventspec/testdata/events); never overwrites
	$(GO) test ./internal/server/platform/eventspec -run TestEventPayloadsKeepTheirGoldenSchema -update

bench: assets ## Benchmarks (SSE fan-out, Rebuild; Docker, minutes, not part of check): BENCH=regexp, BENCHTIME=1x
	$(GO) test -run='^$$' -bench=$(or $(BENCH),.) -benchtime=$(or $(BENCHTIME),1x) -timeout=60m $(or $(PKG),./internal/server/)

test-release: ## Tests of the release scripts (deploy/changelog.sh, install.sh, api-compat.sh) and preview.sh
	sh deploy/changelog_test.sh
	sh deploy/check-ci_test.sh
	sh deploy/install_test.sh
	$(HUB_DIR)/scripts/api-compat_test.sh $(GO_TOOL) oasdiff
	bash $(HUB_DIR)/scripts/preview_test.sh
	sh apps/web/scripts/e2e-image_test.sh

test-web:
	$(PNPM) test $(WEB_ARGS)

e2e: assets ## Playwright end-to-end tests (E2E_ARGS="--project=phone -g drawer" narrows the run)
	$(PNPM) e2e $(E2E_ARGS)

# The same Playwright image on a laptop and in CI (#845): the version comes from pnpm-lock.yaml, the platform is linux/amd64, so a
# screenshot rendered here is the one CI renders. Needs Docker. apps/web/scripts/e2e-image.sh holds the details.
e2e-image: assets ## Playwright end-to-end tests in the official Playwright image CI uses (E2E_ARGS narrows the run); what CI's web job runs
	sh apps/web/scripts/e2e-image.sh run

e2e-baselines-linux: ## Write the workshop's new or changed Linux screenshot baselines (*-chromium-linux.png) in that image; run before a web PR's first push
	sh apps/web/scripts/e2e-image.sh baselines

e2e-flaky: ## List the flaky tests of the last CI-style e2e run (CI=1 make e2e) and fail over the budget (E2E_FLAKY_BUDGET, default 1)
	node apps/web/scripts/flaky-report.mjs apps/web/test-results/results.json

GEN_PATHS := $(HUB_DIR)/internal/server/api $(HUB_DIR)/internal/shared/client $(HUB_DIR)/internal/server/previousapi $(HUB_DIR)/internal/server/modules apps/web/src/shared/api

gen: assets ## Regenerate Go server, Go client, TS types and api-version.gen.ts (web) and sqlc stores (from the copied spec)
	$(GO_TOOL) sqlc generate
	$(GO_TOOL) oapi-codegen -config oapi-codegen.server.yaml internal/shared/apispec/openapi.yaml
	$(GO_TOOL) oapi-codegen -config oapi-codegen.client.yaml internal/shared/apispec/openapi.yaml
	$(GO_TOOL) oapi-codegen -config oapi-codegen.previous.yaml internal/server/previousapi/openapi.yaml
	pnpm exec openapi-typescript --redocly $(REDOCLY_CONFIG)
	$(PNPM) gen:api-version

gen-actions: ## Regenerate docs/design/actions.md (every web action, its keys and command) from the action registry
	$(PNPM) gen:actions

gen-check: gen ## Fail if generated code is out of date (CI); runs gen first, so it leaves the tree as gen would
	@test -z "$$(git status --porcelain -- $(GEN_PATHS))" || { git status --short -- $(GEN_PATHS); echo "generated code is stale: run 'make gen' and commit"; exit 1; }

gen-tokens: ## Regenerate apps/web/src/app/tokens.generated.css (design tokens and the three themes) from tokens.json and the theme generator
	$(PNPM) gen:tokens

gen-icons: ## Regenerate apps/web/public/favicon.ico and apple-touch-icon.png from favicon.svg (the source; uses Playwright's Chromium)
	$(PNPM) gen:icons

concept-shots: ## Regenerate the concepts' screenshots (docs/design/concepts/narrow at 390×844 and diff-view at 1440×900; uses Playwright's Chromium)
	$(PNPM) gen:concept-shots

build: build-web ## Build web assets, then bin/hub (CLI, runner) and bin/hub-server (with the web app embedded)
	$(MAKE) build-go GO_TAGS=webembed

# Also copies apps/web/dist into the hub's webembed package (gitignored), which embeds it with the webembed build tag.
WEBEMBED_DIST := $(HUB_DIR)/internal/server/webembed/dist
build-web:
	$(PNPM) build
	rm -rf $(WEBEMBED_DIST)
	cp -R apps/web/dist $(WEBEMBED_DIST)

install: assets ## Install the hub binary (no server) into $(go env GOBIN) so agents can call `hub`
	$(GO) install -trimpath -ldflags "$(LDFLAGS)" ./cmd/hub
	@command -v hub >/dev/null 2>&1 || echo "note: add $$(go env GOBIN || echo $$(go env GOPATH)/bin) to your PATH to run hub"

# bin/hub is the client (ADR-0031): it never carries web assets. GO_TAGS=webembed embeds the web app that build-web copied
# into package webembed in bin/hub-server; without it hub-server serves a "web app not built" page at /.
build-go: assets
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(CURDIR)/bin/hub ./cmd/hub
	$(GO) build -trimpath -tags "$(GO_TAGS)" -ldflags "$(LDFLAGS)" -o $(CURDIR)/bin/hub-server ./cmd/hub-server

# Release files (.github/workflows/release.yml): hub (the client, no web app) as hub_<os>_<arch>.tar.gz and hub-server
# (web app embedded) as hub-server_<os>_<arch>.tar.gz for each platform, the install script (installs hub only), and
# checksums.txt (SHA-256) over all of them.
DIST := dist
RELEASE_PLATFORMS := darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
dist: assets build-web ## Build the release files into dist/ (VERSION=vX.Y.Z; default: git describe)
	rm -rf $(DIST)
	mkdir -p $(DIST)
	@set -e; for p in $(RELEASE_PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		for bin in hub hub-server; do \
			out=$(DIST)/$${bin}_$${os}_$${arch}; tags=""; \
			[ "$$bin" = hub-server ] && tags=webembed; \
			echo "$$bin $(VERSION) for $$os/$$arch"; \
			mkdir -p $$out; \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -tags "$$tags" -ldflags "-s -w $(LDFLAGS)" -o $(CURDIR)/$$out/$$bin ./cmd/$$bin; \
			cp LICENSE $$out/; \
			tar -C $$out -czf $$out.tar.gz $$bin LICENSE; \
			rm -r $$out; \
		done; \
	done
	cp deploy/install.sh $(DIST)/
	cd $(DIST) && shasum -a 256 *.tar.gz install.sh > checksums.txt

# The release notes a release would carry (RELEASING.md): VERSION=vX.Y.Z; TO=<ref> (default HEAD). Prints to stdout.
release-notes: ## Print the release notes for VERSION=vX.Y.Z (summary, API version, changelog since the previous tag)
	@sh deploy/changelog.sh "$(VERSION)" --to "$(or $(TO),HEAD)"

# Cut a release: checks, then tags origin/main and pushes the tag; the release workflow does the rest (RELEASING.md).
release: ## Cut a release: make release VERSION=vX.Y.Z (tags origin/main, pushes the tag; the workflow publishes)
	@sh deploy/release.sh "$(VERSION)"

# make dev does everything for local use: dependencies, Postgres, the web app, `hub` installed as your CLI, `hub-server`
# built from the same source (web app embedded) into bin/, then the server, and your agent's daemon when
# HUB_DAEMON_HARNESS is set in $(HUB_ENV_FILE). Ctrl-C stops both (apps/hub/scripts/dev.sh).
DEV_ADDR ?= 127.0.0.1:8080
dev: assets db ## Run everything locally: deps, Postgres, web app, install `hub`, hub-server serve --dev on :8080, your agent's daemon (HUB_DAEMON_HARNESS)
	pnpm install --frozen-lockfile --prefer-offline --reporter=silent
	$(MAKE) build-web
	$(GO) install -trimpath -ldflags "$(LDFLAGS)" ./cmd/hub
	$(GO) build -trimpath -tags webembed -ldflags "$(LDFLAGS)" -o $(CURDIR)/bin/hub-server ./cmd/hub-server
	@sh $(HUB_DIR)/scripts/dev.sh "$$($(GO) env GOBIN | grep . || echo $$($(GO) env GOPATH)/bin)/hub" "$(CURDIR)/bin/hub-server" "$(HUB_ENV_FILE)" "$(DEV_DATABASE_URL)" "$(DEV_ADDR)" "$(DEV_DATA_DIR)"

# make seed fills a dev-mode hub through its API with a demo org (people, channels, threads, asks, tasks, a swarm, an idle
# and a working agent; #301). Safe to run twice. It needs the hub running with --dev (make dev).
SEED_SERVER ?= http://127.0.0.1:8080
seed: assets ## Fill a dev-mode hub with a demo org through the API (SEED_SERVER, default :8080); safe to run twice
	$(GO) run ./cmd/hub-seed --server "$(SEED_SERVER)"

# make preview PR=<n>: the pull request running on this machine, in a temporary worktree with its own database on free
# ports, seeded; Ctrl-C removes everything (apps/hub/scripts/preview.sh). Local only.
preview: ## Run pull request PR=<n> locally (temporary worktree, own database, free port, seeded); Ctrl-C cleans up
	@sh $(HUB_DIR)/scripts/preview.sh "$(PR)" "$(CURDIR)"

dev-web: ## Run the Vite dev server with hot reload (proxies /v1 to make dev; use dev login there, Google redirects back to :8080)
	$(PNPM) dev

db: ## Start only Postgres (Docker), published on 127.0.0.1:55432
	$(COMPOSE) up -d --wait postgres

docker: assets ## Build the self-hosting image (hub-server, web app embedded) as ai-hub:dev
	docker build -f deploy/Dockerfile -t ai-hub:dev .

# make smoke (#476): the shipped artifact, started. Builds the image with a known version (or uses SMOKE_IMAGE, built with
# VERSION=$(SMOKE_VERSION), as CI does), runs it against a throwaway Postgres on free ports and checks / (cache headers,
# ETag), a hashed asset, a missing asset, /v1/info's version, /readyz and one message through the SSE stream (deploy/smoke.sh).
SMOKE_VERSION ?= smoke-$(shell git rev-parse --short HEAD 2>/dev/null || echo local)
SMOKE_IMAGE ?=
smoke: assets ## Start the built image against a throwaway Postgres and check it (SMOKE_IMAGE=<image> skips the build)
	@set -e; image="$(SMOKE_IMAGE)"; \
	if [ -z "$$image" ]; then image=ai-hub:smoke; docker build -f deploy/Dockerfile --build-arg VERSION=$(SMOKE_VERSION) -t "$$image" .; fi; \
	sh deploy/smoke.sh "$$image" "$(SMOKE_VERSION)"

db-reset: ## DELETE all local hub data (dev database volume, artifact files) and start fresh Postgres
	$(COMPOSE) down -v
	rm -r -f "$(DEV_DATA_DIR)"
	$(COMPOSE) up -d --wait postgres

up: ## Build and start hub + Postgres in Docker (dev mode), wait until healthy
	$(COMPOSE) up --build -d --wait

down: ## Stop the Docker stack (keeps data)
	$(COMPOSE) down

protect-main: ## Apply the main-branch ruleset on GitHub (needs GitHub Pro or a public repo)
	gh api -X POST repos/{owner}/{repo}/rulesets --input .github/rulesets/protect-main.json

# Architecture review baseline (#434): measured numbers, no opinions. Pinned tools via `go run`/`pnpm dlx`, nothing in go.mod or package.json.
review-baseline: assets ## Measure the codebase (Go complexity/duplication/dead code/imports, web knip/cycles, API, events) into docs/reviews/2026-12/
	$(HUB_DIR)/scripts/review-baseline/run.sh

review-baseline-timings: assets ## Run the Go and Playwright suites for the slowest-tests tables (needs Docker; E2E_PORT must be free, never 8080)
	mkdir -p docs/reviews/2026-12/raw
	env $$(env | grep -o '^HUB_[A-Z_0-9]*' | sed 's/^/-u /') $(GO) test -race -json ./... > docs/reviews/2026-12/raw/gotest.json || true
	env $$(env | grep -o '^HUB_[A-Z_0-9]*' | sed 's/^/-u /') PLAYWRIGHT_JSON_OUTPUT_NAME=$(CURDIR)/docs/reviews/2026-12/raw/playwright.json E2E_PORT=$${E2E_PORT:-4317} $(PNPM) exec playwright test --reporter=json > /dev/null || true
	python3 $(HUB_DIR)/scripts/review-baseline/report.py $(CURDIR)
