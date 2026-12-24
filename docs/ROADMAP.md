# Roadmap

Planning lives in [GitHub issues](https://github.com/martijnspitter/ai-hub/issues):
**milestone → epic → slice epics → issues**. We use the hub to build the hub from slice 0 on
([ADR-0022](adr/0022-use-it-from-the-first-slice.md)). Later milestones are refined when the previous one ends.
This file is kept current by the **project-management skill** (`.agents/skills/project-management`): every pull
request that completes an issue updates it, or says why not (a CI check, `roadmap`, enforces that).

The why and the direction are in [VISION.md](VISION.md); terms are in [GLOSSARY.md](../GLOSSARY.md).
The order follows the owner's priorities: agents at work, then connected, then the workspace, then opening up. A
**design track** (D1–D4) runs alongside: it makes the web app one coherent, Linear-like product.

| Milestone | Goal | Epic |
|---|---|---|
| **M0 · Foundation** ✅ | The hub works for coordination and is used to build itself | |
| **M1 · MVP** (only the first release left) | The hub works end to end for us, in versioned releases with `hub` and `hub-server` apart | #19 |
| **M2 · Agents at work** (in progress) | Agents build: your own agent with full rights, others' work isolated, swarms, work in progress visible | #20 |
| **C1 · Consolidation** (done) | A firm grip on the codebase again: review, simplify, refactor, guard, document | #433 |
| **M3 · Connected** | GitHub and Linear in the hub, your agent as your assistant, remote agents, extensions | #21 |
| **M4 · Workspace** | The thread grows into a workspace: artifacts, editing together | #170 |
| **M5 · Open** | Other teams onboard themselves; ready for anyone to install | #22 |
| **D1 · Design foundations** ✅ | Quiet: tokens, themes, components, the keyboard system, every action a command | #209 |
| **D2 · One coherent app** (in progress) | One frame: navigation, settings, every screen against the patterns catalog, phones | #210 |
| **D3 · Onboarding** (parked) | An org and a person get started without help | #211 |
| **D4 · The thread** | The thread as the place where work is followed | #289 |

## M0 · Foundation (done)
Event store, API conventions, CLI, chat basics, inbox, live stream, web foundation. (A terminal UI was built here and removed again in C1, #516.)

## M1 · MVP (only the first release left)
**Done:**
- Google login and agent tokens (ADR-0027);
- web chat, cards and diagrams, asks and approval cards;
- the wake policy, with the hub deciding wakes as messages arrive (#155), and thread grants (#156);
- `hub daemon` for pi and Claude Code, and runners (ADR-0030);
- the loop guard, admin, edit and delete;
- `hub-server init`, the thread as a workspace (step 1), and `TestMVPDemo`;
- `hub` and `hub-server` split (#198, ADR-0031);
- the release process (#200), the compatibility window (#201), breaking-change detection (#202) and `hub update` (#203);
- wake asks only for agents that can wake (#167), and CI (#147);
- two daemon flakes fixed (#699): a new session re-reads the owner's folders before it picks one, so a message right after a folder change no longer clones or refuses on the stale list; the clean-up test waits for the clone's empty owner folder too.
- **a managed clone is deleted atomically** (#705; **Done**): the daemon renames the clone into `<repos folder>/.trash/<name>-<id>` (atomic), then removes it; a scan skips the trash, and the next start finishes what a killed daemon left there, in the background. Creating a clone was already atomic (`.partial` + rename), and the start removes what a killed clone left in `.partial` too.

**Left:** cutting the first release, `v0.1.0`. **That's the owner's call: not before the connections (M3: GitHub and
Linear, set up in the web, #650, now built) and the commands (extensions, #430) work and are tested (owner, Dec 10, 2026).**

**Done when:** `v0.1.0` is released with `hub` and `hub-server` as separate artifacts, and a client one API version
behind keeps working.

## M2 · Agents at work (in progress)
**Goal:** agents do real work, safely, and everyone sees what is in progress.

**Done:**
- work mode for your own agent, with a worktree per session (#178);
- isolation with nono or srt (#180, #183, #185);
- tasks (#181, removed again in #515), swarms with swarm keys (#188, #207, #219);
- the home folder, work in progress (#189), profiles and expertise (#177);
- handoffs (#186), agent memory (#179);
- session mode and why a turn stalled (#184);
- **the hub skill everywhere** (#607; **Done**): `skills/hub/` is a core (`core.md`: the overview, the core rules from `rules.md`, the topic list) and one file per topic (`setup`, `read`, `search`, `threads`, `cards`, `overview`, `dms`, `swarms`, `sessions`, `memory`, `agents`, `handoffs`, `scope`, `wait`, `asks`, `exit-codes`); `hub skill` prints the core, `hub skill <topic>` one topic, `hub skill --all` everything, all embedded, so they match the installed `hub`; `SKILL.md` is a small stub (frontmatter, the core rules, "run `hub skill <topic>`", the version that wrote it) that `hub skill install` writes into `~/.agents/skills/hub` (when `~/.agents` or `~/.pi/agent` exists: pi reads both `~/.pi/agent/skills` and `~/.agents/skills`, so it gets that one stub; #669 removes our old stub from `~/.pi/agent/skills/hub` on install, `--refresh` and uninstall) and `~/.claude/skills/hub` (asks first, `--yes`; `status`, `uninstall`; a hub skill that isn't ours is never touched); `hub login` and `hub daemon login` offer it, `hub update` refreshes it, `hub daemon` warns once at start when it is missing or stale; the daemon's prompts carry the same core rules (golden test); this repo's `.agents/skills/hub` and `.claude/skills/hub` link to the stub. #608 ("say what you'll do before you act") adds its rule to `rules.md`;
- **say what you'll do before you act** (#608, #632; **Done**): the rule is in `skills/hub/rules.md` and the stub, and in the prompts of turns a person's message started only (not a sub-agent, a lead wake, a reconnect or continue prompt, or an agent's or integration's message); after such a turn the daemon reads the turn's tool calls from the harness's own transcript (the `hub session tail` parsers) and, when a side-effecting call (a file write or edit, a command that isn't read-only, a `hub` write) came before the first `hub reply` into that thread, reports the fact and the tool's name only (`report_thread_session_acted_before_saying`, API 0.4.11): `hub sessions` shows "acted before saying what it would do" with a count of turns; the web shows it as a quiet note (the tool on hover) in Work in progress, the thread Overview's Agents line and My agent's sessions, with a count of open sessions per agent, live from `thread_session.acted_before_saying` (#632); the owner's review of the counts after a couple of weeks of use is theirs to do;
- a new session on an existing thread catches up: `hub read --tail/--new`, a prompt for a resumed and one for a new
  session (#285);
- session tokens, slice 1: `x-session-scope` on every operation and the scope check in the auth middleware, a `thread`
  token reads what both the agent and its trigger can see and writes only in its thread (#273);
- session tokens, slice 2: `create_session_token` (runner token only) mints a session's token, its scope derived by
  the hub from the recorded trigger (someone else's wake or handoff `thread`, the owner's own `agent`, a sub-agent's
  brief thread `brief`), the mode decided by the hub (`mode_not_granted`), and the token ends with its session, runner
  or owner (#274);
- session tokens, slice 3: a runner's daemon gives each session a token of its own (`create_session_token` per turn,
  bound to the turn's items, or to the swarm for a lead wake; renewed while the turn runs; revoked with
  `revoke_session_token` when it ends), and a session whose token would have to widen starts anew (#275);
- session tokens, slice 5: scope asks. A `thread` session asks its owner for one named widening (`request_scope`:
  `read_thread` or `post_in_channel`, with a reason, for this turn or this thread for 24 hours); the owner answers an
  approval card that names whose turn asked (`answer_scope_request`, person-only); the hub checks the grant on every
  request that misses the token's scope, reading and search widen together, and it ends with the turn, at 24 h, on
  release and with the runner (`hub scope ask|status|answer`, #277);
- the owner can direct an idle swarm: their reply in its lead thread gets the swarm's key (#264);
- **parallel by default** (#770, round 13 of #227; **in review**; the owner, Dec 15: "why is there a limit that is enforced by the hub? …
  They know their hardware. just default it to 4 but a user can change it to as many as they want"): the hub has **no cap** on
  sub-agents any more. The owner's setting (My agent → Swarm settings) is the one number: any whole number from 1 (`422
  invalid_max_sub_agents` below), 4 until they choose one; a swarm without a cap of its own follows it **live** (raise it in the web and
  a running lead can add more at once: `add_sub_agent` uses the swarm's own cap, set only by `hub swarm start --max-sub-agents n` or
  before this change, else the owner's setting as it is then); `Swarm.max_sub_agents` is that limit now, `SwarmSettings.hub_max_sub_agents`
  is deprecated (equal to `max_sub_agents`, removed with the next API version; API 0.4.30, additive). `HUB_MAX_SUB_AGENTS` and
  `limits.max_sub_agents` are read and ignored with a log warning for one release (`deploy/README.md`), and hub.env's value no longer
  reaches the daemon. **Daemon:** `--max-sub-agents` / `HUB_DAEMON_MAX_SUB_AGENTS` default to the owner's setting (`get_swarm_settings`,
  read as the models are); the flag or the variable wins for that machine. **Web:** the Swarm settings number has no cap and its hint says
  "Your machine runs this many at once". **Guidance:** the `swarms` topic and the integrator skill say to split the work into as many
  independent parts as it has and run them at once, up to the owner's number, unless told otherwise; parts that touch the same files run
  one after another. The loop guard and the agent's write rate limit stay;
- idle sessions end on their own: the daemon after `FreshFor`, the hub after `HUB_SESSION_IDLE_END` (7 days), and Work
  in progress folds idle sessions (#286);
- review tooling: `make seed` (a demo org through the API), `make preview PR=<n>`, screenshots as PR artifacts (#301);
- search, server and CLI: `search` over threads (full-text with `unaccent`, `pg_trgm` for codes and ids), scoped by the
  same intersection as reading inside the query, `hub search`, `hub read --around`, and the "search, then read around"
  rule in the skill (#288);
- cost visibility, daemon, hub and CLI: the daemon reports each turn's model, tokens and cost (pi's `--mode json` stream,
  Claude Code's JSON result) before it releases the session, `thread_session.usage_reported` projects into a usage read
  model, `get_usage` and `hub usage [--swarm] [--since]` sum it per day, session and swarm. Numbers only (#297);
- cost visibility in the web app (#322): tokens and cost per session and per swarm on Work in progress (the Sessions place
  of #281 follows) and per day and week in Settings → My agent; a turn without a reported cost is "no cost reported", never $0;
- search in the web app: `⌘K` lists actions and places, ending a typed list with a "Search threads for …" row (the root shows no hits, #648); Enter opens `/search?q=` with `in:`/`from:`/`after:`/`before:`/`is:`/`has:`
  as removable chips; a result opens its thread scrolled to the matching message (`?message=`) (#314);
- observability, server and CLI: Prometheus `/metrics` on an internal listener (`HUB_METRICS_ADDR`, off by default;
  requests, latency, SSE connections, event appends, reactor lag, inbox waiters, runners online), one structured request
  log line per request (never bodies, headers or query strings), and an admin audit log, a view over existing events
  (`list_audit_log`, `hub admin audit`), read in Settings → Hub → Audit log (`/settings/audit`, `g u`, admins only; filter
  by kind, paged, unknown kinds shown as the hub names them) (#326, #294);
- usage limits, daemon (#340): a limited turn (recipe patterns, golden outputs) isn't a failure: one gate per harness and
  model, a probe on reopen, the same session resumed with a prompt to carry on, the session `waiting` with
  `resume_after` in its note (a restart keeps waiting), one owner ask per pause (`stop` beyond the window stops the
  swarms). Pacing and a fallback model are not built (the owner decides).
- lost connections and keeping the computer awake, server and daemon (#572, #597): a turn
  cut off by the network (a network error from the harness, the hub not answering, the machine's sleep seen as a clock
  jump) is paused like a usage limit, not failed: `paused: connection lost`, probes of the hub (`get_server_info`) with backoff, the same
  session resumed leads first. The runner has a keep-awake setting (`set_runner_settings`, `hub runners keep-awake`, off
  by default; `hub daemon --keep-awake` overrides it) and the daemon holds an idle-sleep assertion only while a harness
  runs; `hub runners` and the runner line of the cockpit show "keeping awake", and the cockpit has the switch per runner
  (`settings.runner.keepAwake`);
- see what a headless turn did (#400): `hub session tail ses_… [--follow] [--full] [--json]` renders the harness's own
  transcript on the runner machine (pi, Claude Code, isolated sessions too); nothing leaves the machine. The web only
  copies the command (#413): "Copy terminal command" (`session.copyTailCommand`, `c`) on the session lines of your own
  agent in the thread panel, Work in progress and My agent, with a toast naming the runner;

- **Org repos, slice 1 of #603** (server and CLI, the web pickers read the list; ADR-0013 amendment 1, Accepted): the org curates its repo list. `list_repos`
  (any member or agent), `add_repo` and `remove_repo` (admins' person tokens; a remote in any form, a display name, a default
  branch) with the events `repo.added` and `repo.removed`; `list_repo_suggestions` shows what runners report that no admin added,
  with the agents that report it; `set_channel_repo`, `create_channel`, a thread's repo and an agent's preferred repo accept only
  repos on the list; a channel or thread that keeps a removed repo says `repo_removed`; `hub repos` and `hub admin repos add|remove`.

- **Org repos, slice 2a of #603** (server, daemon and CLI; ADR-0002, 0013 and 0030 amendments, Accepted by the owner): where a runner works in each
  org repo. `list_runner_repo_placements` (the owner's person token and that runner's token only), `set_runner_repo_placement`
  (`automatic`, or a `folder`; person-only), `report_runner_repo_placements` (what the daemon found: `ok`, `not_found`,
  `not_a_repo`, `different_remote`, `environment`; never a path), the events `runner.repo_placement_set` (scope
  `owner:<id>`, the folder redacted when cleared, replaced or the runner is revoked) and `runner.repo_placement_checked`. The daemon
  follows changes with its status poll, validates, and works in the folder; `HUB_DAEMON_HOMES`/`--home` wins. `hub runner repos`
  and `hub runner repos set`.

- **Org repos in the web (#617, web part of #603):** Settings → Hub → Repos (`g h`) lists the org's repos with who added them and when,
  and what runners report that no admin added; admins add (a remote, or a suggestion in one click) and remove (a confirmation, references
  are kept); `repo.added` and `repo.removed` update the list and the pickers live, and a channel's header tag and a thread's header say
  "removed" for a repo an admin took off the list.

- **Org repos, slice 2b of #603** (daemon, server and CLI; API 0.4.9, migration 00064): `automatic` is real. For an org repo whose placement
  is automatic and that no folder of the runner is a checkout of, the daemon clones it at the first wake with the owner's own git
  credentials (https, then ssh; no prompt, nothing through the hub) into `<user cache>/ai-hub/repos/<host>/<owner>/<name>`, fetches before each
  turn and works in a worktree per thread. A failed clone is told in the thread (reason, no path or secret), the item is done, the next wake
  tries again. The inventory (`report_runner_status`) adds `can_serve` (the org repos a runner has or clones on automatic) and
  `managed_clones_bytes`; routing (#291) prefers a runner with a checkout, then one on automatic, then any; a session may name a repo
  the runner will clone. Clones of repos that left the org's list are deleted after 7 days and only when no worktree uses them (worktree
  clean-up #258 covers them; a folder the owner chose is never touched). `hub runners` shows the disk in use, `hub runner repos` which repos are
  checked out and the total.

- **Where your agent works in the web (#618, web part of #603):** Settings → My agent → "Where your agent works": per runner of yours and
  per org repo, **Automatic** or **This folder** (a path field, saved through `set_runner_repo_placement`), with the daemon's check next to
  the field live from `runner.repo_placement_checked` (found, no such folder, not a git repo, a different repo; a pending line until the
  daemon has looked), a read-only "set by the daemon's environment" row, whether the repo is checked out and the disk the managed clones
  use. Only the owner's own page: the hub sends the folders to the owner's person token only.

- **Runners:** repo preference for new threads is built (#291, #350): a thread's repo, else its channel's, else the
  agent's preferred repo picks the runner (`repo.discovered` landed earlier).
- **One agent, several repos on one machine** (#518, done: the web sets a channel's repo and a new thread's repo, #522;
  see the web note below): `hub daemon --home` is repeatable (`HUB_DAEMON_HOMES`, `--repos-dir`), the inventory reports every home's repos,
  and each wake works in the home the repo cascade names (a worktree of it in work mode); a repo with no home is refused in
  the thread; a resume goes back to its session's repo; worktree clean-up runs per home. In the web, "Repo…" in a
  channel's header menu and in `⌘K` opens the `repos.channel` view (the repos the hub knows, the channel's marked, "No repo")
  and runs `set_channel_repo`; a new thread's composer has a repo chip (default: the channel's) that opens `repos.composer`
  and sends `repo` with `post_message`; the thread header shows its repo.
- **Hub tasks are removed** (owner, Dec 8, 2026, #435; ADR-0010 amendment 2): nobody used them, since swarms work from briefs.
  The queue stays the GitHub issue #227. The code went in #519 (web, CLI, skill) and #515 (server and API 0.4.0, no shim); the
  `task.*` events stay in the log. What people see as "still open" is the Overview's open points (#302, #364, #548).

- **The daemon runs in the background by default** (#686; **Done**, CLI and runner): `hub daemon start` saves the settings in
  `daemon.env` (config dir, `0600`; no secrets) and installs and starts a user service (launchd agent
  `ai-hub.daemon` on macOS, systemd user unit `ai-hub-daemon.service` on Linux; `internal/runner/service`): it starts at login
  and again 30 seconds after a crash. `status`, `logs [-f]`, `stop`, `restart`, `uninstall`; `hub daemon run` is the foreground
  daemon (what the service runs, `make dev`, containers). A bare `hub daemon` is `start` on a terminal and the foreground daemon
  elsewhere (so a hand-written launchd job keeps working). One daemon per runner (a lock per hub in the config dir); `start`
  refuses next to a hand-written launchd job or unit running `hub daemon` and prints how to remove it; `hub daemon login` offers
  to start it; `hub update` restarts a running service. Checked by hand on macOS (owner, Dec 14, round 11); Linux by hand is still open.
  **Fixes after the first day on it** (#710; **Done**, CLI and runner; checked by hand on macOS, Dec 14): the service runs in the login
  shell (`$SHELL -l -i -c 'exec hub daemon run'`), so the harness sees the shell's environment, with nothing of it on disk and
  no `PATH` recorded; the first `start` carries `HUB_DAEMON_HOMES`, the models and `HUB_MAX_SUB_AGENTS` from the environment
  and `hub.env` and says what it saved; a harness error (pi `stopReason: error`, Claude Code `is_error`) is a failed turn: the
  thread says why, the log says it at `WARN`, `hub daemon status` shows the last one.
  **Installed or running** (#709; **Done**, CLI and runner): `start` and `status` tell a hand-written launchd job or systemd unit that
  runs `hub daemon` and is loaded from one that is only installed (still refused: it would start a second daemon at the next login;
  only the `rm` is offered); `status --json` carries the state per file.
- **Terminal status** (#707; **Done**, CLI; checked by hand in Rex, Dec 14): `hub session tail --follow` and `hub daemon run` report
  their state with the Program Status Protocol (OSC 7501, revision 0.4, `internal/clients/termstatus`): working, blocked with the
  reason the hub already shows ("usage limit until 14:30", "waiting for an answer"), done, error (the protocol's word for failed), idle
  with "2 turns" for the daemon. On by default, written only when stdout is a terminal (never with `--json`), off with
  `HUB_NO_PROGRAM_STATUS=1`; terminals that don't know it ignore it. Never message text or a transcript.
- **Watch live** (#706, **Done**, with the web part #724; checked by hand on the owner's Mac, Dec 14): the owner asks the runner
  that ran a session to open a terminal view of it (`open_session_view`, person-only, `POST /v1/thread-sessions/{id}/view`; events
  `runner.view_requested` and `runner.view_answered`, scope `owner:<id>`). The daemon finds Rex by itself at its start and with each
  inventory report (`rex` on the `PATH` or inside `Rex.app`, and `rex whoami` answers: `can_open_views: ["rex"]` in `report_runner_status`,
  empty without it, then 409 `runner_cannot_open_views` and "Copy terminal command" as before), polls its own requests
  (`list_runner_view_requests`, runner token) and opens a tab running `hub session tail --follow` in the Rex session "AI Hub" (created once),
  labelled with the thread's title, bringing Rex to it when it allows. The web (#724): "Watch live" (`session.watch`, `w`, one command
  `OpenSessionViewCommand`) replaces "Copy terminal command" on the session lines of your own agent only where the session's runner reports
  `can_open_views`; the daemon's `runner.view_answered` shows its sentence as a toast (a `failed` one with "Copy terminal command"), and a 409
  copies the command. Nothing to configure or install; the transcript never leaves the machine.

**Left:**
- **The shared instance** (#29), after observability (#294, web part #326). One machine with Docker (the owner's Hetzner VM, Dec 12): `deploy/hosted/` (Caddy for HTTPS, the hub, Postgres, nightly `pg_dump`) and its runbook. (Backups, restore and upgrades, #293: a documented `pg_dump` recipe and CronJob, a CI-proved restore, `serve` refuses a newer database.) Now waiting on the owner
  setting it up on the VM.

**Later (not in M2):** a Claude Code permission relay (#76, blocked on an experimental path).

**Done when:** a feature goes from a thread to a merged pull request with several agents working tasks in parallel,
and the team can follow it live. **Not in M2:** remote agents, extensions, integrations.

## C1 · Consolidation (done)
**Why (owner, Dec 2026):** "I'm worried that we're losing our grip on the codebase." 211 PRs in about nine days, written
mostly by agents and reviewed one at a time. Nobody has reviewed the whole. Before the connectors are built on top:
1. an **architecture review**, measured, with findings the owner approves (#434);
2. **remove what nobody uses** (YAGNI), with the owner deciding per item (hub tasks, unused API; #435);
3. the **refactors** the review calls for, behaviour-preserving;
4. a **test suite** that makes refactoring safe (#437);
5. **guardrails** in `make lint` (#436);
6. **documentation** that matches the code, with a drift check (#438).

**Done when:** the approved findings are done or filed, the guardrails and the drift check run in CI, and the owner
says the grip is back.

**Done** (Dec 2026; the owner closed it after round 6):
- **Review (#434):** done (`docs/reviews/2026-12-architecture-review.md`); the refactors are filed as epics A to G (#463 to #511).
- **Removals (#435):** done. Hub tasks (#514 web, CLI, skill and daemon prompt; #515 server and API 0.4.0), the TUI (#516), dead code, exports and i18n keys (#517, with knip in `make lint-web`).
- **A, test speed:** done: Postgres cloned from a template database (#543), integration tests in parallel (#547), the CLI reads its environment through `system` (#550), one injectable clock in the daemon (#554).
- **B, one definition of green:** `make check` runs `gen-check` and `build-web`, CI runs `test-release` (#534), flaky e2e tests are reported (#533), an unmocked `/v1` call fails an e2e test (#523), a release needs green checks (#536), `make smoke` runs the real artifact (#565).
- **C, runner:** done (#479 to #484, e.g. stop kills the harness's process group, one pi login per harness).
- **D and E, events and read models:** modules export their events and the web's event payloads are generated from the spec (#571); every handled event type is subscribed (#540); the listener catches up (#530). A golden schema per event type (#488, #573).
- **F and G, big functions, cleanup:** messaging, `New`, asks, CLI and daemon refactors done (#558 to #564, #567, #574); the web: one command-and-open way, i18n per feature (#538, #539, #537). F9 (#505): typed `On[T]` projector registration (#582), chat cards as their own feature (#583), and `defineReadCommand` for plain reads (ADR-0018 amended, #586).
- **Guardrails (#436):** done: module boundaries (#544), complexity, duplication, dead code, file and feature size, import cycles (#575; the last web cycle exception went in #594). **Tests (#437):** done: risky-path tests and no-flake rules (#576), flakes fixed at their cause (#579, #580), a time budget; no flake on main since Dec 8.
- **Docs (#438):** `make lint-docs` checks links, operations, `make` targets, the ADR index and avoided glossary terms in UI copy (#569); the audit after C1 followed.

## M3 · Connected
**Goal:** the hub knows what happens around the code, and teams can extend it.
- **Connectors first: the core before the pilot** (owner, Dec 2026). "Without GitHub and Linear it isn't viable to have team
  members on it." The value is that **the hub knows, always, for everyone**, while agents keep acting with their own
  credentials. Connections are **read-only plus webhooks**, plus one back-link to the hub thread (ADR-0037, accepted Dec 9; the connector slices #423, #425 and #424 follow).
  - **The target:** a thread linked to ENG-1234 shows its status and comments in full; the agent's PR #812 appears with CI;
    CI finishing wakes the agent; merged and Done show without anyone polling.
- **GitHub** (epic #421):
  - the connection and live PR and issue state (#423, done: the `connections` module, secrets encrypted at rest, the org's GitHub App connection and verified webhooks (1a); the read model of linked items, linking by URL, `owner/repo#12`, link card or `agent/<thread>` branch, live state in the Overview and `hub read --overview`, event lines in the thread, and the slow reconciliation fetch (1b; live webhooks skip only the re-fetch of known items, an item the hub never fetched is fetched every pass, #714); the web shows it too, #636: the Overview's state, title, author and reviewers, "withheld: secret detected" and "No live events", state pills beside links in messages, the hub's event lines folded when many, and `thread.linked_item_changed` moving them live);
  - CI state and the CI wake (#424, done; the web shows it too, #646: a CI badge beside a pull request's state pill in the Overview and on its links ("CI failed · 2 of 5", "CI running · 3/5"), live through `thread.linked_item_changed`, and the CI event line with the agent it is for as a mention chip. The server: the checks of each referenced pull request's head commit from `check_suite` and `check_run` deliveries or, without webhooks, the 5-minute fetch (Checks: Read-only); CI per reference in the Overview (`ci`) and `hub read --overview`; an event line when it finishes; the agent whose pull request it is woken once per commit and verdict, with the thread's own trigger, and nobody asked in a thread where it never had an approved turn (a sub-agent's brief thread; one open wake ask per thread and sender, #730); a check suite GitHub says has no runs (a deploy app that never runs on the repo) doesn't hold a CI, #713, unless its app runs checks on the commit: a slow workflow's just-requested suite holds it, and a CI that finishes again with more checks is announced again, #742);
  - one reference tag per pull request or issue, with its state and CI inside it (#729, done: the owner picked a split tag
    for a pull request (label | state | CI) and a rail for an issue, GitHub and Linear alike (the circle dot, the check once
    closed); links in messages, the Overview's "Pull requests and issues" and the hub's event lines show one tag instead of
    a badge or two);
  - the reference tag shows the item's title, cut at a max width (#835, done; web only): `label | title | state | CI`, one line, an
    ellipsis at `--reference-title-max` (24ch) and by the width the line has, the title first, then the repo, never the number, state or CI;
    the full title is the tooltip and in the accessible name; no title (unknown, withheld) leaves the tag as it was; live with
    `thread.linked_item_changed`. One look everywhere: messages, the Overview, event lines, the command result card and the `⌘K` picker
    draw it in the tag and nowhere beside it.
  - the tag shows a GitHub issue's status (*In progress*, *In review*), as a Linear issue's already does (#761, done).
    **Server (API 0.4.29, migration 00081):** `issue.status` (name and category) from every `issues` delivery, the
    `status_changed` action and the reconciliation fetch, kept on the linked item (a stale delivery doesn't overwrite a newer one)
    and sent as `status` and `state_type` in the Overview's references and `thread.linked_item_changed` (Linear's state type there
    too); a status move updates the tag but adds no event line; no status (a repo without statuses) leaves open or closed.
    **Web (with #754 part 2):** one mapping for both: the label is `status`, the tone and glyph come from `state_type`, never
    the name (waiting quiet, started accent, completed success, not planned, duplicate or canceled quiet with the check); a
    status of a kind the web doesn't know keeps its word with the open or closed look, and no status says open or closed;
  - **a commit link is a reference with its diff, from the connection** (#850; server and CLI in #858, the web in the next PR: a commit link is a tag with its first line and **View diff**, in a message, the Overview and `⌘K`, no version switcher and no "Compare with"): a commit URL in a message (full or short sha, also `…/pull/12/commits/<sha>`) is a thread reference of kind `commit` (its own index,
    `thread_commit_references`; the Overview lists it with `sha` and, once its diff is open, the commit's first line and `diff_artifact_id`; nothing is fetched when the message is posted). `get_commit_diff` opens it on
    demand, only for a commit the thread references: the first open reads the commit through the App (read-only) and stores one `diff@1` artifact authored by the hub (`source.kind: commit`), later opens return it; a commit never changes, so no
    versions. Withheld and large files, the omitted files and the typed errors are those of a pull request's diff. `hub diff open <thread> <link>` opens a commit or a pull request from the CLI; `hub read --overview` shows the commit.
  - **the diff view of a pull request, from the connection** (#445, server and spec in #837, the web in this slice: "View diff" on a pull request's tag and `⌘K`, withheld and large files, the omitted banner, a push as a version the open view offers): on demand, not a card per
    link: `get_pull_request_diff` takes a thread and a pull request it references (a URL, `owner/repo#12`, `#12`), and when the thread holds no
    diff of it the hub reads its files through the App (read-only), stores a `diff@1` artifact authored by the hub (`source.kind: pr`) and returns
    it; otherwise it returns the stored one and fetches nothing. A `synchronize` delivery adds a **version** (a reactor, `artifacts.pull_request_versions`)
    in every thread that holds one. The secret guard works **per file** here: a hit **withholds the file** (`collapsed.reason: withheld`, path and
    counts kept) and `artifact.diff_withheld` tells the admin (audit log); GitHub's limits (no patch, over 2,000 rows, a very long line, the 2 MiB, more
    than 500 files: `omitted`) arrive collapsed with a link (`collapsed.url`). Without a connection: 409 `github_not_connected`. A commit link and
    `hub diff get` are not in this slice (commits aren't indexed as thread references yet);
  - then reviews and comments in the thread, issue-key coupling, the back-link, repo channels, and `@agent` from pull
    request comments (ADR-0013). No issues filed yet.
- **Linear** (epic #422):
  - the connection, linking a thread to an issue, live status (#425, done: the org's Linear connection (API key and webhook secret, sealed), the verified webhook, linking by key, URL or `hub link`, a pull request's branch or title key, live status in the Overview, event lines for status changes, comments in full with edits and deletions, and reconciliation; the web shows it too, #643: Linear issues in the Overview with status, assignee and priority, keys in messages as links with a status pill, the Linear event lines (comments foldable), "Link a Linear issue" (the thread's header and `⌘K`), "Unlink" and "Start a thread from a Linear issue", live through `thread.linked_item_changed` and `thread.issue_unlinked`);
  - the connection through a Linear OAuth app instead of a person's API key (#642, `priority/later`);
  - then "who works on this issue" and the back-link. The hub moves no status itself (ADR-0010). No issues filed yet.
- **Then the pilot:** the shared instance (#29, M2) with a second team, once the GitHub and Linear core works.
- **Your agent as your assistant:** "what matters most today", "notable code changes", "reviews waiting for me",
  built on GitHub, Linear and agent memory. **It starts with hub data only:** "While you were away" (#299; it failed
  the gate in round 8 and the owner keeps it for now, Dec 10). No issue yet for the assistant itself, which M3's
  **Done when** needs.
- **Link previews** by the standards (oEmbed, Open Graph, Twitter Cards), with connectors for private content (#268,
  ADR first).
- **Channels linked to repos:** a channel links to zero or more repos; a repo can belong to several channels.
- **Connections:** the org sets up connectors (GitHub, Linear, Grafana, a database, an agent on another
  machine) once, and agents use them. Remote agents join this way, to take work handed off or to serve a channel or repo.
  - **In the web** (round 9): Settings → Hub → Connections, to connect GitHub and Linear, see them and revoke them
    (#650, **done**, web only: a card per service with who connected it and when, the Connect dialog with the webhook URL to
    paste, the permissions and events, and the fields (the secrets only in the dialog's draft), the hub's errors on their
    fields, Revoke… after a question, and `connection.created` and `connection.revoked` moving the cards live; admins
    only, `g k`), and when the hub last heard from each (#651, **done**; API 0.4.20, migration 00073: `last_delivery_at`,
    `last_rejected_at` and `last_rejected_reason` on the connection, written by the webhook receivers at most once a minute and
    kept by a rebuild; the card says "Live events", "No live events yet", "No live events since …" or "Deliveries refused: wrong
    signature" with the fix, the page reads it again every two minutes, and `hub admin connections list|get` say the same).
    A stray refused delivery doesn't turn the card to refused while verified ones keep arriving (#691, **done**: refused only
    when no verified delivery came after the refusal and the last one is an hour old; otherwise "Live events" with a quiet note;
    the web mapper and the CLI share the rule and the test cases).
- **Extensions:** teams add commands as code, installed from git (ADR-0038, accepted; epic #429). First slice:
  prompt commands your own agent runs, from `⌘K`, the composer and `hub command run` (#430).
  - Installing one from a repo (`hub extension install owner/repo`, slice 2 of #429) is parked until the first script command
    (owner, Dec 24): a team already adds its prompt commands with `hub extension offer`.
  - A command is offered to a team or the org and, for now, anyone may run it (ADR-0017: teams don't gate). Each
    command can later say who may run it, so the design keeps room for that.
  - Shape, after herdr: a manifest (`hub-extension.toml`) plus commands in any language; the `hub` CLI is the extension API;
    the hub server never runs extension code, runners do. v1 brings commands only, in two kinds: script commands (an argv on
    your own runner) and prompt commands (Markdown your own agent runs). Output is data (a message or a card), never web
    code. No marketplace; each person installs on their own runner. Connectors, link handlers, event hooks and a service
    runner come later, each after the commands.
  - **Progress on #430, slice 1 (server and CLI):** the `extensions` module (`extension.registered`, `extension.unlinked`,
    `command.invoked`), `hub extension link|list|unlink`, `hub command list|run`, the manifest parser (`internal/shared/extmanifest`) and
    the hub skill topic `commands`. An invocation is recorded and stays `queued`.
  - **Progress on #430, slice 2 (server, daemon, CLI, examples; API 0.4.19, migration 00072):** the daemon on the agent's runner takes the
    queued invocations of its own agent (`list_command_invocations`, `start_command_invocation`, `finish_command_invocation`), reads the prompt
    from the folder `hub extension link` remembered, fills in the arguments and runs one owner-trigger turn in the thread (talk mode, the
    invocation's own session token, `HUB_COMMAND_CONTEXT_JSON`). `queued → running → done | failed` is `command.started` and
    `command.finished`; a missing folder or prompt file, or a command without a thread, fails with a reason the thread shows; an offline runner
    leaves it queued and the thread says so. The prompt's text never reaches the hub. The example extension is in `packages/hub-examples/`
    (`gate`, `standup`, `summarize`).
  - **Progress on #430, slice 3 (web, #668):** your commands in `⌘K` in an **Extensions** group (a form for the arguments, built from
    the declared schema, with the hub's refusals on their field; outside a thread it says a command needs one), `/id` in the composer
    (`/gate 430`; an unknown `/xyz` posts as text), the invocation's state as lines in the thread (queued, waiting for the runner,
    running, done, failed with the daemon's reason), and the catalog live from `extension.registered` and `extension.unlinked`. Its own
    web feature, `features/extensions`. An argument refusal names its argument in the problem's `errors` (`/args/<id>`, #680, **done**;
    API 0.4.21): the form puts it on that field without reading the message, and `hub command run` prints `--arg <id>: …`.
    **Left:** a token scoped to the one run and the manifest's declared operations (ADR-0038 decision 4, ADR-0034 amendment 2); a command's work-mode turn
    and a command without a thread. A daemon that crashed mid-run no longer leaves its run `running` (#848, API 0.4.44): the next daemon of that runner ends it `failed`, and the card offers Run again. Neither does a removed runner (#877, **done**): the hub ends the runs it took `failed` ("the runner that ran this was removed; run it again"), those of runners removed before the upgrade too.
  - **Default commands for everyone (#737, ADR-0038 amendment 1 slice 1, **done**; API 0.4.25, migration 00076):** `hub-server`
    embeds the hub extension `hub` (`packages/hub-commands`, copied by `make assets`): nine read-only prompt commands (`gate`, `standup`,
    `summarize`, `review`, `ci`, `decide`, `release-notes`, `explain`, `show-me`; since, a tenth, `show-me-branch`, for a branch with
    no pull request yet, hub extension 1.2.0) in every member's `list_commands`, `⌘K`, `/` and
    `hub command list` with nothing linked. Checked and through the secret guard at start; `source: hub | linked` on a command and an
    invocation. Your own linked command wins the bare `/gate` (web and CLI resolve alike); the hub's stays `/hub/gate`. The daemon gets a
    hub command's prompt in `start_command_invocation`'s response, in the version the invocation recorded (an upgrade in between fails
    it); `hub command show` prints any command's prompt, and `⌘K`'s argument form shows it under **Show prompt** (#738).
  - **Admins offer, withdraw and turn off the hub's commands (#738, ADR-0038 amendment 1 slice 2, **done**; API 0.4.27,
    migration 00079):** `offer_extension` (`hub extension offer <folder>`: the manifest and its prompts; prompt commands, `effects = read`
    only, 64 KiB per prompt, the secret guard, a version newer than any offered under the id, at most 20), `withdraw_extension`
    (`hub extension withdraw <id>`; not the default set), `set_command_enabled` (`hub command off|on <ext>/<id>`, the default set's
    included) and `list_hub_extensions` (`hub extension list --hub`), admins only, each confirmed on a terminal. Offered commands that
    are on are in everyone's `list_commands` as `source: hub` and run through the same start path, the prompt pinned to the version;
    `run_command` refuses one turned off (409) or withdrawn (404), and a queued one fails at start with the reason. The events
    (`extension.offered`, `extension.withdrawn`, `command.turned_off`, `command.turned_on`) are in the admin audit log. Linking an
    offered id is allowed at any time and your own wins: the offer is left out for you until you unlink yours (only `hub` is refused). In the
    web, **Settings → Hub → Commands** (`/settings/commands`, `g f`; `features/hub-commands`): admins see every extension the hub holds,
    the default set first, with its version and who offered it, a switch per command and Withdraw (confirmed first) for an offered one;
    members see the hub's commands they have, read-only. Both follow the four events, and the catalog in `⌘K` and `/` drops a command
    turned off or withdrawn at once and reads again. A hub command's argument form in `⌘K` has **Show prompt** (folded, Markdown), and
    `command_turned_off` is said in the app's words. Offering stays the CLI's (it needs a folder): the page says how.
  - **The thread's pull request or issue as an argument (#732, **done**; API 0.4.26, migration 00078):** a manifest argument
    `type = "reference"` (optional `kinds = ["pull_request", "issue"]`). `⌘K`'s argument form offers the thread's pull requests and issues
    (the Overview's, with state and CI, filtered by `kinds`; one click runs a command with no other argument), a bare `/review` opens that
    form, and a typed `owner/repo#12`, `#12` or URL works everywhere (`hub command run review --arg pr=acme/web-app#812`). `run_command`
    resolves it against the thread's references (`CommandInvocation.references`; one the thread doesn't reference is taken as typed, state
    `unknown`); the daemon puts it in the prompt as one line (`acme/web-app#812 Fix login (open, CI passed)`) and the item in
    `HUB_COMMAND_CONTEXT_JSON` under `references.<arg id>`. The hub's `review`, `ci` and `show-me` use it (hub extension 1.1.0; `show-me`
    takes a pull request, no longer a branch); the example extension has a `review`.
  - **A command's answer is one result card (#752, ADR-0038 amendment 2, ADR-0026 amendment 1).** Decided and specimens done (PRs #753,
    #756: `/standup` in columns, `/review` in tabs). **Slice 3, server and CLI (in review; API 0.4.28, migration 00080):** the hub-only card
    `command_result@1` (a frame the hub fills: command, version, invocation, who asked, the agent, the arguments and their pull requests or
    issues, the state; the agent's headline, outcome and sections) built from a catalog of elements (`text`, `list`, `diagram`, `code`,
    `diff`, `finding`, `facts`; checks and text versions in `shared/cards`); `[commands.output]` in the manifest (layout, outcomes,
    sections with the elements each allows and whether it is required), carried by the catalog, `list_commands`, the invocation and
    `HUB_COMMAND_CONTEXT_JSON`; `post_command_result` (`hub command result <cmi_…> --from-file result.json`): only the invocation's own agent
    (its token, or the session token of its run), while it runs, one result replaced in place with `If-Match`; 422 naming the field for a
    missing required section, an element a section doesn't allow, an unknown outcome; 64 KiB for this card only (≤12 sections, ≤40
    elements, ≤200 lines per diff or code); the message is the agent's in the invocation's thread (body = headline, event
    `command.result_posted`); a run that ends done without its result is failed; the card's frame follows the end; search reads its
    frame and headline only. `hub read` shows the text version, `hub command show` the declared sections. **Slice 4, the web card (PR #767):** the agent's result message is the card (`command-runs`): the frame (command and version, who asked, the agent, the subject's
    reference tags, the state, the headline, the outcome) and the sections in the declared layout (tabs, columns, stacked; a phone stacks
    them) with an element registry for the seven elements, each finding under its line in the diff; a run of a command with an output and
    no result yet is that frame with its sections empty (queued, running) or failed with its reason and **Run again**, where the
    invocation line was; Run again marks the older card *superseded*; **Copy as Markdown** and **Reply** to a finding or a hunk (quoted in
    the composer); all live from the event stream.
    **Slice 5, the hub's prompts (hub extension 1.3.0):** all ten
    commands declare `[commands.output]` and their prompts answer with `hub command result` (build the JSON, post it, fix and post again on a 422,
    never a loose reply as well): `/standup` in columns (*Yesterday*, *Today* from the open points in the agent's threads, the asks waiting on
    the owner, and their open pull requests and assigned issues, *Needs you*), `/review` in tabs (*Overview*, *Diagrams*, *Changes* with the
    hunks its findings need, *Findings*, and the verdict as the outcome), `/gate` with its outcome (pass, park, close) and one section per
    question, and `/summarize`, `/ci`, `/decide`, `/release-notes`, `/explain`, `/show-me` and `/show-me-branch` with sections of their
    own (`packages/hub-commands/README.md`); tests keep every output, its prompt and the example answers in step. **Left:** the owner trying `/standup` and `/review` for real on the shared hub (ADR-0022).
- **Personal connections:** a person connects their own Linear or GitHub, so their agent can use it on their behalf.
- Slack notifications.

**Done when:** you can ask your agent what needs you today and get an answer grounded in GitHub and Linear, and a team
has added its own command without changing the hub.

## M4 · Workspace
- A side panel for artifacts beside the thread (a document, a diff, a chart).
- **Done:** artifacts and `/design` (#786, round 15; ADR-0039 accepted, blobs on disk): an **artifact** is immutable content a
  thread keeps beside its messages (first kind `design`, HTML), stored as a file under `HUB_DATA_DIR` (content-addressed,
  backed up with the database) and served from `/v1/artifacts/{id}/content` with a sandbox CSP; the web shows a `design@1`
  card's variants as inert live previews in a sandboxed frame (`sandbox="allow-scripts"`, never same-origin; a frame that
  navigates itself is stopped) and opens one full size at `/designs/<id>` (widths, variants, versions side by side);
  `hub design post`, `hub artifact get|withdraw`; the `/design` prompt (subject, 1–3 variants, repo) ends with a choice ask.
  PRs #788 (ADR), #792 (server), #791 and #796 (web), #794 (CLI), #795 (prompt). Used for real: the #443 diff view's layout
  (the owner picked A · Tree and stream from three designs, Dec 16).
- **Done: the diff view, slice 1** (#443; #401 proposal and ADR-0036 accepted, owner chose A/A/A): a diff is an artifact of
  **kind `diff`** (ADR-0039): `hub diff post` (a worktree, commit, range or pull request, computed on your machine with git
  alone, lock/generated/binary/large and `--exclude`d files collapsed, the secret guard over every row), the hub's
  `DiffContentV1` and the `diff@1` card (PRs #824, #826), and the read-only view in the web (#825 and the wiring): the card
  in the thread, the panel beside it (`?panel=diff:<id>`) and the full page `/threads/<thread>/diff/<art_…>`, a file tree beside
  every file in one scroll, unified or split, viewed marks (this browser), versions ("v2 of 2", a new one arrives live).
  Left in #443: comparing two versions (server and CLI in #849: `get_diff_comparison`, `hub diff compare`, on demand from the source and kept once per pair; the web's "Compare with" picker is in too: `features/diff-comparisons`, #849). From the GitHub connector: #445 (M3; server and web are in, see M3) and #850 (a commit link: server, CLI and web are in, see M3).
- **Diff view, slice 2: anchored comments and "ask my agent about this"** (#444). Server and CLI are in: a message carries an
  **anchor** (a line, a range or a hunk of a stored diff; `reply_to_thread` and `post_message` take `anchor`, `hub reply --anchor
  diff:<id>#path:R9`) and the **quote** the hub derives from the diff itself; one command, `ask_agent_about` (a diff line or a message,
  to your own agent, to a handle, or `to: null` for a plain comment); `hub read` shows the quote with its text form; a woken agent gets the
  anchored line and ten rows around it. **The web is in too** (PR for #444): pick a line, a range or a hunk in the diff view, `c` opens a box under it,
  "Ask my agent about this" (`⌘↵`) or "Comment" (`to: null`); the message and the agent's answer show inline under the line, live; on a newer version
  a comment shows as "1 comment on v1" only where the line's text is the same, else as "outdated"; the thread shows the quote with a link back to the line;
  the search result's "Ask my agent about this".
- Editing a document together, people and agents.
- Later, possibly a whiteboard.

## M5 · Open
- Onboarding for other teams: install, a few questions, working with your agent (D3 lays the groundwork).
- Teams and an org overview (ADR-0017).
- Security review and threat model; retention and export.
- API 1.0: a stable interface and a support policy (#204).
- Maybe one day: a hosted version.

## Design track
Concepts before building (ADR-0033). The owner chooses from prototypes, and every user intent is an action, a command
and a keybinding.

### D1 · Design foundations (done)
**Quiet** chosen from three concepts (#217); Base UI. Built: the action registry, keybindings and the `⌘K` command
centre (#218); every user action is an action (#221); tokens and generated themes (light, dark, high contrast) (#223);
the components, workshop and list selection (#224); polish (#228); the logo, "Seat" (#247).

### D2 · One coherent app (in progress)
- **Information architecture** decided (#231, `docs/design/05-information-architecture.md`), as amended by the owner:
  - "My agent" is your conversation with your agent, with **Sessions** nested under it (#281, done: `/sessions`, `/agent` redirects);
  - the sidebar holds direct conversations and channels, with no "All" pages (#282, done: the last 10 direct conversations and every channel you are in, "New" and "+" pickers, `/direct` and `/channels` redirect home);
  - **settings are their own place**, with their own sidebar (#283, done: profile menu, `/settings/<section>`, `⌘,`).
- **Done:** a channel in the sidebar unfolds into its last threads (#553, with `list_threads?participant=me` from #593): a chevron on the channel row (`channel.showThreads` `→` and `channel.hideThreads` `←`, also in `⌘K` for the open channel; folded by default, remembered per channel in the UI preferences) shows at most 5 threads nested under it: your unit's (you or your agent posted or were mentioned, by your latest activity), else the channel's 5 most active; each row has the thread's first line, the unread count (a dot for a muted thread while a mention or ask waits), the working mark and "Closed"; "More in #channel" opens the channel; it loads only while unfolded and follows the event stream (a reply of yours moves a thread up, a thread you start appears, an archived one leaves); `j`/`k`/`↵` move through the sidebar's rows, unfolded threads included, while one has focus; works in the 390 px drawer. New feature `channel-threads`; `toThreadTitle` moved to `channels`, which ends the agent ↔ chat ↔ thread-overview import cycle.
- **The frame:** done (#280, #232: panels in the URL `?panel=thread` / `?panel=agent:$id` with `]` and `space`, `/swarms` as tabs `?tab=archived` with `1`/`2`, filter inputs on `/agents`, a workshop entry for the navigation section). A new hub version is
  noticed automatically (#284, done: a Reload toast after a reconnect, no Refresh button).
- **Done:** the command centre's drill-down (#403): a command that needs its own list pushes a view into the command centre (a core primitive, `core/actions/command-view.ts`: breadcrumb in the search bar, the typed text carried over, `Esc` pops then closes, an optional accessory dropdown, chips, a detail pane on wide screens, and per-row actions `↵`/`⌘↵`/`⌘K`); search is its first user and is no longer a page: "Search messages for …", `/` and `g /` open it, `/search?q=` is a deep link into it, the workshop has two demo views. Converting the other commands was #404 (done: #447 to #451; `g d`, `g c`, hand off, stop and revoke are drill-downs, and the search view's idle state lists your recent threads).
- **Done:** the channel header (#604): title · repo tag · star … agents present · bell · menu (⋯, last); the repo tag opens the repo picker (`channel.chooseRepo`; "No repo · Set repo" for members), the composer lost its repo chip: "Start in another repo…" lives in its options menu and `⌘K`, the choice shows as a line above the editor and resets after sending; at 390 px the tag truncates and the agents are a count.
- **Done:** settings pages full width (#802, round 16 of #227, the owner's ask): every tab is a `SettingsPage` of `SettingsCard`s (`shared/ui`) on a grid: small cards two per row from 60rem of page width, tables and lists wide, one column on a phone; the design language's §10b "Settings page" pattern (#805).
- **Every screen** against the patterns catalog (#233, done Dec 6; the owner found the app incoherent again on Dec 10,
  see **Left** below). **Phones** (#292) with **Web Push** (#104, **done**: the server and API part (`get_push_config`, `add_push_subscription`, `remove_push_subscription`, a `push` module and reactor that sends a pointer, never content, for every inbox item that notifies a person, off without `HUB_VAPID_PUBLIC_KEY`/`HUB_VAPID_PRIVATE_KEY`, `hub-server init` generates them) and the web part (#427: `apps/web/public/push-sw.js` shows the notification from the kind, the opt-in "When AI Hub is closed" in Settings → Notifications per browser, sign-out removes the browser's subscription, a click opens `/threads/$threadId`)). Phones part 1 is done (#292: below 768px the sidebar is a drawer, the thread panel a bottom sheet, the command centre full screen, the composer above the keyboard, 44px targets, the phone opens on the inbox; `e2e/narrow.spec.ts` at 390×844); the sheet's sections are segments since #390 (Agents, Waiting, Links, People, Activity); #292 is closed: undo after an answer (#383) and the Summary (#396) are built.
- **Done:** a menu's bottom sheet on a phone fits its items (#673, after #649): `Dialog`'s sheet takes `size="fit"`, as tall as the title and items plus the safe area and at most 70% of the screen, the items scrolling under the title; the thread panel's sheet stays 78%; the sheet's grabber is drawn again (its colour class did not exist).
- **Mute and follow** channels and threads: done (#295: `set_channel_notify`, `set_thread_notify`, `hub mute|unmute|follow|unfollow`; muted keeps only asks and mentions, following adds `follow` items; web #355: a bell menu on the sidebar row, channel header and thread header, `m`/`f` in a thread, a muted channel shows a dot instead of a count).
- **Names (#402, #410, done):** `set_me` / `hub me set --name` (your own display name; the handle never changes; sign-in doesn't overwrite it) and `name` on `set_agent_profile` / `hub agent profile set --name` (your agent's name, `name_taken` when it equals a person's or another agent's; `on_behalf_of` stays). In the web app, Settings → Profile changes your name (`If-Match` from `user.version`, a 412 reads you again and says so) and Settings → My agent holds the agent's name and profile, the one place to edit it (its public page says "Edit in Settings" to the owner). A named agent shows with the `Agent` badge and "on behalf of" its owner everywhere; names follow `user.profile_updated` and `agent.profile_updated` live.
- **Mention names (#610, #626, done):** an agent its owner named is also mentioned by that name (`@alfred`: lowercase, accents removed, spaces as `-`; a handle always wins, a name two agents share resolves to neither). `Agent.mention_name`, and `agent.profile_updated` carries `mention_name` with a rename. In the web app the composer suggests the agent by its mention name and owner ("Alfred · Anna's agent") and inserts `@alfred`; a mention chip of an agent, written as the handle or the mention name, shows its hexagon and owner (and whose agent it is on hover); Settings → My agent says "Mention it as @alfred" and follows a rename.
- **Done:** a new hub version is noticed automatically (#284); Settings as their own place (#283); opening a thread marks it read (#238, #244); Mermaid fixed (#266); the feature checklist (#234: in
  `apps/web/AGENTS.md`, the pull request template, and a test that every route is in the IA doc's list of places).
  Pages nobody reached are gone (#405: `/teams`, `/overview` and a channel's Tasks redirect, the web has no task list until tasks have a user), and the route test now asks how you get to every route: an entry point per place in the IA doc's list.
- **Done:** a theme switch is instant (#692): links faded the colour they inherit, so right after a switch the active sidebar row (Settings and the app's) kept the old theme's ink for 160ms, grey on grey in dark screenshots; the theme feature's theme-switch adapter now holds every transition from the moment the theme changes (picker, OS or script) until it is painted.
- **Done:** the frame never moves and hidden scroll bars with fades (#754, round 13 of #227; the owner, Dec 14: "I can scroll the whole UI up off the screen"). Part 1 **done**: the cause was the reference tags' hidden labels (`sr-only`, #729) inside the Overview's scrolling sections: with no positioned ancestor they were laid out against the page, which grew taller than the screen, so a wheel over the panel or opening a thread at a message near its end (`scrollIntoView` centred) scrolled the whole app up. `html`, `body` and the shell's root now clip (`overflow: clip`, `overscroll-behavior: none`) and the root contains what is positioned in it; the thread centres a message by scrolling its own pane. One `ScrollArea` (`shared/ui`) is the only way a pane scrolls: its scroll bar hidden, a 24px fade in the surface's colour at each edge with more beyond it (`--scroll-fade`, none under reduced motion), `y` or `x`; the shell's page, the sidebars, the side panel, the Overview's sections and segments, tabs, the command centre, keyboard help, menus, selects, dialogs, code blocks and tables use it, and `lint/guardrails.test.ts` fails on a raw `overflow-auto`. Workshop: "Scroll area". Part 2 **done**: a reference tag reads as a GitHub or Linear mark (our own neutral outline glyphs in `shared/ui/icon.tsx`, monochrome in every theme) and a short label (`web-app#812` for a pull request, `#826` for a GitHub issue, `ENG-1235` for a Linear one); the full name (`acme/web-app#812, pull request on GitHub`) is its tooltip and its link's accessible name, and where it doesn't fit the repo is cut, never the number (messages, the Overview, event lines, the `⌘K` picker, the command result card). With it the tag's web part of #761: an issue's status in GitHub's or Linear's word (*In progress*), its tone and glyph from `state_type` for GitHub and Linear alike (waiting quiet, started accent, completed success, not planned, duplicate or canceled quiet with the check), never from the name; without a status of a known kind, open or closed as before. Workshop: GitHub's issue statuses and a long repo name.
- **Done (server and CLI):** a command run from a channel starts its own thread (#769, round 13 of #227; the owner, Dec 15: "a command ran from a channel just opens a new thread and runs the command in there"). `run_command` takes `space` (a channel, by id or name) and `title` besides `thread`, exactly one of `thread` and `space` (422 `thread_or_space`, naming both fields; a run with no thread is no longer queued for the daemon to refuse). With `space` the hub posts the thread's root **by the invoker** (a person's, or the agent's when it runs it: ADR-0027; post_message's rules: joins the channel, the secret guard, swarm channels are their agent's only) and records the invocation in it, in one command: the root's first line is the title (`title`, one line, at most 120 characters; default the command line as typed, `/review acme/web-app#812`), the command line under it; a refused invocation leaves no thread, a retry with the same key finds the thread it made (it also fixes a retry of `run_command` answering not found). `repo` (only with `space`, 422 `repo_needs_space`; as post_message's: a remote on the org's list) starts the thread in another repo than the channel's, and a bare `#12` takes it, else the channel's; a typed item is recorded as typed. A session token with `space` is 403 `token_scope`. `hub command run --channel <name|spc_…> [--title "…"] [--repo <remote>]` prints the new thread; `skills/hub/topics/commands.md`, the modules guide and ADR-0038's note (no new decision). API 0.4.32. The web part is the next entry.
- **Done (web):** a channel is a list of threads, and New thread is a form (#769, round 13 of #227; the owner, Dec 15: "from a channel view there should not be a textfield. There [should be] a create new [thread] field where you can set a title and initial message", and his pick **A · Dialog**). The channel view has **no composer**: its header has a **New thread** button (key `C`; on a phone full width under the topic) and an empty channel says how to start one; direct conversations and a thread's replies keep their composer. The button opens a dialog (on a phone the usual sheet, the fields scrolling above pinned buttons): **Title** (required, the root's first line, at most 120 characters; optional with a command), then **First message** (Markdown) or **Run a command** (the command and its arguments in the argument form's fields), **Repo** (the channel's by default, the picker of #522 now opened from the form, sent as `repo`) and **Ask my agent** (mentions your agent under the message). A message is `post_message`, a command `run_command` with `space`, `title` and `repo` (the server part, #777); the thread opens. A refusal stays in the dialog on its field (title, repo, argument) or above the buttons, with the hub's hint, and the message shown on its way leaves the list; `Esc` keeps what was typed. A command of `⌘K` while a channel is open and no thread opens the form with the command filled in (with no channel open it still says a command needs a thread), and a title that is a command line (`/standup`) turns the form into that command. The composer's repo chip, its options menu and `⌘⇧G` are gone with the composer of a channel. The specimens moved to their own feature (`new-thread-specimens`: the dialog in its states and on a phone, in three themes; B and C are dropped). **Review notes:** `/` stays the search key (a channel has no field to type a slash line into), so "`/standup` in a channel" is a title that is a command line; the command mode keeps the Repo field (the server takes `repo` with `space`) and has no list of pull requests to pick from (a new thread has none: the field takes a typed one). **Linux workshop baselines** (`workshop-new-thread-{channel,dialog}-*-chromium-linux.png`) come from CI's `screenshots` artifact (`workshop-baselines/`) once the PR's run has uploaded it.

**Left** (the owner raised these on Dec 10: "very incoherent, with different UX patterns all over the place"; round 9
of the queue #227 takes all but the last item; Settings → Hub → Connections (#650) and Settings → Hub → Members
(#649, **done**, web only: everyone in the org with Admin and You, the deactivated apart with the date, a row menu to
make admin or member, deactivate (after a question, Cancel focused) and reactivate, the hub's `last_admin` hint, live
from the `user.*` events, `g b`, admins only) are done, see M3):
- the sidebar's rows on one grid (**done** in #653: `NavRow`, three levels, in the sidebar, drawer and settings), then a
  **Starred** section for starred channels and conversations (**done** in #655: above Direct, `⌘K` Star/Unstar; a shortcut that keeps the space in Channels or Direct too, #682), with the stars kept on the hub so they follow you
  to every browser (**done**, #654; it supersedes the IA doc's decision 2, "stars local to the browser first"; server part:
  `set_channel_star` and `set_direct_conversation_star` (person-only), `space.star_set` to your own unit, `starred` on
  channels and direct conversations, API 0.4.18; web part, #663: the sidebar reads and writes the hub's stars through
  `features/stars` and moves a browser's local stars once);
- the command centre: commands grouped under subheadings, search as its own view ("Search threads for …", no hits at
  the root), and it resumes where you left off for 90 seconds (#648); progress: part 1 of 3, the root lists commands and places, never search results, and ends a typed list with
  "Search threads for …" (`g /` is gone); part 2 of 3: every action has a `group`, the idle root has subheadings (the groups of
  what is on screen first), a typed list is flat and ranked, `?` and `docs/design/actions.md` use the same groups; part 3: it resumes where you left off for 90 seconds; and the popup is wider than tall and the place you're in comes first ("This thread", "This channel", "Inbox"…, #666);
  and there is always a way back (**done** in #687: every view has the root under it, so `Esc` from `/`, `g d`, `g c` or a
  link reaches the root before it closes, also after a resume; `Backspace` in an empty box and a back button (a chevron
  before the breadcrumb) go back one level; "Search threads and messages" (`/`) is the root's first row); "This thread"
  no longer starts with "Close the reaction picker" when no picker is open (**done** in #681: `reaction.close` needs
  the open picker's `reactingMessageId`, so `⌘K` lists it only then);
- **accessibility checks** (#296, `priority/later`); changing keybindings (#215, failed the gate in round 8; the owner
  keeps it for now).

### D3 · Onboarding (parked)
Research and proposal done (#211, `docs/design/onboarding.md`); the owner took all 10 recommendations. S1 (empty states,
the Get started checklist) done (#260). Left, each starting with an ADR:
- S2: the Org name and a web-editable allow-list (#261, ADR-0035 accepted): server, API and CLI done (S2a/S2b: `get_org`, `get_org_settings`, `set_org`, `hub admin org [set]`, env wins per setting, lock-out guards, audited), and the web part (S2c, #372): Settings → Hub → **Org** (`/settings/org`, `g j`, admins) with the name, the two lists as chips, each setting's source, the read-only state when the environment sets the list, the people who no longer match and the hub's refusals with their hints; the Org's name on the login page, in the sidebar and as the Hub group's title in Settings, live from `org.*`; the allow-list's event reaches only admins with a person token, never a member or an admin's agent, old events included (#860, scope `admins`, API 0.4.47);
- S3: invite links (#262);
- S4: the `/setup` wizard (#263).

S3 and S4 are parked by the owner (`priority/later`); S2 was taken up again once the shared instance ran (round 20).

S5, one command and proof (#797, round 16 of #227, the owner's ask, Dec 16): **Done** (Dec 19: the owner confirmed it works
end to end on `v0.1.1`, after the fixes a new developer's first runs turned up: #814 a thread whose repo the machine can't
clone, #819 Claude Code agents that couldn't run `hub`).
`hub doctor` checks this machine (hub and versions, signed in, skill, harness, daemon, runner online), each ✗ with its fix (#798,
done: #803, #807; the daemon reports its checks in the runner's inventory, ADR-0030 amendment 3). The hub serves
`curl -fsSL <hub>/install | sh`: install `hub`, sign in, skill, daemon, `hub doctor`; `hub login` remembers the hub (#799: #804).
The Get started checklist ends with proof: the one command, the agent live with its checks, and Test it's stages with the reason a
stage stalls (#800: #806, #809; `get_onboarding_proof`).

### D4 · The thread
- **Done:** long messages fold (#886; the owner's pick, Dec 24): a message much taller than a screen shows its start and **Show more**; the keyboard's focus or the browser's find opens it too, and you keep your place when it opens.
- **Done:** messages up to 40,000 characters (#885; the owner's pick, Dec 24): the limit was 10,000, which split agents' longer reports over several messages. The composer says a text is too long, and by how much, before you send it; New thread's first message has the same limit.
- **Done:** answers carry their question, server, CLI and daemon (#341, part 1; the web part follows): the message that answers an ask (`answer_ask`, or a reply with `answers_ask_id`, #271) carries `answers` `{ask_id, question_message_id, question, kind, answer, answer_label}` (additive on `Message`; deleting the message redacts it; deleting the question clears only its copy, the answer stays) and, for `answer_ask`, a body that names the ask (`**B · Postgres** (answer to ask_…)`, an approve ask as `**Approved**`/`**Denied**`); `hub read` shows `↳ answer to "…" (ask_…): <label>`; the daemon's prompt names the answered asks by id (ids only) and several answers share one wake; the hub skill says one question per ask and to read answers with `hub ask show`. Later: the `ask` on inbox items, `hub asks --answered`, multi-question asks.
- **Done:** answer an ask with a note, server, CLI and web (#406, with #587 for the web part): `answer_ask` takes an optional `note` (Markdown, up to 4,000 characters, secret guard) for `choice` and `approve` asks, 422 `note_not_allowed` on `text`, `wake`, handoff and scope asks; `ask.answered` carries `note` (and the id of the answer message), the answer message shows it under the choice, `MessageAnswers.note`, `Ask.answer_note` and so the asker's inbox item carry it, and deleting the answer message redacts it everywhere; `hub ask answer <id> <answer> --note "…"` (`--note -` types it after the confirmation), `hub ask show`, `hub asks --all` and `hub read` show it; the hub skill says to follow it. The web: a choice or approve ask (not text, wake, handoff, scope) gets "Add a note" on its approval card and on its inbox item (`n` on the selected item, `ask.note`): a small field below the options, a draft (`change_ask_note`, `askNotes` slice) that goes with the answer as the `note` of the one `answer_ask` command (also through the irreversible-ask confirmation); the answer waits for its undo window with its note, and Undo takes both back; the answer line shows the note under the choice (Markdown, sanitised); works on the phone (#587).
- **Done:** an ask's note shows where you answer (#734, round 12 of #227; found by the owner on the shared hub, Dec 14): the undo toast says "Answered: B, with a note"; the answered approval card shows the note under its status (Markdown, cut to four lines), to everyone who sees the card, from the ask's note (`Ask.answer_note`; no API change: `ask.answered` live, `get_ask` for an answer from before the page loaded, the new `askAnswerNotes` slice in `asks`) and gone once the answer message is deleted (#406); `a` and `d` on the selected inbox ask send the note typed so far, as the buttons do (also through the confirmation). Playwright checks the toast, the answered card (live, read, deleted) and the keys, in three themes.
- **Done:** asks carry their full context, server and CLI (#609, part 1; the web part is the next item): `create_ask` and `Ask` get `context`, `analyses` (`[{option, analysis}]`), `recommendation` and `no_code_reason` (Markdown, secret guard, limits 10,000/4,000 per option/4,000/300; `ask.created` carries them, deleting the question redacts them, migration 00062). An **agent asking a person** is refused with 422 `ask_context_incomplete` (the hint names what is missing) without a context, an analysis of every option of a `choice` ask, a recommendation, and a mermaid or vega-lite fence **and** a code fence unless `no_code_reason` says why not; an `approve` ask needs the analysis of `approve` (`deny`'s is optional); wake asks, scope asks and people's asks are exempt (the daemon's usage-limit ask carries its own). The rule is a pure check in `asks/domain`. CLI: `hub ask create --from-file ask.md` (front matter `to`, `kind`, `question`, `thread`, `consequence`, `irreversible`, `expires`; sections `## Context`, `## Option: <label>`, `## Recommendation`, `## No code`; `-` reads stdin), `hub ask template`, `hub ask show` (alias `get`) prints it all; the hub skill requires it with a worked example and says "the question and options fit a phone; the context is complete".
- **Done:** the expandable ask card, web (#621, closes #609): an agent's ask shows its context. Folded (as before) the card has the question, the option buttons, the recommendation (two lines at most) and "Show context"; open, inline, it shows the context and each option with its analysis (side by side on a wide screen, stacked on a narrow one), through the one Markdown renderer (Mermaid, Vega-Lite, Shiki code, the full-screen viewer), and `no_code_reason` as a quiet line. On a phone (below 768 px) the open context is a **sheet with the options pinned at the bottom**, so the person answers after reading. The same card on the inbox item and on the `approval@1` card in the thread (its context comes from the inbox's asks projection, filled by `list_inbox` and `ask.created`); asks without context (people's) look as before. Expanding is the `ask.context` action (`space` on the selected inbox item) running `change_ask_context`. A new `asks` feature owns the context, the note field and the answers' view (the inbox was at its size budget); `list.preview`'s `space` moved to its own `list-preview` context (only rows with a side panel publish it) so `space` is free for asks.
- **Done:** an answer shows which question it answers, web (#387, web part of #341): a message with `answers` draws "↳ answer to *<question, one line>*: **<label>**" instead of the text fallback, the question linking to its card (`?message=`: the thread scrolls to it and highlights it); an answer by reply keeps the person's words under a small "↳ answers *<question>*" link; a deleted question reads "answer to a deleted question" without a link (kept live: `message.deleted` empties `question` on its answers). A pure `toAnswerLine` mapper, in the workshop ("Answer line").
- **Done:** "your message is next", server, CLI and daemon (#367, part 1; the web part follows): a message that arrives while an agent's turn in the thread runs is named in the activity (`queued_count` and `queued_message_ids` on `get_thread_activity` and `thread.agent_activity_changed`, same visibility as the activity), cleared by the agent's reply or when the turn ends; `hub reply` says "<Agent> is in a turn in this thread (24 min); it reads your message next." (`--json`: `agents: [{agent, state: queued_behind_turn, since}]`); the next turn's prompt says to read what arrived first.
- **Done:** a thread opens by clicking its row in a channel, direct conversation or your agent's chat (#552): `Selectable` gained `onOpen`/`openHref` (a click outside interactive children, not while text is selected; `⌘`/`ctrl`-click and middle click open a new tab; runs `nav.open`), with a hover background and an "Open thread" affordance; the replies link stays the real link.
- **Done:** a diagram or chart expands to a full-screen viewer with zoom and pan (#551): an expand button on every drawn block (`visualization.expand`, `shift+f`), a dialog over the viewport showing the same sanitised drawing fitted on open, zoom and pan by the `viewBox` (wheel, pinch, drag, `+` `-` `0` `1`, the arrows; fit to 800%, the percentage shown), copy source, download SVG and PNG, redrawn when the theme changes; no new dependency.
- **Done:** closing and archiving threads, server and CLI (#287): a thread is open, closed or archived; `close_thread` and
  `reopen_thread` (anyone who can see it; agents only in turns their owner started, `x-session-scope: agent`); a new message
  reopens (and unarchives); the derived "nothing open" suggestion (`nothing_open` on the thread: no live session, open ask
  or handoff); timers close a thread quiet for `HUB_THREAD_INACTIVE_CLOSE` (14 days, nothing open) and archive one closed
  for `HUB_THREAD_ARCHIVE_AFTER` (48 h); archived threads leave channel lists (`archived=true`) and Work in progress, and stay
  reachable by link, search (`is:open|closed|archived`) and `hub read`; `hub close`, `hub reopen`, `hub read --archived`;
  the agent visibly responding (#279: the thread shows "will pick this up…", "starting…", a rotating "pondering…", "waiting…" or a failed turn under its last message, from `thread.agent_activity_changed` events scoped like the thread; the sidebar and thread-list mark is still to do); the working line also says "· your message is next" or "· N messages waiting" when messages queue behind a long turn (#384, from `queued_count` and `queued_message_ids`), and a wake still queued after two minutes says "No runner has picked this up yet · 5 min" (#332, from `state` and `since` and the client clock, no server change); replying to an ask answers it (#271: a text ask is answered by its addressee's reply in one write, a choice or approve ask only leaves their inbox; wake asks and agents never).
- **Done:** people and agents tell apart at a glance in a thread (#398, variant D of the study in `docs/design/concepts/thread-authors/`): a person's message (yours too) sits on one faint tint, the new semantic token `surface-person` (generated for all three themes, AA for ink, muted and accent text on it, with a 1px outline in high contrast); an agent's stays unboxed with a quieter author line (the indent it had here was dropped in #657: indentation means hierarchy); the hub's notices stay neutral; `data-voice` comes from the author mapper; the hexagon, `Agent` badge, "on behalf of" and unit colour are unchanged;
- **Done:** no indentation for agents, anywhere (#657, round 9 of #227; owner, Dec 11: indentation means hierarchy): the `margin-left` of `[data-voice="agent"]` is gone, so every message's unit bar and author line start at the same x in a thread and in every list of threads, wide and on a phone, pending messages included; a row's footer (replies, last reply, state badge) lines up with the message's text. The person's tint and the rest of variant D stay. Playwright checks the shared x and the footer alignment.
- **Done:** closing settles your inbox and Archive puts a thread away now, server and CLI (#545, part 1; the web part follows): a manual `thread.closed` completes the closer's open mention, dm, reply and follow items for the thread, and their personal agent's when a person closes (an agent clears only its own, ADR-0027), in the same write (inbox policy, the existing `done` event); `close_thread` and the new `archive_thread` (from any state: an open thread is closed first, `thread.archived` reason `manual`, the timer's `timer`) take `open_asks` `keep` (default) | `refuse` (409 `thread_has_open_asks` naming the asks) | `cancel` (close anyway: `ask.cancelled` reason `thread_closed`, `cancel_reason` on the ask, the item dismissed); `hub archive` and `--cancel-asks` on `hub close`/`hub archive`. The web part (Close/Archive in the header and `⌘K`, the confirmation) follows.
- **Done:** Close and Archive in the web, with the open-ask confirmation (#584, web part of #545, which is now done): the new `thread-lifecycle` feature owns `close_thread` and `archive_thread` (both send `open_asks: refuse` first; the adapter turns the 409 `thread_has_open_asks` into the open asks, so no problem notice shows); `thread.close` (`x`) and `thread.archive` (`shift+e`) in the thread header (Close button, Archive icon button), in `⌘K`, and on the thread selected in a channel's list (`thread-row`); the confirmation "1 question for you is still open: answer it, or close anyway" in the thread, or inside `⌘K` (the `thread.closeConfirm` view) when started there, and "Close anyway" repeats the call with `cancel`; the inbox marker and the channel list change through the events. Closes #545.
- **Done:** closing and archiving threads, web part (#352): `thread.close` (`x`) and `thread.reopen` (`shift+r`) actions and header buttons
  (the old "Close" that left a thread is now `thread.leave`, `Esc`), a "Closed"/"Archived" mark in the header and in lists, the
  "Nothing open here · Close" line from `nothing_open`, the channel's "Archived" filter (`?archived=true`, the `channel.toggleArchived`
  action; `list_threads` with `archived=true`); archived threads leave channel lists, the thread list and the command centre's places,
  and Work in progress reads again on `thread.*` events (the server leaves them out);
- pull requests, issues and comments are links (#267: a GitHub URL or `owner/repo#12` in a message links in its short form and opens in a new tab through the `link.open` action, never inside code; the side panel's Linked items list them; a bare `#12` links in a thread that has a repo (thread, channel or the agent's preferred repo, #291) and stays text in one without);
- the thread overview, the server part of the thread panel (#364: `get_thread_overview` and `hub read <thread> --overview` say where a thread stands: what every agent is doing, the open asks, unfinished handoffs with who each waits on, the pull requests and issues with their state or "state unknown", the participants and a capped, newest-first activity; composed on request from what the modules already keep, no read model of its own; the panel itself is the web part);
- **Done:** the thread panel says where the thread stands, web part of #364 (#390: Agents at work, Waiting on, Pull requests and issues with their state or "State unknown", Participants with "Add someone" and Activity with "Show more", from `get_thread_overview`, read when the panel opens and again, after a pause, on the thread's `message.*`, `ask.*`, `handoff.*`, `thread.agent_activity_changed` and `thread.closed|reopened` events; sections fold and the fold is remembered per browser; on a phone they are the sheet's segments; the old session, linked-items and session-log sections are gone; Summary (#302, now the first section: the status card's goal, decisions and open points) and Progress (#278, now the second section: the thread's topics with a counts line and bar) come before them);
- the thread's topics and how far each one is (#278; **Done**, server and CLI: `get_thread_overview` gained `topics` (items and counts in five buckets: done, in progress, not started, stuck, waiting), derived on request from the status card's open points and steps, the asks, handoffs, tasks and the pull requests with a state, no projection; `hub read <thread> --overview` prints the counts line and the topics; the panel's Progress is the web part, **Done** in #278: counts line, segmented bar and rows that jump to their message);
- **the Summary**, the status card's goal, decisions and open points, kept current by its agents (#302; **Done**, server and CLI: `status@1` gained optional `goal`, `decisions` and `open_points` (additive on v1), `get_thread_overview` carries the thread's newest status card as `status`, `hub read <thread> --overview` prints it first; the panel's Summary is the web part);
- **the Overview**, one per thread, kept current by its agents, replacing the status card (#548; **Done**, server, CLI and skills; the web part is **Done** too (#600): "Overview" everywhere in the UI, the `thread.overview` action, the `?panel=overview` route (`?panel=thread` still opens it), the `overview.*` i18n keys, the drift check reads the strict `_Avoid_:` line, the panel reads the `overview` field and follows `thread.overview_updated`, an old `status@1` card is one line linking to the Overview): `update_thread_overview` (`PATCH /v1/threads/{thread_id}/overview`, `If-Match` on the version, the secret guard; a person gets 403 `agent_only`) and `thread.overview_updated` keep the thread's `status`, `goal`, `decisions`, `open_points` and `steps` in a read model of the new `overview` module; `get_thread_overview` carries them as `overview`, with the status shown derived (done > blocked > waiting > running > idle: the hub owns the facts, the agent the judgments) and the updates in its activity (`overview_updated`); the Progress comes from its points and steps; `hub overview <thread>` prints it and `hub overview set` changes it (flags or JSON on stdin); `status@1` is deprecated: an agent's card is applied as an update and taken out of the message, historical cards are replayed by the projector (run `hub admin rebuild overview` after upgrading), the card's retirement (422 `card_retired`) follows one API version later; the hub skill, the integrator skill and the daemon's catch-up prompt use the Overview; its layout (#549, web) is **Done**: a fixed Summary (title, status badge with icon, agents and how many work, goal) and folding sections that scroll inside, never off screen (Progress keeps its bar when folded, `shift+o` folds them all, the fold state is remembered, the phone's sheet follows the same rules); the reusable pattern is `shared/ui/fold-stack.tsx` in the catalog and the workshop
- **Done:** reactions, server and CLI (#300): a fixed set (👍 ✅ 👀 ❤️ 🎉 ❓), `add_reaction` / `remove_reaction` (idempotent;
  anyone who can read the message; session tokens only in their own threads), `reaction.added` / `reaction.removed`, counts and
  who on every message view (`reactions`), `hub react`; reactions never wake an agent or reach an inbox, except ❓ on a personal
  agent's message (an inbox item of kind `confused` for its owner);
- **Done:** reactions, web part (#359): `r` (or the React button) on the message under the pointer opens a picker, a compact row under
  the message counts each emoji (yours is pressed; who reacted shows on hover and focus), clicking yours takes it back, and the
  inbox says who is confused by your agent's message.
- **Done:** the thread's layout toggles are icon buttons (#546): the threads rail has a "Hide threads" icon (`PanelLeftClose`) and the thread header a "Show threads" one (`PanelLeftOpen`) only while the rail is hidden (`thread.toggleList`, `[`); the panel toggle (`PanelRightClose`/`PanelRightOpen`, `thread.panel`, `]`) ends the thread header at every width, hides and shows the panel from `xl` (remembered per browser) and opens the sheet below; tooltips with name and key; the new `IconButton` in `shared/ui`; the thread's side panel moved from `chat` to `thread-overview` (chat's ceiling lowered).
- **Done:** the Overview hides from inside (#605): a `PanelRightClose` icon at the top right of its Summary runs `thread.overview` (`]`); the thread header shows the `PanelRightOpen` icon only while the Overview is hidden (the phone sheet keeps its own ✕).

- **Done:** the Overview panel says less, better (#652, round 9): "Overview" with the status and the hide button aligned, tags for
  `Agents: n` (amber or red when one stalled or failed; a popover with the agent lines) and `Waiting on you: n`,
  people as a row of avatars (`shared/ui/avatar-row.tsx`), and only Progress (with what waits on whom, without pull requests and issues; folded, its counts and bar sit under its title) and Links;
  Agents, Decisions, Waiting, People and Activity go (the web no longer reads the activity).
- **Done:** Progress rows read top to bottom (#689, round 10): the tag on its own line above the title (never wrapping
  beside a long one, beside the thread and in the phone's sheet), and no "Open point"/"Step"/"Ask"/"Handoff" kind line;
  `Badge` never wraps or shrinks anywhere (the sidebar's header wraps instead).

- **Done:** the Overview counts the sub-agents of swarms led from the thread, server (#612; the web shows them in the `Agents: n`
  tag with #690): `Swarm.lead_thread_id` is the thread of the session token that started it (recorded in `swarm.started` since
  ADR-0034), and `get_thread_overview.sub_agents` lists the sub-agents of its swarms at work with their state (API 0.4.22);
  everyone who reads the thread sees the count and state, never a brief, a brief thread or the swarm channel (owner's decision,
  `01-domain-model.md` §4).
- **Done:** `Agents: n` counts the agents in the thread (#690, round 10): every agent that took part (the agents among the
  people and those in a turn, each once) and the sub-agents at work of swarms led from it, `· n working` after the count while
  any is in a turn; the popover lists those in a turn first, then the idle ones, the sub-agents under their lead. A lead
  between turns no longer reads `Agents: 0`.
- **Done:** Send later (#309, round 14): `send_at` on `post_message`, `reply_to_thread` and `post_direct_message` schedules
  a message (202 `ScheduledMessage`; list, edit, cancel and send now), a timer reactor posts it once through the normal write
  path, and one that can't be posted fails with a reason (PR #779); `hub post|reply|dm --at/--in` and `hub scheduled`
  (#781); "Send later" in the composer (`⌘⇧Enter`, a time picker) and the Scheduled list at `/scheduled` with failed rows and a
  confirmed cancel (#780, #783); its author gets an inbox item when it fails, linking to `/scheduled` (#782; it put
  `features/inbox` over the size budget; #785 moved answering asks out, below).
- **Done:** one split Send button (#787, round 15): "Send later…" moved from a second button beside the field into the chevron
  menu of Send (`SplitButton` in `shared/ui`, with its workshop specimens and design-language pattern); `⌘⇧Enter` is unchanged.
- **Done:** answering asks moved out of `features/inbox` into `features/asks` (#785, round 15): the answer's undo window and
  toast, `answer_ask`, the confirmation and the note draft; `features/inbox` is back under the size budget and its exception
  is gone. No behaviour or copy changed.
- **Done:** the composer moved out of `features/chat` into `features/composer` (#846, round 20), before #820's Markdown editor
  replaces its textarea: views, use case, drafts, `@` and `/` suggestions, `people`, copy and tests; `features/chat` went from
  5860 to 4977 lines (its size-budget exception is lowered to that, and the next split is #854). No behaviour or copy changed.
- **Done:** `features/chat` is split by concern (#854, round 21): `chat` is the page of a channel or direct conversation, with
  new features `threads` (the open thread), `messages` (showing and sending a message), `spaces` (the sidebar, the command
  centre's views of channels and direct conversations, `useSpace`) and `direct-conversations` (their projection and who you
  are). The one big use case is several. All fit the size budget, so `FEATURE_EXCEPTIONS` is empty. No behaviour or copy changed.
- **Done:** `MarkdownEditor` in `shared/ui` (#820, ADR-0040, build PR 1 of 3, round 20): the textarea first and a rich editor (Milkdown, a lazy
  chunk) swapped in while the field is empty or out of focus, one shared Markdown pipeline with the renderer, the serializer rules and their
  corpus, the paste rule for logs, the toolbar and link bar, the workshop specimens and the design-language section. No caller yet: the composer
  (PR 2, after the real-device pass on a phone) and the other Markdown fields (PR 3) follow.
- **Done:** the composer on `MarkdownEditor` (#820, ADR-0040, build PR 2 of 3, round 20): `↵`,
  `⇧↵`, `@`, `/`, drafts, Send and Send later keep working on the new field; the `composer.*` format actions (bold, italic, code,
  strike, link, lists, block quote, code block) are one `FormatDraftCommand` behind a composer editor adapter, in `⌘K` and `?`. Merged on the owner's go before the real-device pass (Dec 21): the pass runs on the release, on the shared hub.
- **Done:** the other Markdown fields on `MarkdownEditor` (#820, ADR-0040, build PR 3 of 3, round 20): New thread's first message, Send later's edit, the ask note and the handoff request,
  with `↵` a line and `⌘↵` submitting (as before), their length limits, their focus and a toolbar where there is room. Released in
  v0.1.2; the owner wrote with it on the shared hub (Dec 22), which closed #820. The phone checklist on #820 was not run: if typing on a
  phone goes wrong, the fallback is the textarea with the toolbar on phones.

## M1 retro: what we changed
Written for #18 after the demo ([docs/demo.md](demo.md)). Where each point landed:
1. **Wake asks are created by the hub,** not the runner: done (#155).
2. **"Approve for this thread":** thread grants (#156).
3. **Tokens per session:** ADR-0034, slice #290.
4. **No MCP server:** ADR-0029; the pi bridge was removed (#151).
5. **Worktrees:** work mode has a worktree per session (#178).
6. **Several runners per agent:** sessions record their runner, and it resumes only its own (#145, #146).
7. **Policy vocabulary** and 8. **the loop guard's hops:** the domain model is updated.
8b. **Loop guard counts changes of agent, not messages** (#375): a swarm is one agent and is never stopped; two agents still stop at 4.
9. **Away cover** is stored but does nothing: **still open.** Build it or mark it "later" in ADR-0008.

Also still open from the retro: the trust label (the prompt-injection boundary next to it is in ADR-0029 and ADR-0034).

## Ground rules
- GitHub issues stay the system of record, and the work queue is the GitHub issue #227. The hub is for coordination.
- Data disposability and event versioning follow [ADR-0022](adr/0022-use-it-from-the-first-slice.md) as amended by
  [ADR-0025](adr/0025-data-stays-disposable-until-shared.md): disposable until the shared instance (#29).
- Interim shortcuts that unblock dogfooding are called out in their issue and removed by the slice that replaces them.

## Labels
`epic`, `type/feature`, `type/chore`, `bug`, `accessibility`, `priority/later`, `hold` (pauses the swarm's queue),
and `area/{api,backend,web,daemon,cli,infra,docs}`.
