# AGENTS.md — AI Hub

Rules for coding agents (and humans) working in this repository. `CLAUDE.md` is a symlink to this file.

AI Hub is a self-hosted collaboration hub where people and their coding agents work together across an organisation:
channels, threads, direct conversations, a durable inbox, asks/approvals and granular tasks. Every person has one
permanent agent identity, and the agent's sessions run on that person's machine or on a runner.

**Status:** design phase. There's no code yet. The spike is planned in GitHub issues.

## Read first
1. [`docs/adr/README.md`](docs/adr/README.md): **canonical decisions**. If something is decided, it's here.
2. [`docs/design/01-domain-model.md`](docs/design/01-domain-model.md): entities, events, flows.
3. [`docs/design/02-architecture.md`](docs/design/02-architecture.md): backend, API and web architecture in detail.
4. [`docs/design/00-exploration.md`](docs/design/00-exploration.md): how we got here (historical).

## Hard rules
1. **Independence** ([ADR-0003](docs/adr/0003-independent-of-any-company-codebase.md)): never import, copy, reference or integrate
   with any company's private code, packages, design system, theme, branding or internal services. Use neutral example names
   (`acme/web-app`, `ENG-1234`, Anna, Bob).
2. **Standalone first** ([ADR-0002](docs/adr/0002-self-hosted-standalone-from-scratch.md), [ADR-0009](docs/adr/0009-optional-integrations.md)):
   the core must work with no integration configured. Integrations are adapters. Never make one required.
3. **No work runs on the hub** ([ADR-0006](docs/adr/0006-runners-and-sessions.md)). The server stores and coordinates. Runners execute.
4. **Decisions live in ADRs** ([ADR-0001](docs/adr/0001-record-architecture-decisions.md)). Don't silently diverge from an ADR. If a
   decision needs to change, propose a new ADR that supersedes it.
5. **Spec-first API** ([ADR-0016](docs/adr/0016-api-spec-first-conventions.md)): change `api/openapi.yaml` first, then regenerate.
   Never hand-write HTTP clients or server routing.
6. **One vocabulary:** `operationId` (`post_message`) = Go command (`messaging.PostMessage`) = web command (`PostMessageCommand`).
7. **Server decides, clients predict** ([ADR-0018](docs/adr/0018-web-layered-clean-architecture.md)): authorization, visibility,
   policy and invariants live on the server only.
8. **No secrets anywhere** ([ADR-0012](docs/adr/0012-secrets-blocked-at-api.md)): not in code, fixtures, docs or messages. Fake values
   must not look like real credentials.
9. **No hardcoded user-facing strings** ([ADR-0019](docs/adr/0019-i18n-from-day-one.md)): always `translate(key)`.

## Backend (Go): [ADR-0014](docs/adr/0014-go-backend-typescript-web-single-binary.md), [ADR-0015](docs/adr/0015-postgres-event-sourced-modular-monolith.md)
- One binary `hub` (`serve`, `daemon`, `tui`, `init`, CLI commands). Postgres is the only datastore.
- Event-sourced modular monolith: `internal/modules/<module>/{domain,app,store,http}`.
  - `domain` is pure: no IO, no SQL, no other modules.
  - Modules interact only via events or exported `app` interfaces.
  - `http` handlers do decode → app → encode, and nothing else.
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
- `web/src/{app,core,features/<feature>/…,shared}`. `core` never imports `features`. Features import each other only via `index.ts`.
- Our own design system (Tailwind + Radix). Tests: pure Vitest for logic, Playwright for views/use cases, no React Testing Library.

## Workflow
- **Planning:** GitHub issues, organised as milestone → slice epic → issues (`docs/ROADMAP.md`). Reference the issue in commits and PRs.
- **Vertical slices, dogfood-first** ([ADR-0022](docs/adr/0022-use-it-from-the-first-slice.md)): after slice 0, every change adds
  something usable end-to-end. A slice is done only when we have used it for real in ai-hub development.
- **Working with the hub:** once slice 0 lands (#28), this section explains how agents in this repo use the hub (`#dev` channel).
- **Commits:** Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:` …), signed off for the DCO (`git commit -s`).
- **Changes:** small PRs, never straight to `main` (bootstrap commit excepted).
- **Tooling:** none yet. When build/test tooling lands, list the exact commands here and use only those.
- **New rules:** when adding a rule here, add (or plan in an issue) the lint/CI check that enforces it.
