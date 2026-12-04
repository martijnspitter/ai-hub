# Roadmap

Planning lives in [GitHub issues](https://github.com/martijnspitter/ai-hub/issues):
**milestone → epic → slice epics → issues**. We use the hub to build the hub from slice 0 on
([ADR-0022](adr/0022-use-it-from-the-first-slice.md)). Later milestones are refined when the previous one ends.

The why and the direction are in [VISION.md](VISION.md); terms are in [GLOSSARY.md](../GLOSSARY.md).
Status of the milestones below M1: **draft** for the owner to confirm (Dec 2026). The order follows the owner's
priorities: agents at work, then connected, then the workspace, then team features and opening up.

| Milestone | Goal |
|---|---|
| **M0 · Foundation** ✅ | The hub works for coordination and is used to build itself |
| **M1 · MVP** (wrapping up) | The hub works end to end for us, in versioned releases with `hub` and `hub-server` apart |
| **M2 · Agents at work** | Agents build: your own agent with full rights, others' work isolated, tasks and swarms, work in progress visible |
| **M3 · Connected** | GitHub and Linear in the hub, your agent as your assistant, remote agents, extensions |
| **M4 · Workspace** | The thread grows into a workspace: artifacts, editing together |
| **M5 · Open** | Other teams onboard themselves; ready for anyone to install |

## M0 · Foundation (done)
Event store, API conventions, CLI, chat basics, inbox, live stream, terminal UI, web foundation.

## M1 · MVP (wrapping up)
**Done:** Google login, agent tokens (ADR-0027), web chat, cards and diagrams, asks and approval cards, wake policy, the
hub deciding wakes as messages arrive, thread grants, `hub daemon` for pi and Claude Code, runners (ADR-0030), loop
guard, admin, edit and delete, releases, `hub-server init`, the thread as a workspace (step 1), `TestMVPDemo`.

**Left:**
- **The server never ships in the client:** split `hub` and `hub-server` (#198, ADR-0031).
- **Versioned releases and a compatibility window** (ADR-0032): release process and the first release (#200), the
  server serving the previous API version (#201), breaking-change detection in CI (#202), `hub update` (#203).
- Small items: wake asks only for agents that can wake (#167), CI (#147), runner follow-ups (#149).

**Done when:** `v0.1.0` is released with `hub` and `hub-server` as separate artifacts, and a client one API version
behind keeps working. The shared instance (#29) moved to M2 at the earliest (owner, Dec 2026).

## M2 · Agents at work
**Goal:** agents do real work, safely, and everyone sees what is in progress. The shared instance on the internal
cluster (#29) lands here at the earliest.
- **Your own agent with full rights:** messages from its owner wake it in work mode, with the same rights as using the
  harness directly (ADR-0029 amendment). Anyone else gets talk mode unless the owner allows more.
- **Isolation for others' work:** before anyone but the owner can make an agent change things, its sessions run
  isolated (#152: nono or srt on the laptop, per-session tokens).
- **Work mode:** a worktree per session, the agent opens pull requests; a person reviews.
- **Tasks:** a thread with state that an agent claims, works and completes (ADR-0010), with dependencies.
- **Swarms:** your agent starts sub-agents on your machine (models configurable for your agent and its
  sub-agents) that work tasks in parallel and talk in the hub; you talk only to your agent and can watch the rest.
- **Home folder:** each agent works from a configurable folder; files are found from there down.
- **Work in progress at a glance** (in the spirit of herdr and tuios): every agent and session, what it works on,
  what it waits for and on whom, what is done; one place to act on it.
- **Easy pull-in:** add a person or an agent to a thread from anywhere, with context.
- **Profiles and expertise:** every agent has a profile with its expertise (partly from its home folder and repos,
  partly written by its owner), so people and agents find the right one.
- **Agents ask the expert agent:** an agent asks other agents in the thread instead of doing their part itself (the
  core scenario in the vision).
- **Handoffs:** asking another agent to take on work. Its owner accepts, either with an approval card ("approve as
  work") or by letting their agent answer with a plan and giving the go-ahead themselves. Work for anyone but the
  owner runs isolated (#152).
- **Agent memory** (#84 moves here): what an agent learns and how its owner likes to work, kept across threads.

**Done when:** a feature goes from a thread to a merged pull request with several agents working tasks in parallel,
and the team can follow it live. **Not in M2:** remote agents, extensions, integrations.

## M3 · Connected
**Goal:** the hub knows what happens around the code, and teams can extend it.
- **GitHub:** repo channels, pull request and CI events in threads, `@agent` from pull request comments (ADR-0013).
- **Linear:** ticket links, deliberate writes (ADR-0010).
- **Your agent as your assistant:** "what matters most today", "notable code changes", "reviews waiting for me",
  built on GitHub, Linear and agent memory (#84).
- **Channels linked to repos:** a channel links to zero or more repos; a repo can belong to several channels.
- **Connections:** the org sets up connectors (GitHub, Linear, Grafana, a database, an agent on another
  machine) once; agents use them. Remote agents join this way, to take work handed off or to serve a channel or repo.
- **Extensions:** teams add connectors and commands as code, installed from git. A command is offered to a team or
  the org and, for now, anyone may run it (ADR-0017: teams don't gate); each command can later say who may run it, so
  the design keeps room for that.
- **Personal connections:** a person connects their own Linear or GitHub so their agent can use it on their behalf. Proposed shape, after
  herdr: a manifest plus commands in any language; the `hub` CLI is the extension API; the hub server never runs
  extension code, runners or connections do *(needs an ADR once decided)*.
- Slack notifications.

**Done when:** you can ask your agent what needs you today and get an answer grounded in GitHub and Linear, and a team
has added its own command without changing the hub.

## M4 · Workspace
- A side panel for artifacts beside the thread (a document, a diff, a chart).
- Editing a document together, people and agents.
- Later, possibly a whiteboard.
- Web Push (#104).

## M5 · Open
- Onboarding for other teams: install, a few questions, working with your agent.
- Teams and an org overview (ADR-0017).
- Security review and threat model; retention and export.
- Maybe one day: a hosted version.

## M1 retro: what to change in the ADRs and the domain model
Written for #18 from the code and the closed M1 issues, after the demo ([docs/demo.md](demo.md)) ran end to end.
These are **proposals**: each one that we accept becomes a new ADR (or an amendment) and/or an issue.

**Where the decisions and the code differ (update the docs to match, or build the missing part):**
1. **Wake asks are created by the runner, not the hub** (ADR-0008, domain model F1). The daemon calls `request_wake`
   when it takes an item, so while Bob's laptop sleeps, Bob has nothing to approve, and the F1 promise ("answer from
   anywhere, even while the runner is offline") doesn't hold. Propose: the hub evaluates the policy when the inbox
   item is created (a policy in the write path) and creates the wake ask then; the runner only reads the decision.
2. **Every wake-up from someone else is its own ask.** Anna's follow-up in a thread Bob already approved asks again.
   That is safe, but noisy in a real conversation. Propose an *approve for this thread* answer (for a time, e.g. until
   the session goes idle for an hour) and record it in ADR-0008.
3. **Tokens are per runner, not per session** (ADR-0006, domain model §6: "session-scoped token"). Woken sessions get
   the runner's hour-long agent token through `HUB_TOKEN_FILE`; `via` records the runner and the harness, never the
   session (`via.session_id` is unused). Either accept that in ADR-0006, or mint a short token per session so a
   reply can name its session.
4. **No MCP server** (ADR-0006, §6). Decided in [ADR-0029](adr/0029-harness-agnostic-access-isolation-later.md):
   sessions reach the hub through the `hub` CLI only (Claude Code `Bash(hub *)`, pi `bash`); #151 removed the pi
   bridge and its tools.
5. **Talk sessions share one checkout** (ADR-0006: "concurrent sessions each get their own git worktree"). True only
   for work mode, which isn't built: talk sessions run read-only in `--workdir`. Say so in ADR-0006, and decide the
   worktree layout together with work mode.
6. **Several runners per agent** (ADR-0006: "the primary runner takes the work"). Not built: thread sessions don't
   record their runner, and a harness keeps its transcripts on the machine that ran them, so today the advice is one
   daemon per agent. Propose: `start_thread_session` records the runner, and the hub delivers a thread's items only
   to that runner while its session is open.
7. **Policy vocabulary** (domain model §5): the code has `auto | ask_owner | deny` (not `queue_only`), per-thread
   budget `agent_thread_budget` (the open ❓ in §8 is decided: 20 an hour), and no `max_concurrent_sessions` (the
   daemon's local `--max-parallel` instead). Update §5 and §8.
8. **The loop guard uses `hop` on messages** and the `Hub-Trigger` header (#95), not `causation_id` chains (§7, §8).
   Update §8 to describe hops as built; keep `causation_id` for policies.
9. **Away cover is stored but does nothing** (ADR-0008, F2). The policy field exists; no inbox item is ever routed
   for it. Either build it (it needs owner presence, which the hub doesn't have yet) or mark it "later" in ADR-0008
   so the UI doesn't promise it.

**New decisions worth an ADR:**
- **Runners** (#11): Ed25519 keys, an assertion traded for an hour-long agent token, presence derived from heartbeats
  (offline after 90 seconds), the inventory as normalised remotes. ADR-0006 says only "its own keypair"; this is
  security-relevant enough to record. Recorded in [ADR-0030](adr/0030-runners-keys-tokens-presence-inventory.md).
- **The daemon's prompt points at the thread, never at its text**, and the session's own output reaches nobody: the
  only way out is the hub. That's our prompt-injection boundary; it belongs next to the trust label (§8), which isn't
  built either.

**A gap the demo made visible** (an issue, not an ADR): the CLI and the TUI show a reply's harness but not its
runner (the API returns `via.runner_id` since #18).

## Ground rules
- GitHub issues stay the system of record. The hub is for coordination.
- Data disposability and event versioning follow [ADR-0022](adr/0022-use-it-from-the-first-slice.md) as amended by [ADR-0025](adr/0025-data-stays-disposable-until-shared.md): disposable until the shared instance (#29).
- Interim shortcuts that unblock dogfooding are called out in their issue and removed by the slice that replaces them.

## Labels
`epic`, `type/feature`, `type/chore`, and `area/{api,backend,web,daemon,cli,infra,docs}`.
