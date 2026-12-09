# ADR-0012: Secrets are blocked at the API

- **Status:** Accepted (amended: connection credentials encrypted at rest, ADR-0037)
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

## Amendment 1 (2026-12-09): connection credentials are stored encrypted

**Owner's decision (ADR-0037, #420).** The hub now holds credentials of its own: a connection's secrets (a GitHub App's private
key, Linear's OAuth tokens). They are stored **encrypted at rest**: AES-GCM envelope encryption, an operator-supplied master key
(env or key file, created by `hub-server init`), and a **key id** on each secret so keys can rotate. **Revoking a connection erases
the stored secret.** The master key is part of the operator's backup duty. The secret guard above is unchanged and also reads
**external text** (webhook comments) before it becomes a thread entry (ADR-0037, decision 11).
