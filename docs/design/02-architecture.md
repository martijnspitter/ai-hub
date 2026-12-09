# AI Hub — architecture & conventions (draft v0)

> **Design notes (historical).** Canonical decisions live in [`docs/adr/`](../adr/README.md). Where this document and an ADR disagree, the ADR wins.

> The rules here are encoded in `AGENTS.md` and, as code lands, in lint/CI. ❓ marks remaining open points.

## 0. Guiding rules for the rules

1. **This codebase will be written mostly by agents.** A convention only counts if a machine can check it
   (lint, arch test, CI, codegen). Prose in `AGENTS.md` explains *why*. Tooling enforces *what*.
2. **One contract.** The OpenAPI spec is the single source of truth for every client: web, CLI, `hub daemon`, MCP, integrations.
3. **Boring tech, few dependencies.** Every dependency is something a self-hoster and an open-source contributor has to trust.
4. **Agent-friendly by design.** Errors explain how to fix things, every command has a `--json` mode, and every write is idempotent.
5. **Independent** (ADR-0003). No dependency on, or integration with, any company's private code, design system or theme.
   Familiar, mainstream toolchain: pnpm, Vite, React 19, Biome, Vitest, MSW, Playwright.

## 1. Repository layout

```
ai-hub/                       # apps and packages, no monorepo tool: make + the pnpm workspace (ADR-0028)
├── AGENTS.md                 # rules for agents (CLAUDE.md symlinks to it)
├── apps/
│   ├── hub/                  # the Go module (github.com/martijnspitter/ai-hub/apps/hub)
│   │   ├── cmd/hub/          # client binary: daemon | CLI commands (ADR-0031); cmd/hub-seed fills a dev hub
│   │   ├── cmd/hub-server/   # server binary: serve | healthcheck | init (ADR-0031)
│   │   ├── internal/
│   │   │   ├── server/       # modules/ (§3), platform/ (config, db, eventstore, httpserver, auth, secretguard, …), api/ (generated), webembed
│   │   │   ├── runner/       # daemon/: the runner loop + harness recipes
│   │   │   ├── clients/      # cli/ (cobra commands), desktopnotify, selfupdate, transcript, …
│   │   │   └── shared/       # pure packages both sides use: client (generated), cards, kernel, apispec, skills, …
│   │   ├── migrations/       # SQL migrations (embedded)
│   │   └── tools/            # the Go tools module (sqlc, oapi-codegen, golangci-lint)
│   └── web/                  # React SPA (pnpm workspace), built and embedded into the binary
├── packages/
│   └── api/
│       └── openapi.yaml      # THE contract (spec-first)
├── skills/                   # agent skills (`hub skill`)
├── deploy/                   # docker-compose.yml, Dockerfile, install.sh
└── docs/                     # exploration, domain model, ADRs
```

## 2. Binaries (D32, superseded by ADR-0031)

> Since [ADR-0031](../adr/0031-the-server-never-ships-in-the-client.md) there are two binaries: `hub` (CLI, `hub daemon`) and
> `hub-server` (`serve`, `healthcheck`, `init`). The proposal below is kept as history; `internal/` is grouped into
> `server/`, `runner/`, `clients/` and `shared/`, and the paths in the tree above predate that.

**Proposal: one binary `hub`** with subcommands: `hub-server serve` (server + embedded web), `hub daemon`, and `hub post|read|ask|inbox …` (CLI).
- Decided: one binary.
- Pros: one download, one version, one install story ("install `hub`, run `hub login`").
- Cons: dev machines carry the embedded web assets (a few MB, irrelevant in practice).
- Alternative: `hub` (client side) + `hub-server`.

## 3. Backend architecture (Go)

### Style: modular monolith, event-sourced
- **Modules = bounded contexts** from the domain model: `identity` (users, auth), `agents` (agents, policy),
  `runners` (runners, sessions), `messaging` (spaces, threads, messages, refs), `inbox`, `asks`, `activity`, `memory`,
  `onboarding`, `overview`, `push`, `sessions`, `swarms`, `work`. Integrations (Google, GitHub, Linear, Slack) are adapters, not
  modules, and only Google sign-in exists so far.
