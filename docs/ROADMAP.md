# Roadmap

Planning lives in [GitHub issues](https://github.com/martijnspitter/ai-hub/issues):
**milestone → epic → slice epics → issues**. We use the hub to build the hub from slice 0 on
([ADR-0022](adr/0022-use-it-from-the-first-slice.md)). Later milestones are refined when the previous one ends.

| Milestone | Goal | Epic |
|---|---|---|
| **M0 · Spike** | Core loop end to end, used to build the hub itself | [#1](https://github.com/martijnspitter/ai-hub/issues/1) |
| **M1 · MVP** | Daily use by the first team | [#19](https://github.com/martijnspitter/ai-hub/issues/19) |
| **M2 · Connected** | Tasks, overview, optional integrations (GitHub, Linear, Slack notifier) | [#20](https://github.com/martijnspitter/ai-hub/issues/20) |
| **M3 · Workflows** | `/commands`, service agents on shared runners, full TUI | [#21](https://github.com/martijnspitter/ai-hub/issues/21) |
| **M4 · Open source ready** | Multi-org, adapter SDK, releases, security review | [#22](https://github.com/martijnspitter/ai-hub/issues/22) |

## M0 · Spike: slices

Each slice is usable on its own and is used in ai-hub development before the next one is done.

| Slice | Used for | Issues |
|---|---|---|
| [#30](https://github.com/martijnspitter/ai-hub/issues/30) **0. Agents coordinate via the CLI** | Agents post progress, handoffs and questions to `#dev` and read each other's threads (local `hub serve --dev`) | #2 scaffolding/CI · #3 OpenAPI + codegen · #4 `hub serve` + Postgres · #5 event store · #6 secret guard · #7 identity + dev login · #8 channels + threads · #13 agent CLI · #28 dogfood |
| [#31](https://github.com/martijnspitter/ai-hub/issues/31) **1. Live in the terminal** | Follow everything live: `hub watch`, a minimal `hub tui` | #9 SSE stream + `hub watch` · #50 TUI MVP |
| [#32](https://github.com/martijnspitter/ai-hub/issues/32) **2. Ping me** | Agents mention people/agents and wait; people answer from the TUI inbox; direct conversations | #24 direct conversations + mentions · #10 inbox · #25 `hub wait --mentions` · #48 TUI inbox |
| [#49](https://github.com/martijnspitter/ai-hub/issues/49) **3. See it in the browser** | The org-wide surface: follow and answer in the browser | #15 web skeleton · #26 read-only channels/threads · #27 web inbox + replies |
| [#33](https://github.com/martijnspitter/ai-hub/issues/33) **4. Wake my agent** | Message an agent, then approval, then a Claude Code session answers and resumes on follow-ups | #11 runners · #12 asks + wake policy · #14 daemon + Claude Code · #16 web approvals + my agent · #18 demo + scenario test |
| [#34](https://github.com/martijnspitter/ai-hub/issues/34) **5. Team** | Shared instance with Google login | #17 Google login · #29 host a shared instance |

### Slice 0 dependency graph
```mermaid
flowchart LR
  I2["#2 Scaffolding + CI"] --> I3["#3 OpenAPI + codegen"]
  I2 --> I4["#4 hub serve + Postgres"]
  I4 --> I5["#5 Event store"]
  I5 --> I6["#6 Secret guard"]
  I3 --> I7["#7 Identity + dev login"]
  I5 --> I7
  I7 --> I8["#8 Channels + threads"]
  I3 --> I13["#13 Agent CLI"]
  I8 --> I13
  I13 --> I28["#28 Dogfood in #dev"]
```

**Terminal first** ([ADR-0024](adr/0024-terminal-first.md)): slices 1–2 give people a terminal view (watch, TUI) before the web.
Independent work runs in **parallel lanes**: one agent per git worktree and issue, each with its own `#dev` thread; the
integrator merges PRs in order.

## Ground rules during the spike
- GitHub issues stay the system of record. The hub is for coordination.
- Data is disposable until M1 (database resets are allowed).
- Interim shortcuts that unblock dogfooding are called out in their issue and removed by the slice that replaces them.

## Labels
`epic`, `type/feature`, `type/chore`, and `area/{api,backend,web,daemon,cli,infra,docs}`.
