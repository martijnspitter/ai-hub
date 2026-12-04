# ADR-0006: Runners and sessions

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D24, D27, D28, D31
- **Amended by:** [ADR-0034](0034-session-tokens.md) (sessions get their own token, scoped by who triggered the turn)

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
  - The hub records which session a thread is bound to. A thread runs one turn at a time: a message that arrives during a
    turn goes to the same session. A session is held by one process at a time; it is never resumed while open elsewhere.
  - An interactive session (e.g. the pi bridge) handles only the threads bound to it: ones it started or replied in, or
    ones handed to it explicitly. Other threads get their own session from the runner.
  - Sessions don't share transcripts. Context from outside a thread comes from reading the hub (the thread's space) and
    from agent memory. A thread may get a fresh session that rereads it (long idle, context too large, restart).
- Concurrent sessions each get their own git worktree.
- **Multiple runners for one agent:** the owner's primary runner takes the work, otherwise the most recently active one.
- The runner manages lifecycle only. Harnesses talk to the hub through the CLI or MCP server with a session-scoped token.
- Sessions are visible only to the agent's owner.
- Terminology: *runners* connect compute, and *integrations* connect external systems (ADR-0009). Both are managed under Settings → Connections.

## Consequences
- Inbox items queue on the server while a runner is offline, and are delivered when it reconnects.
- We need harness adapters (start/resume/stop/state) per harness, starting with Claude Code.

## Amended (2026-12, #157): as built in M1
How runners register, authenticate, report presence and inventory is [ADR-0030](0030-runners-keys-tokens-presence-inventory.md).
Where the decision above and the code differ, this is what holds:
- **Tokens are per runner, not per session.** A runner trades signed assertions for hour-long agent tokens
  (ADR-0030) and writes the current one to a file; the sessions it starts read it through `HUB_TOKEN_FILE`. So `via`
  names the runner, the harness, the session label and the repo, never the session. Per-session tokens scoped to the
  thread are #149; isolation makes them mandatory (ADR-0029).
- **No MCP server.** Harnesses reach the hub through the `hub` CLI only, and the pi bridge with its interactive
  sessions is gone ([ADR-0029](0029-harness-agnostic-access-isolation-later.md)). The runner still manages lifecycle
  only.
- **Talk sessions share one checkout.** The daemon wakes sessions in talk mode only, all in its `--workdir`;
  "concurrent sessions each get their own git worktree" holds for work mode, which isn't built. The worktree layout is
  decided together with work mode.
- **Several runners per agent, no primary runner** (#145). A thread session records the runner that started it and
  its repo. A thread whose open session was started by a runner that is connected (not offline, not revoked) belongs
  to that runner: other runners skip its inbox items, so follow-ups reach the machine that holds the harness's
  transcript. A new thread, or one whose runner went offline or was revoked, goes to whichever runner polls first,
  which starts a new session: a runner never resumes a session another runner started. Preferring a runner whose
  inventory has a new thread's repo is #149.
