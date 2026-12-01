# ADR-0017: Teams are optional and non-restrictive

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D10

## Context
Some organisations want team structure and some don't. Structure should help people find things, never block them.

## Decision
- Teams are an **organising layer only**. Anyone can view, join, leave, follow and comment on anything a team has.
  Membership never gates access.
- Teams can be defined in the hub and/or imported from Linear when it is connected (ADR-0010). Using teams is entirely optional.

## Consequences
- There are no team-based permissions to build or reason about.
- Team spaces in the UI are a convenience view.
