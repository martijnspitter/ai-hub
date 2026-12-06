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

## Amended (2026-12, #155, #156): the hub decides as the message arrives; thread grants
- **The hub decides when the item arrives** (#155). The wake policy is evaluated in talk mode as an item lands in the
  agent's inbox, in the write path (the asks policy), not when a runner takes the item. The wake ask is in the owner's
  inbox at once, even while the runner is offline, and the item shows the decision (`wake`: approved, pending or
  declined; an expired wake ask counts as declined). `request_wake` reads that decision. It decides only for work mode
  and for items from before. This replaces the #157 note that the runner requests the wake.
- **Approve for this thread** (#156). A talk wake ask has a third answer, `approve_thread`. It approves this wake-up
  and records a **thread grant**: follow-ups **from the same sender** in **that thread** wake the agent in talk mode
  without a new ask. Anyone else in the thread, including people who join later, is asked about as usual.
  - A grant lasts **24 hours**, or until the owner revokes it (`hub agent grants revoke`, or **My agent** in the web
    app). Expiry is computed: a grant counts while `now < expires_at` and it isn't revoked.
  - Grants are events (`wake.grant_created`, `wake.grant_revoked`) with a read model. Only the owner sees them (scope
    `owner:<id>`). Only the owner makes them, by answering their own wake ask, and only the owner lists and revokes
    them (`x-person-only`). Agents never grant.
  - The hub's decision checks grants only where the policy would ask the owner. A `deny` rule and a sender who isn't
    allowed still decline, and the loop guard still applies. Decisions that a grant approved say so (reason
    `thread_grant`, with the grant's id in `wake.requested`).
  - This isn't `auto` for others (ADR-0029, trigger 1). It is the owner's explicit approval, scoped to one sender in
    one thread for a day. Grants cover talk mode only: work wake-ups always ask.

## Amendment: a loop needs two agents (#375)
The owner decided in [#375](https://github.com/martijnspitter/ai-hub/issues/375) that the loop guard's limits count
what can loop. An author never gets an inbox item for its own message, so one agent can't wake itself; a loop is
agent A waking agent B waking agent A. A swarm is one agent (its lead, sub-agents and integrator post as the owner's
agent), and the guard stopped it on its own reports.

- **Hops count changes of agent, not messages.** "Same agent" means the same agent id: sessions, sub-agents and
  session tokens of one agent are one agent. `A,A,A,A,A` is hop 1 each; `A,B,A,B` is 1, 2, 3, 4, so two agents
  (including two people's agents in talk mode) still stop at `max_agent_hops`. Reacting to another agent's message
  (`Hub-Trigger`) is a change of agent. A person's message resets the count; the hub's notices don't.
- **The hourly budget applies only when at least two different agents** posted since the last person's message.
  A single agent posting a lot is cost and noise (#297), not a loop. The per-token rate limit stays.
- **The hub's notice names the agents** that were in the loop, and tells their owners.

Nothing is loosened between different agents: only one agent's own messages stop counting.
