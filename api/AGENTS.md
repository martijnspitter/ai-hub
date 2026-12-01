# api/ — the API contract

`openapi.yaml` (OpenAPI 3.1) is the single contract for every client ([ADR-0016](../docs/adr/0016-api-spec-first-conventions.md)).
Change it first; never hand-write routes or clients.

## Adding or changing an operation
1. Edit `openapi.yaml`. Every operation needs: a snake_case `operationId` (it becomes the Go method name:
   `get_thread` → `GetThread`), a `description`, an example on every body, and a `default` → `#/components/responses/Problem`.
2. Writes (`POST`) take `#/components/parameters/IdempotencyKey` plus `ActAs`, `Harness`, `SessionLabel`.
   Exception: operations that issue credentials (a replay would have to store the token).
3. Public operations say `security: []`. Everything else needs a bearer token — enforced automatically from the spec
   (`internal/server/api.go` → `publicOperations`), so don't re-check that in handlers beyond `auth.Require`.
4. `make lint-api`, then `make gen`. The build fails until the owning module's `httpapi` handler implements the new method.
5. Test through the generated client in `internal/server/*_test.go`.

## Pitfalls we hit
- **`example` is literal.** `$ref` inside an `example` is just data. To reuse an example, use
  `examples: { name: { $ref: "#/components/examples/X" } }`; inside list examples, write the object out.
- **Quote YAML strings that contain `: `** (e.g. a description containing `Authorization: Bearer <token>` must be in double quotes).
- Property names and `operationId`s must be snake_case; Redocly enforces it (`/redocly.yaml`).
- Never edit `*.gen.*` files; `make gen-check` fails CI on drift.
- `spec.go` embeds the document; the server serves it at `GET /v1/openapi.json`.