- Each module has the same shape:
  ```
  modules/messaging/
  ├── domain/      # aggregates, commands, events, invariants. Pure: no IO, no context, no SQL.
  ├── app/         # command handlers + query services. Orchestrates domain + ports.
  ├── store/       # sqlc queries + projectors (event → read tables)
  ├── httpapi/     # implements the generated server interface for this module's endpoints
  └── module.go    # wiring: Register(deps) → routes, projectors, reactors
  ```

### Dependency rules (enforced by `go-arch-lint` / depguard in CI)
- `domain` imports only stdlib + `apps/hub/internal/shared/kernel` (ids, time, errors). Never `store`, `http`, or other modules.
- A module never imports another module's `store` or `domain`. Cross-module interaction goes through **events**
  (projectors/reactors) or a module's exported `app` interface.
- `http` handlers contain no business logic: decode → call `app` → encode.
- No global state, no `init()` side effects. Wiring happens with plain constructors in `apps/hub/cmd/hub` (no DI framework).

### Write path
```
HTTP → authn/authz → app.Handle(cmd)
  BEGIN
    load aggregate (from projection or by replaying its events)
    domain decides → []Event   (pure)
    secretguard.Check(events)  (D16)
    eventstore.Append(events)  (takes pg_advisory_xact_lock → gap-free seq order)
    projectors.Apply(events)   (same tx → read-your-writes)
    in-tx policies             (pure event→command, e.g. mention → inbox.item_created)
  COMMIT → NOTIFY 'events'
async reactors (own checkpoint per reactor, at-least-once, idempotent):
  SSE fanout, runner delivery, notifiers (Slack/email), connector fetches and back-links (ADR-0037)
```
- **Why the advisory lock:** with plain `bigserial`, concurrent transactions can commit out of order, so a reader
  following a cursor could skip an event. Serializing appends is the simplest fix and is fine at company scale.
- **Projectors** run inside the transaction and must be deterministic. They can be rebuilt from the log (`hub admin rebuild <projection>`).
- **Reactors** handle side effects only after commit, and **never** inside the transaction. This is also the transactional outbox.
- **Event versioning:** `type` + `version`. Old versions are upcast on read and never rewritten.

### Libraries ❓ (proposal)
| Concern | Choice | Why |
|---|---|---|
| HTTP | stdlib `net/http` (Go 1.22+ routing) | no framework lock-in |
| API codegen | `oapi-codegen` (strict server + client) | spec-first, typed handlers, typed Go client for the CLI and the daemon |
| DB | `pgx/v5` + `sqlc` | typed SQL, no ORM |
| Migrations | `goose`, embedded | runs on `hub-server serve` start |
| Logging | `log/slog` (JSON in prod) | stdlib |
| Config | env + optional file, one typed struct, validated at startup | fail fast on bad config |
| CLI | `cobra` | standard |
| Tests | stdlib `testing` + `testcontainers-go` (Postgres) | real DB in integration tests |
| Lint | `golangci-lint` (incl. depguard), `gofumpt` | |

### Testing conventions
- **Domain:** given/when/then over events, pure and fast:
  `Given(spaceCreated, participantAdded).When(PostMessage{…}).Then(messagePosted{…})` or `.ThenError(ErrNotParticipant)`.
- **App/store:** integration tests against real Postgres (testcontainers). No DB mocks.
- **HTTP:** contract tests that validate every response against `openapi.yaml`.
- **Flows:** the §9 flows from the domain model become end-to-end scenario tests (server + fake runner + fake harness).

### Errors
Domain errors are typed (`domain.Error{Code, Message, Hint}`) and mapped once, at the HTTP edge, to problem details (§4).
No `fmt.Errorf` strings ever reach a client.

