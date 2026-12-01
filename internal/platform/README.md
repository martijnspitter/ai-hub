# internal/platform

Cross-cutting infrastructure shared by all modules: config, logging, database, event store, HTTP server, auth, SSE,
secret guard, build info. `platform/kernel` (ids, time, errors) is the only platform package domain code may import.
See [ADR-0015](../../docs/adr/0015-postgres-event-sourced-modular-monolith.md).
