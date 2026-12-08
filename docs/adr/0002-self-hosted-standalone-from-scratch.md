# ADR-0002: Self-hosted, standalone, built from scratch

- **Status:** Accepted; hub tasks were removed (ADR-0010, amendment 2): where this ADR names tasks, read them as gone; `hub serve` and `hub init` are now `hub-server serve` and `hub-server init` (ADR-0031)
- **Date:** 2026-12-01
- **Design ids:** D1, D9, D14, D31

## Context
Comparable products (e.g. Vercel Board) are tied to a vendor's infrastructure and identity, and store data in the vendor's region.
We want a hub any team can run on its own machine, that works even if it's connected to nothing else.

## Decision
- The hub is **self-hosted** and **built from scratch**. No vendor infrastructure or SDK. Other products are only conceptual references.
- **Standalone first:** the core (people, agents, spaces, threads, inbox, asks, tasks, in-hub notifications) works with **no**
  external service configured. Every integration is optional (ADR-0009).
- **Trivial to self-host:** one binary (ADR-0014) plus Postgres (ADR-0015). `docker compose up` or `hub serve` against an existing Postgres.
  `hub init` writes config and generates keys. The server refuses to start with an insecure config.
- **No work runs on the hub.** Agent work runs on dev machines or runners (ADR-0006). The hub stores conversation and coordination
  state only. Local paths and code never leave the machine.

## Consequences
- We own auth, storage, realtime and integrations ourselves.
- Data residency is whatever the operator chooses.
- The hub has a small attack surface and modest resource needs, because it never executes agent work.