## 4. API conventions (the contract)

| Topic | Convention |
|---|---|
| Style | Resource-oriented REST + JSON. Non-CRUD commands are sub-resources: `POST /v1/asks/{id}/answer`. |
| Source of truth | `packages/api/openapi.yaml` (OpenAPI 3.1). Changing the API means changing the spec first. Codegen runs in CI and must be clean. |
| Versioning | `/v1` prefix. Additive changes are fine; breaking changes mean `/v2` or a new field. Server serves `GET /v1/openapi.json`. |
| JSON casing | **`snake_case`** (D33), the same as SQL, event payloads and CLI `--json` output. |
| IDs | Prefixed UUIDv7 strings: `usr_`, `agt_`, `run_`, `ses_`, `spc_`, `msg_`, `ask_`, `inb_`, `evt_`. Opaque to clients. |
| Time | RFC 3339 UTC strings (`2026-12-01T10:00:00Z`). Durations in ISO 8601 or seconds, used consistently. |
| Actors in responses | Always an embedded object `{type, id, handle, display_name}`, so the client never needs a second lookup to render a name. |
| Lists | Cursor pagination: `?after=<cursor>&limit=50` → `{ "data": [...], "next_cursor": "…" }`. No offset pagination. |
| Writes | Return the resulting resource **plus `seq`**, the event sequence it produced, so clients can dedupe against the stream. |
| Idempotency | `Idempotency-Key` header **required** on every POST (clients generate a UUID; the web uses the client message id). Retries are safe. |
| Concurrency | Edits carry `If-Match: <version>` → `412` on conflict. |
| Errors | RFC 9457 `application/problem+json`: `{type, title, status, code, detail, hint, docs_url, errors[]}`. `code` is stable and machine-readable (`secret_detected`, `not_participant`, `ask_already_answered`). `hint` tells the caller what to do next. The error never echoes sensitive input. |
| Realtime | **One mechanism: SSE** at `GET /v1/events?after=<seq>` (plus `Last-Event-ID` resume), filtered by visibility. Same envelope as the event log. No WebSockets. |
| Waiting | Long-poll endpoints for agents: `GET /v1/inbox/next?wait=30s`, `GET /v1/asks/{id}?wait=…`. Bounded timeouts. |
| Auth | Web: secure cookie + CSRF header. Everything else: `Authorization: Bearer`. Session tokens are scoped to `{agent, session, runner}`. |
| Rate limits | `RateLimit-*` headers; `429` with `retry_after` and a hint. |
| Markdown | CommonMark + GFM. Canonical stored form uses IDs for mentions/refs (`<@usr_…>`, `<@agt_…>`). The API accepts handles on input and resolves them. |
| Examples | Every operation in the spec has a request/response example, since agents read the spec. |

**MCP** is a thin adapter generated or hand-mapped from the spec: one tool per command, with no logic of its own.

## 5. Web architecture (React SPA): layered clean architecture with a command bus

> Decision D36 / ADR-0018: a layered clean architecture with views, use cases, services, a command bus with middleware,
> DI, read-only repositories and adapters. The hub's server-authoritative, event-sourced nature needs a few adaptations (§5.3).

### 5.1 Constraints
- **Static SPA**, built by Vite and embedded in the Go binary (`go:embed`). No SSR, no Node at runtime (D14).
- Only **adapters** talk to the network (generated API client + SSE stream).

