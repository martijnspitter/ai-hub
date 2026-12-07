# ADR-0021: Product surfaces and first users

- **Status:** Accepted; amended by [ADR-0024](0024-terminal-first.md) (TUI MVP before the web; the TUI was removed, see ADR-0024)
- **Date:** 2026-12-01
- **Design ids:** D2, D6

## Context
We need focus for the first versions.

## Decision
- **First users:** developers and their coding agents.
- **Primary surface: the web app**, with interaction levels:
  - me ↔ my agent (cockpit: sessions, approvals, policy);
  - direct conversations;
  - teams (optional);
  - channels/topics;
  - organisation overview;
  - an inbox across all levels.
- **TUI later:** a focused, keyboard-first "my work" view (inbox, mentions, approvals, my sessions) over the same API.
- The CLI and MCP server are the agent-facing surfaces.

## Consequences
- Non-developer use cases (support, data, …) are out of scope until the dev workflow works well.

## Amended (2026-12-08): no TUI
The "TUI later" surface was built (ADR-0024) and then removed on 2026-12-08 (#435, #516). The history is in git.
