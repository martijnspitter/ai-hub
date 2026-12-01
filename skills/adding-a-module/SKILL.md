---
name: adding-a-module
description: Scaffolds a new bounded-context module in AI Hub (migration, sqlc store, pure domain, app service, HTTP handlers, server wiring, tests). Use when a task introduces a new kind of thing with its own events and tables, such as inbox, asks, tasks or runners. Not for adding an operation to an existing module (see adding-api-operations).
---

# Adding a module

A module is a bounded context with its own events and read models (ADR-0015). Rules live in
`internal/modules/AGENTS.md`. **`internal/modules/messaging` is the reference implementation**: mirror its files.

Copy this checklist and tick it off:

```
- [ ] 1. Events and rules designed (names, payloads, invariants, error codes)
- [ ] 2. Migration for the read models
- [ ] 3. sqlc.yaml entry + store/queries.sql, make gen
- [ ] 4. domain/ + kerneltest tests
- [ ] 5. store/projector.go
- [ ] 6. app/service.go (+ ports for other modules' data)
- [ ] 7. Spec operations (follow adding-api-operations) + httpapi/
- [ ] 8. Wire in internal/server
- [ ] 9. Tests: domain, app (testpg), API (generated client)
- [ ] 10. Area guide + docs updated, make check, make gen-check after commit
```

## 1. Design first
Write down the events (dotted snake_case, e.g. `inbox.item_created`), their payloads (snake_case JSON tags), the
decisions that emit them and the error codes. Check `docs/design/01-domain-model.md` for the intended model.
Post the design in the issue's hub thread if a person should weigh in.

## 2. Migration
`/migrations/NNNNN_<module>.sql` with goose `-- +goose Up` / `-- +goose Down`. Tables are read models: they
can be rebuilt from events, so no foreign keys into other modules' tables. Add the indexes your queries need.
Unique constraints back invariants (map violations with `db.IsUniqueViolation`).

## 3. Store queries
Copy the `messaging` block in `/sqlc.yaml`, replacing the paths. Write `store/queries.sql`, then `make gen`.
Use `sqlc.embed(t)` for joined rows and `sqlc.arg(name)::type` for clear parameter names.

## 4. Domain
`domain/<module>.go`: event types (constants + structs with `EventType()`), a small state struct, and pure
decision functions `func X(state, …ids, …input) ([]kernel.Event, error)`. Ids and time come in as arguments.
Only stdlib + `platform/kernel` imports (depguard enforces it). Test every rule with `kerneltest`.

## 5. Projector
`store/projector.go`: a `Projector` with a `Name()` and a `switch e.Type` that decodes each event and writes
through the generated queries on the given `tx`. Deterministic, no side effects; export `Projectors()`.

## 6. App service
`app/service.go`: `New(events, pool, ports…)`. Writes use `eventstore.Execute` (see adding-api-operations, step 5);
give events a `Subject` (`<aggregate>:<id>`) and a `Scope`. Need another module's data (names, membership)?
Define or reuse a port interface (like `auth.Profiles`) and let that module implement it. Never query its tables.

## 7. API
Add the operations to the spec (adding-api-operations). Create `httpapi/handlers.go` with a handler type **named
after the module** (`httpapi.Inbox`), so the server can embed it next to the others.

## 8. Wire it
In `internal/server/server.go`: append `<module>store.Projectors()` to the event store's projectors, construct the
service, and add the handler to `apiHandlers`. In `internal/server/api.go`: embed `*<module>http.<Module>`.
Side effects outside the database (notifications, deliveries) go in a Reactor registered with the runner.

## 9. Tests
- `domain/*_test.go`: `kerneltest.Given(…).When(…).Then(…)`
- `app/*_test.go`: real Postgres with `testpg.Database(t)`, migrations via `db.Migrate`
- `internal/server/<module>_test.go`: the generated client against `startServer(t, true)`

## 10. Finish
Add the module's rules and pitfalls to `internal/modules/AGENTS.md` (or a module-level `AGENTS.md` + `CLAUDE.md`
symlink if it has many). Run `make check`; after committing, `make gen-check`.
