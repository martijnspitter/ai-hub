# Onboarding: research and proposal (#211, D3)

> **Status: decided (2026-12-04).** The owner took all ten recommendations in §3.7; the slices S1–S4 are issues in the
> work queue (#227). Nothing here is built yet.
> Terms follow [GLOSSARY.md](../../GLOSSARY.md) (**Org**, not workspace; **Personal agent**; **Runner**; **Wake ask**).
> Constraints respected: [ADR-0002](../adr/0002-self-hosted-standalone-from-scratch.md) (standalone first),
> [ADR-0009](../adr/0009-optional-integrations.md) (integrations optional), [ADR-0011](../adr/0011-authentication-google-and-dev-mode.md)
> (Google + dev mode, first user is admin), [ADR-0027](../adr/0027-agents-never-act-as-their-owner.md) (agents never act as
> their owner), [ADR-0031](../adr/0031-the-server-never-ships-in-the-client.md) (`hub` vs `hub-server`), [ADR-0019](../adr/0019-i18n-from-day-one.md) (i18n).

## 1. Today, measured

Measured by reading the code and docs (`README.md`, `deploy/`, `apps/hub/internal/server/command/init.go`,
`apps/hub/internal/clients/cli/{auth,daemon,agent}.go`, `apps/web/src/features/**`, `apps/web/src/core/i18n/en.ts`).
Nothing was run (no sign-in, no hub started, per the brief), so **times are estimates** from the number of manual
actions, not stopwatch figures. A "step" is one thing the person must do or decide outside the product.

### 1.1 Org journey: from nothing to a hub people can join

| # | Step | Where | Notes / dead ends |
|---|---|---|---|
| 1 | Get the server: image `ghcr.io/martijnspitter/ai-hub`, or `hub-server_<os>_<arch>.tar.gz` from a release | deploy/ | No install script for `hub-server` (`install.sh` installs `hub` only, ADR-0031). No compose file for production: `deploy/docker-compose.yml` is dev mode, localhost only. Hosting a shared instance is #29 (not done). |
| 2 | Provision Postgres | you | Nothing creates it; `init` only asks for the URL. |
| 3 | Google Cloud console: consent screen, then **two** OAuth clients (Web, and TVs/Limited Input) | browser | The longest step: ~10 console screens, ~10–20 min for someone who has never done it. Two client ids + two secrets to copy. A wrong redirect URI fails later, at first sign-in. |
| 4 | `hub-server init`: 5 questions (public URL + listen address, web client id/secret, device client id/secret, allow-list, database URL) | terminal | Good: guided, secrets hidden, file `0600`, or a Kubernetes Secret. Dead end: needs a terminal, no `--json`/non-interactive form (CI, Terraform), no re-run to *change* one answer (it overwrites after confirmation). |
| 5 | Start it: `set -a; . hub.env; set +a; hub-server serve` | terminal | The user must wire the env file into their own process manager. Migrations: not documented in `init`'s output. |
| 6 | `hub-server init --check --server <url>` | terminal | Good: ready, not dev mode, Google offered. Does not check that the redirect URI is registered, or the allow-list admits *you*. |
| 7 | Open the URL, **Sign in with Google**: first person becomes admin (ADR-0011) | web | Silent: nothing says "you are the admin" or that the org has no name. If you are not in the allow-list you get `sign_in_not_allowed` with a hint, and must edit env and restart. |
| 8 | Change who may join (domain/email) | env + restart | **Dead end for admins in the web:** the allow-list lives only in `HUB_ALLOWED_DOMAINS`/`HUB_ALLOWED_EMAILS`. No invite concept exists. The Org has no name, logo or settings entity. |
| 9 | Make others admins: `hub users`, `hub users role <person> admin` | CLI | Web has no people/admin screen. |
| 10 | Tell people how to join | you | Copy the README "Join your team's hub" section by hand: no invite link, no per-hub instructions. |

**Count: 10 steps, 4 config artefacts** (Google project, 2 OAuth clients, env file, Postgres), **3 tools** (console,
terminal, browser). **~30–60 min**, dominated by step 3. Time to *first value for the org* (one person messaging their agent):
add the person journey below, ~1 h+. Local evaluation (dev mode, `make up` + dev login) is much shorter (~5 min, per the
README quickstart) but needs Docker and a checkout, and its path differs from the real one (dev login, no Google).

### 1.2 Person journey: from "my team has a hub" to a first answer from my agent

| # | Step | Where | Notes / dead ends |
|---|---|---|---|
| 1 | Receive the hub URL | out of band | No invite, no landing page explaining what to do next. |
| 2 | Open the web app, **Sign in with Google** | web | Lands on **My agent** (`nav.me`) with the chat empty ("No messages yet. Say hello below.", `chat.empty`). Nothing says the agent is *not yet running* or what to do. |
| 3 | Install `hub`: the `gh api … \| sh` line (private repo) or `curl … \| sh` | terminal | Needs `gh auth login` while the repo is private. `~/.local/bin` may not be on `PATH`. The web never shows this command. Version must match the hub (`hub info`); mismatch gives exit 12. |
| 4 | `export HUB_SERVER=https://…` (+ shell profile) | terminal | Easy to forget; not persisted by `hub login`. |
| 5 | `hub login` (device flow: code + URL, approve in browser) | terminal + browser | Works well. Token in keychain. |
| 6 | Teach the agent the hub: `hub skill install` (since #607; was `hub skill > ~/.claude/skills/hub/SKILL.md`) | terminal | Harness-specific path the user must know. |
| 7 | `hub agent token --name agents --out …` (confirm at terminal) | terminal | Needed for agents *outside* the daemon; the daemon has its own path (step 8). Confusing which one you need. |
| 8 | `hub daemon login` (once), you confirm at your terminal | terminal | Registers the machine as a **Runner** (ADR-0030). |
| 9 | `cd <checkout>; hub daemon --harness pi\|claude-code` | terminal | A foreground process: close the terminal and the agent is offline. No service install. `--help` is a very long wall of text (isolation, tokens, permission modes). |
| 10 | Send the first message (web or `hub dm`) | web | Reply arrives within seconds. If the runner is down the message queues (good) but the web does not say so. |
| 11 | Optional: set the agent's **Profile** (`hub agent profile set`; web profile page) | CLI/web | Not prompted anywhere; expertise stays empty, "Its owner hasn't written anything yet." (`profiles.aboutEmpty`). |

**No checkout needed (#603).** A teammate's agent works in the org's repos without cloning them first: for an org repo whose placement
is `automatic` (the default) that the runner has no folder of, the daemon clones it at the first wake into its own cache folder
(`<user cache>/ai-hub/repos/<host>/<owner>/<name>`) with the person's own git credentials (ssh or https, as their git is set up), fetches
before each turn, and works in a worktree per thread. If it can't (no access), the thread says why. `--home` and a folder chosen with
`hub runner repos set` still win. So step 9 no longer needs `cd <checkout>`: any directory works, and the runner's inventory shows the
org's repos it can serve.

**Count: 10 required steps, ~9 commands, 5 config touchpoints** (`HUB_SERVER`, keychain token, skill file, runner key,
daemon workdir/harness flag), **3 tools** (browser, terminal, harness). **~10–15 min** if `gh`, Docker-free, and a harness
are already installed; ~30 min otherwise. Time to first value (first agent answer) ≈ that, and **it happens only on a
terminal**: the web app never leads the person there.

### 1.3 First-run screens and empty states in the web today

| Screen | Today (i18n key → text) | Gap |
|---|---|---|
| Login | `session.title`, Google button, `session.noProviders` | No hub/org name, no "who may join" hint, no "ask your admin" path when refused. |
| My agent | `chat.empty` "No messages yet. Say hello below." | Does not say whether the agent can answer; no runner state. |
| My agent (cockpit) | `agent.runners.empty` "No runners yet. Register a machine with hub daemon login." ; `agent.sessions.empty` | Best empty state today: says the command. No copy button, no install step before it, no progress. |
| Channels | `channels.empty` "No channels yet…" | Fresh hub has none: the sidebar is empty on day one. |
| Inbox | `inbox.empty` "Inbox zero: nothing needs you." | Right once you have been using it; wrong on day one (it should teach what lands here). |
| Work | `work.section.*Empty` | Fine. |
| Profile | `profiles.aboutEmpty`, `profiles.reposEmpty` | Neutral; no nudge for the owner to fill it in. |

No checklist, no welcome, no invite or admin screen, no org name anywhere.

### 1.4 Today's path

```mermaid
flowchart TD
    subgraph Org["Org (admin): ~10 steps, 30–60 min"]
      O1[Get hub-server image or tarball] --> O2[Provision Postgres]
      O2 --> O3[Google Cloud: consent screen + 2 OAuth clients]
      O3 --> O4["hub-server init (5 questions) → hub.env"]
      O4 --> O5[Start hub-server with the env]
      O5 --> O6["init --check"]
      O6 --> O7[First sign-in = admin, silently]
      O7 --> O8["Allow-list changes: edit env + restart (dead end in web)"]
      O8 --> O10[Tell people by hand]
    end
    subgraph Person["Person: ~10 steps, 10–30 min"]
      P1[Get URL out of band] --> P2[Web sign-in: empty chat, no guidance]
      P2 --> P3["Install hub (gh/curl)"]
      P3 --> P4[export HUB_SERVER] --> P5[hub login]
      P5 --> P6[hub skill > harness dir] --> P7[hub agent token]
      P7 --> P8[hub daemon login] --> P9[hub daemon --harness …]
      P9 --> P10[First message → first answer]
    end
    O10 --> P1
```

## 2. What good looks like

I had no web tools in this session (the `web_enable` tools were not used), so these findings rest on my knowledge of
the products' public docs and behaviour as of early 2025, not a fresh fetch. **Each source should be re-checked before it is quoted
as fact**; the proposal does not depend on exact wording. Sources named are the product's own help centre or docs.

1. **Slack, creating a workspace:** a short wizard (name, then "what's your team working on", then invite) and the
   workspace is usable after 3 screens; defaults (#general, #random) exist from the first second, so it is never empty. (Slack Help: "Create a new workspace".)
2. **Slack, joining:** an invite link *or* "anyone with an `@acme.com` address can join" are two first-class ways in, switchable by an admin later. (Slack Help: "Manage who can join / email-domain sign-up".)
3. **Linear, workspace creation:** the workspace URL slug, then connect GitHub *optionally*, then invite; each step skippable, a "Getting started" set of issues seeded into the workspace. (Linear Docs: "Getting started".)
4. **Linear, domain sign-up:** admins allow "anyone with this email domain" to join; the setting is in the web, not config. (Linear Docs: "Workspace settings > Security".)
5. **Notion:** first run asks one question (use), lands in a page with a short template that *is* the checklist; the sidebar "Getting started" can be dismissed. (Notion Help: "Get started".)
6. **GitHub orgs:** invite by username/email with a role chosen at invite; a pending-invitation list; "Verified domains" prove ownership before domain claims. (GitHub Docs: "Inviting users to join your organization".)
7. **Tailscale:** the first device is joined with *one* command shown in the product (`tailscale up`), and the admin console shows the device the second it connects: the web confirms the terminal step. (Tailscale Docs: "Quickstart".)
8. **Tailscale, domain sign-up:** the first person who signs in with an email domain creates the tailnet and becomes owner; identity provider is the whole auth config. (Tailscale Docs: "Identity providers".)
9. **Vercel:** "import a repo" is the one primary action on an empty dashboard; empty states always carry the next action as a button. (Vercel Docs: "Getting started".)
10. **Vercel/Linear/Notion:** the checklist is short (3–5 items), persists, dismissable, and items tick themselves when the event happens rather than on a click. (Product behaviour; Linear's and Vercel's onboarding checklists.)
11. **Generic B2B pattern (time to first value):** show the shortest path to the "aha" moment, and keep everything else (profile, integrations, billing) after it. (Commonly cited in PLG onboarding literature; no single source.)
12. **Dev-tool pattern (Docker, Tailscale, gh):** the command to run is shown *in the web UI*, copyable, pre-filled with this hub's URL; the UI waits and reacts when it succeeds. (gh `auth login` device flow; Tailscale "add device" page.)

Takeaways that shape the proposal: one primary action per empty state; defaults exist (never an empty sidebar); config an
admin changes lives in the product; web *shows* the terminal commands and *reacts* when they succeed; checklists
complete from events; invite and domain-allow are both first-class.

## 3. Proposal

### 3.1 Principles
- **Standalone first.** Everything below works with only Postgres and a login provider (Google, or dev mode). GitHub, Linear and Slack never appear in the required path (ADR-0002/0009); they may appear as *optional* later checklist items.
- **Server decides.** Allow-list, roles and invites are checked on the server; the web only shows them (AGENTS.md rule 7).
- **Terminal commands stay terminal.** `hub login`, `hub daemon login` and `hub agent token` need the owner at their terminal by design (ADR-0027). The web shows the exact command and *detects* completion; it never performs them.
- **`hub` vs `hub-server`** (ADR-0031): org-setup commands live only in `hub-server`; person onboarding commands only in `hub`. The web is served by the server and may show both.
- **No strings in code**: every text below is an i18n key (ADR-0019).

### 3.2 Target journeys

**Org** (target: ≤ 6 steps, the Google part the only long one; ~20 min)

```mermaid
flowchart TD
    A["Run hub-server (image or tarball) with HUB_DATABASE_URL + HUB_PUBLIC_URL only"] --> B{"First start: no Org setup yet"}
    B --> C["hub-server prints: open https://… /setup with the one-time setup code"]
    C --> D["Web /setup (setup code): Org name → Sign-in method"]
    D --> E["Who may join: allowed domains, emails, invite links"]
    E --> F["Finish → you are admin, land on the Get started checklist"]
    F --> G["Invite people (copy link) / share the join page"]
    D -. "Google needs two clients" .-> H["Web shows the exact redirect URIs, copyable, and tests them"]
```

Key idea: `hub-server serve` can start with *only* the database URL and public URL. Until the Org is set up, it serves
just `/setup`, guarded by a **one-time setup code printed to the server log** (so only whoever runs the server can claim
it; this also fixes the "first sign-in wins" race). Google credentials move from env to a stored, encrypted org setting
editable in the web (decision 1). `hub-server init` stays for scripted/Kubernetes installs and becomes the thin,
non-interactive-capable path (`--from-env`, prints only what the web cannot hold: database, public URL, master key).

**Person** (target: 5 steps, the first answer in ≤ 5 min after sign-in)

```mermaid
flowchart TD
    I["Invite link or hub URL"] --> J["Web: Sign in (hub name, 'you may join as you@acme.test')"]
    J --> K["Welcome: Get started checklist + your agent's empty My agent"]
    K --> L["Step 1 shows: install hub (copy, pre-filled with this hub's version)"]
    L --> M["Step 2 shows: hub login (this hub pre-set via --server) → ticks on first CLI token"]
    M --> N["Step 3 shows: hub daemon login, then hub daemon --harness … → ticks when Runner reports"]
    N --> O["Step 4: send your agent a first message (prefilled suggestion) → ticks on the first agent reply"]
    O --> P["Step 5 (optional): fill your agent's Profile"]
```

Concrete changes that cut steps: `hub login` stores the server (so no `export HUB_SERVER` step; the web's copy-command
embeds `--server <url>`); `hub daemon login` is documented as *the* path, and the separate `hub agent token`/`hub skill`
step becomes an "agents on this machine" optional item (the daemon already hands woken sessions their token).

### 3.3 The checklist ("Get started")

Shown in **My agent** (right panel or top card) and reachable from the command centre. Items complete **from events
the server already has or can derive**, never from a click, so they are true even if done in the TUI. The server
projects `onboarding` state per person (read model from events; derived, not stored by the web).

| # | Item (i18n key `onboarding.checklist.<key>`) | Completes when (event) | Notes |
|---|---|---|---|
| 1 | `signedIn`: "Sign in" | person's first web session created | always ticked on arrival |
| 2 | `installHub`: "Install `hub`" | first request carrying a `Hub-Client-Version` from a CLI user agent for this person | detect by client header |
| 3 | `hubLogin`: "Sign in with `hub login`" | first CLI person token issued | |
| 4 | `runner`: "Connect your machine" | first **Runner** registered for your agent (`register_runner`) | ties to the daemon |
| 5 | `firstMessage`: "Message your agent" | first message in a direct conversation with `you/agent` | |
| 6 | `firstAnswer`: "Get your agent's answer" | first reply by your agent in that thread | the "aha" |
| 7 | `profile`: "Describe your agent" (optional) | `set_agent_profile` by the owner | |
| 8 | `invite` (admins only): "Invite your team" | first invite created or second person joined | |
| 9 | `channel` (optional): "Join a channel" | first `join_channel` | |

**The proof steps (#800).** The page proves a setup works instead of ticking on registration. `get_onboarding_proof` (`GET /me/onboarding/proof`,
person-only) is the read model, and the server decides every ✓:

| Step | ✓ when |
|---|---|
| **Set up your machine** | this person's CLI signed in (`hub login`) **and** a runner that isn't revoked is registered for their agent. It carries the one command, `curl -fsSL <hub>/install | sh` (#799), absent on a hub that isn't a release build |
| **Your agent is running** | live, from the runner: it is online (presence) **and** every check passes: the hub's own `versions` (the daemon's version is this hub's release) and the daemon's `skill`, `harness`, `daemon` (`runner.setup`, #798). A skipped check isn't proof. Each ✗ has the hub's own words and the daemon's fix. It un-ticks when something breaks |
| **Test it** | the agent answered the person's first message to it |

The test is a normal message: the person's latest top-level message to their agent until one is answered (the answer stays). Its stages
come from events the hub already has: `message.posted` (waiting for your machine) → `thread_session.started` (picked up by `<runner>`) →
`thread_session.held` working (your agent is working) → the agent's reply in that thread (answered in `N` s). A stage that stalls says why:
the machine is offline (the runner's presence, read live), the turn failed (`thread_session.released` with `turn_failed`, and what the
daemon told the thread, `My turn failed: …`, which is never taken for an answer) or a usage limit (the session waits with its limit
note, and the ask the agent gave its owner is `ask_id`). It lives in `onboarding_progress.test` (migration 00086). **All set** (hub
version, runner, harness) shows once all three are ✓. Still to come: `hub onboarding` printing the same state in the terminal.

Rules: 6 required-looking items at most visible at once (items 1–6, then 7–9 as "More"); dismissable and re-openable;
hidden automatically after 1–6 are done and the person has used the product for N days (decision 6); never blocks.
Optional later items for connectors (GitHub, Linear) appear only if an admin has enabled that connector (ADR-0009).

### 3.4 Empty states (text in GLOSSARY terms; keys new unless noted)

| Screen | Key | Proposed text (en) |
|---|---|---|
| Login | `session.hubName` / `session.whoMayJoin` | "{org}. People with an {domain} address may join." / "Not on the list? Ask an admin of {org} for an invite." |
| Login, refused | `session.notAllowed.hint` | "{email} may not join {org} yet. Ask an admin for an invite." |
| My agent, no runner | `chat.empty.noRunner` | "Your agent is not running yet. Messages you send now wait in its inbox and are answered once you connect a machine." + button `onboarding.connectMachine` "Connect your machine" |
| My agent, runner up | `chat.empty` (changed) | "Say hello to your agent. It answers here, from your machine." + suggested first message chip `onboarding.firstMessage.suggestion` "What does this repo do?" |
| My agent, no runner | `agent.runners.empty` (changed) | "No runner yet. Run `hub daemon login`, then `hub daemon --harness pi` in a checkout." + copy buttons |
| Channels | `channels.empty` (changed) | "No channels yet. Create the first one for your team." + primary button (admin and member) |
| Inbox, day one | `inbox.empty.new` | "Your inbox collects asks, mentions and replies for you and your agent. Nothing yet." (swap to `inbox.empty` "Inbox zero" after the first item) |
| Work | `work.empty.new` | "Work in progress shows what your agent and sub-agents are doing. Ask your agent to start something." |
| Profile | `profiles.aboutEmpty.owner` (owner view) | "Tell your org what your agent is good at. It helps others find the right agent." + button |
| Org admin, People | `admin.people.empty` | "Only you are here. Invite people with a link or allow your email domain." |
| Org admin, Invites | `admin.invites.empty` | "No open invites." |

### 3.5 What changes where

**Server (`hub-server`, modules/identity + a small `orgsetup` area)**
- An **Org setup** state (name, sign-in providers, allow-list, invites) as events; `serve` runs with only DB + public URL and serves `/setup` until set up.
- One-time setup code in the log; allow-list and invites checked on sign-in (the server stays the only decider).
- Settings stored in the database, secrets encrypted with a master key from env (decision 1); env keeps working as an override (`init`, Kubernetes).
- Onboarding read model (checklist state) projected from events.
- New operations (list only, names follow the one-vocabulary rule; **not** designed here): `get_org`, `setup_org`, `update_org`, `get_org_sign_in_methods`/`set_org_sign_in_methods`, `get_join_policy`/`set_join_policy`, `create_invite`, `list_invites`, `revoke_invite`, `accept_invite` (public), `get_onboarding` (per person), `dismiss_onboarding`, `get_setup_status` (public, for the setup screen).

**CLI**
- `hub-server init`: gains a non-interactive form and writes only bootstrap values; `serve` prints the setup URL and code.
- `hub login`: remembers the server (no `export HUB_SERVER`); `--server` printed in the web's copy command.
- `hub`: `hub onboarding` (or a line in `hub whoami`) showing the same checklist for terminal-first people (ADR-0024); `hub daemon --help` gets a short `--help` summary above the long text (docs change only).
- `hub invite create/list/revoke` for admins (owner-confirmed, like `hub users role`).

**Web** (Quiet design system; new `features/onboarding` and `features/admin`; views stay pure)
- `/setup` wizard, **Admin → Org** (name, sign-in, who may join), **Admin → People & invites**, Get-started checklist, the empty states above, the join page (invite link landing).
- Strings only via i18n; commands in the checklist come from the server (`onboarding` read model carries the hub URL and the client version), never hardcoded.

**Docs**: README "Join your team's hub" shrinks to "open the link and follow the checklist"; `deploy/README.md` gets the production path.

### 3.6 What stays out
- Billing, plans, multiple Orgs per server (domain model is multi-org *ready*, single org in practice).
- SSO other than Google (SAML/SCIM); the `LoginProvider` interface (ADR-0011) is where they go later.
- Connector setup (GitHub, Linear, Slack) in onboarding; only optional later checklist items, off by default (ADR-0009).
- Installing `hub` or the daemon *from the web*, or the web performing `hub login`/`hub daemon login` (ADR-0027: owner at the terminal).
- Running the daemon as a system service (launchd/systemd units); a possible follow-up.
- Tours, tooltips, product-analytics tracking of funnels (self-hosted, no telemetry unless the owner decides otherwise).
- A hosted offering or cloud signup.

### 3.7 Open decisions for the owner

1. **Where does sign-in configuration live?** (a) *Env only, as today*; web shows it read-only. (b) *Stored in the DB, encrypted with a master key from env; editable in the web.* (c) Both: env wins when set. **Recommendation: (c).** It keeps Kubernetes/`init` installs working, and gives admins the Linear/Slack-like web setup. Cost: a master key and an encrypted-settings store (ADR-0012 applies).
2. **Who may set up a fresh hub?** (a) First person to sign in becomes admin (today). (b) One-time setup code printed in the server log, entered at `/setup`. (c) Admin account created by `hub-server init`. **Recommendation: (b)**: closes the race where a stranger who finds the URL first becomes admin, and needs no email.
3. **Join policy.** Which first-class ways in? (a) Allow-list only (today, but editable in the web). (b) Allow-list + **invite links** (per link: expiry, role, single/multi use). (c) Also admin-approves-requests. **Recommendation: (b).** Invites cover people outside the domain without editing a list; skip approval queues until asked.
4. **Org name and branding.** Add an Org name (shown on login, in the sidebar and in the CLI `hub whoami`/`hub info`)? Logo? **Recommendation: name only now**, logo later. The GLOSSARY already has **Org**; it only lacks a name.
5. **Checklist scope and location.** (a) Web only. (b) Web + `hub onboarding` in the CLI. (c) Per-org admin checklist (invite, channel) as well as per-person. **Recommendation: (b) with admin items for admins only (c)**, because ADR-0024 makes the terminal a first-class surface and the person journey ends there.
6. **When does the checklist go away?** (a) When items 1–6 are done. (b) Also dismissable at any time. (c) Time-boxed (e.g. 14 days). **Recommendation: (a)+(b)**: no timer, no nagging.
7. **Seed content on a fresh hub.** (a) Nothing (today). (b) A `#general` channel and a welcome message from the system explaining the hub. (c) Also a sample thread. **Recommendation: (b)**: a hub must never be an empty sidebar (Slack, Linear pattern); keep it a normal, deletable channel, no hidden system magic.
8. **Does `hub-server init` survive?** (a) Keep as is. (b) Shrink to bootstrap + non-interactive, the web does the rest. (c) Remove. **Recommendation: (b).** It remains the Kubernetes/automation path, and the setup is no longer a wall of console steps.
9. **Does the person flow stay terminal-first for the runner?** (a) Yes: the web shows commands and detects completion. (b) Add a one-line installer that also runs `hub login`/`hub daemon login` (`curl … \| sh -s -- --hub <url>`). **Recommendation: (a) first, (b) as a follow-up**; (b) needs a careful look at ADR-0027 (the installer must not hold tokens) and checksum handling.
10. **Order of work if accepted.** Proposed slices (each usable end-to-end, ADR-0022): **S1** empty states + checklist (read-only, from events, no new server writes beyond the read model): the biggest win for the person journey at low risk; **S2** Org name + web-editable allow-list (ADR-0035; server, API and CLI built: #261, the web part S2c follows); **S3** invites + join page; **S4** `/setup` wizard + setup code + stored sign-in config. **Recommendation: this order.** Alternative: org first (S4 first) if the first external hosted installs are imminent (M5).

### 3.8 Risks and notes
- Stored Google secrets in the DB raise the security bar (ADR-0012); needs the master key story before S4.
- The invite link is a bearer secret: single-use or expiring, shown once, revocable; sign-in still goes through the provider.
- The "client detected" signal for checklist items 2–3 relies on the `Hub-Client-Version` header (ADR-0032); a person using only the web never ticks them, by design.
- All times in §1 are estimates; once S1 ships, measure the real "sign-in → first answer" time from events (the checklist data gives it for free).
