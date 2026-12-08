# ADR-0013: Repos are a core concept

- **Status:** Accepted; hub tasks were removed (ADR-0010, amendment 2): where this ADR names tasks, read them as gone
- **Date:** 2026-12-01
- **Design ids:** D18

## Context
Agents work in local git repos whether or not a code-hosting integration is connected.

## Decision
- A **repo** is identified by its normalized git remote (`github.com/acme/web-app`). Runners report the repos they have, and the hub creates
  a repo record the first time it sees one.
- Channels, threads, tasks and sessions can reference repos without any integration.
- When GitHub is connected, it adds PR, review and CI events and `@agent` routing from PR comments on top.

## Consequences
- Repo-bound channels work in a standalone install.
- Local paths are never sent to the hub (ADR-0002).
