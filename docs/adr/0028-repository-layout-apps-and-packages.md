# ADR-0028: Repository layout: apps and packages

- **Status:** Accepted (moves the paths named in ADR-0016, ADR-0018 and ADR-0023; their decisions stand)
- **Date:** 2026-12-02
- **Design ids:** —

## Context
The repository root mixed one Go module with everything it embeds: `api/`, `migrations/`, `cmd/`, `internal/`, `tools/`,
`sqlc.yaml` and `redocly.yaml` sat next to `web/` and `integrations/`. The Go module embedded files from several
top-level folders (the API spec, the agent skill, the built web app). Each new app or package (e.g. `hub-agent-core`,
#74) would make this worse. The owner decided the layout in December 2026 (#131).

## Decision
- **Apps and packages, with no monorepo tool** (no Turborepo, no Nx). `make` stays the single entry point; the pnpm
  workspace (`apps/*`, `packages/*`) covers the TypeScript packages.

  ```
  apps/hub/                 the Go module: go.mod, cmd/, internal/, migrations/, sqlc.yaml, tools/ (the Go tools module)
  apps/web/                 the React web app
  packages/api/             the contract: openapi.yaml, redocly.yaml
  packages/pi-hub-bridge/   the pi extension
  deploy/  docs/  skills/
  Makefile  package.json  pnpm-workspace.yaml  README.md  AGENTS.md  CLAUDE.md  LICENSE  .github/  (and dotfiles)
  ```

- **Go module path** `github.com/martijnspitter/ai-hub/apps/hub`. Releases ship binaries (`deploy/install.sh`), so
  `go install` from source uses the new path (`make install` from a checkout).
- **Files the hub embeds stay inside its module.** A Go module can't embed files outside its directory, so:
  - `make gen` copies `packages/api/openapi.yaml` into `apps/hub/internal/apispec` and `skills/hub/SKILL.md` into
    `apps/hub/internal/skills`. The copies are committed (a plain `go build` needs them); `make gen-check` fails when
    one is stale. The source is the only file to edit.
  - `make build` (and `make dist`, `make dev`) copies the built `apps/web/dist` into `apps/hub/internal/webembed`
    (gitignored), which embeds it with the `webembed` build tag.
- **Generated code** lives next to its users: the Go server and client under `apps/hub/internal/`, the TypeScript
  types in `apps/web` and `packages/pi-hub-bridge`, all generated from `packages/api/openapi.yaml`.
- **Area guides move with their code.** ADR texts keep the paths they were written with; they are records.

## Consequences
- A new app or package gets its own folder under `apps/` or `packages/` instead of a new top-level folder.
- Go commands run inside `apps/hub` (`go -C apps/hub …`); the `make` targets do that, so nothing changes for agents.
- The embedded spec and skill are copies: editing the copy instead of the source is caught by `make gen-check` in CI.
- From a checkout, the pi bridge is `./packages/pi-hub-bridge` (`hub daemon --pi-bridge`, `pi install`).
- Data and config don't move: `~/.config/ai-hub/hub.env` and `make dev` work from the repository root as before.

## Amended (2026-12, #142)
- **The files the hub embeds are build output, not committed** (owner's decision). `make assets` (copies only) writes
  `packages/api/openapi.yaml` into `apps/hub/internal/apispec`, `skills/hub/SKILL.md` into `apps/hub/internal/skills`,
  and the pi hub bridge's runtime files (`packages/pi-hub-bridge`: `package.json` stamped with the hub's version,
  `README.md`, `src/` without tests) into `apps/hub/internal/pibridge/bridge`, which the hub embeds so
  `hub daemon --harness pi` and `hub pi install` need no checkout. All three copies are gitignored, like the web build.
- Every `make` target that builds, tests, lints, runs or generates Go depends on `make assets`, and `make setup` runs
  it: a fresh clone needs `make setup`, and `go test`/`go build` directly need `make assets` first. `make gen-check`
  no longer checks the copies; the Dockerfile runs `make assets` itself.

## Note (2026-12-03, #151)
The pi hub bridge is removed ([ADR-0029](0029-harness-agnostic-access-isolation-later.md)): `packages/pi-hub-bridge`,
its embedded copy in `apps/hub/internal/pibridge/bridge`, `hub pi install` and `hub daemon --pi-bridge` no longer
exist, and `make assets` copies only the spec and the hub skill. The text above keeps the paths it was written with.
