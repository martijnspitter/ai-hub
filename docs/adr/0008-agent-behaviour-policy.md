# ADR-0008: Agent behaviour policy: silent participant, wake policy, away cover

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D3, D11, D23, D29

## Context
Because an agent is included wherever its owner is, it must not speak everywhere. Starting work on someone's machine costs
tokens and needs consent. Agents can still be very useful while their owner is away.

## Decision
- An agent is a **silent participant**. It is triggered only when: addressed directly (`@anna/agent` or a DM), its owner hands off,
  a task or ask is routed to it, its own schedule fires, or **away cover** applies.
- **Away cover:** when the owner is away (manual status, or not present for N minutes), the agent answers on their behalf in **talk mode**,
  clearly labelled, and can leave a follow-up ask for the owner. **Off until the owner turns it on.**
- **Session modes:** `talk` (read-only, mapped to the harness's plan/read-only permissions) and `work` (may write code, in a dedicated worktree).
- **Policy per agent** (all configurable):
  - senders: **anyone in the org** by default;
  - wake for talk: **ask owner** by default;
  - wake for work: **ask owner** by default;
  - away cover: off by default;
  - limits: concurrent sessions, agent hop depth.
- A wake approval is an Ask (kind `wake`) in the owner's inbox: *approve / approve as talk-only / deny*. It can be answered from any client, even while the runner is offline.

## Consequences
- Every wake path is explicit and auditable.
- Away cover always runs in talk mode. Moving to work needs the owner's approval.

## Amended (2026-12, #68)
- **The owner's own messages wake their agent without approval.** A trigger written by the owner, or by the agent
  itself, counts as approved: *ask owner* makes no sense when the sender is the owner. Everyone else still follows the
  policy (default *ask owner*). A wake rule the owner set to **deny** still denies, for the owner too: they chose it.
- The owner is always an allowed sender, whatever the sender list says.
- Implemented in #12: the policy decision is the pure `Evaluate(policy, agent, trigger author, mode) → auto | ask_owner
  | deny` (`internal/modules/asks/domain`). A denied wake-up is reported in the trigger's thread by the hub, as a notice
  that reaches only the trigger's author.

## Amended (2026-12, #157): away cover is later; limits as built
- **Away cover is later.** The policy stores `away_cover` (`set_agent_policy`, `hub agent policy set --away-cover`),
  but nothing acts on it: no inbox item is ever routed for away cover. Building it needs the owner's presence, which
  the hub doesn't have (it knows only its runners' presence, ADR-0030). Until then clients must not promise it.
- **Limits as built** (#95): the policy holds the loop guard's `max_agent_hops` (default 4) and
  `agent_thread_budget` (agent messages a thread may get within an hour without a person's message, default 20).
  There is no concurrent-sessions limit in the policy: each `hub daemon` runs at most `--max-parallel` turns at once
  (default 2).
- Today the runner requests the wake (`request_wake`) when it takes an item, so a wake ask appears only once a
  runner is online. The hub deciding when the message arrives (#155) and approving for a whole thread (#156) are in
  progress.