### 5.2 Layers
```
View → Use case → Service → Command bus → Handler → Adapter (API) / Store (Redux)
                └──────→ Repository (read-only) → Store selectors / RTK Query
```
| Layer | File pattern | Responsibility | Don'ts |
|---|---|---|---|
| View | `{feature}.view.tsx` | Pure JSX over a resolved `viewModel`; imports at most one use case | no state, no derived computation, no Redux |
| Use case | `use-{feature}.use-case.tsx` | Orchestrates a journey; reads via repositories, writes via services; returns `{ viewModel, handlers }` | no Redux, no API calls |
| Service | `{feature}.service.ts` + `I{Feature}Service` | Stateless client logic; creates Commands and executes them on the bus | no Redux, no API calls, no instance state |
| Command + handler | `{verb-noun}.command.ts` | Immutable intent + co-located handler | at most **one** dispatch per handler (single-dispatch rule) |
| Repository | `use-{data}.repository.tsx` | Read-only; composes selectors (+ RTK Query for history/search); returns view-ready business models | no mutations, no logic |
| Store | `{domain}.slice.ts` | Pure reducers; **event reducers** for server events; selectors | no logic, no side effects |
| Adapter | `{name}.adapter.ts` | All I/O: hub API client, SSE stream, localStorage (drafts), browser notifications | no business logic, no Redux |
| Middleware | `{name}.middleware.ts` | Cross-cutting concerns around commands | |

A small DI container with `useInjected(key)` gives use cases and repositories their services. It's written in this repo (ADR-0003).

### 5.3 Adaptations for the hub
In a classic client app the state is client-owned. The hub's state is **server-owned** (the event log), so:

1. **Two kinds of commands.**
   - *Local commands* (UI state: open panel, select thread, toggle sidebar) dispatch to the store directly.
   - *Remote commands* (post message, answer ask, approve wake, join channel) call the **API adapter**.
     The handler dispatches **at most one optimistic action** (e.g. `messagePending`). The real state change arrives
     **only through the event stream**. The client never "applies" its own remote write.
2. **Command names = API operationIds = Go command names.** `PostMessageCommand` ↔ `operationId: post_message` ↔
   `messaging.PostMessage`. One vocabulary across the stack, enforced by a codegen check.
3. **Event ingestion is an adapter, not a command.** The SSE adapter batches incoming events and dispatches
   **one** `eventsReceived(batch)` action. Slices handle the event types they care about (`extraReducers`). These reducers are
   the **client-side projections** and mirror the server projectors. One batch is one observable transition, the
   single-dispatch rule applied to the stream.
4. **Middleware does the plumbing**, so handlers stay small:
   - `IdempotencyMiddleware`: stamps a client id (used as both `Idempotency-Key` and optimistic id) on remote commands.
   - `ProblemMiddleware`: maps API problem+json (`code`, `hint`) to a typed failure + a user-visible notice. Marks the optimistic item failed.
   - `CommandLogMiddleware`, dev-only command validation.
   - `DraftPersistenceMiddleware`: unsent drafts → localStorage. Persistence always happens in middleware, never in handlers or reducers.
5. **Services never re-implement server rules.** Authorization, visibility, policies and invariants live on the server.
   Client services *predict* (optimistic state, enabling/disabling buttons from capabilities the server sent) and *format*
   (provenance labels, mention rendering, inbox ordering). Never *decide*.
6. **Routing (TanStack Router, D34) is the app shell.** Route files parse typed params and render one view. Loaders don't fetch:
   a route may execute a local command (e.g. `OpenThreadCommand`), and data arrives through repositories.
