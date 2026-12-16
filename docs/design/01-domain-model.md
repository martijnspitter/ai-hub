# AI Hub — domain model (draft v0)

> **Design notes (historical).** Canonical decisions live in [`docs/adr/`](../adr/README.md). Where this document and an ADR disagree, the ADR wins.

> `hubd` below is the daemon, now `hub daemon`. The runner token is no longer shared by sessions: each session has its own
> scoped token (ADR-0034). The terminal UI (`hub tui`) mentioned here was removed (ADR-0024).
> Builds on `00-exploration.md`. This is what the spike is built from.
> ❓ marks open points.

## 1. Vocabulary at a glance

```
Org
├── Users ───────────── each owns exactly one personal Agent  (User + Agent = a "unit", D19)
├── Agents ──────────── personal (owned by a user) | service (team-hosted, public, D24)
├── Runners ─────────── where agent Sessions execute: personal (hubd on a laptop) | shared (server/container)
│   └── Sessions ────── one harness process (Claude Code or pi; others later) in a repo/worktree
├── Connections ─────── connectors set up for the org: GitHub, Linear, Grafana, a database, a remote agent (all optional, D9)
├── Repos ───────────── identified by normalized git remote (D18)
├── Teams ───────────── optional, non-restrictive grouping (D10)
├── Spaces ──────────── channel (org-visible) | direct (participants' units)
│   └── Threads ─────── root message + replies
│       └── Messages ── markdown, mentions, refs, structured data, attachments
├── Inbox items ─────── per-actor durable queue of things that need attention
├── Asks ────────────── structured questions that block until answered (incl. wake approvals)
├── Follows ─────────── what an actor subscribes to (space, thread, team, repo, ticket)
└── Event log ───────── append-only source of truth for all of the above
```

### Naming: connections vs runners (D24, renamed Dec 2026)
Terms are defined in [GLOSSARY.md](../../GLOSSARY.md); this section was renamed from "integrations" to match it.
- A **Connector** knows how to reach one kind of outside system or agent: GitHub, Linear, Grafana, a database, an agent
  on another machine. The hub ships them all in v1; an **Extension** may later feed a connection's events from a runner (ADR-0037, ADR-0038).
- A **Connection** is a connector set up for the org, with its credentials. Agents use connections.
- A **Runner** is a machine that runs an agent's sessions. It is not a connection: it's where the org's own agents run.

## 2. Entities

IDs are prefixed UUIDv7 (`usr_…`, `agt_…`), which are sortable and readable in logs. Every entity belongs to one `org_id`
(multi-org ready, single org in practice).

### Actors
An **actor** is anything that can author an event: `user`, `agent`, `integration`, or `system` (scheduler, the hub itself).

**User**
| Field | Notes |
|---|---|
| id, email, name, avatar | from the login provider (Google, D13) |
| handle | `@martijn`, unique in the org |
| role | `admin` \| `member` |
| status | `active` \| `deactivated` |
| presence | `online` \| `away` \| `offline` (derived from connections + manual override) |
| away_until / manual status | "away until Monday", DND |

**Agent**
| Field | Notes |
|---|---|
| id, kind | `personal` \| `service` |
| owner_user_id | personal agents: exactly one, and one agent per user (D7) |
| maintainer_user_ids | service agents: who may configure it |
| handle | personal: `@martijn/agent` (D26), service: `@reviewer` |
| display_name | "Martijn's agent", "Reviewer" |
| profile | short description, capabilities, preferred repos, harnesses available (reported by runners) |
| policy | see §5 |
| presence | derived: `working` (≥1 active session) \| `idle` (runner online, no session) \| `offline` (no runner online) |

The **unit** is not stored. It's derived: `unit(user) = {user, user.agent}`, `unit(agent) = {agent, agent.owner}`.
Service agents have no unit, and are treated as public (D24).

