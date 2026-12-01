# internal/platform/eventstore — the write path

Every state change in the hub goes through `Execute` ([ADR-0015](../../../docs/adr/0015-postgres-event-sourced-modular-monolith.md)).

## Invariants — do not break
- **Write only through `Execute`.** `decide` may read through its `tx` but must not write; projectors and policies do the writing.
- **The append lock (`pg_advisory_xact_lock`) makes seq order equal commit order.** Cursor readers (SSE, reactors) rely on it.
  `TestCursorReadersNeverSkipEventsUnderConcurrentWrites` fails without it — keep it that way.
- **Events are append-only** (a trigger rejects UPDATE/DELETE). To change meaning, add a new event type or version and upcast on read.
- **Projectors are deterministic and in-transaction**; a projector error rolls back the events too.
- **Side effects outside the database only in Reactors**, after commit: delivery is at least once and in seq order, so
  handlers must be idempotent. Never call external systems from a projector, policy or decide func.
- Policies' follow-up events are authored by `SystemActor` with causation/correlation set; chain depth is capped.
- The guard (secret guard) sees every event, including policy follow-ups, before anything is stored.

## Idempotency
- Keys are scoped per actor. Same key + same `RequestHash` → the stored result is replayed and nothing is written;
  same key + different hash → `idempotency_key_reused`.
- Results are stored as JSON for replay: never put credentials in a `Result`.
