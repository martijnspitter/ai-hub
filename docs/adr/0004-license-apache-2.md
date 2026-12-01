# ADR-0004: License: Apache-2.0

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D38

## Context
We want maximal adoption and outside contributions, with protection for users and contributors against patent claims.
MIT is simpler but has no explicit patent grant. AGPL would deter adoption.

## Decision
- The project is licensed under **Apache-2.0** (`LICENSE`).
- Contributions are accepted under the same license with a **DCO sign-off** (`git commit -s`).

## Consequences
- Anyone may use, modify and offer the hub commercially, including as a hosted service.
- Dependencies must have licenses compatible with Apache-2.0.
