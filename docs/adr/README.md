# Architecture Decision Records

Canonical decisions for AI Hub. Process: [ADR-0001](0001-record-architecture-decisions.md). Template: [0000-template.md](0000-template.md).
"Design ids" refer to the decision log in `docs/design/00-exploration.md` and `02-architecture.md` (D1–D40).

| ADR | Title | Design ids |
|---|---|---|
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | — |
| [0002](0002-self-hosted-standalone-from-scratch.md) | Self-hosted, standalone, built from scratch (amended: a runner's folder preference for a repo may be stored on the hub, #603) | D1, D9, D14, D31 |
| [0003](0003-independent-of-any-company-codebase.md) | Fully independent of any company codebase | D40 |
| [0004](0004-license-apache-2.md) | License: Apache-2.0 | D38 |
| [0005](0005-actors-person-and-agent-as-one-unit.md) | Actors: one personal agent per person, person + agent as one unit | D7, D19, D24, D26 |
| [0006](0006-runners-and-sessions.md) | Runners and sessions | D24, D27, D28, D31 |
| [0007](0007-visibility-relevance-not-privacy.md) | Visibility is about relevance, not privacy | D12, D15, D24 |
| [0008](0008-agent-behaviour-policy.md) | Agent behaviour policy: silent participant, wake policy, away cover (amended: an agent's direct messages go to its owner's conversation, #833) | D3, D11, D23, D29 |
| [0009](0009-optional-integrations.md) | Integrations are optional adapters; notifications are in-hub first (amended: see ADR-0037) | D5, D9, D24 |
| [0010](0010-linear-automatic-reads-deliberate-writes.md) | Linear: automatic reads, deliberate writes; hub tasks stay minimal (amended: tasks removed; hub writes limited to the back-link) | D4, D17, D20, D25 |
| [0011](0011-authentication-google-and-dev-mode.md) | Authentication: Google login behind a provider interface, plus dev mode | D13, D21 |
| [0012](0012-secrets-blocked-at-api.md) | Secrets are blocked at the API (amended: connection credentials encrypted at rest) | D16 |
| [0013](0013-repos-are-a-core-concept.md) | Repos are a core concept (amended: the org curates its repo list, runner reports are suggestions; a runner's folder per repo is the one local path the hub keeps, #603) | D18 |
| [0014](0014-go-backend-typescript-web-single-binary.md) | Go for server and clients, TypeScript for the web; one binary | D8, D32 |
| [0015](0015-postgres-event-sourced-modular-monolith.md) | Postgres-only, event-sourced modular monolith | D22 |
| [0016](0016-api-spec-first-conventions.md) | API: spec-first OpenAPI and conventions | D33, D37 |
| [0017](0017-teams-optional-and-non-restrictive.md) | Teams are optional and non-restrictive | D10 |
| [0018](0018-web-layered-clean-architecture.md) | Web: layered clean architecture, command bus, client-side event projection, TanStack Router (amended: plain read commands come from `defineReadCommand`, tested once, #505) | D34, D35, D36 |
| [0019](0019-i18n-from-day-one.md) | Internationalisation from day one | D39 |
| [0020](0020-attachments-on-server-disk.md) | Attachments are stored on the hub server's disk | D30 |
| [0021](0021-product-surfaces-and-first-users.md) | Product surfaces and first users | D2, D6 |
| [0022](0022-use-it-from-the-first-slice.md) | Use it from the first slice (dogfood-first, vertical slices) | — |
| [0023](0023-how-agent-guidance-is-organised.md) | How agent guidance is organised (root, area guides, skills) | — |
| [0024](0024-terminal-first.md) | Terminal first: a minimal TUI before the web (amends 0021) (amended: web first; TUI removed) | — |
| [0025](0025-data-stays-disposable-until-shared.md) | Hub data stays disposable until there is a shared instance (amends 0022) | — |
| [0026](0026-rich-messages-markdown-visualizations-and-typed-cards.md) | Rich messages: Markdown visualizations and typed cards from a hub catalog; amendment 1 (Accepted, #752): a card made of elements (`command_result@1`) | — |
| [0027](0027-agents-never-act-as-their-owner.md) | Agents act on behalf of their owner, never as their owner (refines 0005) | — |
| [0028](0028-repository-layout-apps-and-packages.md) | Repository layout: apps and packages | — |
| [0029](0029-harness-agnostic-access-isolation-later.md) | Agents reach the hub through the CLI only; isolation comes later, at fixed triggers (amended: your own agent has your rights; connector content under trigger 2) | — |
| [0030](0030-runners-keys-tokens-presence-inventory.md) | Runners: Ed25519 keys, hour-long agent tokens, presence from heartbeats, inventory as remotes (refines 0006); amended: the inventory lists installed extensions (ADR-0038); a runner's folder preference per repo is kept next to it, readable by its owner and that runner only (#603); the daemon's setup checks (ids, statuses, fixes) are part of it (#798) | D24, D31 |
| [0031](0031-the-server-never-ships-in-the-client.md) | The server never ships in the client (`hub` vs `hub-server`; supersedes the one-binary part of 0014) | — |
| [0032](0032-versions-releases-and-compatibility.md) | Versioned releases and a compatibility window between clients and the server | — |
| [0033](0033-design-system-foundations.md) | Design system foundations: Linear-like, Base UI, generated themes, keyboard first (amends 0018) | — |
| [0034](0034-session-tokens.md) | Session tokens: one token per session, scoped by who triggered the turn, plus scope asks (amends 0030 and 0006); amended: a `thread` session reads what its trigger can see; a command run's token (ADR-0038) | — |
| [0035](0035-org-name-and-web-editable-allow-list.md) | Org name and a web-editable allow-list, env wins when set (amends 0011; accepted, #261) | — |
| [0036](0036-diff-as-an-artifact.md) | A diff is an immutable artifact that something outside the hub computes; kind `diff` on ADR-0039 (Accepted, #401, #443) | — |
| [0037](0037-connectors-and-connections.md) | Connectors and connections: the hub knows, agents act (read-only plus webhooks) (Accepted, #420; amended: Linear by read-only API key, #425) | — |
| [0038](0038-extensions-and-commands.md) | Extensions and commands: a manifest in a git repo, code on runners, the `hub` CLI as the API (Accepted, #428); amendment 1 (Accepted, #733): default commands for everyone, prompt extensions the hub holds; amendment 2 (Accepted, #752): a command's answer is one result card, a frame plus sections | — |
| [0039](0039-artifacts-blobs-and-sandboxed-html.md) | Artifacts: immutable content beside the thread, blobs in the data directory behind a store (builds 0020), agent-written HTML in a sandbox (Accepted, #786) | — |
| [0040](0040-markdown-editor.md) | One Markdown editor: rich text on a remark engine (Milkdown on ProseMirror), Markdown in and out, our own escape and paste rules, a lazy `MarkdownEditor` seam with a textarea first and B as the fallback (Proposed, #820) | — |
