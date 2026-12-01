---
name: adding-api-operations
description: Adds or changes an operation in the AI Hub API end to end (OpenAPI spec, generated code, module handler and use case, tests). Use when a task in this repository needs a new endpoint, a new request or response field, or a CLI command backed by a new API operation. Not for new modules (see adding-a-module).
---

# Adding an API operation

The spec is the contract; everything else is generated from it or implements it. Rules live in
`api/AGENTS.md` and `internal/modules/AGENTS.md`; this is the order of work.

Copy this checklist and tick it off:

```
- [ ] 1. Spec: operation in api/openapi.yaml
- [ ] 2. make lint-api passes
- [ ] 3. make gen
- [ ] 4. Handler in internal/modules/<module>/httpapi
- [ ] 5. Use case in internal/modules/<module>/app (+ domain if it writes)
- [ ] 6. Queries in store/queries.sql (then make gen again)
- [ ] 7. API test through the generated client
- [ ] 8. CLI command, if agents need it
- [ ] 9. make check, commit, make gen-check
```

## 1. Spec
Add the path to `api/openapi.yaml`, next to its siblings. Copy the shape of a similar operation:
- reads like `get_thread` / `list_threads` (pagination: `After` + `Limit` parameters, `{data, next_cursor}`)
- writes like `post_message` (`IdempotencyKey`, `ActAs`, `Harness`, `SessionLabel` parameters; `201` with the resource)

Every operation needs a snake_case `operationId`, a `description`, an example per body, and
`default: $ref: "#/components/responses/Problem"`. Reuse schemas from `components`; new schemas use
snake_case properties and `additionalProperties: false`. Public operations add `security: []`.

## 2–3. Lint and generate
`make lint-api` (Redocly with our rules), then `make gen`. The build now fails with
"missing method <GoName>": that's the list of what to implement.

## 4. Handler
Implement the method on the module's handler type (e.g. `func (h *Messaging) GetThread(…)` in
`internal/modules/messaging/httpapi/handlers.go`). Shape: `auth.Require(ctx)` → call the app service →
map to `api.*` types. No business logic here. Errors are returned as-is; the server maps `kernel.Error` to problems.

## 5. Use case
Reads: query the read model through `store.Queries`, resolve actors through `auth.Profiles`, return a view.
Writes: `eventstore.Execute(ctx, s.events, actor.Command("<operation_id>", idemKey, eventstore.HashRequest(…)), decide)`,
where `decide` loads state with `store.New(tx)`, calls a pure domain function and returns `Decision{Events, Result}`.
New rules go in `domain/` with a `kerneltest` test. Every error is a `kernel.Error` with a code **and a hint**.

## 6. Queries
Add named queries to the module's `store/queries.sql` (`-- name: X :one|:many|:exec`), then `make gen`.
New tables need a migration in `/migrations` (`NNNNN_description.sql`, goose Up/Down) and a projector case.

## 7. Test
Drive the real server with the generated client in `internal/server/<module>_test.go`
(`startServer(t, true)`, `signIn(…)`): the happy path, and each error code with its hint.

## 8. CLI (optional)
Add or extend a command in `internal/cli` using `s.api.<Op>WithResponse`; support `--json`; map failures
with `problemError`. If agents should use it, update `skills/hub/SKILL.md`.

## 9. Verify
`make check` must pass. After committing, `make gen-check` must pass (it compares generated code with the commit).

## Traps we already fell into
- `$ref` inside `example:` is literal data. Use `examples: {name: {$ref: "#/components/examples/X"}}`.
- YAML strings containing `: ` need quotes.
- Timestamps must stay UTC (`db.Open` handles it; don't convert to local time).
- Handlers return `nil, err` for domain errors; never write problems yourself.
- The CLI may not import `net/http`; add helpers to `internal/client/session.go` instead.
