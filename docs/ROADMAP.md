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

## Ground rules
- GitHub issues stay the system of record. The hub is for coordination.
- Data disposability and event versioning follow [ADR-0022](adr/0022-use-it-from-the-first-slice.md) as amended by [ADR-0025](adr/0025-data-stays-disposable-until-shared.md): disposable until the shared instance (#29).
- Interim shortcuts that unblock dogfooding are called out in their issue and removed by the slice that replaces them.

## Labels
`epic`, `type/feature`, `type/chore`, and `area/{api,backend,web,daemon,cli,infra,docs}`.
