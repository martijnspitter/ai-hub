# internal/server/platform/eventstore — the write path

Every state change in the hub goes through `Execute` ([ADR-0015](../../../../../../docs/adr/0015-postgres-event-sourced-modular-monolith.md)).

## Invariants — do not break
- **Write only through `Execute`.** `decide` may read through its `tx` but must not write; projectors and policies do the writing.
- **The append lock (`pg_advisory_xact_lock`) makes seq order equal commit order.** Cursor readers (SSE, reactors) rely on it.
  `TestCursorReadersNeverSkipEventsUnderConcurrentWrites` fails without it — keep it that way.
- **Events are append-only** (a trigger rejects UPDATE/DELETE). To change one, add a version and an upcaster (below).
  The one exception is redacting content (below): never write to `events` any other way.
- **Projectors are deterministic and in-transaction**; a projector error rolls back the events too. They read only
  the event (never the clock, other tables' state that isn't theirs, or random ids), so `Rebuild` reproduces their read
  models exactly.
- **A projector's `Project` is an `eventstore.Router`** (`router.go`): `eventstore.On(r, TypeX, onX)` registers a handler that gets the payload decoded into its own type, one handler per event type, no `switch e.Type` and no hand-written `e.Decode`. An unregistered type is ignored; a second registration of a type panics. Pin the handled types in a `projector_test.go` (see `modules/asks/store`).
- **Side effects outside the database only in Reactors**, after commit: delivery is at least once and in seq order, so
  handlers must be idempotent. Never call external systems from a projector, policy or decide func.
- **A reactor never blocks forever on one event** (#495): after `RunnerOptions.MaxAttempts` (default `DefaultMaxAttempts`)
  with backoff, the event is logged at Error and recorded in `reactor_dead_letters`, and the reactor moves on. Check
  that table (and the log) after an incident: those events' side effects didn't happen.
- **A scope is how an event is read, so a rule about who reads an event applies to the ones already stored.** The stream asks
  `identityapp.ReadScope(type, stored)` for each event (`internal/server/events.go`, `visible`); an event only admins read
  (`org.allow_list_changed`, scope `admins`, #860) is read under that scope whatever it was stored with. A new rule of that kind goes
  there, never a rewrite of the log.
- Policies' follow-up events are authored by `SystemActor` with causation/correlation set; chain depth is capped.
- The guard (secret guard) sees every event, including policy follow-ups, before anything is stored.

## Idempotency
- Keys are scoped per actor. Same key + same `RequestHash` → the stored result is replayed and nothing is written;
  same key + different hash → `idempotency_key_reused`.
- Results are stored as JSON for replay: never put credentials in a `Result`.

## Changing an event: new version + upcaster
Stored events are never rewritten and never change meaning. To change a payload's shape:
1. Bump the event's version: `func (MessagePosted) EventVersion() int { return 2 }` (no method = version 1). The Go
   struct always describes the **current** version.
2. Register an `Upcaster{Type, From: 1, Upcast}` that turns a version 1 payload into version 2: pure and
   deterministic, JSON in, JSON out. Pass it in `Options.Upcasters` where the Store is built (`internal/server/server.go`).
   Upcasters chain per type from version 1 (1→2, 2→3, …); `New` panics on a gap or a duplicate.
3. Run `make golden-events` to write the new version's golden (`platform/eventspec/testdata/events/<type>@<version>.json`)
   and **keep the old version's golden**: `TestEventPayloadsKeepTheirGoldenSchema` fails when a payload loses, renames or
   retypes a field, or gains a required one, without that bump, or when an earlier golden or its upcaster is missing.
   Adding an optional (`omitempty`) field needs no bump.
4. Test it with an old payload (see `versions_test.go`: release 1 writes, release 2 reads).

Then:
- Only the current version can be written: writing any other fails, so a bump without an upcaster (or the reverse)
  fails in the first test that writes the event.
- Everything that reads the log gets the current version: `ReadAfter` (reactors, the SSE stream) and `Rebuild`
  upcast on read. Projectors and policies in the write path only see events that were just written, in the current version.
- An event newer than the hub knows (after a downgrade) fails to read instead of being misread.
- Changing what an event *means* is a new event type, not a version.

## Redacting content (deleting messages, #99)
Deleting must remove what someone wrote from the log too. A decide func asks for it with
`Decision.Redactions []Redaction{Type, Subject, Match, Fields}`; `Execute` applies them after appending the command's
events, through the SQL function `redact_events` (migration 00012), and records the command's **first event** (e.g.
`message.deleted`, the tombstone and audit fact) in `events.redacted_by`. A redaction without an event fails.
- `redact_events` blanks the named top-level payload keys of the matching events to `""`, `[]`, `{}` or `null` (by
  their JSON type). Missing keys are skipped; redacting a redacted event changes nothing.
- The append-only trigger allows exactly that and nothing else: the update must come from `redact_events` (it sets
  the transaction-local `hub.redacting` to the event's id around its UPDATE and back), keep every other column, keep
  the payload's keys, only blank values, and name an existing later event in `redacted_by`.
  `TestOnlyRedactEventsCanChangeAnEvent` covers direct and forged updates.
- The command that wrote a redacted event forgets its request fingerprint (`idempotency_keys.request_hash`, a hash of
  the content, becomes `redacted`): a retry with its key replays the stored result instead of writing again.
- Readers (`ReadAfter`, the SSE stream's replay), upcasters and `Rebuild` see the blanked payload, so projectors and
  upcasters must accept it; a rebuild then reproduces the tombstone, not the content.
- Which keys hold content is listed per event type in one place: `messaging/domain.ContentFields` (body, mentions,
  cards of `message.posted` and `message.edited`, cards of `message.card_updated`). A new event type or key that carries message content must be
  added there, and its read-model copies blanked by the deleting projector.
- Another module's event that copies a message's content (an ask's question in `ask.created`, #117) is redacted
  through `messagingapp.ContentCopies`: the owning module returns the redactions (it knows the subject and the keys,
  e.g. `asks/domain.QuestionFields`) and blanks its read-model copy on `message.deleted`.
- **Caveat:** Postgres keeps the old row version until `VACUUM` reclaims it, and WAL archives and backups taken
  before the deletion still hold the content. Redaction removes it from everything the hub reads and serves, not from
  those; operators who need it gone from disk run `VACUUM` and rotate backups.

## Rebuilding read models
`Store.Rebuild(ctx, name | AllProjections)` (`hub admin rebuild <projection|all>`, admins only) runs each selected
projector's `Reset` and replays the whole log into it, in one transaction under the append lock. Writes wait, and
readers see the old read models until it commits. Policies and reactors don't run: their effects are already in the log.
Use it after changing a projector.
- `Reset` deletes the projector's own rows (`DELETE`, not `TRUNCATE`, so readers keep their snapshot).
- A table that isn't projected but has a foreign key into a read model (e.g. `api_tokens` → `users`) needs that key
  `DEFERRABLE`, and the projector's `Reset` defers it (`SET CONSTRAINTS … DEFERRED`). The rows come back with the same
  ids, so the check passes at commit. `TestRebuildReproducesIdenticalReadModels` (`internal/server`) fails otherwise.
