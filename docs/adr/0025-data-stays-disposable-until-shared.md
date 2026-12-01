# ADR-0025: Hub data stays disposable until there is a shared instance

- **Status:** Accepted (amends ADR-0022)
- **Date:** 2026-12-01
- **Design ids:** —

## Context
ADR-0022 made spike data disposable "until M1", after which ADR-0015's event-versioning rules would apply in full.
We are now in M1, but the only hub with data is the owner's local dev hub, and the domain model still changes quickly
(e.g. one person with several login identities, #17).

## Decision
- Hub data stays **disposable until a shared instance exists** (#29, slice *Team*). Until then a migration may change
  tables or event payloads incompatibly; `make db-reset` is the expected upgrade path.
- From the first shared instance on, ADR-0015 applies in full: events are versioned and upcast on read, migrations are
  forward-only and keep existing data.

## Consequences
- Faster changes now; no upcasters or data migrations yet.
- PRs that change stored data must say "needs `make db-reset`" in their description.
- #29 must not ship before the event/migration discipline is in place.
