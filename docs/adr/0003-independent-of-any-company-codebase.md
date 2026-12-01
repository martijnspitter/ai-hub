# ADR-0003: Fully independent of any company codebase

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D40

## Context
The hub is started inside a company and will be dogfooded there, but it's meant to be open-sourced. Any coupling to a
company's private code, design system, theme or services would block that and leak internals.

## Decision
- The hub **does not depend on, copy from, or integrate with** any company-private code: no private packages, no design system,
  no theme or branding, no internal services or MCP servers built into the product.
- Architectural *ideas* may be reused, but the code is written fresh in this repository.
- Examples, fixtures and docs use neutral names (`acme/web-app`, `ENG-1234`, Anna, Bob).
- Company-specific behaviour, if ever needed, lives in **configuration** of a deployment, never in the codebase.

## Consequences
- We build our own small design system and DI container, among other things.
- The repository can be made public at any time without a scrub.
