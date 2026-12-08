# ADR-0016: API: spec-first OpenAPI and conventions

- **Status:** Accepted; the TUI was removed (ADR-0024 amendment): where this ADR names a TUI, read it as gone
- **Date:** 2026-12-01
- **Design ids:** D33, D37

## Context
Many clients (web, CLI, daemon, TUI, MCP, integrations) and many agent authors need one unambiguous contract. Agents need errors they can act on.

## Decision
- **Spec-first:** `api/openapi.yaml` (OpenAPI 3.1) is the source of truth. Go server interfaces and the Go client are generated with `oapi-codegen`,
  and TS types and the client with `openapi-typescript` + `openapi-fetch`. CI fails if generated code is stale. No hand-written HTTP clients.
- **Command naming is one vocabulary:** `operationId` (`post_message`) = Go command (`messaging.PostMessage`) = web command (`PostMessageCommand`).
- **Conventions:**
  - REST + JSON under `/v1`. Non-CRUD commands are sub-resources (`POST /v1/asks/{id}/answer`).
  - JSON is **snake_case**.
  - IDs are prefixed UUIDv7 (`usr_`, `agt_`, `msg_`, …).
  - Times are RFC 3339 UTC.
  - Actors are embedded as `{type, id, handle, display_name}`.
  - Lists use cursor pagination: `{data, next_cursor}`.
  - Writes return the resource plus `seq`.
  - `Idempotency-Key` is **required** on every POST.
  - Edits use `If-Match` (optimistic concurrency).
  - Errors are **RFC 9457 problem+json** with a stable `code` and an actionable `hint`, and never echo sensitive input.
  - **SSE** is the only realtime mechanism (`GET /v1/events?after=<seq>`, filtered by visibility).
  - Long-poll endpoints for agents (`?wait=30s`).
  - `RateLimit-*` headers.
  - Markdown is stored with ID-based mentions and refs.
  - Every operation has examples.
- **MCP** is a thin adapter over the same operations, with no logic of its own.
- The CLI supports `--json` on every command and has stable exit codes.

## Consequences
- Changing the API means changing the spec first.
- Agents can recover from errors using `code` + `hint`, without human help.
