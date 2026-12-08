# ADR-0014: Go for server and clients, TypeScript for the web; one binary

- **Status:** Accepted; the "one binary" part superseded by [ADR-0031](0031-the-server-never-ships-in-the-client.md) (`hub` and `hub-server`); the TUI was removed (ADR-0024) and `tasks` with it (ADR-0010)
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


## Amended (2026-12-04)
The single binary is superseded by [ADR-0031](0031-the-server-never-ships-in-the-client.md): the server ships as `hub-server`, never inside the `hub` client.
