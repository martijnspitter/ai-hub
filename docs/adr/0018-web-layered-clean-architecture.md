# ADR-0018: Web: layered clean architecture, command bus, client-side event projection, TanStack Router

- **Status:** Accepted; the component foundation amended by [ADR-0033](0033-design-system-foundations.md) (Base UI, not Radix); amended 2026-12-08 (a plain read command is defined by `defineReadCommand` and tested once; needs the owner's approval, #505)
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

## Amended (2026-12, #130)
- **Tests live in a `__tests__/` folder inside the layer folder they test** (`services/__tests__/chat.service.test.ts`,
  `commands/__tests__/…`, `store/__tests__/…`), not next to the code (owner's decision). Every command has its handler
  test in `commands/__tests__/`.
- **Mappers are services.** Pure functions that turn store models into view models live in
  `services/<name>.mapper.ts`; `use-cases/` holds only `use-<name>.use-case.ts`, and a use-case file defines only its
  hook. View-model types that views need live in `types/`.
- **Use cases hold no state.** They wire repositories, services and handlers, with `useEffect`, `useCallback`,
  `useMemo` and `useId` only (`useState`, `useReducer`, `useRef`, `useLayoutEffect`… are denied). State for one view
  lives in a slice keyed by the view's scope (`useId()`), dropped when the view unmounts (`viewScopeEnded`); the status
  of the requests a view started is kept the same way (core `requests` slice). DOM work belongs in a `shared/ui`
  primitive.
- `shared/ui` holds primitives only; components that know a feature's data are views of that feature. The app shell is
  a feature (`features/shell`); `app/` keeps the composition root, router, store and styles.
- The rules are checked by Biome (`apps/web/biome.json`) and `apps/web/lint/architecture.test.ts`.


## Amended (2026-12-04)
The component foundation is **Base UI**, not Radix ([ADR-0033](0033-design-system-foundations.md)). The command palette promised above is the **command centre** of ADR-0033: every action is registered once and runs from the command centre, its keybinding, or a button.

## Amended (2026-12-08, #505): plain read commands come from one factory, tested once
*Proposed in the PR of #505 (architecture review, L8); it applies once the owner approves it.*

- **What changes.** "Every command has its handler test in `commands/__tests__/`" (Amended 2026-12, #130) now has one
  exception. A **plain read command**, one that calls an adapter and dispatches the result once, is defined with
  `defineReadCommand` (`core/commands/read-command.ts`): `defineReadCommand({ type, read, store, returns? })`, where
  `read(adapter, payload)` is the one adapter call, `store(data, payload)` makes the one action that is dispatched, and
  `returns: true` makes the command resolve to the data (otherwise it resolves to nothing). The definition is still the
  command factory (`GetServerInfoCommand()`, `type` = the operationId, `kind` `remote`), and `.handler(adapter)` is its
  handler, registered as before (`bus.register(GetServerInfoCommand, GetServerInfoCommand.handler(adapter))`).
- **Testing.** The factory has one test (`core/commands/__tests__/read-command.test.ts`): the command is remote with the
  given type, the adapter gets the payload, exactly one dispatch carries what `store` made, the result is returned only
  with `returns`, and nothing is dispatched when the adapter fails. A read command defined this way has **no test of its
  own** (`architecture.test.ts` exempts a file that calls `defineReadCommand`). The adapter keeps its test, and the slice
  keeps its reducer test; the types check that `store` accepts what `read` returns.
- **What stays as it was.** A command with anything more than "call, then dispatch": a branch on the payload before the
  call, several adapter calls or adapters, several or conditional dispatches, an optimistic update, `open`, a retry, a
  local command, or any write. It keeps `defineCommand`, its handler and its handler test. A write is never a read command,
  even when it returns the changed resource.
- **Why.** The review counted 100 commands (2,166 lines) and 101 command tests (4,005 lines, 1.85 times the code); most are
  the same 17 lines and the same 50-line test, which assert wiring, not behaviour. The bus already throws on a second
  dispatch, so the factory is where the rule "at most one dispatch per handler" is kept for these commands. One
  operation added by a slice becomes one definition instead of a command, a handler and a test.
