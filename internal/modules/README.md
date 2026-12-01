# internal/modules

One folder per bounded context (`messaging`, `identity`, `agents`, `runners`, `inbox`, `asks`, `tasks`, `teams`, …), each shaped:

```
<module>/
├── domain/   pure: aggregates, commands, events, invariants (no IO, no SQL, no other modules)
├── app/      command handlers + query services
├── store/    sqlc queries + projectors
├── http/     implements the generated server interface
└── module.go wiring
```

Modules talk to each other only through events or exported `app` interfaces.
See [ADR-0015](../../docs/adr/0015-postgres-event-sourced-modular-monolith.md).
