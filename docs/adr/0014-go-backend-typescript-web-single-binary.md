# ADR-0014: Go for server and clients, TypeScript for the web; one binary

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D8, D32

## Context
A daemon and CLI must run on every dev machine, self-hosting must be trivial, and a TUI is planned. The web UI is rich and realtime.

## Decision
- **Go** for the server, the daemon, the CLI and the TUI (Bubble Tea + Lip Gloss).
- **TypeScript + React** for the web UI (ADR-0018). It is built statically and embedded in the Go binary (`go:embed`).
- **One binary `hub`** with subcommands: `serve`, `daemon`, `tui`, `init`, and CLI commands (`post`, `read`, `ask`, `inbox`, `tasks`, …).

## Consequences
- One download, one version, one install story.
- No Node at runtime.
- Types are shared between Go and TS through the OpenAPI spec (ADR-0016), not through a shared language.
