# api/

`openapi.yaml` (OpenAPI 3.1) is **the** contract for every client: web, CLI, daemon, TUI, MCP ([ADR-0016](../docs/adr/0016-api-spec-first-conventions.md)).

Workflow for any API change:
1. Edit `openapi.yaml`. Every operation needs a snake_case `operationId`, a description, examples and a `default` problem response.
2. `make lint-api`: Redocly with our rules (`/redocly.yaml`).
3. `make gen`: regenerates
   - `internal/api/api.gen.go`: types, Go 1.22 router and the typed `StrictServerInterface` (config: `oapi-codegen.server.yaml`);
   - `internal/client/client.gen.go`: Go client for the CLI, daemon and TUI (`oapi-codegen.client.yaml`);
   - `web/src/shared/api/schema.gen.ts`: TS types for `openapi-fetch` (`x-openapi-ts` in `/redocly.yaml`).
4. Implement the new method of `StrictServerInterface` in the owning module's handlers. The build fails until you do.

`spec.go` embeds the document so the hub serves it at `GET /v1/openapi.json`.