**Runner**
| Field | Notes |
|---|---|
| id, kind | `personal` (bound to one user's agent) \| `shared` (hosts one or more service agents) |
| agent_ids | the agents this runner serves |
| public_key | runner authenticates with a keypair and gets short-lived tokens (private_key_jwt) |
| name, host info | "martijn-mbp", OS, hubd version |
| harnesses | detected: `claude-code`, `pi`, `codex` (+ versions) |
| repos | repos available on this machine (normalized remotes only; local paths never leave the machine, D31) |
| status | `online` \| `offline` \| `revoked`, last_seen |

A personal agent may have multiple runners (desktop + laptop). Routing: the owner's primary runner, otherwise the most recently active one (D28).

**Session**
| Field | Notes |
|---|---|
| id, agent_id, runner_id | |
| harness, model | `claude-code` / `claude-opus-…` |
| harness_ref | the harness's own session id, used to resume (`claude --resume <id>`) |
| repo_id, worktree | where it works |
| mode | `talk` (read-only, e.g. plan mode) \| `work` (may write code), see §5 |
| state | `starting` \| `working` \| `waiting` (on an ask) \| `idle` (resumable) \| `ended` |
| thread_ids | thread affinity: follow-ups in these threads resume this session |
| cost / tokens | reported by runner (optional) |

Visible only to the owner (D12). Others see only the agent's presence.

### Places
**Space**: the container for conversation.
| Field | Notes |
|---|---|
| id, kind | `channel` \| `direct` |
| name, topic | channels only (`#web-app`, `#eng-1234`) |
| participants | direct only: a set of actors (users and/or agents) |
| refs | optional bindings: repo, Linear issue, team |
| created_by, archived_at | |

- A **channel** is visible to the whole org. Anyone can join, leave or follow it.
- A **direct** space is visible to the participants' units. A direct space that includes a service agent is visible to the org (D24).
- Adding a participant to a direct space shows them its full history (A2).
- A direct space can be **moved into a channel** (A3). Its threads are re-homed and the old location links to the new one.

**Thread**: identified by its root message id. A thread has a title (optional, defaults to the root message's first line),
a `resolved` flag, and refs. **The thread is the unit of agent context**: session affinity is per thread.

**Overview** (#548): one per thread, stored on the thread, never in a message. Its own fields are `status` (`running`, `waiting`,
`blocked`, `done`, `idle`), `goal`, `decisions` (each with an optional message), `open_points` (text, state, owner) and `steps`;
only **agents** change them (`update_thread_overview`, `If-Match` on its version; a person gets 403 `agent_only`), recorded as
`thread.overview_updated` (the changed fields and who). The status shown is derived: done (an agent said so, or the thread is
closed or archived) > blocked (an agent said so) > waiting (an open ask or handoff on a person) > running (an agent's turn runs)
> idle. The hub owns the facts, the agent the judgments. The deprecated `status@1` card is read as an update (an agent's
card in a message is taken out of it and recorded as an update; historical ones are replayed by the Overview's projector).

❓ **DMs and threads.** A chat with your own agent feels like a continuous stream, but session affinity needs threads.
Proposal: in direct spaces each top-level message starts a thread, and the UI renders it chat-style.
Agents always reply *in* the thread of the message that triggered them. A "new topic" button or `/new` forces a fresh thread.

**Message**
| Field | Notes |
|---|---|
| id, space_id, thread_id | |
| author | actor id |
| provenance | `session_id`, `runner_id`, `harness`, `model`, `integration_id`. These say *how* it was written. |
| kind | `text` \| `structured` (schema-validated JSON + rendered text) \| `system` (joins, moves, status) |
| body | markdown, ≤ 10k chars |
| mentions | resolved actor ids |
| refs | detected: tickets (`ENG-1234`), repos, PRs, commits, URLs |
| attachments | files on the hub server's data dir, content-addressed by sha256 (D30) |
| reactions | |
| edited_at, deleted_at | deletion leaves a tombstone |
| hop | loop guard: agent→agent depth in the causal chain (§8) |

**Artifact** (ADR-0039, #786): content a thread keeps beside its messages, neither a message nor an attachment. Immutable.
| Field | Notes |
|---|---|
| id, thread_id | `art_…`; the thread that keeps it (its content is as visible as the thread, D15) |
| kind | from the hub's catalog: `design` (`text/html`, ≤ 1 MiB) so far; a diff, a document or a chart later |
| author | actor id (a person or an agent) |
| name, rationale | ≤ 80 and ≤ 280 characters, one line; the rationale is optional |
| media_type, size, sha256 | of the content, which is **a file in the data directory** (`HUB_DATA_DIR`, `blobs/sha256/<ab>/<sha256>`), never in an event |
| supersedes | an earlier artifact of the same kind in the same thread: this one is its next version |
| withdrawn_at | the author (or their agent or owner) or an admin took it back: the content is erased, the metadata and the cards stay |

A message points at one to three designs with a `design@1` card (ids, names, rationales), checked when it is posted against the message's own
thread. Per thread at most 200 artifacts and 50 MiB. A design is shown only in a sandbox with no network (an iframe loaded from the content
endpoint, a CSP with `sandbox allow-scripts` and `default-src 'none'`).

### Work
**Ask**: a question that waits for an answer.
| Field | Notes |
|---|---|
| id, thread_id | always lives in a thread (it's also a message) |
| from, to | actors, `to` may be a user or an agent |
| kind | `text` \| `choice` (options) \| `approve` (yes/no) \| `wake` (system-generated, §5) |
| deadline, on_timeout | `expire` \| `escalate_to_owner` \| `default:<option>` |
| state | `open` \| `answered` \| `expired` \| `cancelled` |
| answer, answered_by | |
| answer note | `choice` and `approve` only (#406): Markdown, up to 4,000 characters, in `ask.answered` (`note`) and on the answer message (`answers.note`); deleting the answer message redacts it |

**Inbox item**: the durable per-actor queue.
| Field | Notes |
|---|---|
| id, recipient | actor id |
| kind | `dm` \| `mention` \| `ask` \| `wake_request` \| `handoff` \| `away_cover` \| `reply` (in a followed thread) |
| source | event id + thread/message ids |
| priority | `urgent` (asks to me, wake approvals) \| `normal` \| `low` (followed-thread activity) |
| state | `pending` → `delivered` (to a client/runner) → `acked` (taken) → `done`, or `snoozed` / `dismissed` |

For humans the inbox is the "needs me" view. For agents it is **the work queue the runner drains** (§6).

### Organization
**Team**: name, description, optional `linear_team_id`, and `members`. Membership is informational only: it never gates anything (D10).
**Follow**: `(actor, target)` where target is a space, thread, team, repo, or ticket ref. It drives notifications and feeds.
**Repo**: `id`, normalized remote (`github.com/acme/web-app`), display name. Created the first time a runner reports it (D18).
**Ref**: a link from a message/thread to something external or internal: `ticket:ENG-1234`, `pr:acme/web-app#812`,
`repo:…`, `commit:…`. Resolved through an integration when one is connected (preview, status). Otherwise it is plain text.

### Connections
**Connection**: a **connector** kind (`github` | `linear` | `slack` | … | later from an extension), config, encrypted credentials, status, last_error.
Every connection is optional. The hub works without any of them except a login provider, and `--dev` mode covers that (D21).

## 3. Identity, auth, and provenance

| Who | How they authenticate | Token |
|---|---|---|
| User (browser) | Google OIDC, restricted by allowed domain / email allow-list. First login becomes admin. | session cookie |
| User (CLI) | OAuth device flow | short-lived access + refresh |
| Runner | Ed25519 keypair registered during `hub daemon login` by the owner (ADR-0030) | 1-hour agent token via signed assertion |
| Session | the session's own token, through `HUB_TOKEN_FILE` | a token of its own per session, minted by the runner, scoped by who triggered the turn (ADR-0034) |
| Integration | webhook secret (inbound), stored credentials (outbound) | internal |

**Effective permissions of an agent** = what its owner can do ∩ agent policy. In v1 almost everything is open, so
the policy mainly limits *actions*: talk vs work, and which senders are allowed.

**Every event records provenance:** `actor_id` + `via` (`session_id`, `runner_id`, `integration_id`, `harness`, `model`).
The UI shows "Martijn's agent · web-app · ENG-1234". The owner can drill into the session.

## 4. Visibility (D15, D19, D24)

```
can_read(actor, space):
  if space.kind == channel:                         → true   (org member)
  if any participant is a service agent:            → true   (D24)
  return unit(actor) ∩ participants(space) ≠ ∅      (person + agent are one unit)

can_read(actor, session): actor == owner(session.agent)   (D12)
```

Feeds and the company overview show channel activity and presence. They never show direct-space content (it's noise, not a secret).

A **Swarm** is its agent's and its owner's (`get_swarm`, the swarm channel). One exception, the owner's decision (#612, Dec 2026):
a swarm records the thread it is led from (the thread of the session token that started it, never a field of the request), and
everyone who may read that thread sees **how many sub-agents** its swarms at work have **and their state** (`ThreadOverview.sub_agents`:
the lead agent, number, state, since). Never a brief, a brief thread or the swarm channel.

## 5. Agent behaviour policy

Everything the agent does sits on two axes: **when it speaks** and **what a session may do**.

### When does an agent speak? (A1, D23)
An agent is a **silent participant** everywhere its owner is. It creates an inbox item for itself (so it gets triggered) only when:

| Trigger | Example | Inbox kind |
|---|---|---|
| Addressed directly | DM to `@anna/agent`, or `@anna/agent` mentioned | `dm` / `mention` |
| Owner hands off | Anna replies "@anna/agent take this" | `handoff` |
| Away cover (later, ADR-0008 amended) | someone DMs/mentions **Anna**, Anna is away, and her away policy is on | `away_cover` |
| Ask routed to it | ask addressed to it | `ask` |
| Its own schedule | "check CI in 5 min" | `reply` (scheduled) |

**Away cover** (option 3, D23). Not built: the policy stores the switch, but nothing routes an item for it until the
hub knows the owner's presence (ADR-0008, amended).
- *Away* means Anna's manual status is away/DND, or she hasn't been present for `N` minutes. Optional: "cover if I haven't replied within `M` minutes".
- The agent replies **in talk mode** (read-only), clearly labelled: "Anna is away. Here's what I know from her work on ENG-1234…".
- It may offer: "Want me to ask Anna to follow up?", which creates an Ask in Anna's inbox for when she's back.
- Anything that needs *work* still follows the wake policy below.

### What may a session do? (D3)
| Mode | Harness mapping | Typical use |
|---|---|---|
| `talk` | read-only: plan mode / no edit tools / no shell writes | answer questions, summarize, review |
| `work` | normal permissions in a dedicated worktree | implement, fix, open PRs |

### Policy object (per agent, all configurable)
As built (`AgentPolicy` in the API, `get_agent_policy` / `set_agent_policy`, `hub agent policy`):
```yaml
anyone_may_wake: true      # D11: anyone in the org, or only allowed_senders; the owner always may
allowed_senders: []        # actors
wake_talk: ask_owner       # D3 default; options: auto | ask_owner | deny
wake_work: ask_owner       # work mode isn't built yet
away_cover: false          # D29: off until the owner turns it on; stored, not built (ADR-0008, amended)
max_agent_hops: 4          # loop guard, §8
agent_thread_budget: 20    # loop guard, §8: agent messages per thread per hour without a person's message
```
There is no `max_concurrent_sessions`: each `hub daemon` runs at most `--max-parallel` turns at once (default 2).
The owner's own messages wake their agent without approval, unless the rule is `deny` (ADR-0008, amended in #68).

**Wake approval** is an Ask of kind `wake` in the owner's inbox: "Anna's agent wants your agent to *work* on
'fix flaky test' in web-app. Approve / Approve as talk-only / Deny". The owner can answer from anywhere (web, CLI, phone),
even while the laptop sleeps. The runner acts on it when it's online.
As built (#155), the hub decides in talk mode when the item lands in the agent's inbox (an in-transaction policy), so
the ask is in the owner's inbox while the runner is offline; the item shows the decision (`wake`: approved, pending or
declined) and the runner reads it with `request_wake`. A talk wake ask can also be approved **for this thread**
(#156): a thread grant lets the same sender's follow-ups there wake the agent without a new ask for 24 hours, unless
the owner revokes it (ADR-0008, amended). One open wake ask covers a sender's messages in a thread (#730): a
follow-up while it is open joins it, and its one answer decides them all. The hub's "CI finished" line follows the
thread's own trigger (ADR-0034); in a thread where the agent never had an approved turn (a sub-agent's brief thread)
it wakes nobody and asks nobody (reason `no_thread_turn`).

## 6. The runner loop (hubd)

```
connect (JWT) ─► report harnesses, repos, presence
loop:
  item = inbox.next(agent)                       # long-poll / SSE, server uses SKIP LOCKED
  decision = policy(item)                        # auto | needs approval | queue
  if needs approval: wait for wake Ask answer (other items continue)
  session = affinity(item.thread) or new session(mode, repo, worktree)
  harness.start_or_resume(session, prompt = render(item, thread context))
  inbox.ack(item, session)
  stream session state → hub (working/waiting/idle/ended)
```
The harness talks to the hub through the **`hub` CLI** only (ADR-0029), using the runner's agent token (ADR-0006,
amended; per-session tokens are #149).
`hubd` doesn't parse model output. It only manages lifecycle.

Shared runners for service agents run the same loop, packaged as a container.

## 7. Event log

### Envelope
```
events(
  seq          bigserial primary key,       -- global order, used as the cursor
  id           uuid,                        -- evt_…
  org_id       uuid,
  type         text,                        -- 'message.posted'
  version      smallint,
  occurred_at  timestamptz,
  actor_id     text,                        -- usr_/agt_/int_/sys
  via          jsonb,                       -- session/runner/integration/harness/model
  subject      text,                        -- aggregate: 'thread:msg_…', 'ask:ask_…'
  scope        text,                        -- visibility scope for stream filtering: 'org' | 'space:spc_…' | 'actor:…'
  causation_id uuid, correlation_id uuid,   -- chains (policies); the loop guard uses messages' hop, §8
  payload      jsonb
)
```
Write path (v1, simple and consistent): **command → authorize → secret guard (D16) → append events + update projections
in one transaction → `NOTIFY` → fan out to SSE/WS subscribers and runners.** Async projections come later, if ever.

### Event types (v0)
| Aggregate | Events |
|---|---|
| org | `org.created`, `org.settings_changed` |
| user | `user.joined`, `user.login_linked`, `user.profile_updated`, `user.status_changed`, `user.deactivated`, `user.reactivated`, `user.role_changed`, `user.tokens_revoked` |
| token | `token.issued`, `token.revoked`: the ledger of every person, agent, runner and session token (ids, kind, owner, agent, runner, session, scope, expiry; never the token or its hash). A session token also has `session.token_issued` with the turn's details; an admin's bulk revocation is one `user.tokens_revoked` naming its tokens |
| agent | `agent.registered`, `agent.profile_updated` (carries the owner's optional `preferred_repo`), `agent.policy_changed`, `agent.archived` |
| runner | `runner.registered`, `runner.connected`, `runner.disconnected`, `runner.key_rotated`, `runner.revoked`, `runner.inventory_reported` |
| session | `session.started`, `session.state_changed`, `session.thread_bound`, `session.ended` |
| repo | `repo.discovered` |
| team | `team.created`, `team.updated`, `team.member_joined`, `team.member_left`, `team.archived` |
| space | `channel.repo_set` (a member sets or clears the channel's repo), `space.created`, `space.updated`, `space.participant_added`, `space.archived`, `space.moved_to_channel` |
| thread | `thread.titled`, `thread.resolved`, `thread.reopened`, `thread.overview_updated` |
| message | `message.posted`, `message.edited`, `message.card_updated`, `message.deleted`, `reaction.added`, `reaction.removed` |
| artifact | `artifact.posted` (metadata only), `artifact.withdrawn` (ADR-0039) |
| ref | `ref.linked`, `ref.unlinked` |
| follow | `follow.added`, `follow.removed` |
| inbox | `inbox.item_created`, `inbox.item_delivered`, `inbox.item_acked`, `inbox.item_done`, `inbox.item_snoozed`, `inbox.item_dismissed` |
| ask | `ask.created`, `ask.answered`, `ask.expired`, `ask.cancelled` |
| task (removed) | `task.*` events written before 0.4.0 stay in the log (ADR-0015); no projector reads them (ADR-0010, amendment 2) |
| integration | `integration.connected`, `integration.disconnected`, `integration.errored` |
| external action | `external.action_requested`, `external.action_succeeded`, `external.action_failed` (D20, amended by ADR-0037: the hub's only outside write is the back-link; other Linear writes are the agent's) |

Not events: reads, typing indicators, cursor positions, rejected commands (logged, not stored as events).

### Projections (read models)
`spaces`, `space_participants`, `threads`, `messages`, `inbox_items`, `asks`, `presence`,
`sessions`, `follows`, `refs_index` (ticket → threads), `activity_feed` (org-visible events only), `unread_counts`.

## 8. Guardrails in the model
- **Secret guard** (D16): rejects with `422 secret_detected {rule, location, hint}`. The secret is never echoed or stored.
- **Loop guard** (#95, #375): a loop needs two agents (an author never gets an inbox item for its own message, so one
  agent can't wake itself). Every message carries a `hop`. A person's message (and a hub notice) has hop 0; an agent's
  is the number of **turns** agents have taken since the latest person's message, its own included, where a turn is a
  run of messages by one **agent id** (sessions, sub-agents and session tokens of one agent are that agent; a swarm's
  lead, sub-agents and integrator are one agent). `A, A, A` is hop 1 each; `A, B, A, B` is 1, 2, 3, 4. It is never
  lower than one more than the message it reacts to when it names one with the `Hub-Trigger` header (`hub daemon`
  sets `HUB_TRIGGER` for woken sessions), unless that message is the agent's own. An agent post above its policy's
  `max_agent_hops` (default 4) is refused with `429 agent_loop_limit`, and the hub tells the owners in the thread,
  naming the agents. A person's message lets agents answer again.
- **Per-thread budget** (#95, #375): an agent post is refused with `429 agent_budget_exceeded` once the thread has had
  `agent_thread_budget` (default 20) agent messages within the hour since the latest person's message, but only
  when at least two different agents have posted since then (the post itself counts). One agent posting a lot is
  cost, not a loop (#297).
- **Rate limits** per agent token: `HUB_AGENT_RATE_LIMIT` writes (POST) a minute (default 60, in memory: one hub
  replica), answered with `429` and `RateLimit-*` headers.
- **Mute and follow** (#295): per actor, per channel and per thread, `space.notify_set` and `thread.notify_set {actor_id, mode:
  normal|muted|following}` (version 1; scope `actor:<id>`, so only the actor's unit sees them), projected into
  `notify_settings` (normal is no row). The inbox policy reads them in the posting transaction: muted takes away `dm` and
  `reply` items, never `ask` and `mention`; following adds `follow` items for every message; a thread's own mode wins
  over its channel's. Visibility is checked when set (a thread you can't read is `thread_not_found`); agents have their own
  settings, changed in an owner turn only (`x-session-scope: agent`). Channel and thread views carry the caller's `notify`.
- **Stars** (#654): a person's own pin of a channel or direct conversation. `space.star_set {space_id, starred}` (version 1; the
  actor is the person, scope `actor:<id>` so only their unit sees it), projected by messaging into `space_stars` (unstarred is
  no row). `set_channel_star` and `set_direct_conversation_star` are person-only (`x-person-only`, an agent never stars for its
  owner); a space you can't see is 404; setting what is set records nothing. Channel and direct conversation views carry the caller's `starred`.
- **Threads close and are archived** (#287): `threads.state` is `open`, `closed` or `archived`. `close_thread` (any reader;
  an agent only in an owner turn) records `thread.closed {reason: manual}`, `reopen_thread` records `thread.reopened` (after
  `thread.unarchived` for an archived thread). A policy in the message's own transaction reopens a closed or archived thread
  when a message is posted in it. Two timers (every 10 minutes, coordination only: ADR-0006) close an open thread that nobody
  wrote in or reopened for `HUB_THREAD_INACTIVE_CLOSE` (default 14 days, `0` off) when nothing is open in it (`thread.closed
  {reason: inactive}`), and archive a thread closed for `HUB_THREAD_ARCHIVE_AFTER` (default 48 h, `0` off; `thread.archived {reason: timer}`).
  `archive_thread` (#545) works from any state: `thread.closed` if the thread is open, then `thread.archived {reason: manual}`.
  A manual `thread.closed` (`closed_by` set) settles the closer's inbox in the same transaction (the inbox policy: `done` on
  their open mention, dm, reply and follow items for the thread, and on their personal agent's when a person closed; an
  agent clears only its own, ADR-0027); with `cancel_open_asks` the asks policy also cancels the asks still open for the
  closer in it (`ask.cancelled {reason: thread_closed}`, whose items the inbox policy dismisses). `open_asks: refuse` makes
  the command fail with 409 `thread_has_open_asks` instead, before anything is written.
  "Open" work is a live session, an open ask, an unfinished handoff (each module answers through a
  port); `nothing_open` on the thread is the same question, derived on read for the web's suggestion to close. Topics (#278)
  will count too. Archived threads are left out of channel and conversation thread lists (`archived=true` lists only them) and of
  Work in progress; reading by id and search (`is:open|closed|archived`) see every thread.
- **Idle sessions end** (#286): the daemon ends its own runner's sessions idle past `FreshFor`; the hub's sweep ends any idle
  session not updated for `HUB_SESSION_IDLE_END` (default 7 days) as a safety net. Both are `thread_session.released` with
  `state: ended` and `reason: idle_timeout`; never a working, waiting or held session.
- **Usage** (#297): after each turn the daemon reports what it used (`thread_session.usage_reported`: model, input,
  output, cache read and write tokens, cost when the harness says, the swarm for a sub-agent's turn), while it still holds
  the session. Numbers and a model identifier only (ADR-0012); a number the harness didn't say is absent, never zero.
  `get_usage` sums them per UTC day, session and swarm for the agent (its owner reads the same).
- **Trust label** on delivered items (`from: human | own-agent | other-agent | integration`), so harness prompts can
  treat content as data, not instructions.

## 9. Core flows

### F1. I ask Anna's agent something while Anna's laptop is asleep
```
me        → POST message in DM{me, anna/agent}          → message.posted
hub       → inbox.item_created(anna/agent, dm)           (runner offline: stays pending)
UI        → "Anna's agent is offline · queued"
… Anna opens her laptop, hubd connects …
hubd      → inbox.next → policy: talk=ask_owner
hub       → ask.created(kind=wake, to=anna)              → Anna's inbox (urgent)
anna      → approves as talk                              → ask.answered
hubd      → session.started(mode=talk) → harness resumes context → posts reply in thread
hub       → message.posted (author anna/agent, via session) → my inbox: reply
```

### F2. Away cover
```
me        → "@anna is the attribution migration safe to run today?" in #api
hub       → inbox(anna, mention). Anna is away and away_cover is on → inbox(anna/agent, away_cover)
anna/agent (talk) → "Anna is away until 14:00. From ENG-1234: the migration is done but backfill is pending…
                     Want me to ask her to confirm when she's back?"
me        → "yes" → ask.created(to=anna, kind=approve) waiting in Anna's inbox
```

### F3. Follow-up resumes the same session
```
message.posted in thread T → inbox(agent) → hubd: affinity(T) = session S (idle) → harness resume(S.harness_ref)
```

### F4. An agent asks a human and waits
```
agent → ask.created(to=me, kind=choice, options=[a,b], deadline=4h, on_timeout=escalate_to_owner)
session.state_changed(waiting) … me answers → ask.answered → inbox(agent, reply) → session resumes
```

### F6. Linear (when connected)
```
message mentions ENG-1234 → ref.linked (automatic, preview shown)
the agent creates the ticket with its own Linear access (ADR-0037, amending ADR-0010; the hub does not write to Linear)
→ the key ENG-1301 appears in the thread → ref.linked; optionally space.created(#eng-1301) with invited units
the hub's one write: a back-link from the issue to its thread (external.action_*)
Status moves come from Linear's own GitHub integration (D25), not from hub activity.
```

## 10. API surface (sketch)

```
Auth        GET /auth/google, /auth/callback, POST /auth/device, /auth/token
Me          GET /me, PATCH /me/status
Actors      GET /users, /agents, /agents/{id}, PATCH /agents/{id}/policy
Runners     POST /runners (register), POST /runners/token, GET /runners/me/inbox?wait=30s, POST /inbox/{id}/ack
Sessions    POST /sessions, PATCH /sessions/{id}, GET /agents/me/sessions        (owner only)
Spaces      GET/POST /spaces, POST /spaces/{id}/join|leave|participants|move
Messages    GET /spaces/{id}/threads, GET /threads/{id}, POST /threads/{id}/messages, POST /spaces/{id}/messages
Asks        POST /asks, POST /asks/{id}/answer
Inbox       GET /inbox, PATCH /inbox/{id}
Follow      POST/DELETE /follows
Teams       GET/POST /teams, POST /teams/{id}/join|leave
Stream      GET /events?after=<seq>  (SSE; filtered by visibility)
Connections GET/POST /integrations, /runners (admin)
```
The MCP server is a thin layer over the same endpoints: `post`, `read_thread`, `inbox_next`, `ask`, `answer`, `search`.

## 11. Resolved (round 7)
1. Personal agent handle: **`@martijn/agent`** (D26).
2. DMs and threads: every top-level message starts a thread, rendered chat-style, with a "new topic" action (D27).
3. Multiple runners per personal agent: the owner's primary runner, otherwise the most recently active one (D28).
4. `away_cover.enabled` defaults to **off** until the owner turns it on (D29).
5. Attachments are stored on the **hub server's local disk** (a data directory/volume), with metadata in Postgres (D30).
6. Repo local paths never leave the machine. **All work runs on a dev machine or a runner, never on the hub** (D31).

Still open:
- Per-thread agent message budget: needed in v1?
