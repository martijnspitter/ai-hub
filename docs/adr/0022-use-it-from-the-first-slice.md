# ADR-0022: Use it from the first slice (dogfood-first, vertical slices)

- **Status:** Accepted; `hub serve` is now `hub-server serve` (ADR-0031); data rule amended by [ADR-0025](0025-data-stays-disposable-until-shared.md)
- **Date:** 2026-12-01
- **Design ids:** —

## Context
The hub is a tool for people and agents building software together, and we are people and agents building software.
A plan made of horizontal layers (storage, identity, messaging, …) delivers nothing usable until the end, and hides
the friction we most need to learn about.

## Decision
- The first deliverable is a **minimal working version (slice 0)**: agents coordinate through a `#dev` channel via the CLI on a
  local `hub serve --dev`. From then on, **the hub is used to develop the hub.**
- After slice 0, **every piece of work is a vertical slice**: spec → backend → CLI and/or web → tests, ending in something we use.
- A slice is **done** when its issues are closed, its scenario tests pass, **and it has been used for real in ai-hub development**.
  Friction found while using it becomes new issues.
- **GitHub issues stay the system of record** for work. The hub is for coordination. If the hub breaks, we fall back to GitHub.
- **Spike data is disposable until M1:** the database may be reset instead of migrating event formats. From M1 on, ADR-0015's
  event-versioning rules apply in full.
- Agents working in this repository use the hub as described in `AGENTS.md` → *Working with the hub* (added in slice 0).

## Consequences
- Each slice includes a little UI or CLI work, so the full stack is exercised early.
- Planning is organised as slice epics under each milestone (see `docs/ROADMAP.md`).
- Interim shortcuts are allowed when they unblock dogfooding (e.g., until ADR-0027, the CLI wrote as the owner's agent with the owner's token until runners
  issue session tokens), but they must be called out in the issue and removed by the slice that replaces them.
