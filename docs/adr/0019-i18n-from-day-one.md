# ADR-0019: Internationalisation from day one

- **Status:** Accepted; the TUI was removed (ADR-0024 amendment): where this ADR names a TUI, read it as gone
- **Date:** 2026-12-01
- **Design ids:** D39

## Context
Retrofitting i18n is expensive, and open-source users will want other languages.

## Decision
- English is the only shipped locale for now, but **every user-facing string** in the web UI (and the TUI where practical) goes through
  `translate(key)` with a real key. No hardcoded copy, and interpolation instead of concatenation.
- API problem `title`/`hint` texts are English. Clients may map `code` to translated messages.

## Consequences
- Adding a locale is a translation task, not a refactor.
- Lint/review enforces "no hardcoded strings".
