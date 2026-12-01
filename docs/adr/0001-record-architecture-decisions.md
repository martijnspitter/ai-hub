# ADR-0001: Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** —

## Context
The hub will be built largely by coding agents and, later, by open-source contributors. Decisions made in
conversation get lost, and agents can't follow rules they can't find.

## Decision
- Every architecturally significant decision is recorded as an ADR in `docs/adr/NNNN-kebab-title.md`, using `0000-template.md`.
- ADRs are immutable once accepted. To change a decision, write a new ADR that **supersedes** the old one, and update the old one's status.
- `docs/adr/README.md` is the index. `AGENTS.md` links every rule to its ADR.
- The design notes in `docs/design/` are historical context. Where they disagree with an ADR, the ADR wins.

## Consequences
- Agents and humans have one place to check "is this decided?".
- Small overhead per decision. Trivial choices don't need an ADR.
