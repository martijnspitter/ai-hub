# ADR-0031: The server never ships in the client

- **Status:** Accepted (supersedes the "one binary" part of ADR-0014)
- **Date:** 2026-12-04

## Context
ADR-0014 chose one Go binary, `hub`, for every role: the server (`hub serve`), the runner (`hub daemon`), the terminal UI
and the CLI. So everyone who installs `hub` on a laptop to sign in and run their agent also downloads the whole server
and the embedded web app (~36 MB), sees server commands (`serve`, `init`) in `hub --help`, and the onboarding message
becomes "install the server". The owner decided: **the server is never included in the client.**

## Decision
1. **Two binaries from one Go module** (`apps/hub`):
   - **`hub`**: what people and agents install: the CLI, the runner (`hub daemon`) and, while it exists, the terminal UI.
   - **`hub-server`**: the server (`serve`, `healthcheck`, `init`, server-side maintenance) with the web app embedded.
     It ships as the container image for the cluster, and as a binary for self-hosting without Docker.
2. **Enforced, not by convention:** the `hub` binary must not link any server package. CI checks the binary's
   dependency graph (`go list -deps ./cmd/hub`) against the server's packages, and fails if one appears. Tests may still
   use the server (test dependencies don't end up in the binary).
3. **Code is grouped by role** inside `apps/hub/internal`: server, runner, clients, and the few packages both sides share
   (pure ones only: the card catalog, the generated API types and client, terminal-safety helpers, build info). Lint rules
   keep server and client packages from importing each other.
4. **Admin actions that go through the API stay in `hub`** (e.g. `hub admin` for people with the admin role): they are
   API calls, not server code.
5. Releases, `install.sh`, the Dockerfile, `make dev` and the docs follow: laptops install `hub`; the cluster runs the
   `hub-server` image; the version check (#121) catches a client and server that don't match.

## Consequences
- The laptop download is a fraction of today's, and `hub --help` shows only what a person or agent uses.
- Two artifacts to release instead of one, from the same module and the same version.
- Done before the shared instance (#29), so the cluster runs `hub-server` from the start.
