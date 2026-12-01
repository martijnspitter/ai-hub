# ADR-0018: Web: layered clean architecture, command bus, client-side event projection, TanStack Router

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D34, D35, D36

## Context
The web UI is realtime and driven by a server-side event log. It will be written mostly by agents, so its structure must be predictable and machine-checkable.

## Decision
- **Layers:** View → Use case → Service → Command bus (+ middleware) → Handler → Adapter / Store. Read-only Repositories feed use cases.
  - **View:** pure JSX over a resolved `viewModel`. Imports at most one use case. No state, no derived computation.
  - **Use case:** orchestrates a journey. Returns `{ viewModel, handlers }`. Reads via repositories, writes via services.
  - **Service:** stateless client logic behind an `I{Name}Service` interface. Creates commands and executes them on the bus.
  - **Command + handler:** an immutable intent with a co-located handler. **At most one dispatch per handler.**
  - **Repository:** read-only hooks over selectors (and RTK Query for history/search) that return view-ready models.
  - **Store:** pure Redux Toolkit slices.
  - **Adapter:** the only layer that does I/O (API client, SSE, storage, notifications).
  - **Middleware:** cross-cutting concerns (idempotency stamping, problem → notice mapping, logging, draft persistence).
  - DI via a small in-repo container and `useInjected`.
- **Server-owned state:** remote commands call the API adapter and dispatch at most one optimistic action. State changes arrive **only via
  the event stream**. The SSE adapter dispatches one `eventsReceived(batch)` per batch, and slice reducers are the **client-side projections**
  of the event log (bootstrap snapshot + resume from `seq`).
- Client services never re-implement server rules (authorization, visibility, policy). They predict and format, never decide.
- **TanStack Router** is the app shell. Routes parse typed params and render one view, and loaders don't fetch.
- **Folders:** `web/src/{app,core,features/<feature>/{adapters,commands,repositories,services,store,use-cases,views,types},shared}`.
  Import boundaries are enforced in CI.
- **Stack:** Vite, React 19, TS strict, pnpm, Biome, Redux Toolkit, TanStack Router, Tailwind + Radix (our own design system, ADR-0003), remark/rehype.
- **Tests:** pure Vitest for core, services, handlers (asserting dispatch counts) and reducers. Playwright for views and use cases. No React Testing Library.
- **UX:** keyboard-first, with a command palette that dispatches the same commands as buttons.

## Consequences
- There's more ceremony than a plain React app, but structure is predictable for agents and reviewers.
- Server events become the shared language between Go projectors and TS reducers.
