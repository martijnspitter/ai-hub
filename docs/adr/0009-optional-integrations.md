# ADR-0009: Integrations are optional adapters; notifications are in-hub first

- **Status:** Accepted (amended: see ADR-0037)
- **Date:** 2026-12-01
- **Design ids:** D5, D9, D24

## Context
Organisations use different tools, and some use none. The hub must not assume any of them.

## Decision
- **Integrations** connect external systems (Google login, GitHub, Linear, Slack, …). Each one is an adapter behind a small interface
  (inbound webhooks → events, outbound reactors → API calls). None is required for the core to work.
- Integration credentials are stored encrypted. Integration calls run in **async reactors** after commit, never inside a write transaction (ADR-0015).
- **Notifications:** always in the hub (inbox, badges, browser push). If Slack is connected **at organisation level**, it is used for
  **notifications only** (no channel mirroring). Email is used if SMTP is configured. Other notifiers can be added as adapters later.

## Consequences
- A fresh install works without any external system except a login provider, and dev mode doesn't even need that (ADR-0011).
- Community adapters (Discord, Jira, GitLab, …) fit the same interface.

## Amendment 1 (2026-12-09): see ADR-0037

ADR-0037 (#420) decides what a connector is. "Integration" reads as **connector**. "Stored encrypted" now means the scheme in
ADR-0012 amendment 1 (AES-GCM envelope, master key, key id, erased on revoke). Inbound webhooks become events in the log and
outbound calls stay in async reactors, as here; for GitHub and Linear the hub's outbound calls are reads plus one back-link.
