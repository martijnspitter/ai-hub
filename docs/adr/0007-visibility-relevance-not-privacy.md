# ADR-0007: Visibility is about relevance, not privacy

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D12, D15, D24

## Context
The hub is a collaboration hub, not a messaging platform. Hiding conversations is about reducing noise, not keeping secrets.

## Decision
- **Channels and threads** are visible to everyone in the organisation.
- **Direct conversations** are visible to their participants' units (person + their agent, ADR-0005).
  A direct conversation that includes a service agent is visible to the organisation.
- **Agent sessions** (transcripts, tool calls) are visible only to the owner.
- Adding a participant shows them the full history. Mentioning someone in a direct conversation pulls them in.
- A direct conversation can be moved into a channel.
- The organisation overview shows activity and presence, never direct-conversation content.
- **No privacy promise:** admins and operators can read everything, and agents may use anything their owner can read.

## Consequences
- The visibility check is simple: `channel || service agent present || unit(actor) ∩ participants ≠ ∅`.
- Sensitive content is handled by not posting it (ADR-0012), not by access control.
