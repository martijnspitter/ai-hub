# internal/server/modules — bounded contexts

One folder per bounded context, each shaped the same ([ADR-0015](../../../../../docs/adr/0015-postgres-event-sourced-modular-monolith.md)):

| Folder | Holds | Rules |
|---|---|---|
| `domain/` | events, decisions, invariants | Pure. Imports only stdlib + `shared/kernel` (depguard strict allowlist). Ids and time come in as arguments. |
| `app/` | use cases | Load state through `store.New(tx)` inside `eventstore.Execute`'s decide func, call domain, return `Decision{Events, Result}`. Read views after commit. |
| `store/` | `queries.sql` → sqlc `*.gen.go`, plus a `Projector` | Projectors are deterministic and run in the command's transaction. `Reset` empties their tables so `hub admin rebuild` can replay the log into them. |
| `httpapi/` | this module's part of the generated `StrictServerInterface` | decode → app → encode, nothing else. |

## Events: `<module>/events` (#487)
A module that emits events exports a read-only `events` package: the event type constants (`TypeMessagePosted`), the
payload structs (aliases of the `domain` ones, so `domain` stays the single definition) and `All`, one zero value of
each. **Read another module's events from its `events` package** (`messagingevents.MessagePosted`, never a private
struct or a copy of the type string); the depguard rules deny another module's `domain`, `store` and `httpapi` but not
its `events`, and `events-are-read-only` keeps the package to re-exports. Adding an event type:
1. In `domain`: the struct, `EventType()`, the `Type…` constant. 2. In `events`: the constant, the alias, an entry in `All`.
3. In `packages/api/openapi.yaml`: its schema (`<TypeName>Payload`) and its line in `EventPayloads`, then `make gen`
   (the web's payload types come from it; bump `info.version`, additive: the patch at 0.x).
`events_test.go` of each module (`eventspec.Check`, `internal/server/platform/eventspec`) fails when the struct, `All`
or the spec disagree (property names, required = no `omitempty`, types, a JSON round trip).

## Adding a module
- Add an entry to `apps/hub/sqlc.yaml` (copy an existing block, change the paths), a migration in `apps/hub/migrations`,
  then `make gen`.
- Name the handler type after the module (`httpapi.Messaging`): the server embeds all of them in one struct, and two
  embedded types both called `Handlers` would collide.
- Wire it in `internal/server` (one line per phase, each marked "A new module adds ..."): `wire_stores.go`
  (`projectors()`, `policies()`), `wire_services.go` (construct the `app` service in `wireServices`; add its field to
  `deps` in `server.go`), `wire_http.go` (`handlers()`, and `reactors()` if it has one).
- A service another one needs **before** it exists is a late dependency (`bind.go`): `newLate` in `newDeps`, `Bind`
  right after construction. `New` fails, naming it, if one stays unbound. Never use a bare `var x *Service` closure.

## Rules of thumb
- **Cross-module data goes through ports, never another module's tables.** Example: messaging needs author names, so it
  depends on `auth.Profiles`, which identity implements.
- **Logic two modules need goes in a pure package under `internal/shared/`**, allowed in `domain-is-pure`, never in one module's domain
  for the other to import. Example: `shared/setuphealth` (#813), the hub's verdict on a runner's setup (the daemon's version against
  this hub's release, the failed checks in the hub's words, the install command): onboarding's "Your agent is running" step and
  identity's `list_runners` (`Runner.health`) both use it, so the two never differ.
- **In-transaction policies read other modules through `tx`**, via ports whose methods take the `pgx.Tx` (the inbox
  policy uses `messagingapp.TxThreads`). Never take a second pool connection while holding
  the append lock: under load every connection can end up waiting for it.
- **Inbox recipients are exact actor ids, never units** (`inbox/domain.Recipients`). Only the author is skipped, so a
  person and their own agent ping each other in a direct conversation (that's how you talk to your agent), while a
  message to a person never pings their agent unless it is addressed or a participant (silent participant, ADR-0008).
- Domain errors are `kernel.Error` with a stable snake_case code **and a hint** telling the caller what to do next.
- Events: dotted snake_case types (`message.posted`), snake_case JSON tags, a `subject` (`thread:<id>`) and a `scope`
  (`org` for channels). Never change an event's meaning; to change its shape, add a version and an upcaster
  (`internal/server/platform/eventstore/AGENTS.md`).
- Races on unique read-model columns surface as unique violations: map them with `db.IsUniqueViolation` to a `Conflict`.
- Actor of a request: `auth.Require(ctx)`; build the command with `actor.Command(operationId, idempotencyKey, eventstore.HashRequest(…))`.

## Tests
- Domain: `kerneltest.Given(…).When(…).Then(…)` — fast, no DB.
- App: real Postgres via `testpg.Database(t)`.
- API: drive the real server with the generated client (`internal/server/*_test.go`).
- A test that starts a hub passes `server.WithEmbedded` (what `server.LoadEmbedded` read, once per test binary). Work a
  hub does at every start is paid by hundreds of tests: put what is the same for every hub in `server.Embedded` (#880).
- **Direct conversations are invisible to outsiders in every operation**: `TestDirectConversationsAreInvisibleToOutsidersInEveryOperation`
  (`internal/server/visibility_walk_test.go`) walks the spec: every operation with a thread, message, conversation, channel or ask id
  (path, query or body) must answer Carol and Carol's agent exactly as for an unknown id. A new operation passes it or goes into
  `visibilityExceptions` with a reason; a new kind of id goes into `visibilityIDNames`.

## Search (#288)
`messaging` search has **one visibility predicate in SQL** (`SearchThreads` in `store/queries.sql`) next to the Go one
(`Service.visibleTo`, `SessionMayRead`). Change a space kind's visibility in both; `TestSearchUsesTheSameIntersection`
fails when they drift (every kind of caller: a thread is found exactly when `get_thread` reads it). Never filter hits
after the query: `limit`, counts and snippets would carry what an invisible thread said. The index is a generated
column on `messages` (`search`, config `hub_search`), so edits, deletes and rebuilds need no projector code.
`SEARCH_BENCH=1 go test ./internal/server/modules/messaging/app -run TestSearchLatency -v` measures it on generated data.

## Send later (#309)
A message written now and posted by the hub at a chosen time, as its author (`messaging/app/schedule.go`, `domain/schedule.go`). Holding it
and posting it on time is coordination, not work (ADR-0006).
- **It is a post that waits.** `post_message`, `post_direct_message` and `reply_to_thread` take `send_at` and answer 202 with a `ScheduledMessage`
  (`sch_…`). Scheduling **decides the post without appending it** (`decidePost`, `decidePostDirect`, `replyAs` with `noGuard`: where it goes, who may write
  there, its content), so a message that couldn't be posted is refused now; the loop guard counts when it is posted. The ids of the message and
  its thread are fixed at scheduling (`message_id`; a new thread's id is its root's), so every event about it has the subject `thread:<thread_id>`
  and deleting the posted message redacts the scheduled copies too (`ContentFields`).
- **Events** `message.scheduled`, `message.schedule_edited`, `message.schedule_cancelled`, `message.schedule_failed`, then the ordinary
  `message.posted` with `scheduled_id` (and `scheduled_for`, only when it was posted late: `domain.LateAfter`). Their scope is `scheduled:<author id>`:
  **only the author**, not their unit (`Service.CanSeeScope`). The secret guard sees `message.scheduled` and `message.schedule_edited` like any event.
  Cancelling redacts the text from the log (`Decision.Redactions`) and the read model; a failed one keeps its text until the author cancels it.
- **The timer** (`RunScheduledTimer`, `sweeper.Every`, 15 s; `SendDueScheduled`) posts what is due through the same `decide…` functions as a live write
  (mentions, status cards, wakes, inbox items, ReopenPolicy all apply), as the author with the `via` copied at scheduling. **Exactly once, also with two hubs:**
  `postScheduled` locks the row (`LockScheduled`, `FOR UPDATE`) before the append lock and decides again on it (`domain.DueAction`); the projector of
  the `message.posted` marks it sent in the same transaction, so a second hub finds it sent. A refusal (access lost, the loop or secret guard, a deactivated
  author) is recorded as `message.schedule_failed` by `failScheduled` in a second command; more than `MaxOverdue` (24 h) late is failed with `schedule_overdue`
  and not posted. Send now (`SendScheduledNow`) is the same command with the time ignored; a refusal then returns to the caller and changes nothing.
- **Only the author sees or changes it**; to anyone else (their agent, their owner, an admin) it doesn't exist (404 `scheduled_message_not_found`). A session
  token (`x-session-scope: brief`, `sessionTargets` has empty entries) lists and changes only the scheduled messages in the threads it writes in (`mayManage`).
  Scheduling itself is gated by the posting operation's own scope check.
- **The inbox tells the author it wasn't posted** (`inbox/app/policy.go` `scheduleFailed`, `scheduleCancelled`): `message.schedule_failed` gives **the author, and only
  them** (never their owner or agent) an item of kind `scheduled_message_failed`, unless they are deactivated; one per scheduled message
  (`ItemsOfScheduled`, so a replayed event adds none). The item points at the scheduled message: `inbox_items.scheduled_id`, and `message_id`/`thread_id`/`space_id`
  are where it would have gone (nothing is posted there). `list_inbox` embeds `scheduled_message` (messaging's `ScheduledMessagesByID`) and a stand-in `message` (by the
  recipient, with the scheduled text), because `message` is required for every kind and making it optional would break old clients. The author cancelling it
  (`message.schedule_cancelled`) makes the item done. No message means nothing to wake an agent for: the asks policy decides no wake for the kind,
  `next_inbox_item` skips it for agents unless called with `kind=scheduled_message_failed`, and push sends none (its thread may not exist).
- Tests: `domain/schedule_test.go` (given/when/then), `messaging/app/schedule_test.go` (real Postgres, a movable clock, two hubs racing),
  `internal/server/scheduled_messages_test.go` and `scheduled_inbox_test.go` (the API, wakes, session tokens, the inbox item; `server.WithClock` and `PostDueScheduled` in `export_test.go`).

## Connections (ADR-0037, #423)
`connections` holds the org's connection to GitHub (Linear joins with #425) and the one inbound path of a connector.
- **Inert without a connection** (decision 15): no connection, no route (`POST /v1/webhooks/github` is 404 as for any unknown
  path), no fetch. The code is always compiled in. A test per behaviour runs with none.
- **Secrets are never in an event, a log, a result or an API response.** They live in `connection_secrets`, sealed by a
  `secretbox.Keyring` (`platform/secretbox`: AES-GCM envelope, key id per secret for rotation, `HUB_MASTER_KEY` or
  `HUB_MASTER_KEY_FILE`; no key = the hub runs and setting up is 409 `master_key_missing`). The table is **not projected**:
  the app writes it before the command, the projector of `connection.revoked` erases it, `Reset` leaves it. An idempotent
  replay or a refused command erases the rows the failed attempt wrote. The idempotency fingerprint covers ids only, never a secret.
- **A webhook is a public operation** (`security: []`, no `Idempotency-Key`: the provider sends none; each delivery is
  processed once by its id instead, `connection_deliveries`). The body is read raw (`application/octet-stream` in the spec, so
  the generated handler hands over the bytes) and verified with an HMAC in constant time *before* anything is parsed. A new
  provider (Linear does) adds its own receiver the same way and records the same `connection.event_received`, never a second path.
- **Connection health** (#651, `app/health.go`): the receivers note a verified delivery and a refused one (only the error code,
  never anything of the request) in `connection_health`, **not projected** like `connection_secrets` (`Reset` leaves it, so a
  rebuild keeps it) and **not an event**: a refused delivery is none, and an event per delivery would only feed this. The
  query writes at most once a minute per connection, except when the newer of delivery and refusal changes. A failure to note
  is logged and never fails the delivery. A new receiver notes the same way, after its own checks.
- **External text is data, and is guarded before it is stored** (`domain.ParseGitHub`: a text with a secret is left empty and
  its field named in `withheld`; lengths are bounded; control characters dropped). Add a field to the payload, and it goes through
  the same `withholder`.
- **GitHub App authentication** (`app/githubapp.go`: RS256 JWT, installation token) sits behind `GitHubAuth`; tests use an
  `httptest` fake (`config.Secrets.GitHubAPIURL`). It fetches in two places only, never in a write transaction:
  `create_connection`'s verification and linked items (below).
- Admin only and person-only (`x-person-only`); the `connection.*` events are in the admin audit log.
- **Linked items (slice 1b, `app/items.go`, `store/projector.go`).** The projector turns every `connection.event_received`
  into `github_items` (state: open, draft, merged, closed; an older delivery by GitHub's `updated_at` never overwrites a newer
  one) and indexes the PR and issue mentions of messaging's `message.posted/edited/deleted` into `thread_references` (a URL,
  `owner/repo#12`, a `link@1` card; a bare `#12` is stored without a repo and takes its thread's repo when read, so a channel's
  repo changing needs no rebuild). Event lines (system messages) are never indexed. **An item is shown only where a thread
  references it**: the Overview asks `Service.Linked(thread, keys)` after messaging said the reader may read the thread, so
  the visibility is the thread's, nothing else (decision 3). The pull request on branch `agent/<last 8 chars of the thread id>`
  links to its thread too; several matching threads all get it, never one guessed.
- **`connections.linked_items` (in-tx policy)** runs after the projector: for an item the delivery changed it finds the threads
  (by name, by bare number plus repo, by branch) and emits per thread `thread.linked_item_changed` with *that thread's scope*
  (so the stream tells exactly its readers) and, when the **state** changed (`domain.Change`), a notice of the hub with an
  `external_event@1` card: an entry, never a person's message, mentioning nobody so it wakes nobody (except the CI entry, below). It
  doesn't reopen a closed thread (`messaging.ReopenPolicy`). The hub learning of an item by a fetch is no change. Once per
  change: the row says which event changed it (`last_event_id`, `changed`, `previous_state`).
- **Reconciliation (decision 12).** `Service.Reconcile` (every `ReconcileInterval`, `Server.Serve`) and the `Fetcher` reactor
  (a reference first appears) fetch with the installation token and record the *same* `connection.event_received` with
  `fetched: true` and a `fetch:` delivery id (one inbound path, decision 16), only when it differs from what the hub knows, so
  the log doesn't grow with polling. Reconcile holds back while a delivery arrived within `WebhookRecent`; `live_events` in the
  Overview is false when none arrived within `LiveWindow`. Titles pass the same secret guard. Tests: `internal/server/linked_items_test.go`
  (fake GitHub with `setItem`; `ReconcileLinkedItems` in `export_test.go`). A hub that upgrades replays the log into these read models once at its first start (`linked_items_backfill`, `backfillLinkedItems`). The Fetcher reactor has a checkpoint that moves while the hub runs: `readModels` in the tests leaves `reactor_checkpoints` out.
- **CI (#424; `domain/ci.go`, `app/cipolicy.go`, `store/projector.go` `onChecksReceived`).** The same inbound path: a `check_suite`/`check_run`
  delivery (one check) or the fetch of a commit's suites and runs (`Checks` on `GitHubAuth`, called by `fetchItem` for an open PR, only
  when they differ: `domain.SameChecks`) is one `connection.event_received` (`head_sha`, `checks`). The projector keeps `github_checks`
  per `(repo_key, head_sha, check_key)` and, when `domain.CIOf` says the commit's CI finished, takes `github_ci_finished` once per
  commit and verdict, with the event id: **that row is the dedupe** (a replayed delivery, a repeated fetch, a re-run with the same
  verdict find it taken), and the policy's `reactChecks` announces only for the event that took it (`CIFinishedBy`). A fetch of a CI that
  ended over `CIFreshFor` before, with no earlier check known, takes the row with no event id: seen, not news. The policy tells every thread
  of the PR (`thread.linked_item_changed` with `ci_*`, thread scope) and, on finish, posts one `external_event@1` entry
  (change `CI failed`/`CI passed`) that **mentions the agents that opened the PR** (`agentsOfPullRequest`: an agent's message in the thread
  names it; or on the `agent/<thread>` branch, a work-mode poster of the thread). That mention is the inbox item. **The wake's trigger is the
  thread's own** (`asks` `waker.hubTrigger`): for a hub entry whose card change is a CI one, the trigger author is the trigger of the agent's
  latest approved wake in that thread, so an owner-started thread gives an owner-trigger (work-capable) turn, anyone else's follows the policy,
  and a declined one tells nobody (`Trigger.ByHub`). No approved wake in the thread: the hub is the trigger, as for any notice (ask_owner).
  Never widen this: ADR-0029/0034.
- **Linear (#425; `app/linear.go`, `linearapi.go`, `linearpolicy.go`, `domain/linear.go`).** Same path, no second one: a verified delivery
  or a fetch (GraphQL `issue(id:)`, stdlib JSON, behind `LinearAPI`; tests use `fakeLinear`, `config.Secrets.LinearAPIURL`) is one
  `connection.event_received` with `source: linear`; `onLinearReceived` keeps `linear_items`; the policy's `reactLinear` announces
  `thread.linked_item_changed` and posts an `external_event@1` line when the *status* changes. A Linear key in a message is indexed
  in `thread_references` as `repo_key = "linear:eng"` (every `[A-Z]{2,}-n` is indexed; the read side filters to the teams the active
  connection covers, `connections.teams`, so a connection set up later still finds them and `UTF-8` shows nowhere). A thread's issues
  are `thread_references` ∪ `thread_issue_links` (the member's hand: `thread.issue_linked/unlinked`, unlink suppresses) in
  `LinearKeysOfThread`/`ThreadsOfLinearKey`. A pull request holding the key (`github_items.issue_keys`, from branch and title) shows in
  those threads (`LinkedBy: issue`). **Comments** are entries (`external_event@1` with a `comment_id`, `linear_comments` maps comment →
  message per thread); an edit is `UpdateHubCard`, a removal is deleted *in the delivery's own command* (`recordLinear` +
  `messaging.TxThreads.DeleteNotice`) because only a command can carry the redactions that blank the text in the log, including the
  earlier deliveries' `comment_body` (a redaction is recorded by a later event, so it skips the removing delivery itself). Webhook:
  HMAC hex in constant time, then the body's `webhookTimestamp` within a minute, then once per delivery id. Comments of issues no thread
  is linked to are not recorded. `Place` (messaging's, as for the Overview's update) says who may link or unlink.

## Extensions (ADR-0038, #430)
`extensions` holds a person's declared catalog, the hub's own commands, and the invocations of both. **It never reads or runs extension code and never sees
a linked extension's prompt text**: `extension.registered` carries ids, titles, argument forms and effects (the same `extmanifest.CheckCatalog` the CLI
runs), nothing else.
- **The hub extension** (ADR-0038 amendment 1, #737): `hub-server` embeds `packages/hub-commands` (`internal/server/hubcommands`, a `make assets` copy) and
  serves it as extension `hub` to every member, next to their linked commands (`list_commands`, with each `prompt`). No rows of its own: `hubcommands.Load`
  checks it (`extmanifest`, `domain.NewHubExtension`: prompt commands only, a size cap) and runs each prompt through `secretguard.Scan` when the server
  starts; a failure stops the start. `hub` can't be linked (`invalid_manifest`). An invocation of one records `source: hub` and the extension's
  `version`; `start_command_invocation` hands that daemon the `prompt`, and one recorded against another version (an upgrade between run and start)
  ends `failed` as it is taken (`domain.Start`). The prompt is never in an event or any other response.
- **Offered extensions and switches** (amendment 1 point 3, #738; `domain/offers.go`, `app/offers.go`): an admin (`RequireAdmin`, person-only)
  offers a prompt extension to the org (`offer_extension`, `extension.offered` holds the prompts; the read models `hub_extensions`,
  `hub_extension_commands`), withdraws it (`extension.withdrawn`) and turns any of the hub's commands off and on (`command.turned_off/on`,
  `hub_commands_off`), the default set's included. The rules are `domain.Offer`: the hub extension's rules, `effects = read` only, not the id
  `hub`, a version strictly newer than any offered under the id (`hub_extension_versions` keeps it after a withdrawal), at most 20. The secret
  guard is the platform's: it sees the prompts in the event. Every change takes `LockHubExtensions` (an advisory lock) in its decide, so two
  offers can't both pass the version check. The events are `org`-scoped (subject `hub_extension:<id>`) and in the admin audit log
  (`auditedTypes`). An offered command is `source: hub` with its extension's version; `run_command` resolves the default set, then the
  caller's catalog, then the offers (a member who linked the id, before or after it was offered, keeps their own: your own wins, and
  unlinking brings the offer back; only `hub` is refused, `invalid_manifest`); `domain.Start` ends a queued one whose extension changed version, was withdrawn or whose command was turned off
  since (`HubNow`).
- **Who ends a run** (#848, #877): only the runner that took it (`domain.Finish`). A removed runner never does, so the reactor
  `extensions.removed_runner_runs` (on identity's `runner.revoked`) ends its `running` runs as the hub (`domain.EndOfRemovedRunner`, same
  `command.finished`, same card update). A reactor, not an in-tx policy: every write on an invocation locks its row, then appends; a policy
  holds the append lock already and would deadlock with a run's own finish. A new reactor reads the log from seq 0, so it also ended what was
  stuck before. `start_command_invocation` with a runner token checks the runner under `LockAppends` (`runner_removed`), so no start lands after
  the removal. Anything else a removed runner must leave behind goes the same two ways.
- **Personal**: every query is keyed by the installer (a person, or an agent's owner). Someone else's command is `command_not_found` (404), the
  same answer as for one that doesn't exist. Linking is `x-person-only`.
- **`run_command` records `command.invoked`** (state `queued`, read model `command_invocations`) for the invoker's own agent. No inbox item, no wake:
  the daemon on the agent's runner picks queued invocations up (thread, extension id, command id, args, invoker, agent, as in the event). A `write` command
  needs `OwnerTurn` (`domain.Invoke`: a person, or an agent whose session scope is `agent` or that has no session); a `thread` session may run
  `read` commands in its own thread only (`sessionTargets["RunCommand"]` makes it name one), a `brief` token none. A test per refusal in
  `internal/server/extensions_test.go`.
- The event's scope is the thread's (`threadPlace`, as for the Overview); catalog events are the person's unit.
- **A run names a thread or a channel (#769, `domain/thread_start.go`, `Service.Run`).** Exactly one of `thread` and `space`, else 422
  `thread_or_space` naming `/thread` and `/space` (a command with no thread is no longer queued: nothing could run it); `title` only with
  `space` (`invalid_title`, `title_needs_space`), and so does `repo` (`repo_needs_space`, naming `/repo`). With `space` the run starts the thread: `runInNewThread` posts the root through
  messaging's `TxThreads.PostRootAs` (post_message's rules: joins the channel, swarm channels are their agent's only, the secret guard sees
  it at append, `repo` through `messagingapp.CheckKnownRepo` as post_message's, `PostRootAs` starts the thread in it) **by the invoker** (ADR-0027), then `command.invoked` with the root's id as `thread_id`, in one `Execute`: a refused
  invocation (argument, command, turned off) leaves no root. The root's body is `domain.RootBody`: the command line as typed
  (`domain.CommandLine`, the slash id from `domain.SlashID`) alone, or the title and the command line under it; mentions are resolved
  through `MentionsTx`. A `reference` argument resolves against no thread items and the thread's repo, the `repo` named or else the channel's (`references.ThreadRepo`). A
  session token with `space` is 403 `token_scope` whatever its scope (`session_scope.go` `enforce`). Idempotency: the request hash holds
  the space and the title, and a replay returns the stored invocation (`Outcome.Result`), never a second thread.
- **A `reference` argument (#732)** is resolved in `domain.Invoke` (`references.go`) against the thread's pull requests and issues, which `Run`
  reads before the transaction through `ThreadReferences` (wired to `overview.Service.References` in `internal/server/overview.go`, so the
  Overview's read decides who may see them). `command.invoked` carries the items (`references`, read model column `refs`); `args` holds each
  item's short form. One the thread doesn't reference is taken as typed with state `unknown`; a Linear key must be one of the thread's.
- **A command's result (ADR-0038 amendment 2, #752; `domain/results.go`, `app/results.go`).** A command may declare `[commands.output]`
  (`extmanifest.Output`): it is carried by the catalog (`extension.registered`, `extension.offered`, the default set), recorded with the
  invocation (`command.invoked.output`, column `output`) and a result is checked against **that** recorded version. `post_command_result`:
  only the invocation's own agent (an unscoped agent token, or a session token whose thread is the invocation's; anyone else is
  `invocation_not_found`), only while it runs, in its thread. The answer is checked as sent (`cards.ParseCommandResultAnswer`), then
  against the output (`domain.PostResult`), and posted through messaging's `TxThreads.ReplyAs` as the agent's message with the hub-only
  `command_result@1` card, in the same command as `command.result_posted` (read model `result_message_id`). One per invocation: a
  replacement needs `If-Match` and is `TxThreads.ReplaceHubContent` (a `message.edited`). `domain.Finish` turns done-without-result
  into failed when an output is declared; `Finish` updates the card's frame state (`UpdateHubCard`). The frame is read before the
  transaction (profiles take a connection of their own); the invocation is locked and checked again inside.

## Artifacts (ADR-0039, #786)
`artifacts` keeps **immutable content beside a thread**: a `design` (an HTML page an agent built, `text/html`) and a `diff` (below), later documents, charts. The
metadata is an event (`artifact.posted`, `artifact.withdrawn`, scope and subject of the thread, **never the content**) and a read model
(`artifacts`); the bytes are a file in the data directory (`HUB_DATA_DIR`, `platform/blobstore`, `blobs/sha256/<ab>/<sha256>`).
- **Write order: file first, event second** (`app/service.go` `Post`): the checks that need no database (kind, name, size, the secret guard over the
  **whole HTML, the name and the rationale**: `secretguard.CheckDocument`, entropy rules skip only `data:image|font/…;base64,` payloads), then
  `Put` (temp file, fsync, rename), then the command. A command that fails leaves an **orphan file**; `Sweep` (hourly, `RunSweep`) deletes files older
  than `OrphanAge` that no live artifact names. The blob's stripe (`blobstore.Locks`) is held from the write to the commit, and by the reactor and the
  sweep around their decisions, so a delete can't land between a post of the same bytes and its commit. One hub process per data directory.
- **Deleting is a side effect**: `artifact.withdrawn` is read by the `Eraser` reactor, which deletes the file only when no other live artifact has the
  same sha256. Metadata and the cards stay ("withdrawn"). `hub admin rebuild` never touches the directory (`TestRebuildKeepsArtifactsAndTheDataDirectory`).
- **Visibility is the thread's** (ADR-0007): every operation resolves the thread through messaging (`ThreadPlace`, which also applies a session token's read
  intersection) and answers an unreadable artifact exactly like an unknown id (404 `artifact_not_found`; the visibility walk covers `artifact_id`).
  `post_artifact` is a session `brief` write to the token's own thread; the two reads are `brief` reads of the artifact's thread (the session guard resolves the
  artifact to its thread, `session_scope.go`, and the service asks messaging again); `withdraw_artifact` needs `agent`.
- **The content endpoint** sets exactly the headers of ADR-0039 decision 4 (`httpapi/handlers.go`, pinned by
  `TestTheContentEndpointServesTheDesignInASandboxWithExactlyTheseHeaders`): change one only with an amendment to the ADR, and the web's frame with it.
- **Limits** (`domain`): 1 MiB per design, 80/280 characters for name and rationale, 200 artifacts and 50 MiB of live content per thread (counted under an
  advisory lock per thread, so two posts can't pass them together). `limitArtifactBodies` (`internal/server/api.go`) caps the request at 8 MiB (JSON may
  escape the content six-fold) and answers 413 `body_too_large` before it fills memory.
- **`design@1` and `diff@1` cards** (`shared/cards/design.go`, `diff.go`) name one to three designs, or one diff (`cards.ArtifactRefs`: the id and the kind the card shows).
  Messaging asks `ArtifactCards.CheckCards` (implemented by `artifactsapp.TxArtifacts`) in the write's transaction, for every post, reply and scheduled send, and for an
  edit that changes the cards: every artifact must be in **the message's own thread** (so a message that starts a thread can't carry one), of the card's kind and not
  withdrawn (`card_artifact_not_in_thread`, `card_artifact_wrong_kind`, `card_artifact_withdrawn`). Another thread's artifact is answered as an unknown one. A `diff@1`
  card holds counts and the first 20 files, 8 KB at most, never a hunk; it is a copy the author wrote, **not compared with the diff** (the artifact is the source).
- **A `diff` is the same artifact with content the hub parses** (ADR-0036, #443; no operations of its own: `post_artifact` with kind `diff`,
  `get_artifact`, `get_artifact_content`). `domain/diff.go` `CheckDiff` is the whole check, pure, and the app calls it after `CheckContent` (`checkContent` in
  `app/service.go`): it decodes with unknown fields refused, then in this order guards the names (title, repo, refs, every path and hunk header), checks the limits
  (`MaxDiffBytes` 2 MiB, `MaxDiffFiles` 500, `MaxDiffFileRows` 2,000 for a file that isn't collapsed, `MaxDiffLineChars` 2,000: `diff_too_large`, never a truncation),
  checks the shape and what must add up (`invalid_diff` with the field in `errors`: stats against files, a file's counts against its hunks, a hunk's counts and `o`/`n`
  against its rows, `old_path` exactly for `R`, no hunks for a collapsed file), and last guards **every row** (a hunk at a time, one text, so a rule that spans lines still
  hits). A hit is `secret_detected` naming the rule, the file, its line (the new file's, the old file's for a removed row) and the side, **never the value**, nothing stored.
  The domain stays pure: the secret rules come in as a `SecretScanner` (`scanDiff` wires `secretguard.Scan`), so keep the refusal's code and advice the secret guard's
  (`TestTheRefusalOfADiffIsTheSecretGuardsOwn`). What is stored is the domain's re-encoding (compact, only the fields it knows, `hunks: []` for a file with none), so a
  stored diff is one shape. `domain.DiffContent` has to stay `DiffContentV1` in the spec (`eventspec.CheckSchema`, in `events/events_test.go`) and the spec's own example has to
  pass `CheckDiff` (`app/diff_test.go`). Its content is served by `httpapi.diffContent`, which writes the stored bytes (so the ETag is their sha256) as
  `application/vnd.ai-hub.diff+json` with `nosniff` and `default-src 'none'; sandbox`: the spec types that response with `DiffContentV1` for clients, and the generated
  response type would re-encode it, so the handler returns its own response object. A new field, status or reason is a change to the schema, the domain's lists and the card's
  (`shared/cards/diff.go`), checked by `TestCatalogMatchesTheSpec` and `TestCardEnumsAndNestedLimitsMatchTheSpec`.
- **Anchors on a diff (#444, `domain/anchor.go`, `app/anchor.go`, `shared/diffanchor`).** A message may carry the place in a diff it is about (a line, a range or a
  hunk of one file: messaging's `message.posted` has `anchor` and `quote`, read model columns `messages.anchor`, `messages.quote`; deleting the message redacts
  both). **Artifacts decides, messaging stores:** `messagingapp.DiffAnchors` (implemented by `artifactsapp.Service.ResolveAnchor`, bound late, `diffAnchors` in
  `internal/server/server.go`) is asked **before the message's transaction opens**: a diff is immutable, so nothing can change between the check and the write, and the
  blob is read outside the transaction. It checks the shape (`diffanchor.Anchor.Check`), that the diff is of kind `diff`, not withdrawn and **readable by the author**
  (`readable`: the thread's visibility, a session token's intersection; any miss is the same `anchor_diff_not_found`, so an anchor can't probe what exists elsewhere),
  and derives the **quote from the stored content, never from the client** (`domain.ResolveAnchor`: the anchored rows, up to 40; for a line or a range ten rows of the
  same hunk on each side, flagged `context`; a row the secret guard would refuse in a message, scanned alone as the event guard does, is `withheld` without its text).
  A range stays inside what the diff shows (`anchor_line_not_in_diff` says which lines it shows); a collapsed file has no lines (`anchor_file_collapsed`). The anchor is
  part of the request's idempotency hash. `post_message` and `reply_to_thread` take it (`PostAnchored`, `ReplyAnchored`; scheduled messages refuse it,
  `schedule_cannot_anchor`); `post_direct_message` does not yet.
- **`ask_agent_about` is a reply, not a second write path** (`messaging/app/ask.go`, `domain/anchor.go` `AskBody`): it resolves the subject (a diff anchor, or a message the
  asker may read, whose own anchor is passed on when the asker may read that diff too), the thread (`thread_id`, checked **first**, so an unreadable one is an
  unknown one; else the subject's), and who is asked (`to` left out = the asker's own agent, `<handle>/agent`; a handle; `null` = nobody: a comment needs text), composes the
  text (the mention, the question or "Please explain this.", a blockquote of a message subject with its `@` neutralised so a quoted mention wakes nobody) and
  posts it through `Service.reply`, the same function as `reply_to_thread`: the secret guard, the loop guard, the events, the inbox items and the wake policy are
  unchanged (an owner's message to their own agent wakes it without approval, ADR-0029). `x-person-only`: an agent answers at a line with `reply_to_thread` and an anchor.
  `to` is `json.RawMessage` in the generated types (`x-go-type`, `x-omitempty`) because absent and `null` mean different things.
- Tests: `artifacts/domain/anchor_test.go` and `messaging/domain/anchor_test.go` (given/when/then: the quote, context, withheld rows, every refusal, `to` me versus
  null), `internal/server/anchored_comments_test.go` (real Postgres: visibility, withdrawn, replay, delete, the wake without approval, `to: null` waking nobody),
  `clients/cli/anchor_test.go`, `runner/daemon/anchored_prompt_test.go`.
- **A diff from the GitHub connection** (#445, source B of `docs/design/diff-view.md`; `artifacts/app/githubdiff.go`, `domain/githubdiff.go`, connections' `app/githubdiff.go`).
  **On demand, never a card per link**: `get_pull_request_diff` (`Service.OpenPullRequestDiff`) takes a thread and a pull request the thread **references**
  (`connections.PullRequestOfLink`: a URL, `owner/repo#12`, `#12` with the thread's repo; `thread_references`, the thread's agent branch; anything else is
  `pull_request_not_in_thread`, so it is no way to read every repo the App sees; a commit link is `get_commit_diff`, below). The thread's newest
  non-withdrawn diff of that source (`artifacts.source`, `pr:<lower repo>#<n>`, from `artifact.posted`'s `source`/`revision`, derived from the content by
  `domain.DiffSourceOf`, so a `hub diff post --pr` diff counts too) is returned and nothing is fetched; else the hub reads the pull request and its files
  (`connections.PullRequestFiles`: `GitHubAuth.Item` and `.PullRequestFiles`, pages of 50, at most 500 files), `domain.BuildPullRequestDiff` makes the content, and it
  goes through `checkContent` like any diff, then `Service.keep` stores it **as the hub** (`SystemActor`; the author shows as `hub`, an admin can withdraw it).
  The modules meet only at the port `artifactsapp.GitHub`, implemented by `internal/server/github_diffs.go`; connections has no artifact code and artifacts has no
  GitHub code. No connection: 409 `github_not_connected` unless the thread already holds one; GitHub unreachable or unreadable: 502 `github_unavailable`
  (`kernel.Unavailable`); not shown to the App: 404 `github_item_not_found`.
  **The secret guard is per file here** (nobody can fix GitHub's content): `BuildPullRequestDiff` withholds a file whose rows, header or path hold a secret
  (`collapsed.reason: withheld`, path and counts kept; a path that holds one is replaced by `(withheld file n)`; a title or ref that holds one is left out) and `artifact.diff_withheld`
  (rule and path, never a value; scope `internal`, in `auditedTypes`) is appended with `artifact.posted` in the same command. The whole diff still passes `CheckDiff`, so a bug
  in the builder is `github_unavailable`, never a stored secret. GitHub's limits are `large` with `collapsed.url`: no patch with changes, a patch that doesn't match its
  counts (cut), over 2,000 rows, a line over 2,000 characters, and what no longer fits the 1.75 MiB budget; `omitted` says how many files beyond 500 are not listed.
  **A push adds a version**: the reactor `artifacts.pull_request_versions` reads `connection.event_received` (`pull_request` `synchronize`, from `connectionsevents`),
  finds the threads whose newest diff of that source isn't at the pushed head, fetches **once** and, in each thread, `keep` with `ruleVersion` supersedes the newest
  (`LatestOfSource` under the thread's artifact lock, so two pushes can't both add one). A transient GitHub failure fails the event (retried, then dead-lettered, #495);
  no connection or a pull request that is gone adds nothing. Tests: `domain/githubdiff_test.go`, `internal/server/github_diffs_test.go` (fake GitHub with paged files).
- **A commit's diff** (#850; `get_commit_diff`, `Service.OpenCommitDiff`, the sibling of the above with the same builder, guard, limits and errors). A commit URL
  (`…/commit/<sha>`, `…/pull/12/commits/<sha>`, 7 to 40 hex digits) in a message becomes a **thread reference of kind `commit`**: `references.Commits` (a separate function: `Extract`
  and `Mentions` keep returning pull requests and issues, so nothing that fetches an item ever sees a commit), indexed by connections' projector into **its own table**
  `thread_commit_references` (thread, message, lower case repo, sha as written; `forgetMessageReferences` clears it on an edit or a delete, `Reset` empties it, migration 00090 sets
  the backfill flag so an upgraded hub replays the log). **Nothing is fetched when a message names a commit** (`Fetcher` knows only `thread_references`). `connections.CommitOfLink`
  resolves the link (`references.ParseTypedCommit`: a URL, `owner/repo@sha`, or a bare sha with the thread's repo) and asks `ThreadReferencesCommit`: the same commit when one sha is the
  start of the other, so a short link opens what a message wrote in full and the reverse; anything else is `commit_not_in_thread` (so it is no way to read any commit the App sees) or
  `invalid_commit_link`. The artifact is looked up by `LatestOfSourcePrefix` (`commit:<repo>@<sha as linked>`), else `GitHubAuth.CommitFiles` reads `GET /repos/{repo}/commits/{sha}` page by page
  (100 files a page, the first 500 kept, the rest only counted, up to GitHub's 3000; a 422 is "no such commit"), `domain.BuildCommitDiff` (`ghSource`: the builder is shared with a pull request's)
  makes the content (base the **first parent**, the empty tree for a root commit; head the commit with its short sha as `ref`; the first line as `title`, left out when it holds a secret) and
  `keepFetched` stores it as the hub with `source = commit:<repo>@<full sha>`. **The source is set by the fetch, never derived from posted content** (`DiffSourceOf` stays pull requests
  only), so nobody can plant a "stored" diff of a commit with a diff they posted. A commit never changes: `ruleOpen` only, **no versions**, no reactor. The artifact's name is the first
  line (80 characters), or `repo@short` when it was left out; the Overview (`overview/app` `withCommits`, fed by `Sources.Commits` = `Service.CommitDiffsOfThread`, asked only when a message
  of the thread names a commit) turns it into the reference's `title`, `sha` (the full one) and `diff_artifact_id`. A commit reference has `number: 0`, `state: unknown`, and is left out of the
  keys asked of the connection and of a command's `reference` arguments. Tests: `references/references_test.go`, `artifacts/domain/githubdiff_test.go`, `overview/app/service_test.go`,
  `internal/server/commit_diffs_test.go` (fake GitHub with paged commit files), `clients/cli/diff_open_test.go`.
- **Comparing two versions of a diff** (#849; `app/compare.go`, `domain/compare.go`, `get_diff_comparison`): "what changed since v1". The hub has no checkout, so it asks the **source**
  for the change between the two versions' **head commits** and keeps the answer: for a pull request's versions, GitHub's compare through the App (`connections`
  `CompareCommits`, behind the `GitHub` port; read-only). **On demand, stored once per `(from, to)` pair** (`ComparisonOf`, checked again inside `keep`'s transaction, a
  unique index on non-withdrawn pairs): the second ask by anyone who may read the thread fetches nothing. It is a `diff` artifact like any other (same `CheckDiff`, the
  per-file secret guard, collapsed and 500-file rules: `BuildComparisonDiff` reuses the pull request's builder) with `source.kind: compare`, `base.sha` the earlier head,
  `head.sha` the later one, authored by the hub, and is **in no chain**: `artifact.posted` carries `compare_from`/`compare_to` (columns `compare_from`/`compare_to`) and **no
  `supersedes` and no `source`**, so a push never supersedes it and `get_artifact` doesn't list it as a version (`Artifact.compare` says what it compares). **Never skip
  these checks** (`versionsOf`): both artifacts readable by the caller (else the same 404 as an unknown one), the same thread, kind diff, neither a comparison, `from` before
  `to` in the chain (`invalid_comparison`); then `PlanCompare`: both heads need a commit (`comparison_needs_commits`: a worktree), and both must be the diff of the **same pull
  request** (`comparison_not_available`: a local range or commit, hub can't ask GitHub; the hint is the `hub diff post --range` that posts the same change); then the **thread
  must reference the pull request** (`ResolvePullRequest`, as `get_pull_request_diff`: a diff's content names any repo, so it is no reason for the App to read it); then GitHub's
  `status` must be `ahead` or `identical` and the commit must exist, else `comparison_history_rewritten` (a force-push or rebase: what the push changed can't be told). A
  GitHub that fails is 502 `github_unavailable` and nothing is kept. **An anchor on a comparison is refused** (`ResolveAnchor`): comments stay on their version. `Artifact.revision` is
  a diff's head commit (the content's `head.sha`) for any diff that has one, so a client sees which versions can be compared. Tests: `domain/compare_test.go`,
  `internal/server/diff_compare_test.go` (the fake GitHub: after a push the comparison holds only the push's change, asked twice fetched once, a worktree, a local range, rewritten history, a
  thread you can't see, a withheld file), `connections/app/githubdiff_test.go` (paging).
- Tests: `domain/artifact_test.go` and `domain/diff_test.go` (given/when/then, every limit, every shape rule, every place the guard looks, with a fake scanner),
  `app/diff_test.go` (the real secret rules over a diff, no database), `internal/server/artifacts_test.go` and `artifacts_diff_test.go` (the API against real Postgres and a
  temporary data directory: a refused diff leaves no event and no file).
