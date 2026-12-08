# internal/server/platform

Cross-cutting infrastructure shared by all modules ([ADR-0015](../../../../../docs/adr/0015-postgres-event-sourced-modular-monolith.md)).

| Package | What |
|---|---|
| `kernel` | **The only platform package domain code may import**: TypeIDs, typed errors (`kernel.Error`), `Event`, `Clock`. `kernel/kerneltest` has given/when/then helpers for domain tests. |
| `eventstore` | Append-only event log and the write path (`Execute`), projectors, in-transaction policies, idempotency replay, LISTEN wake-ups and checkpointed reactors. |
| `problem` | RFC 9457 problem responses; maps `kernel.Error` to HTTP status + code + hint. |
| `httpserver` | HTTP server, middleware (request ids, access log, panic recovery), health and readiness. |
| `config`, `logging`, `db`, `buildinfo` | Configuration, slog, Postgres pool + embedded migrations, version info. |
| `testpg` | Real Postgres for integration tests (`testpg.Database(t)`). |
