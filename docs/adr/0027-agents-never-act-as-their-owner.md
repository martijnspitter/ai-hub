# ADR-0027: Agents act on behalf of their owner, never as their owner

- **Status:** Accepted; the TUI was removed (ADR-0024 amendment), so "CLI/TUI" reads CLI (refines ADR-0005; removes the interim shortcut in ADR-0022)
- **Date:** 2026-12-01
- **Design ids:** —
- **See also:** [ADR-0034](0034-session-tokens.md) (session tokens: still the agent, never the owner)

## Context
ADR-0005 makes a person and their agent one unit: the agent knows what its owner knows and acts on the owner's behalf.
In the first slices, agents wrote with their **owner's** token and asked to act as the agent (`Hub-Act-As: agent`,
`HUB_AS=agent`). Leaving the header off made the agent *the owner*: it could post under `@martijn`, and once asks exist
(#12) approve its own wake-ups. The owner decided: an agent may act on behalf of its owner, but it is never an
impersonation feature, and it can never use the owner's handle.

## Decision
1. **An agent only ever acts as itself.** Everything an agent writes, asks, answers or approves is attributed to the agent
   (`@martijn/agent`, shown as "Martijn's agent, on behalf of Martijn"). It can never post, answer, approve or administer
   as its owner.
2. **Reading on the owner's behalf stays** (ADR-0005/D19): the agent may read what its owner can read.
3. **No switch.** `Hub-Act-As` / `HUB_AS` are removed. **The token decides the actor:**
   - **person tokens** come from a person's sign-in (web session, `hub login`), and only act as that person;
   - **agent tokens** are issued by the owner for their agent (`hub agent token`, or automatically by the daemon and the
     bridges), only act as that agent, and are revocable.
4. **Owner-only operations accept person credentials only:** answering asks (wake approvals, approvals), policy and admin
   changes, managing tokens, linking login identities.
5. **Defence in depth** (agents run under the owner's OS account, so a local agent could in principle read the owner's
   credential; the server can't tell):
   - the CLI stores the person token in the OS keychain (macOS Keychain, Secret Service on Linux), not in a plain file;
   - owner-only actions from the CLI/TUI require an interactive confirmation on a real terminal (agents' tool shells are
     not terminals); the web session cookie is `HttpOnly`;
   - every event records the credential type it came through, so misuse is visible in the audit trail.
   This makes misuse hard and visible; on a shared OS account it is not impossible, and the docs say so.
6. Harness integrations (daemon, pi bridge, future bridges) give sessions **agent tokens only** (`HUB_TOKEN`).

## Consequences
- The ADR-0022 interim shortcut ("CLI writes as the owner's agent with the owner's token") ends.
- The pi bridge, the hub skill and AGENTS.md move from `HUB_AS=agent` + owner token to agent tokens. Data is disposable
  (ADR-0025), so the switch can be hard.
- Asks (#12) and their approvals are meaningful only on top of this.