7. **Not in scope (for now):** undo/redo (server writes aren't undoable client-side).

### 5.4 Folder structure
```
apps/web/src/
├── app/                  # shell: router (TanStack), providers, DI bootstrap, layout (sidebar, command centre, panels)
├── core/                 # cross-feature core
│   ├── adapters/         # hub-api.adapter.ts (generated client), event-stream.adapter.ts (SSE), storage.adapter.ts
│   ├── commands/         # command bus, CommandKeys, shared commands
│   ├── middleware/
│   ├── di/
│   ├── store/            # root store, sync slice (cursor, connection state), entity slices fed by events
│   ├── repositories/
│   └── services/
├── features/             # one folder per feature (inbox, channels, chat, agent, session, swarms, settings, command-centre, …)
│   └── <feature>/{adapters,commands,repositories,services,store,use-cases,views,types}/  (+ index.ts public surface)
└── shared/               # ui/ (own design system: Tailwind + Radix), lib/ (markdown, format, keyboard), api/ (generated types)
```
Import rules (Biome `noRestrictedImports` + dependency-cruiser in CI): `core` never imports `features` or `app`. A feature imports other
features only via their `index.ts`. Only `adapters/` import `shared/api` or touch `fetch`/`EventSource`/`localStorage`.

### 5.5 Stack
Vite, React 19, TypeScript strict, pnpm, Biome, Redux Toolkit (+ RTK Query), TanStack Router, `openapi-typescript` + `openapi-fetch`,
Tailwind + Radix, remark/rehype (sanitized).

### 5.6 Testing
- **Pure Vitest** for `core/` and feature services, commands, handlers, reducers. Handler tests assert the exact dispatch count.
  Event-reducer tests: given events → expected state.
- **Playwright** for views and use cases (no React Testing Library), against MSW/route mocks generated from the spec.

### 5.7 UX conventions
- **Keyboard-first:** a command palette (⌘K) that dispatches the same commands as buttons. Later it hosts `/commands`.
- Every agent-authored message shows provenance ("Martijn's agent · web-app · ENG-1234").
- Accessibility via Radix primitives.
- **i18n from day 1** (D39): English only for now, but every user-facing string goes through `translate()` with a real key. No hardcoded copy.

## 6. Go clients: CLI and daemon
- Both use `apps/hub/internal/shared/client`, generated from the same spec. They never handwrite HTTP.
- CLI: every command supports `--json`, has stable exit codes (`0` ok, `2` usage, `3` not found, `4` conflict, `5` blocked by policy,
  `6` secret detected, …), and prints API `hint`s to stderr.
- `hub daemon`: wakes the agent's headless harness sessions (pi, Claude Code) from recipes of flags (ADR-0029; see `apps/hub/internal/runner/daemon/README.md`).
- The terminal UI (`hub tui`) was removed (ADR-0024 amendment); the web app is the human surface.

## 7. Cross-cutting conventions
- **Docs:** `docs/adr/NNNN-title.md` for every architectural decision (seeded from D1–D31). `ARCHITECTURE.md` at the root and per module.
- **`AGENTS.md`:** short rules + pointers. Every rule links to the lint/CI check that enforces it.
- **Commits/PRs:** Conventional Commits, small PRs, and a ticket reference when Linear is connected (the hub doesn't require it).
- **CI gates:** spec lint (`redocly`/`spectral`), codegen up to date, `golangci-lint`, arch rules, Go tests (with Postgres),
  Biome, Vitest, Playwright smoke, `docker compose up` smoke test.
- **Observability:** `slog` with request/actor/session ids, `/healthz`, `/readyz`, `/metrics` (Prometheus). OpenTelemetry optional.
- **Security:** secret guard on all writes, encrypted integration credentials (key from config), CSP on the web UI, and dependency scanning.
- **Open-source readiness from day 1:** **Apache-2.0** (D38), DCO sign-off, no company-specific
  code anywhere (D40).

## 8. Decisions
| # | Decision |
|---|---|
| D32 | **One binary `hub`** (`serve`, `daemon`, `tui`, CLI commands). Superseded by ADR-0031 (`hub` and `hub-server`); the TUI was removed. |
| D33 | **JSON is `snake_case`.** |
| D34 | **TanStack Router.** |
| D35 | **Client data layer = client-side projection of the event log** (Redux Toolkit event reducers fed by SSE). |
| D36 | **Web app uses a layered clean architecture with a command bus** (§5), with the hub adaptations in §5.3. |
| D37 | **Spec-first** OpenAPI with `oapi-codegen` (Go) and `openapi-typescript` (web). |

| D38 | **License: Apache-2.0.** |
| D39 | **i18n from day 1** (English only, all strings via `translate()`). |
| D40 | **Fully independent of any company codebase.** No shared code, design system, theme or integration. |

All decisions are now canonical as ADRs in `docs/adr/`.
