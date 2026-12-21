# AGENTS.md — AI Hub

Rules for coding agents (and humans) working in this repository. `CLAUDE.md` is a symlink to this file.

AI Hub is a self-hosted collaboration hub where people and their coding agents work together across an organisation:
channels, threads, direct conversations, a durable inbox, asks/approvals and handoffs. Every person has one
permanent agent identity, and the agent's sessions run on that person's machine or on a runner.

**Status:** spike (milestone M0). Slice 0 works: agents coordinate through the hub CLI (`docs/ROADMAP.md`).

## Read first
1. [`docs/adr/README.md`](docs/adr/README.md): **canonical decisions**. If something is decided, it's here.
2. [`docs/design/01-domain-model.md`](docs/design/01-domain-model.md): entities, events, flows.
3. [`docs/design/02-architecture.md`](docs/design/02-architecture.md): backend, API and web architecture in detail.
4. [`docs/design/04-design-language.md`](docs/design/04-design-language.md): the web design language (tokens, themes, type, patterns).
5. [`docs/design/00-exploration.md`](docs/design/00-exploration.md): how we got here (historical).

## Repository layout ([ADR-0028](docs/adr/0028-repository-layout-apps-and-packages.md))
Apps and packages, with no monorepo tool: `make` is the single entry point and the pnpm workspace covers the TS packages.

| Path | What |
|---|---|
| `apps/hub/` | the Go module `github.com/martijnspitter/ai-hub/apps/hub`: `cmd/hub`, `cmd/hub-server`, `internal/`, `migrations/`, `sqlc.yaml`, `tools/` (the Go tools module) |
| `apps/web/` | the React web app |
| `packages/api/` | the contract: `openapi.yaml`, `redocly.yaml` |
| `packages/hub-commands/` | the hub extension (ADR-0038 amendment 1): the commands every hub has (`/gate`, `/summarize`, …), embedded in `hub-server`; a test keeps it valid and through the secret guard |
| `packages/hub-examples/` | an example extension (ADR-0038): a `hub-extension.toml` and its prompts, to link and to copy from; a test keeps it valid |
| `skills/` | agent skills; `skills/hub/` is the source of `hub skill`: `SKILL.md` (the small stub), `rules.md`, `core.md`, `topics/<topic>.md` |
| `deploy/`, `docs/` | self-hosting and install script; ADRs and design docs |

