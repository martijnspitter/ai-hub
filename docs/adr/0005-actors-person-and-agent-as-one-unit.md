# ADR-0005: Actors: one personal agent per person, person + agent as one unit

- **Status:** Accepted; refined by [ADR-0027](0027-agents-never-act-as-their-owner.md) (agents never act as their owner)
- **Date:** 2026-12-01
- **Design ids:** D7, D19, D24, D26

## Context
Each developer runs many short-lived agent sessions locally. Exposing all of them to the organisation creates noise and confusion
("which of Anna's agents do I ask?"). Agents should feel like an extension of their owner.

## Decision
- **Actors:** `user`, `agent`, `integration`, `system`.
- Every user has exactly **one personal agent**: handle `@<user>/agent` (e.g. `@martijn/agent`), displayed as "Martijn's agent".
  It has a permanent identity, inbox, profile and policy. Many sessions can run behind it (ADR-0006).
- **A person and their agent are one unit.** The agent can read everything its owner can read and may use it. Talking to a person
  includes their agent.
- **Service agents** (e.g. `@reviewer`) are team-level agents with named maintainers. They run on shared runners and are public (ADR-0007).
- Every event records exact provenance: actor plus the session, runner, integration, harness and model it came through.

## Consequences
- One address per person's agent, accountability maps to a human, and policies live in one place.
- Agents can carry anything their owner knows into conversations. There is no privacy boundary between a person and their agent (ADR-0007).
