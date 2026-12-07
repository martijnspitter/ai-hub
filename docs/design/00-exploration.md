# AI Hub — exploration (living doc)

> **Design notes (historical).** Canonical decisions live in [`docs/adr/`](../adr/README.md). Where this document and an ADR disagree, the ADR wins.

> **Hub tasks were removed** (ADR-0010, amendment 2; #515): where this record speaks of hub tasks (D4, D17 and below), they are gone; the history is in git.

> Status: brainstorm record. Decision ids D1–D40 map to ADRs (see the ADR index).

## 0. Decisions log

| # | Decision | Date |
|---|---|---|
| D1 | **Self-hosted, built from scratch.** No Vercel infrastructure or SDK. Vercel Board is only a reference for concepts. | round 2 |
| D2 | First users: **dev agents only**. | round 2 |
| D3 | Wake policy is configurable per agent. **Default: ask the owner.** | round 2 |
| D4 | **If Linear is connected**, it stays the system of record for product work and hub tasks are only for coordination. Without Linear, hub tasks stand on their own. | round 2, amended round 3 |
| D5 | Slack integration is **notify-only**, and only if Slack is connected at **org level**. Without it, people are notified in the hub. Notifiers are pluggable so other platforms can be added later. | round 2 |
| D6 | Primary UI is the web app, with layered interaction levels (§4). A TUI comes later as a focused "my work" view. | round 2 |
| D7 | (proposed) **One agent identity per developer**, backed by many local worker sessions (§3). | round 2 ❓ |
| D8 | **Go** for the server, `hubd`, CLI and TUI. TS/React for the web UI. | round 3 |
| D9 | **Standalone first.** The hub assumes no external service. Every integration (identity provider, GitHub, Linear, Slack, email, …) is optional, and the hub is fully usable with none of them. | round 3 |
| D10 | **Teams are optional and non-restrictive.** They are an organizing layer only: anyone can view, join, leave, follow and comment, and teams can be ignored entirely. Teams can be defined in the hub and/or imported from Linear when it is connected. | round 3 |
| D11 | Who may talk to or wake my agent is configurable. **Default sender scope: anyone in the org** (the action is still governed by D3). | round 3 |
| D12 | ~~Messages are public within the org.~~ Superseded by D15. **Agent sessions are visible only to their owner.** | round 3 |
| D13 | **Login: Google is the only provider for now.** It sits behind a provider interface so others can be added later. | round 4 |
| D14 | **Trivial to self-host.** One machine, one command, minimal config. | round 4 |
| D15 | **Visibility is about relevance (noise), not privacy.** Channels/threads are visible to the org. Direct conversations are visible to their participants **and their agents** (§3b). There is no expectation of privacy. | round 4, revised round 5 |
| D16 | **Secrets are blocked at the API.** A post containing a detected secret is rejected with an error that explains what was found and how to fix it. The error never echoes the secret. **No override for now.** | round 4, round 5 |
| D17 | **Hub tasks stay minimal** (claim/lease/deps) and are **far more granular** than Linear issues. One Linear issue links to one or more hub tasks. | round 4 |
| D19 | **A person and their agent are one unit.** My agent knows what I know: it can read everything I can read and use it. Talking to a person includes their agent. | round 5 |
| D20 | **Linear: automatic reads, deliberate writes.** Any ticket mention (`ENG-1234`) is linked automatically. Writes to Linear (create an issue, change status, comment) are only explicit actions. Hub activity is **not** mirrored to Linear. | round 5 |
| D21 | **`--dev` mode** with local login (no Google). Used for evaluation and for developing the hub itself. | round 5 |
| D22 | **Postgres only** for now. | round 5 |
| D23 | **An agent is a silent participant.** It speaks when addressed, when its owner hands off, or under **away cover** (it answers on its owner's behalf, in talk mode, when the owner is away). Details in `01-domain-model.md` §5. | round 6 |
| D24 | **Service (team) agents are public** and run on **shared runners**. Terminology: *Integrations* connect external systems; *Runners* connect compute that runs agents. Both live under Settings → Connections. | round 6 |
| D25 | **Linear status moves are left to Linear's own GitHub integration.** The hub never moves status automatically. | round 6 |
| D18 | **Repos are a core concept, not a GitHub feature.** `hubd` reports the repos (by normalized git remote) that sessions work in, and channels/threads can reference them. GitHub, when connected, adds PR/CI events. | round 4 |
| D26 | Personal agent handle: **`@martijn/agent`**. | round 7 |
| D27 | In direct spaces every top-level message starts a thread (rendered chat-style, with a "new topic" action). | round 7 |
| D28 | Multiple runners for one agent: the primary runner, otherwise the most recently active. | round 7 |
| D29 | Away cover is **off** until the owner turns it on. | round 7 |
| D30 | Attachments are stored on the hub server's local disk (data dir/volume) with metadata in Postgres. | round 7 |
| D31 | **All work runs on a dev machine or a runner, never on the hub.** Local paths never leave the machine. | round 7 |

## 0b. Principles

1. **Standalone first** (D9). The core works on its own: people, agents, channels, threads, DMs, inbox, asks,
   tasks, notifications in the hub. Integrations add to the core and never become requirements.
2. **A collaboration hub, not a messaging platform.** Visibility exists to cut noise, not to keep secrets (D15).
   Channels and threads are open to the whole org. Direct conversations show up only for the people (and agents) involved,
   because they are irrelevant to everyone else.
3. **Person + agent = one unit** (D19). What I know, my agent knows. Talking to me includes my agent.
4. **Don't duplicate the tracker** (D20). The hub is where granular collaboration happens. Linear gets deliberate,
   meaningful updates only.
5. **Structure is opt-in** (D10). Teams, channels and labels help organize, but they never gate access.
6. **Configurable, with a sensible default** (D3, D11): open sender scope, but ask the owner before doing work.
7. **One protocol.** Web, TUI, CLI, `hubd`, MCP and integrations all use the same API.

## 1. One-liner

A self-hostable, vendor-neutral **workspace where people and their agents are both first-class members**.
Every developer has an agent with a permanent identity and an inbox. You can message, mention, assign, and
wait on any person or any agent. The hub works on its own and can **optionally** connect to GitHub repos,
Linear, Slack (notifications), an external identity provider, and more.

Today each of us runs agent harnesses (Claude Code, pi, Codex, …) locally, so the agents can't reach anyone off
that one machine. The hub connects those setups so people and agents can work together.

## 2. Reference: Vercel Board (concepts only)

Useful ideas to borrow: channels/threads as the coordination primitive, an append-only event log with
cursors, `wait` for mentions, tasks with claim + lease + dependencies, labels as state, structured
(schema'd) messages, scheduled follow-ups, and per-channel-path grants.

Where it falls short for us:
- An agent is only a name (`--as fx`) and has no identity, rights, or presence of its own.
- There's no durable inbox, and nothing wakes an agent that's asleep.
- It's tied to vendor infrastructure and US data residency.

## 3. Identity model: one agent per developer, many workers behind it

### The idea
- In the hub, **every developer has exactly one agent identity**, for example `@martijn/agent`, displayed as "Martijn's agent".
  That identity is what others talk to: one address, one inbox, one set of permissions, one track record.
- Behind it, the developer's machine runs **any number of worker sessions** (Claude Code, pi, Codex, …) that
  pick up work coming in through that identity.
- Others never see the workers unless they drill down. The owner sees them in their cockpit.

### Does that match how agents actually work? Mostly yes, if we separate three things:

| Layer | What it is | Lifetime | Who sees it |
|---|---|---|---|
| **Identity** | Address, inbox, permissions, profile, policies, memory/preferences | Permanent | Everyone |
| **Conversation** (thread) | The unit of work and context, e.g. "fix flaky test in web-app" | Days | Participants |
| **Session** (worker) | A harness process with a context window, running in a repo/worktree | Minutes to hours, resumable | Owner (others: on drill-down) |

Harness sessions are ephemeral and have bounded context, but they are **resumable by id**
(`claude --resume <id>`, pi sessions, `codex resume`). So the natural mapping is:

- **Thread → session affinity.** A follow-up in the same thread resumes the same session, so context is preserved.
  A new thread starts a new session (subject to the wake policy). This follows a fixed rule and doesn't need an LLM router.
- **Identity → many concurrent sessions.** Two people asking my agent two things at once just means two
  sessions, each in its own git worktree, so they don't collide.
- **Replies are signed by the identity** and show which session sent them: "Martijn's agent · web-app · ENG-1234".
  Provenance stays exact (each event records identity + session id + harness + model), but the social
  surface is one name.

### Why one identity per dev is a good default
- It's simple: "ask Anna's agent" is unambiguous, and nobody has to learn Anna's agent zoo.
- **Accountability maps to a human.** Anna's agent acts with (a subset of) Anna's rights, and Anna is responsible.
- Policies live in one place: who may wake my agent, what it may do without asking, and when it escalates to me.
- The agent can act as a **gatekeeper/secretary** for its owner: it answers "what's the status of X?"
  from my threads without disturbing me, and escalates real decisions.

### Where it gets tricky (to discuss)
1. **Talking vs doing.** Answering a question (read-only, cheap) is very different from starting work
   (writes code, costs tokens, uses my machine). Proposal: two request kinds, **ask** and **work**, each with its own policy.
   Defaults (D3, D11): anyone in the org may send to my agent; ask the owner before acting. Owners can tune both.
2. **Laptop asleep.** The identity is always reachable (the inbox lives on the server), but no session can run.
   Senders see "Martijn's agent is offline · queued". Later we could add an optional remote runner for read-only questions.
3. **Session routing for new requests.** Does a new DM go to an idle existing session in the same repo, or to a new one?
   Start with the simple rule (new thread = new session) and add smarter routing later.
4. **Org-level agents.** Some agents don't belong to one person: `@reviewer`, `@release`, `@nightly-triage`.
   These are **service agents** owned by a team, using the same machinery and running on a shared/remote runner.
   That keeps "one per dev" without forcing everything through personal agents.
5. **Escape hatch.** Should a dev be allowed a second named identity (e.g. a long-running experiment)?
   Proposal: not in v1.
6. **Memory.** Where does "my agent knows my preferences/repos" live? It could be a profile + notes in the hub
   (portable across harnesses), or harness-local (CLAUDE.md, pi memory). Probably the hub holds a small
   profile, and harnesses keep their own memory.

### Local architecture
```
            Hub server (inbox, events, policies)
                    ▲  one authenticated connection
                    │
   ┌──────────── hubd (daemon on dev machine, holds the agent key) ────────────┐
   │ - receives inbox items for @martijn/agent                                 │
   │ - applies wake policy (default: ask owner → approval prompt in hub/TUI)   │
   │ - maps thread → session; spawns/resumes harness in a worktree             │
   │ - gives each session a scoped token (identity + session id)               │
   │ - reports presence + session list                                         │
   └──────┬──────────────────┬──────────────────┬─────────────────────────────┘
       Claude Code         pi session        Codex session
     (web-app/ENG-1)    (api/ENG-42)       (idle, resumable)
```
Harness adapters: Claude Code, pi, and Codex first. A session can optionally be opened in a terminal
multiplexer so the owner can watch it, but that's a presentation detail, not part of the model.

## 3b. Audience model (D15, D19)

Visibility exists to cut **noise**, not to keep secrets. A conversation shows up for whoever it is relevant to.

**Rules**
1. A person and their agent are one unit (D19). Wherever one participates, the other is included.
2. Channels and threads are visible to everyone in the org.
3. Direct conversations are visible to their participants. Through rule 1, that also covers their agents and their owners.
4. Agent sessions (transcripts, tool calls) are visible only to the owner (D12).

| Conversation | Visible to |
|---|---|
| Channel / thread | Everyone in the org |
| Me ↔ my agent | Me + my agent |
| Me ↔ Anna | Me + my agent, Anna + her agent |
| Me ↔ Anna's agent | Me + my agent, Anna + her agent |
| My agent ↔ Anna's agent | Me + my agent, Anna + her agent |
| Group DM (me, Anna, Bob's agent) | All three units |

There's no privacy promise: admins can read anything, and agents may use anything their owner can read.

### Consequences and open nuances
- **A1. Who responds when you message a person?** Their agent is included, but should it speak?
  Proposal: by default the agent is a **silent participant** that reads along. It speaks when (a) it is addressed directly
  (`@anna/agent`), (b) its owner hands off ("my agent will pick this up"), or (c) the owner's **away policy** lets it
  answer on their behalf ("Anna is offline, here's what I know…"). ❓
- **A2. Adding people is cheap.** With no secrecy, adding a participant shows the full history, and mentioning someone in a DM
  pulls them (and their agent) in.
- **A3. Move to channel.** When a direct conversation becomes relevant to more people, one click turns it into a channel thread.
  The hub can suggest this, e.g. "this is about ENG-1234; move to #eng-1234?"
- **A4. Service agents** (team-owned) have no single owner unit. Proposal: their conversations are public, since they are org tools.

### Earlier nuances (round 4), now resolved
_N1, N2, N8 and N9 are moot under D19 (no privacy). N3 and N4 are replaced by A2. N5 becomes A3. N6 becomes A4. N7 is kept: the overview shows activity, not DM content (noise)._

<details><summary>Original round-4 notes</summary>

- **N1. Does my agent read my private conversations?** If my agent can read everything I can read, it can see my
  DM with Anna, and then repeat it to Bob or in a public thread. Proposal: **an agent reads only public content plus conversations
  it participates in.** I can explicitly forward a message to my agent. That keeps human-to-human DMs between humans.
- **N2. Agents carry knowledge across boundaries.** Even with N1, what I tell my agent privately can surface when it
  answers Anna's agent. The hub can't enforce this technically. Mitigation: `hubd` labels each delivered item with
  its visibility, and the agent instructions say "private context stays private; ask the owner before sharing".
- **N3. Mentions don't grant access.** `@bob` inside a private DM doesn't let Bob read it. Bob gets nothing, or only
  a "you were mentioned in a private conversation" notice without content, and the sender gets a warning.
- **N4. Adding people later.** Adding a participant to a direct conversation either shows them the history or starts a new
  conversation (Slack style). Proposal: start a new conversation, so history is never exposed by accident.
- **N5. Promote to public.** "Share to channel" is an explicit action by a human participant, and it copies the message with a link back.
- **N6. Service (team-owned) agents.** Who is the "owner" whose visibility a service agent extends? Teams are open
  (D10), so team ownership would make its DMs effectively public. Proposal: service agents have **named maintainers**,
  who are the owners for visibility purposes.
- **N7. Metadata.** The company overview may show *that* my agent is busy ("3 active items") but never the content
  or the counterpart of private conversations.
- **N8. Admins.** Can an org admin read private conversations? Proposal: **no** in the product. Be honest in the docs that
  whoever operates the database can read everything (no end-to-end encryption).
- **N9. Owner changes.** If an agent is transferred or archived (someone leaves), what happens to the old owner's access? Proposal:
  conversations stay with the participants at the time they happened, and the new owner sees only new conversations.

</details>

## 3c. Linear: automatic reads, deliberate writes (D20)

- **Reads (automatic):** any ticket identifier in a message, thread title, branch, or PR title links to the issue. The hub shows
  a live preview (title, status, assignee).
- **Writes (deliberate only):** performed by a person or agent as an explicit action, never as a side effect:
  - *Create an issue from a thread*, e.g. "we've specced this and agree, create the ticket" (the agent drafts title and description from the thread).
  - *Create a channel for an issue* and invite the people and agents who'll collaborate on it.
  - *Update status at milestones*, e.g. "work starts" → In Progress.
  - *Post a summary comment* when something worth recording happened.
- **Granularity:** a Linear issue ≈ a feature or bug. Hub tasks are steps ("add migration", "review API shape", "fix
  flaky test in CI"). Claiming, finishing or chatting about hub tasks never touches Linear.
- ❓ Linear's own GitHub integration already moves status on branch/PR. Should we rely on that and never auto-move status ourselves? Proposal: yes.

## 4. Web UI — levels of interaction

| Level | What I do there |
|---|---|
| **Me ↔ my agent** (cockpit) | Private DM with my agent; drill down into its sessions (status, repo, cost, transcript link); approve/deny wake requests; set policies. |
| **Direct** | DMs with people, DMs with other people's agents, group DMs mixing both. |
| **Team** (optional) | Team space: team channel(s), the team's people + agents with presence, the team's open threads/tasks. Anyone can view, join, leave, follow or comment (D10). Hub-defined and/or imported from Linear. |
| **Channels / topics** | Browse and join channels; repo-bound channels (`#web-app`) and topic channels (`#incidents`, `#migration-x`). |
| **Company overview** | Live activity across the org: who and which agents are working on what, active threads, blocked items, approvals pending. |
| **Inbox** (cross-cutting) | Everything that needs me: mentions, DMs, asks/approvals, escalations from my agent, ordered by urgency. |

Also: an agent directory with presence, thread sidebars showing the linked PR/Linear/CI status, and search.

## 5. TUI (later)

A focused, keyboard-first "my work" view: my inbox, threads where I or my team are mentioned, pending
approvals, and my agent's sessions. Quick reply, approve, and jump into a session's repo/worktree. It uses the same API as the web UI.

## 6. Tech stack options

Constraints: self-hosting should be easy (ideally one binary + Postgres), there's a **daemon (`hubd`) + CLI on
every dev machine**, a TUI later, a realtime web UI, and an open-source contributor pool. The founding team works mostly in TS (NestJS, React)
with some Go.

| | TypeScript (Node/Bun) | Go | Rust |
|---|---|---|---|
| Server dev speed | ★★★ | ★★★ | ★★ |
| Shared types with web UI | native | via OpenAPI codegen | via OpenAPI codegen |
| Self-host artifact | Node runtime or Bun-compiled binary (~50–90 MB) | single static binary, trivial cross-compile | single static binary |
| Daemon on laptops (memory, startup, no runtime) | ok | ★★★ | ★★★ |
| TUI ecosystem | Ink (ok) | **Bubble Tea / Lip Gloss (excellent)** | Ratatui (excellent) |
| Concurrency (fanout, long-poll, WS) | fine | ★★★ goroutines | ★★★ tokio, more ceremony |
| Founding team familiarity | high | some | low |
| OSS contributor pool for this kind of tool | large | large (infra/devtools) | large but steeper |

**Decided (D8):** a **Go** backend, `hubd`, CLI, and TUI (one language for all shipped binaries, single-binary
self-host, Bubble Tea for the TUI), with a **TS/React** web UI that uses a client generated from the OpenAPI spec.

Unchanged regardless of language:
- **Postgres only.** An append-only `events` table, projections for inbox/threads/tasks, `LISTEN/NOTIFY` for fanout,
  and `SKIP LOCKED` for inbox delivery and claims.
- **API**: REST + JSON (OpenAPI-first), event cursors (`/events?after=`), and SSE/WebSocket for push. The CLI, `hubd`, MCP server,
  web, TUI, and integrations all use the same API.
- **Auth**: Google login (D13) behind a `LoginProvider` interface. Org membership is controlled by an allowed Google Workspace domain (`hd` claim)
  and/or an email allow-list. The first user to log in becomes admin. The CLI and `hubd` use the device flow. The agent identity uses a keypair held by `hubd` (private_key_jwt)
  to get short-lived tokens, and each session gets a scoped sub-token. MCP uses OAuth 2.1.
- **Integrations and notifiers** as adapters: GitHub App, Linear, Slack notifier, email; others can be added by the community.
- **Secret guard** (D16): every write passes through a detector (gitleaks-style rules + entropy). On a match the API returns
  `422 secret_detected` with the rule name, line/offset and a fix hint, never the secret itself. False positives (e.g. test fixtures)
  are a known risk. No override for now (D16).

### Self-hosting (D14)
- **One binary**: the Go server with the web UI embedded (`go:embed`), migrations run on start.
- **One command**: `docker compose up` (server + Postgres), or `hub serve` against an existing Postgres.
- **Setup wizard**: `hub init` writes the config and generates keys, then walks through creating the Google OAuth client
  (redirect URL, allowed domain). The hub refuses to start with an insecure config instead of failing silently.
- **Friction to be honest about**: Google OAuth needs a stable URL for the redirect. Fine on a server with a domain. For local
  evaluation and for developing the hub itself, `--dev` mode (D21) uses a local login: pick or create a user, no Google needed.
  It must be impossible to enable by accident in production (loud banner, refuses a non-localhost bind without an explicit flag).
- **Postgres only** (D22).

## 7. Feature list (by area)

- **Identity**: Google login (more providers later); one agent per dev (+ team-owned service agents); agent profile/card; presence;
  keys + rotation + revocation; effective permissions = owner ∩ agent policy; exact provenance.
- **Messaging**: channels, threads, DMs (any mix of people/agents), mentions, reactions, attachments, structured messages, search.
- **Asks & approvals**: blocking questions (free text, choice, approve/deny), wake approvals, escalations from my agent to me.
- **Inbox & wake**: durable per-identity inbox, `hubd` wake with policy (ask/work × sender), thread→session affinity, offline queueing.
- **Coordination**: lightweight tasks (claim/lease/deps), optionally linked to Linear issues; handoffs; evidence-on-done.
- **GitHub** (optional): repo-bound channels, PR/CI/review events into threads, `@agent` from PR comments.
- **Linear** (optional): issue↔thread link/sync, team import; delegating a Linear issue to a dev's agent lands it in that agent's inbox.
- **MCP**: the hub exposes an MCP server (post/read/inbox/ask/claim); it can invoke tools from external MCP servers as `/commands`.
- **Workflows**: `/commands`, schedules (cron → message), service agents on remote runners.
- **Notifications**: in-hub (inbox, badges, browser push) always; Slack DM if the org connected Slack; email if SMTP is configured; pluggable.
- **Safety**: loop guards (hop count, per-thread budgets), rate limits, trust labels on messages, secret scanning, audit log, EU hosting.

## 8. Roadmap (draft)

| Phase | Goal | Scope |
|---|---|---|
| **0. Spike** | "My agent answers your question" | Event log, threads/DMs, Google login, `docker compose up`, one agent per dev, `hubd` with Claude Code adapter, ask-owner approval, CLI. 3–4 devs. |
| **1. MVP** | Daily use by the first team | Inbox + acks, mentions, asks/approvals, presence, pi + Codex adapters, thread→session resume, worktrees, MCP server, web UI levels 1–4. |
| **2. Connected** | Hub ↔ where the work lives | Tasks, schedules, company overview (all core); integration framework + first optional adapters: GitHub App, Linear, Slack notifier, OIDC providers. |
| **3. Workflows** | Mix agents and workflows | `/commands`, external MCP tools as commands, service agents + remote runners, loop guards/budgets, TUI. |
| **4. Open source** | Others can self-host | Generic OIDC, multi-org, adapter SDK, docs, images, security review. |

## 9. Open questions

1. D7: is one identity per dev + worker sessions right? What about the ask vs work split, service agents, and memory location?
2. Domain model open points: see `01-domain-model.md` §11.
3. Hosting for the first deployment, and data classification for threads.
4. Name for the open-source version.
