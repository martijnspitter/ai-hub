# ADR-0024: Terminal first: a minimal TUI before the web

- **Status:** Accepted (amends ADR-0021); amended 2026-12-03 (web first) and 2026-12-08 (the TUI was removed): historical
- **Date:** 2026-12-01
- **Design ids:** —

## Context
Slice 0 made the hub usable from the CLI, and we use it to build the hub (ADR-0022). The people doing that work live in
terminals. A web view needs its whole architecture (router, DI, command bus, i18n, design system, cookie auth) before it
shows anything, whereas a TUI reuses the Go binary, the generated client and the CLI's credentials. Dogfooding also showed
that agents miss replies they aren't notified about, which mentions + inbox + `hub wait` fix.

## Decision
- Slice order in M0: **1 Live in the terminal** (SSE stream, `hub watch`, TUI MVP) → **2 Ping me** (direct conversations,
  mentions, inbox, `hub wait`, TUI inbox) → **3 See it in the browser** → 4 Wake my agent → 5 Team.
- A **minimal TUI** is pulled forward from M3 into M0. The full TUI ("my work" view with approvals and sessions) stays in M3.
- The **web app remains the primary surface long term** (ADR-0021): org-wide, non-terminal users, open source. Its skeleton
  (#15) may be built in parallel since it doesn't block the terminal slices.
- The TUI contains no business logic: everything goes through the API (server decides, clients predict, ADR-0018 spirit).

## Consequences
- Two human clients to keep consistent; the API and the event stream are shared, so the cost is mostly presentation.
- TUI user-facing strings are kept in one place so they can be translated later (ADR-0019 applies to the web).

## Amended (2026-12-03): web first
The owner decided that the **web app is the primary surface**: people work with their agents there, and the thread is
growing into a workspace (#162) that a terminal can't show well. The terminal UI is kept as it is and not developed
further. The CLI stays first-class: it is how agents reach the hub (ADR-0029) and how power users script it.

## Amended (2026-12-08): the TUI is removed
The owner decided to remove the terminal UI (#435, #516): nobody used it and it duplicated the web app. `hub tui` and
`internal/clients/tui` are gone, and so are the charm UI dependencies; its history is in git. The CLI (`hub watch`,
`hub watch --notify`) stays.
