# ADR-0032: Versioned releases and a compatibility window between clients and the server

- **Status:** Accepted
- **Date:** 2026-12-04

## Context
Since ADR-0031, people install the `hub` client on their laptops and the server (`hub-server`) runs on the cluster.
They will be upgraded at different moments. Today (#121) every client sends `Hub-Client-Version` and the server refuses
an incompatible one before the request runs; but every breaking API change locks out *all* older clients at once, no
release has been cut yet, and whether a change is breaking depends on the person writing it.

Industry practice (researched Dec 2026): Kubernetes supports `kubectl` within one minor of the API server and documents
the upgrade order (server first); Docker keeps the API version separate from the product version and the daemon serves a
range of API versions; GitHub and Stripe pin a version per request and the server keeps serving older versions; Oxide
(RFD 532, a self-hosted product) prefers **server-side versioning**: the server keeps serving the previous API while
clients catch up, checked by automation in CI. Tools such as oasdiff detect breaking OpenAPI changes in CI.

## Decision
1. **Versioned releases.** Releases are tagged `vX.Y.Z` and carry a changelog. `hub` and `hub-server` are built from one
   module and released together with the same version; they are deployed independently.
2. **The API version stays separate** from the release version (`info.version` in the spec, semver; ADR-0016, #121).
3. **A compatibility window, kept by the server.** The server supports clients of its own API version and of the
   previous minor (before 1.0) or major (from 1.0). A breaking change bumps the API version **and** keeps the old
   behaviour for clients that send the previous version, for at least one release. Clients outside the window are
   refused with a clear hint, as today.
4. **Upgrade order:** the server first, then the clients. Documented for whoever runs a hub.
5. **Breaking changes are detected, not remembered:** CI compares the spec with the last release's and fails on a
   breaking change unless the PR bumps the API version and keeps the previous version working.
6. **Clients help people stay current:** `hub` notices when a newer release exists (at most once a day) and
   `hub update` installs it.
7. **Pre-release until API 1.0 (M5):** until then the hub is not safe for production use. Data may be reset (ADR-0025),
   and 0.x rules apply; from 1.0 on, breaking changes only in a new major, with a longer support window.

## Consequences
- Laptops and the cluster can be a release apart without anyone being locked out.
- Breaking changes cost more (keeping the previous behaviour for a release), which is the point: they should be rare.
