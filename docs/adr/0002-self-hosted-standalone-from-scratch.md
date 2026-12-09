# ADR-0002: Self-hosted, standalone, built from scratch

- **Status:** Accepted; hub tasks were removed (ADR-0010, amendment 2): where this ADR names tasks, read them as gone; `hub serve` and `hub init` are now `hub-server serve` and `hub-server init` (ADR-0031). Amendment 1 (a runner's folder preference for an org repo may be stored on the hub, the one exception to "local paths never leave the machine") Accepted (owner, 2026-12-09, #603)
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

## Amendment 1 (2026-12-09, Accepted (owner, 2026-12-09, #603)): a runner's folder preference may be stored on the hub

**Owner's decision (#603, option A).** Where the Decision above says "Local paths and code never leave the machine", read it with
one exception: **the folder an owner chooses for one of their runners to work in, for one repo of the org's list** (a *placement*,
ADR-0013 amendment 2) may be stored on the hub. Everything else stays as written: code never leaves the machine, and no other
local path does (inventories, status reports, messages, logs).

The exception is narrow:
- Only the runner's **owner** (a person token) sets and reads it, and only that runner's **daemon** (its runner token) reads it
  to follow it. No other person, no agent token (the owner's own agent included) and no admin sees it.
- It is **never** in an inventory, in a status report, in another person's view, in a log line or in an error message.
- It is **redacted** (removed from the read model and from the event's payload, ADR-0015) when the owner clears it or replaces
  it, and when the runner is revoked.
- The daemon reports back what it found at the folder (`ok`, `not_found`, `not_a_repo`, `different_remote`,
  `set_by_environment`), never the path.
