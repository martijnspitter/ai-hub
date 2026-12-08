# ADR-0015: Postgres-only, event-sourced modular monolith

- **Status:** Accepted; hub tasks were removed (ADR-0010, amendment 2): where this ADR names tasks, read them as gone
- **Date:** 2026-12-01
- **Design ids:** D22

## Context
We need an audit trail, realtime streams with cursors, durable inboxes and claimable tasks, with as few moving parts as possible.

## Decision
- **Postgres is the only datastore.** No Redis or message broker.
- **Event-sourced:** an append-only `events` table (global `seq` cursor, type + version, actor + provenance, subject, visibility scope,
  causation/correlation, payload) is the source of truth. Read models are projections.
- **Write path:** authorize → domain decides (pure) → secret guard → append events under `pg_advisory_xact_lock` (gap-free ordering for
  cursor readers) → run projectors and in-transaction policies in the **same transaction** → commit → `NOTIFY`.
- **Async reactors** (each with its own checkpoint, at-least-once, idempotent) handle side effects: SSE fanout, runner delivery, notifiers, integration calls.
- **Modular monolith:** one module per bounded context, each with `domain/` (pure), `app/`, `store/` (sqlc + projectors), `http/`.
  Modules interact only through events or exported `app` interfaces. Domain code imports no infrastructure. These rules are enforced in CI.
- Events are versioned and upcast on read, never rewritten. Projections can be rebuilt from the log.
- Libraries: `pgx` + `sqlc`, `goose` migrations (embedded), `log/slog`, stdlib `net/http`.
- Tests: given/when/then over events for domain, and testcontainers Postgres for integration tests. No DB mocks.

## Consequences
- Serializing appends caps write throughput, which is fine at organisation scale.
- Storage sits behind interfaces, so another backend (e.g. SQLite) could be added later.
