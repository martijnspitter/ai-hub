# api/ — the API contract

`openapi.yaml` (OpenAPI 3.1) is the single contract for every client ([ADR-0016](../../docs/adr/0016-api-spec-first-conventions.md)).
Change it first; never hand-write routes or clients.

## Adding or changing an operation
1. Edit `openapi.yaml`. Every operation needs: a snake_case `operationId` (it becomes the Go method name:
   `get_thread` → `GetThread`), a `description`, an example on every body, and a `default` → `#/components/responses/Problem`.
2. Writes (`POST`) take `#/components/parameters/IdempotencyKey` plus `Harness`, `SessionLabel`.
   Exception: operations that issue credentials (a replay would have to store the token).
   The hub keeps an Idempotency-Key for **7 days** (ADR-0016 sets no retention; #139): a retry with the same key within
   them returns the original result, later it runs again. A periodic clean-up in the server forgets older keys
   (`eventstore.IdempotencyKeyRetention`).
3. Public operations say `security: []`. Everything else needs a bearer token or the web session cookie — enforced automatically from the spec
   (`apps/hub/internal/server/api.go` → `operationRulesOf`), so don't re-check that in handlers beyond `auth.Require`.
   Owner-only operations (answering asks, policy, admin, tokens, login linking) say `x-person-only: true`: the same
   middleware refuses agent tokens with 403 `person_only` (ADR-0027), and `TestEverySpecPersonOnlyOperationRefusesAgentTokens`
   covers every marked operation automatically.
   **Session tokens** (ADR-0034): every operation a session token may call says `x-session-scope: brief | thread | agent`,
   the narrowest scope that may call it (`brief` ⊂ `thread` ⊂ `agent`). An operation without it is refused to session
   tokens with 403 `token_scope`: classify a new operation, or add it to `deniedToSessions` in
   `apps/hub/internal/server/session_scope_internal_test.go` (the test `TestEveryOperationDeclaresSessionScopeOrIsDenied` fails
   otherwise). A `brief` or `thread` operation also needs an entry in `sessionTargets` (`apps/hub/internal/server/session_scope.go`):
   which thread it touches (read: the agent ∩ trigger intersection; write: the token's own threads) or that it names none.
   `x-runner-only: true` refuses every token that isn't a runner's (403 `runner_only`). Plain agent and person tokens
   are untouched by both markers.
4. `make lint-api`, then `make gen`. The build fails until the owning module's `httpapi` handler implements the new method.
5. Test through the generated client in `apps/hub/internal/server/*_test.go`.

## Event payloads (`EventPayloads`)
`Event.payload` is open (`stream_events`), but each event type's payload is a schema in `components.schemas`
(`<EventType>Payload`, e.g. `MessagePostedPayload`), listed by type in `EventPayloads` (`"message.posted": $ref`). The web
generates its payload types from it (`make gen`), and a Go test per module (`<module>/events/events_test.go`) checks the
module's `events` structs against it, so an event that changes without the spec fails. A map keyed by event type, not an
`x-` extension, because both generators (oapi-codegen, openapi-typescript) turn it into a type, and not a `oneOf` of
envelopes because 80 union members would bloat the Go client; Redocly's snake_case rule allows dots in this map's keys
only (`.redocly.lint-ignore.yaml` notes that nothing references it). A new or changed event: change its schema, bump the
version (additive: patch at 0.x). Name enums with `x-enum-varnames` or reference an existing enum schema: a second inline
enum with the same values renames the Go constants of the first (`client.Inactive`).

## API version (`info.version`)
`info.version` is the API version (semver). Clients send the one they were built against as `Hub-Client-Version`,
and the hub refuses an incompatible one with 409 `client_incompatible` before the operation runs
(`apps/hub/internal/server/api.go` → `requireCompatibleClient`; the CLI exits with code 12). The hub serves its own API
version **and the previous one** (ADR-0032 §3): the same major version, or the previous major from 1.0; before 1.0 the
same minor or the previous minor. A client newer than the hub is refused (upgrade the hub first). One rule, used by the
hub and the CLI alike: `apps/hub/internal/shared/buildinfo.APICompatible`. So, in the PR that makes the change:
- **Breaking** (removing or renaming an operation, field or enum value, a new required input, changed meaning): bump
  the minor while we're at 0.x (`0.1.3` → `0.2.0`), the major from 1.0.
- **Additive** (a new operation, optional field or enum value clients may ignore): bump the patch at 0.x, the minor from 1.0.
- Response-side additions are additive, so **clients must tolerate unknown enum values and card types in responses**: an
  unknown card type renders as the message body only, an unknown enum value must not break decoding (the web draws what it
  knows, the Go client decodes enums as plain strings). `make lint-api-compat` relies on it: it downgrades exactly
  `response-property-enum-value-added` and `response-property-any-of-added` (a new card type) to non-breaking
  (`apps/hub/scripts/api-compat-severity.txt`, tested by `make test-release`). Request-side changes stay breaking.
- A breaking change also **keeps the previous version working** for clients that send it: see "Making a breaking change".
- CI enforces this: `make lint-api-compat` (job `api`) runs oasdiff, pinned in `apps/hub/tools/go.mod`, against the newest
  `v*` tag (while there is none, where the branch left `origin/main`: `git fetch origin main --tags` first) and fails on a breaking change
  unless `info.version` is bumped as above. It lists the changes in the job summary and is part of `make lint`.
- The web app's `apps/web/src/shared/api/api-version.gen.ts` is generated from `info.version` by `make gen` (`gen-check`
  fails until it is committed). The Go CLI reads the spec.
- `get_server_info` always answers, whatever the client's version: it's how a refused client learns what to install.

## Making a breaking change
The previous API version keeps working through **an adapter at the HTTP edge**, so the domain, app services and handlers
only ever know the current shape (`apps/hub/internal/server/compat.go`, `previousVersion`). In the PR that breaks:
1. Change `openapi.yaml` and bump `info.version` as above (the oasdiff check, `make lint-api-compat`, demands it).
2. Write the adapter in `previousVersionAdapters()`: `Matches(method, path)` picks the requests to reshape, `Request`
   turns the old JSON body into the current one, `Response` turns the current answer (problems included) into the old
   one. It runs only for clients whose `Hub-Client-Version` is in an earlier generation than the hub's
   (`buildinfo.APIBehind`: the previous minor before 1.0, the previous major from then on); other clients and other
   requests pass through unbuffered. Query-string and header changes, or a removed operation, are the adapter's job
   too: extend `previousVersion` (small, no framework) when a change needs it. `compat_internal_test.go` shows the
   shape with a fake rename.
3. **Move the test fixture** (`apps/hub/internal/server/previousapi/openapi.yaml`): replace it with the spec as it was
   just before your change (`git show <last-commit-of-the-old-version>:packages/api/openapi.yaml`; after a release, the
   newest `v*` tag's), then `make gen` regenerates the test-only client next to it. `previous_client_test.go` runs that
   client (post, read, inbox with an agent token) against the current server; it must still pass, so it proves the adapter.
   `TestPreviousAPIFixtureIsInsideTheWindow` fails when the fixture falls out of the window.
4. Remove an adapter when the window moves past it: the next breaking change (the version it served is then two
   generations back and is refused, which the release summary says: `RELEASING.md`).
Old clients can do what the previous spec says, shaped by the adapter; they can't use anything added since. A change that
no adapter can express (a changed meaning the old shape can't carry) makes the old version unsupported: say so in the
release summary instead of faking it.

## Browser sessions and CSRF (`cookieAuth`)
The web app authenticates with the `hub_session` cookie (`HttpOnly`, `SameSite=Lax`, `Path=/v1`, `Secure` outside dev
mode), set by `create_dev_session` or `finish_google_login` and cleared by `delete_session`. It holds an API token from the same hashed token
store as `hub login`; `apps/hub/internal/server/modules/identity/httpapi.Authenticate` resolves it. Rules:
- **CSRF: a custom header.** An unsafe request (POST, PUT, PATCH, DELETE) that carries the cookie must send
  `Hub-CSRF: 1`, or it fails with 403 `csrf_header_missing`. Browsers only send custom headers cross-origin after a CORS
  preflight, and the hub grants none. The web's API client sends it on every request.
- `Authorization: Bearer` wins: with it, the cookie is ignored (and so is the CSRF rule).
- An invalid or expired cookie counts as signed out instead of failing with 401, so public operations (signing in
  again) still work. A bad bearer token still fails.
- The web session is always the person: a cookie holding an agent token counts as signed out too (ADR-0027).
- `delete_session` revokes only the cookie's token, never a bearer token.
- Header-only CSRF needs no spec parameter: it's documented on the `cookieAuth` scheme, not on every operation.
- Google sign-in is two GET redirects: `start_google_login` → Google → `finish_google_login`. The `hub_login_state`
  cookie (`Path=/v1/auth/google`) binds the attempt to the browser (login CSRF); failures a person can act on redirect
  to `/?login_error=<code>` instead of answering JSON. Generated response headers are single-valued, so a response
  sets at most one cookie: the state cookie just expires. `hub login` uses the device flow instead
  (`start_device_login`, `poll_device_login`), brokered by the hub so Google's client secrets never leave it.

## The event stream (`stream_events`, `GET /v1/events`)
It goes through the generated router and strict handler like every operation (auth from the spec, generated
parameter parsing), but its handler (`apps/hub/internal/server/events.go`) returns a hand-written `StreamEventsResponseObject`.
The generated `text/event-stream` response copies an `io.Reader` and flushes only through `http.Flusher`, which our
middleware hides; ours writes each SSE frame and flushes it with `http.ResponseController`. Consequences:
- Errors after the first byte can't become a problem response: the stream just ends and the client resumes from its
  last `seq`. Validate everything (auth, `Last-Event-ID`) before returning the response object.
- `http.Server.Shutdown` doesn't cancel request contexts, so long-lived handlers also return on `httpserver.Stopping(ctx)`.
- Clients read it with `client.FollowEvents` (`apps/hub/internal/shared/client/events.go`); the generated `StreamEventsWithResponse`
  would wait for the body to end. Browsers' `EventSource` can't send `Authorization`: the web app uses the cookie.
- Events with a scope other than `org` are delivered only if `auth.Visibility` (wired in `apps/hub/internal/server/server.go`)
  says the actor may see them.

## Cards (ADR-0026)
The card catalog is the schemas marked `x-card: <type>@<version>` (e.g. `FactsCardV1`). Adding a type or version:
1. Add its schema with `x-card`, limits and `examples`, and list it in the `anyOf` of `CardInput.data` and `Card.data`.
2. Add its entry to `apps/hub/internal/shared/cards` (`catalog`: the schema name, a check that mirrors the schema and refuses control
   characters, and its text version). `TestCatalogMatchesTheSpec` fails until spec and catalog agree.
3. Add its component in the web (`shared/ui`, picked by `type@version` in `features/cards/views/card.view.tsx`);
   other clients print `text`, which the hub renders.
- `command_result@1` (ADR-0026 amendment 1) is made of **elements** from a second catalog (`CommandResultElement`, a `oneOf` by
  `kind`; `shared/cards/elements.go`). A new element is the same three steps: its schema in the `oneOf` and the
  `CommandResultElementKind` enum, its check and text version in `elementKinds`, its view in the web. `TestElementCatalogMatchesTheSpec`
  fails until they agree. Only this card may take 64 KiB (`cards.MaxBytes`); every other keeps 10,000 bytes.

## Pitfalls we hit
- **`example` is literal.** `$ref` inside an `example` is just data. To reuse an example, use
  `examples: { name: { $ref: "#/components/examples/X" } }`; inside list examples, write the object out.
- **Quote YAML strings that contain `: `** (e.g. a description containing `Authorization: Bearer <token>` must be in double quotes).
- Property names and `operationId`s must be snake_case; Redocly enforces it (`/redocly.yaml`).
- Never edit `*.gen.*` files; `make gen-check` fails CI on drift.
- **Not everything the hub serves is an operation.** `/` (the web app), `/healthz`, `/readyz` and `GET /install` (the setup script, #799: `deploy/install.sh` with this hub's URL
  and release version filled in, `apps/hub/internal/server/installscript`) are for browsers, probes and `curl | sh`, so they are plain `net/http` handlers on the server's
  mux (`wire_http.go`), not in the spec: there is no client to generate and nothing to version. A new route like that says so in its package, and has its own test.
- The hub embeds a copy of the document (`apps/hub/internal/shared/apispec`, written by `make assets`, gitignored; a Go module can't embed files
  outside it) and serves it at `GET /v1/openapi.json`. Edit `openapi.yaml` here, never the copy.
