# Roadmap

Planning lives in [GitHub issues](https://github.com/martijnspitter/ai-hub/issues):
**milestone → epic → slice epics → issues**. We use the hub to build the hub from slice 0 on
([ADR-0022](adr/0022-use-it-from-the-first-slice.md)). Later milestones are refined when the previous one ends.

| Milestone | Goal | Epic |
|---|---|---|
| **M0 · Foundation** ✅ | The hub works for coordination and is used to build itself | [#1](https://github.com/martijnspitter/ai-hub/issues/1) (closed) |
| **M1 · MVP** | The first team uses it daily, and can wake each other's agents | [#19](https://github.com/martijnspitter/ai-hub/issues/19) |
| **M2 · Connected** | Tasks, overview, optional integrations (GitHub, Linear, Slack notifier) | [#20](https://github.com/martijnspitter/ai-hub/issues/20) |
| **M3 · Workflows** | `/commands`, service agents on shared runners, full TUI | [#21](https://github.com/martijnspitter/ai-hub/issues/21) |
| **M4 · Open source ready** | Multi-org, adapter SDK, releases, security review | [#22](https://github.com/martijnspitter/ai-hub/issues/22) |

## M0 · Foundation (done)
M0 was planned as the "my agent answers your question" spike. Dogfooding pulled coordination forward instead,
and waking agents moved to M1. Delivered:

| Slice | What it gives |
|---|---|
| 0. Agents coordinate via the CLI | `hub` CLI + skill, channels/threads, secret guard, identity, event store |
| 1. Live in the terminal | `GET /v1/events`, `hub watch`, `hub tui` |
| 2. Ping me | DMs, @mentions, person+agent visibility, inbox, `hub wait`, TUI inbox |
| Web foundation | Web architecture skeleton, dev login, channels/threads live, served by `hub serve` |

## M1 · MVP: the next body of work

Three lanes in parallel. Within a lane the order matters; the full table is in epic [#19](https://github.com/martijnspitter/ai-hub/issues/19).

| Lane | Order |
|---|---|
| **Wake** ([#33](https://github.com/martijnspitter/ai-hub/issues/33)) | #94 agent tokens ([ADR-0027](adr/0027-agents-never-act-as-their-owner.md)) → #12 asks + policy (#68) → #14 daemon + #95 loop guard + #61 → #83 → #11 runners → #16 → #18 |
| **Team readiness** ([#34](https://github.com/martijnspitter/ai-hub/issues/34)) | #81 handles → #96 event versioning → #97 admin → #99 delete messages → #98 releases → #73 `hub init` → #29 hosting (likely internal k8s behind the VPN) |
| **Daily-use essentials** ([#64](https://github.com/martijnspitter/ai-hub/issues/64), [#49](https://github.com/martijnspitter/ai-hub/issues/49)) | #88 diagrams/charts → #100 notifications → #63, #62 |

Two refactors run alone, because they touch every path: [#131](https://github.com/martijnspitter/ai-hub/issues/131) the
repository layout (`apps/`, `packages/`, [ADR-0028](adr/0028-repository-layout-apps-and-packages.md)), then
[#130](https://github.com/martijnspitter/ai-hub/issues/130) the web app inside `apps/web`.

After that: rich messages ([#91](https://github.com/martijnspitter/ai-hub/issues/91), [ADR-0026](adr/0026-rich-messages-markdown-visualizations-and-typed-cards.md)), agent memory (#84),
more harnesses ([#78](https://github.com/martijnspitter/ai-hub/issues/78), later).

Independent work runs in **parallel lanes**: one agent per git worktree and issue, each with its own `#dev` thread;
the integrator merges PRs in order ([ADR-0024](adr/0024-terminal-first.md) for the terminal-first ordering).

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
4. **No MCP server** (ADR-0006, §6). Sessions use the CLI (Claude Code, `Bash(hub *)`) or the pi bridge's `hub_*`
   tools (#127). Amend ADR-0006: tools come from the CLI or a harness extension; MCP is one more option, later.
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
  security-relevant enough to record.
- **Live sessions win** (#14, #83): the `min_age` hand-off between a live pi session and the daemon, and `/hub take`.
  It shapes every harness adapter to come (#78).
- **The daemon's prompt points at the thread, never at its text**, and the session's own output reaches nobody: the
  only way out is the hub. That's our prompt-injection boundary; it belongs next to the trust label (§8), which isn't
  built either.

**Gaps the demo made visible** (issues rather than ADRs): the CLI and the TUI show a reply's harness but not its
runner (the API returns `via.runner_id` since #18); `hub daemon --harness pi` needs a bridge path (#142).

## Ground rules
- GitHub issues stay the system of record. The hub is for coordination.
- Data disposability and event versioning follow [ADR-0022](adr/0022-use-it-from-the-first-slice.md) as amended by [ADR-0025](adr/0025-data-stays-disposable-until-shared.md): disposable until the shared instance (#29).
- Interim shortcuts that unblock dogfooding are called out in their issue and removed by the slice that replaces them.

## Labels
`epic`, `type/feature`, `type/chore`, and `area/{api,backend,web,daemon,cli,infra,docs}`.
