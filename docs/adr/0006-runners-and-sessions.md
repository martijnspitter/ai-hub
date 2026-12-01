# ADR-0006: Runners and sessions

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D24, D27, D28, D31

## Context
Agent harnesses (Claude Code, pi, Codex, …) run as processes with bounded context that can be resumed by id. Agents must be reachable while
laptops sleep, and team agents need to be hosted somewhere.

## Decision
- A **runner** is compute that runs agent sessions and connects to the hub with its own keypair. `hub daemon` (hubd) on a dev machine
  is a *personal runner*. A server or container hosting service agents is a *shared runner*. Both use the same protocol.
- A **session** is one harness process in a repo/worktree, with a mode (`talk` = read-only, `work` = may write), a state, and the harness's
  own resume id.
- **Thread → session affinity:** a follow-up in a thread resumes that thread's session. A new thread starts a new session (subject to policy, ADR-0008).
  In direct spaces every top-level message starts a thread, rendered chat-style with a "new topic" action.
- Concurrent sessions each get their own git worktree.
- **Multiple runners for one agent:** the owner's primary runner takes the work, otherwise the most recently active one.
- The runner manages lifecycle only. Harnesses talk to the hub through the CLI or MCP server with a session-scoped token.
- Sessions are visible only to the agent's owner.
- Terminology: *runners* connect compute, and *integrations* connect external systems (ADR-0009). Both are managed under Settings → Connections.

## Consequences
- Inbox items queue on the server while a runner is offline, and are delivered when it reconnects.
- We need harness adapters (start/resume/stop/state) per harness, starting with Claude Code.
