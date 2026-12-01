# internal/modules

One folder per bounded context (`identity`, `messaging`, `inbox`, `asks`, `tasks`, `runners`, …), each shaped:

```
<module>/
├── domain/    pure: events, decisions, invariants. Imports only the stdlib + platform/kernel (depguard).
├── app/       use cases: load state, call domain, eventstore.Execute; tokens and other non-event state.
├── store/     queries.sql → sqlc-generated *.gen.go (`make gen`, config in /sqlc.yaml) + projectors.
└── httpapi/   implements this module's part of the generated StrictServerInterface.
               The handler type is named after the module (e.g. httpapi.Identity) so the server can embed them all.
```

Modules talk to each other only through events or exported `app` interfaces.
Wiring happens in `internal/server` (register projectors/policies/reactors, embed handlers).
See [ADR-0015](../../docs/adr/0015-postgres-event-sourced-modular-monolith.md).
