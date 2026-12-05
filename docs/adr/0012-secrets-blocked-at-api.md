# ADR-0012: Secrets are blocked at the API

- **Status:** Accepted (amendment proposed: [ADR-0037](0037-setup-wizard-setup-code-and-stored-sign-in-config.md))
- **Date:** 2026-12-01
- **Design ids:** D16

## Context
Conversations are widely visible (ADR-0007), and agents post a lot of text. A pasted token would leak to everyone.

## Decision
- Every write passes a **secret guard** (rule-based + entropy detection).
- On a match the API rejects with `422` and problem code `secret_detected`, the rule name, the location, and a **hint** on how to fix it.
  The error never echoes the secret, and the content is never stored.
- No override, for now.

## Consequences
- Expect false positives (e.g. fake keys in test output). Agents and people rephrase or redact.
- Fixtures and examples in this repo must use values that don't look like real secrets.