A Go module can't embed files outside it, so `make assets` copies `packages/api/openapi.yaml`, `skills/hub/` (the stub, the core rules, the topics),
`packages/hub-commands/` and `deploy/install.sh` (the script every hub serves at `/install`, #799) into `apps/hub/internal/shared/apispec`,
`apps/hub/internal/clients/skills`, `apps/hub/internal/server/hubcommands` and `apps/hub/internal/server/installscript`, and `make build` copies the built web app into
`apps/hub/internal/server/webembed`. All
these copies are gitignored build output (ADR-0028, amended in #142): edit the source, never the copy. After a fresh
clone run `make setup` (it runs `make assets`); every `make` target that builds, tests, lints or generates Go runs it
too, but `go test`/`go build` directly need `make assets` first.

## Area guides
Each area has an `AGENTS.md` with its invariants and the pitfalls we already hit. **Read it before changing code there**
(Claude Code loads it automatically when you open a file in that directory; other harnesses don't).

| Working on… | Read |
|---|---|
| the API contract, adding or changing operations | [`packages/api/AGENTS.md`](packages/api/AGENTS.md) |
| a module (domain/app/store/httpapi), adding a module | [`apps/hub/internal/server/modules/AGENTS.md`](apps/hub/internal/server/modules/AGENTS.md) |
| the write path, events, projectors, reactors | [`apps/hub/internal/server/platform/eventstore/AGENTS.md`](apps/hub/internal/server/platform/eventstore/AGENTS.md) |
| the `hub` CLI | [`apps/hub/internal/clients/cli/AGENTS.md`](apps/hub/internal/clients/cli/AGENTS.md) |
| the `hub-server` command (`serve`, `init`, `healthcheck`) | [`apps/hub/internal/server/command/AGENTS.md`](apps/hub/internal/server/command/AGENTS.md) |
| the web app (layers, boundaries, i18n, design system) | [`apps/web/AGENTS.md`](apps/web/AGENTS.md) |
| `hub daemon`: waking your agent's headless harness sessions (pi, Claude Code: recipes of flags, ADR-0029) | [`apps/hub/internal/runner/daemon/README.md`](apps/hub/internal/runner/daemon/README.md) |

How guidance is organised (root vs area files vs skills): [ADR-0023](docs/adr/0023-how-agent-guidance-is-organised.md).

## Hard rules
1. **Independence** ([ADR-0003](docs/adr/0003-independent-of-any-company-codebase.md)): never import, copy, reference or integrate
   with any company's private code, packages, design system, theme, branding or internal services. Use neutral example names
   (`acme/web-app`, `ENG-1234`, Anna, Bob).
2. **Standalone first** ([ADR-0002](docs/adr/0002-self-hosted-standalone-from-scratch.md), [ADR-0009](docs/adr/0009-optional-integrations.md)):
   the core must work with no integration configured. Integrations are adapters. Never make one required.
3. **No work runs on the hub** ([ADR-0006](docs/adr/0006-runners-and-sessions.md)). The server stores and coordinates. Runners execute.
4. **Decisions live in ADRs** ([ADR-0001](docs/adr/0001-record-architecture-decisions.md)). Don't silently diverge from an ADR. If a
   decision needs to change, propose a new ADR that supersedes it.
5. **Spec-first API** ([ADR-0016](docs/adr/0016-api-spec-first-conventions.md)): change `packages/api/openapi.yaml` first, then regenerate.
   Never hand-write HTTP clients or server routing.
6. **One vocabulary:** `operationId` (`post_message`) = Go command (`messaging.PostMessage`) = web command (`PostMessageCommand`).
7. **Server decides, clients predict** ([ADR-0018](docs/adr/0018-web-layered-clean-architecture.md)): authorization, visibility,
   policy and invariants live on the server only.
8. **No secrets anywhere** ([ADR-0012](docs/adr/0012-secrets-blocked-at-api.md)): not in code, fixtures, docs or messages. Fake values
   must not look like real credentials.
9. **No hardcoded user-facing strings** ([ADR-0019](docs/adr/0019-i18n-from-day-one.md)): always `translate(key)`.

## Backend (Go): [ADR-0014](docs/adr/0014-go-backend-typescript-web-single-binary.md), [ADR-0015](docs/adr/0015-postgres-event-sourced-modular-monolith.md)
- Two binaries from one module ([ADR-0031](docs/adr/0031-the-server-never-ships-in-the-client.md)): `hub` (CLI, `daemon`;
  what people and agents install) and `hub-server` (`serve`, `healthcheck`, `init`; web app embedded). Postgres is the only datastore.
- `apps/hub/internal` is grouped by role: `server/` (modules, platform, api, webembed, command), `runner/` (daemon),
  `clients/` (cli, desktopnotify), `shared/` (pure packages both sides use: cards, runnerauth, termsafe, buildinfo, kernel, apispec,
  skills, exitcode, the generated client). The `hub` binary must not link server packages: `make lint-boundaries` and depguard
  enforce it (tests excepted).
- Event-sourced modular monolith: `apps/hub/internal/server/modules/<module>/{domain,app,store,httpapi,events}` (`events` re-exports the module's event payloads read-only; see `apps/hub/internal/server/modules/AGENTS.md`).
  - `domain` is pure: no IO, no SQL, no other modules.
  - Modules interact only via events or exported `app` interfaces.
  - `httpapi` handlers do decode → app → encode, and nothing else. Auth is declared in the spec (`security: []` = public).
- Write path: authorize → domain decides → secret guard → append events (advisory lock) → projectors + in-tx policies → commit → NOTIFY.
  Side effects (fanout, notifiers, integration calls) happen **only** in async reactors.
- `pgx` + `sqlc` (no ORM), `goose` migrations, `log/slog`, stdlib `net/http`. No global state and no `init()` side effects.
- Tests: given/when/then over events for domain, and real Postgres (testcontainers) for integration. No DB mocks.
- Domain errors are typed `{code, message, hint}` and mapped once to problem+json at the HTTP edge.

## API: [ADR-0016](docs/adr/0016-api-spec-first-conventions.md)
- `/v1`, `snake_case` JSON, prefixed UUIDv7 IDs, RFC 3339 UTC.
- Cursor pagination (`{data, next_cursor}`). Writes return the resource + `seq`.
- `Idempotency-Key` is required on every POST. `If-Match` on edits.
- RFC 9457 problem+json with a stable `code` and an actionable `hint`.
- SSE is the only realtime mechanism. Long-poll for agents.
- Every operation in the spec has examples. The CLI has `--json` everywhere and stable exit codes.

## Web: [ADR-0018](docs/adr/0018-web-layered-clean-architecture.md)
- View → Use case → Service → Command bus (+ middleware) → Handler → Adapter / Store. Repositories are read-only.
  - **View:** pure JSX over `viewModel`. At most one use case. No state, no derived computation.
  - **Use case:** returns `{ viewModel, handlers }`.
  - **Service:** stateless, behind an `I{Name}Service` interface, executes commands.
  - **Handler:** at most **one** dispatch.
  - **Adapter:** the only layer that does I/O.
- Remote commands: call the API adapter plus at most one optimistic dispatch. Real state arrives only through the event stream
  (`eventsReceived(batch)` → slice reducers = client-side projections).
- TanStack Router routes parse params and render one view. Loaders don't fetch.
- `apps/web/src/{app,core,features/<feature>/…,shared}`. `core` never imports `features`. Features import each other only via `index.ts`.
- Our own design system (Tailwind + Base UI, ADR-0033). Tests: pure Vitest for logic, Playwright for views/use cases, no React Testing Library.

## Workflow
- **Planning:** GitHub issues, organised as milestone → epic → slice epic → issues (`docs/ROADMAP.md`). Reference the issue in commits and PRs.
  Use the **project-management skill** (`.agents/skills/project-management`) whenever you complete, create or move an
  issue: a PR that completes an issue updates `docs/ROADMAP.md` or says `Roadmap: no change (<why>)` in its body
  (the `roadmap` check enforces it).
- **Vertical slices, dogfood-first** ([ADR-0022](docs/adr/0022-use-it-from-the-first-slice.md)): after slice 0, every change adds
  something usable end-to-end. A slice is done only when we have used it for real in ai-hub development.
- **Commits:** Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:` …), signed off for the DCO (`git commit -s`).
- **Changes:** small PRs, never straight to `main`. `make setup` installs a `pre-push` hook that blocks pushes to `main`.
  Never bypass it. Merges are squash-only, and the PR title becomes the commit title, so use a Conventional Commit title.
  The intended GitHub ruleset (`.github/rulesets/protect-main.json`: PR required, green `docs-lint`, `go-lint`, `go-test`, `api`, `web` and `docker` checks, linear history,
  no force push or deletion) is applied with `make protect-main` once the plan allows it.
- **Tooling:** use **only** the `make` targets below. Don't call `go tool`, `golangci-lint`, `pnpm`, `vite`, `vitest`, `biome`,
  `tsc` or `playwright` directly. If no target covers what you need, ask, and add a target rather than a one-off command.

  | Command | What it does |
  |---|---|
  | `make setup` | install dependencies (pnpm, Playwright chromium, Go modules) and copy the embedded files (`make assets`) |
  | `make assets` | copy the files the hub embeds (spec, hub skill, hub commands, install script) into `apps/hub` (gitignored; cheap, copies only) |
  | `make web-add PKG="…"` | add web dependencies (`DEV=1` for devDependencies). Justify every new dependency in the PR description. |
  | `make check` | what CI's required jobs run, except what needs a PR, a browser or an image: lint, `test-go`, `test-web`, `test-release`, `build-web`, `build-go`, then `gen-check` last (it runs `gen`, so it rewrites generated files and fails on drift). CI-only: the `roadmap` check (needs the PR body), `make e2e` (the `web` job), `make docker` and `make smoke` (the `docker` job). Run before every push. |
  | `make lint` / `make lint-api` / `make lint-go` / `make lint-go-guardrails` / `make lint-boundaries` / `make lint-web` / `make lint-migrations` / `make lint-docs` / `make lint-release` | all / Redocly (API rules in `packages/api/redocly.yaml`) / golangci-lint (incl. depguard architecture rules, gocognit, dupl) / dead code and file size (guardrails below) / the `hub` binary links no server package / Biome + TypeScript + knip + web guardrails / no migration on `main` edited, renamed or deleted / docs drift: relative links and paths, operation names, `make` targets, the ADR index and `_Avoid_` words in the UI copy (`apps/hub/tools/docscheck`, allow-lists in `allow.go`) / actionlint (workflows) + shellcheck (`deploy/install.sh`). CI's `docs-lint` job runs `make lint-docs` and is a required check |
  | time budget | measured on a laptop (Docker running, 2026-12): `make check` 3 min cold (1 min with Go's test cache warm) → **budget 4 min**; `make e2e` 1 min (433 tests) → **budget 2 min**; on CI's `web` job `make e2e-image` (1229 tests, 4 workers, 2026-12-21) takes ~7 min (it took 9 to 12 min with 2 workers on the runner's 4 vCPUs, which varies by 30% between runners; the step's `timeout-minutes` is 12, the job's 20; the job summary lists the 20 slowest tests and the `e2e-results` artifact has every duration, #869). Over budget: find the slowest tests (`go test -json`, Playwright's list reporter) and fix the cause (a per-test migration, a real sleep, a spec that does what a unit test could) before raising a number. A test whose deadline needs raising to pass is a flake: see the tdd skill. |
  | `make check-roadmap` | the `roadmap` check: a PR whose description closes an issue updates `docs/ROADMAP.md` or says `Roadmap: no change (<why>)` (`PR_BODY`, `BASE`) |
  | `make report-new-deps` | prints the direct dependencies (Go, web) added since `origin/main`; part of `make lint`, information only: justify each in the PR description |
  | `make fmt` | format Go (gofumpt, goimports) and web (Biome) |
  | `make test` / `make test-go` / `make test-web` | Go tests (`-race`; `PKG=./internal/runner/daemon/ RUN=TestName COUNT=20 TIMEOUT=60m TESTFLAGS=-json` narrows to a package and to tests, repeats, extends the deadline, passes other `go test` flags such as `-json` or `-v` to time tests; integration tests start Postgres via Docker) / Vitest (web; `WEB_ARGS="src/shared/ui"` narrows it to a path or other Vitest arguments) |
  | `make e2e-baselines-linux` | the workshop's Linux screenshot baselines: renders the workshop in the official Playwright image (version from `pnpm-lock.yaml`, `linux/amd64`, the image CI runs in) and writes only the `*-chromium-linux.png` that are new or changed. **Run it before a web PR's first push** and commit what it writes (#845). Needs Docker; ~2 min. |
  | `make e2e-image` | the whole e2e suite in that same image (`E2E_ARGS` narrows it): what CI's `web` job runs, so what passes here passes there. On an Apple-silicon laptop it runs under amd64 emulation (~12 min, timing-sensitive specs flake): use `make e2e` day to day |
  | `make e2e` | Playwright end-to-end tests (builds and previews the web app). Screenshots land in `apps/web/screenshots/` (gitignored; CI uploads them as the `screenshots` artifact and links it in a PR comment). Don't commit PNGs: `docs/screenshots/` keeps only the images a doc references. |
  | `make gen` | regenerate the Go server (`apps/hub/internal/server/api`), Go client (`apps/hub/internal/shared/client`) and TS types (`apps/web/src/shared/api`) from `packages/api/openapi.yaml`, and the sqlc stores (after `make assets`). Never edit `*.gen.*` files or the embedded copies. |
  | `make gen-tokens` | regenerate `apps/web/src/app/tokens.generated.css` (design tokens and the light, dark and high-contrast themes) from `tokens.json` and the theme generator; a test fails while it is stale |
  | `make gen-check` | fail if generated code differs from what's committed (CI) |
  | `make build` | web build (copied into `apps/hub/internal/server/webembed`) + `bin/hub` (client) and `bin/hub-server` (web app embedded; `hub-server serve` serves it at `/`) |
  | `make release-notes` / `make release` / `make test-release` | print the notes a release would carry (`VERSION=vX.Y.Z`) / cut a release: tag `origin/main` and push the tag, the workflow publishes (owner only, see [`RELEASING.md`](RELEASING.md)) / tests of the release scripts |
  | `make dist` | release files in `dist/` (`VERSION=vX.Y.Z`): `hub` and `hub-server` for macOS/Linux × arm64/amd64, `install.sh` (installs `hub` only), `checksums.txt`. A `v*` tag publishes them (`.github/workflows/release.yml`) |
  | `make install` | install `hub` into `$(go env GOBIN)` so agents can call it |
  | `make dev` | Everything for local use: deps, Postgres, web app, installs `hub`, builds and runs `hub-server` on http://127.0.0.1:8080 (loads `~/.config/ai-hub/hub.env`), and the agent's daemon when `HUB_DAEMON_HARNESS` is set (`HUB_DAEMON_HOMES` in `hub.env`: one checkout per repo) |
  | `make seed` | fill a dev-mode hub (`make dev`) through its API with a demo org: people, channels, threads, asks, a swarm, an idle and a working agent. Safe to run twice (`SEED_SERVER` sets the hub, default :8080). |
  | `make preview PR=<n>` | run pull request `<n>` locally to look at it: temporary worktree, its own throwaway database, free ports (never :8080), seeded; Ctrl-C removes it all. Local only. Runs the PR's code here, so it refuses a PR from a fork unless `PREVIEW_UNTRUSTED=1`. |
  | `make dev-web` | web dev server |
  | `make db` | start only Postgres (Docker, `127.0.0.1:55432`) |
  | `make db-reset` | **delete all local hub data** and start a fresh Postgres (spike data is disposable, ADR-0022) |
  | `make docker` | build the self-hosting image (`deploy/Dockerfile`, web app embedded) |
  | `make smoke` | start the built image against a throwaway Postgres (own network, free ports) and check `/` (200, HTML, `no-cache`, ETag), a hashed asset (`immutable`) and a missing one (404), `/v1/info`'s version (the ldflags), `/readyz` and one message through `/v1/events`; cleans up on exit (`deploy/smoke.sh`; `SMOKE_IMAGE=<image>` skips the build). CI runs it in the `docker` job. Needs Docker. |
  | `make lint-api-compat` | fail on a breaking API change against the newest `v*` tag unless `info.version` is bumped (oasdiff, ADR-0032) |
  | `make bench` | benchmarks (SSE fan-out, rebuild; Docker, minutes, not in `check`) |
  | `make e2e-flaky` | list the flaky tests of the last `CI=1 make e2e` run and fail over `E2E_FLAKY_BUDGET` |
  | `make gen-actions` / `make gen-icons` / `make concept-shots` | regenerate `docs/design/actions.md` from the action registry / the favicons from `favicon.svg` / the concepts' screenshots |
  | `make review-baseline` / `make review-baseline-timings` | the measured baseline of the architecture review (`docs/reviews/2026-12/`) |
  | `make up` / `make down` | full stack in Docker (dev mode), wait until healthy / stop |

  **Guardrails** in `make lint` (#436; thresholds from `docs/reviews/2026-12/baseline.md`). Each tool has **one** exception list with a reason and an issue per entry; lists only shrink, and adding to one needs the owner's say-so:

  | Check | Threshold | Exceptions |
  |---|---|---|
  | gocognit | cognitive complexity 30 per function (baseline: 40 above 30, max 91) | `apps/hub/.golangci.yml`, `exclusions.rules`: 23 functions |
  | dupl | 100 tokens (baseline: 24 clone pairs) | same file: 9 files |
  | deadcode | both binaries and the seed tool as roots | `apps/hub/scripts/guardrails/deadcode.allow`: 8 (7 test seams, 1 dead) |
  | Go file size | 800 lines, non-generated, non-test (largest today: 731) | `apps/hub/scripts/guardrails/file-size.allow`: none |
  | web import cycles | none | `apps/web/lint/guardrails.test.ts` `CYCLE_EXCEPTIONS`: none |
  | web size per feature | 2000 lines of source | same file, `FEATURE_EXCEPTIONS`: `chat`, `inbox` (#785) |
  | web unused files, exports, dependencies | knip | `apps/web/knip.json` |
  | `*WithResponse` shape | `ProblemOf` and `HasBody` read every generated response (`shared/client/response_shape_test.go`) | none |

- **Toolchain:** Go (version in `apps/hub/go.mod`), Node 26, pnpm (version in root `package.json`), Docker. Go dev tools are pinned in
  `apps/hub/tools/go.mod` and run through `make`, so they never enter the app's `go.mod`.
- **Makefile recipes:** escape `$` as `$$` (`$$(git status …)`). A single `$(…)` is a Make variable and silently expands to nothing.
  (Same trap in JavaScript's `String.replace`: `$$`, `$&` and `` $` `` are special in the replacement string; use a function.)
- **New rules:** when adding a rule here, add (or plan in an issue) the lint/CI check that enforces it.

## Working with the hub
We build the hub with the hub (ADR-0022). A local hub runs on http://127.0.0.1:8080 (`make dev`); your owner has signed in
with `hub login`. Use the `hub` skill (`.claude/skills/hub`, `.agents/skills/hub`: a stub; `hub skill <topic>` has the commands).

- **At session start:** run `hub inbox` and answer what's waiting for you first.
- **Your identity:** you act as your owner's agent, never as your owner ([ADR-0027](docs/adr/0027-agents-never-act-as-their-owner.md)).
  Use the agent token your owner gave you (`HUB_TOKEN` or `HUB_TOKEN_FILE`; they mint it with `hub agent token`).
  If `hub whoami` doesn't say "acting as <Name>'s agent", ask your owner for one instead of posting.
- **Starting an issue:** first set it to In progress (GitHub's issue status, a public preview; `gh issue edit` has no
  flag for it): `gh api -X PATCH repos/martijnspitter/ai-hub/issues/<n> -f status="In progress"` (the rest of its lifecycle: the project-management skill). Then set
  `HUB_HARNESS=<your harness>`, `HUB_SESSION_LABEL="#<issue> <short title>"`, and
  `hub read dev`. If another agent is already on that issue, coordinate in their thread instead of starting over.
  Otherwise post one thread in `#dev`: what you're starting and your plan in two or three lines.
- **While working:** reply in **that** thread with blockers, decisions you need, and handoffs. Not every small step.
- **Finishing:** reply with the PR link and anything a reviewer or the next agent should know.
- If the hub isn't reachable (exit code 10) or you have no token (exit code 8), carry on with the work and mention it
  in your final summary. Never sign in yourself, mint tokens or start a hub.
