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

## M1 · MVP: slices

| Slice | Used for | Issues |
|---|---|---|
| [#33](https://github.com/martijnspitter/ai-hub/issues/33) **Wake my agent** | Message an agent → owner approves → a pi or Claude Code session answers and resumes on follow-ups | #11 runners · #12 asks + wake policy · #14 daemon + pi and Claude Code · #16 web cockpit · #18 demo |
| [#34](https://github.com/martijnspitter/ai-hub/issues/34) **Team** | A shared instance the whole team signs in to | #17 Google login · #29 hosting |
| [#49](https://github.com/martijnspitter/ai-hub/issues/49) **Web parity** | Everything the TUI does, in the browser | #27 posting, inbox, mentions · #63 Markdown, older threads |
| [#64](https://github.com/martijnspitter/ai-hub/issues/64) **Reliability** | Nothing gets stuck or lost | #61 inbox redelivery · #62 `hub wait` across restarts |
| [#91](https://github.com/martijnspitter/ai-hub/issues/91) **Rich messages** | Diagrams, charts, status cards that update in place, approvals with a button ([ADR-0026](adr/0026-rich-messages-markdown-visualizations-and-typed-cards.md)) | #88 Mermaid + Vega-Lite · #86 cards · #87 edit + status card · #89 link/table/chart · #90 approval card |

Later in M1, not yet broken into issues: asks with deadlines, presence + away cover, work mode with worktrees,
OpenCode/Codex adapters (#78), an MCP server, reactions/attachments/search, push notifications (see #19).

Independent work runs in **parallel lanes**: one agent per git worktree and issue, each with its own `#dev` thread;
the integrator merges PRs in order ([ADR-0024](adr/0024-terminal-first.md) for the terminal-first ordering).

## Ground rules
- GitHub issues stay the system of record. The hub is for coordination.
- Data disposability and event versioning follow [ADR-0022](adr/0022-use-it-from-the-first-slice.md) as amended by [ADR-0025](adr/0025-data-stays-disposable-until-shared.md): disposable until the shared instance (#29).
- Interim shortcuts that unblock dogfooding are called out in their issue and removed by the slice that replaces them.

## Labels
`epic`, `type/feature`, `type/chore`, and `area/{api,backend,web,daemon,cli,infra,docs}`.
