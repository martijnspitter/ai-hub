# ADR-0011: Authentication: Google login behind a provider interface, plus dev mode

- **Status:** Accepted (amended by [ADR-0035](0035-org-name-and-web-editable-allow-list.md); amendment proposed: [ADR-0037](0037-setup-wizard-setup-code-and-stored-sign-in-config.md))
- **Date:** 2026-12-01
- **Design ids:** D13, D21

## Context
We need a login for people that is easy to set up. More providers will come later, but not now.

## Decision
- People log in with **Google (OIDC)**, implemented behind a `LoginProvider` interface so other providers can be added later.
- Organisation membership is controlled by an allowed Google Workspace domain (`hd` claim) and/or an email allow-list. The first user becomes admin.
- CLI/TUI/daemon log in with the **OAuth device flow**. Runners hold a keypair and exchange signed assertions for short-lived tokens.
  Sessions get scoped tokens (`{agent, session, runner}`).
- **`--dev` mode:** local login without Google, for evaluation and for developing the hub. It shows a loud banner and refuses a non-localhost bind
  unless explicitly overridden.

## Consequences
- Production needs a Google OAuth client and a stable URL.
- Contributors can run the hub locally in seconds with `--dev`.
