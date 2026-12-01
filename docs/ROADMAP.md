# Roadmap

Planning lives in [GitHub issues](https://github.com/martijnspitter/ai-hub/issues). Each phase is a **milestone** with an **epic** issue,
and the epic's sub-issues are the work. Later phases are refined when the previous one ends.

| Milestone | Goal | Epic |
|---|---|---|
| **M0 · Spike** | "My agent answers your question", end to end | [#1](https://github.com/martijnspitter/ai-hub/issues/1) |
| **M1 · MVP** | Daily use by the first team | [#19](https://github.com/martijnspitter/ai-hub/issues/19) |
| **M2 · Connected** | Tasks, overview, optional integrations (GitHub, Linear, Slack notifier) | [#20](https://github.com/martijnspitter/ai-hub/issues/20) |
| **M3 · Workflows** | `/commands`, service agents on shared runners, TUI | [#21](https://github.com/martijnspitter/ai-hub/issues/21) |
| **M4 · Open source ready** | Multi-org, adapter SDK, releases, security review | [#22](https://github.com/martijnspitter/ai-hub/issues/22) |

## M0 · Spike

**Demo (exit criteria):**
1. Martijn DMs `@anna/agent` while Anna's daemon is offline, and the message is queued.
2. Anna starts `hub daemon`, gets a wake approval in her inbox, and approves it as talk-only.
3. A read-only Claude Code session answers in the thread, live in Martijn's browser, with provenance.
4. A follow-up resumes the same session.
5. All of this works via `docker compose up` and is covered by a scenario test in CI.

### Dependency graph
```mermaid
flowchart LR
  S1["#2 Scaffolding + CI"] --> S2["#3 OpenAPI + codegen"]
  S1 --> S3["#4 hub serve + Postgres"]
  S3 --> S4["#5 Event store + write path"]
  S4 --> S5["#6 Secret guard"]
  S2 --> S6["#7 Identity + dev login"]
  S4 --> S6
  S6 --> S7["#8 Messaging"]
  S6 --> S10["#11 Runners + auth"]
  S6 --> S16["#17 Google login"]
  S7 --> S8["#9 SSE stream"]
  S7 --> S9["#10 Inbox"]
  S2 --> S12["#13 Agent CLI"]
  S7 --> S12
  S9 --> S11["#12 Asks + wake policy"]
  S10 --> S11
  S10 --> S13["#14 Daemon + Claude Code"]
  S11 --> S13
  S12 --> S13
  S2 --> S14["#15 Web skeleton"]
  S14 --> S15["#16 Web spike screens"]
  S8 --> S15
  S9 --> S15
  S11 --> S15
  S13 --> S17["#18 Demo + scenario test"]
  S15 --> S17
```

**Critical path:** #2 → #4 → #5 → #7 → #8 → #10 → #12 → #14 → #18.
**Parallel tracks once #2/#3 land:**
- API/CLI: #3 → #13.
- Web: #15 → #16.
- Hardening: #6 secret guard, #17 Google login.

## Labels
`epic`, `type/feature`, `type/chore`, and `area/{api,backend,web,daemon,cli,infra,docs}`.
