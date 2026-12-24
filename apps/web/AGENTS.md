# web/ — the React app

Layered clean architecture ([ADR-0018](../../docs/adr/0018-web-layered-clean-architecture.md)), i18n from day one
([ADR-0019](../../docs/adr/0019-i18n-from-day-one.md)), our own design system ([ADR-0003](../../docs/adr/0003-independent-of-any-company-codebase.md)),
design system and actions ([ADR-0033](../../docs/adr/0033-design-system-foundations.md)).
`features/server-info` is the reference feature (View → Use case → Service → Command → Handler → Adapter),
`features/channels` the reference event projection.
`features/cards` draws the cards a message carries (view models and views, no state); `features/messages` uses it via its `index.ts`.

**What each feature shows, the operations and events it uses, its entry point:** [`docs/design/web-features.md`](../../docs/design/web-features.md)
(current state: update the feature's section in the PR that changes it, not this file). Places and routes:
`docs/design/05-information-architecture.md`. Every action and key: `docs/design/actions.md` (generated). Design language:
`docs/design/04-design-language.md`. The rules below are enforced by `lint/architecture.test.ts` and Biome (`biome.json`);
a failing test names the rule.

## Layers and their rules

- **View:** pure JSX over one use case's `viewModel`, no other hooks, store, services or DI. Static copy is `translate("key")`;
  data-dependent text arrives formatted. View-model types a view needs live in `types/` (views can't import `services/`).
- **Use case:** returns `{ viewModel, handlers }`, holds no state. Biome denies `useState`, `useReducer`, `useRef`,
  `useContext`, `use`… in `*.use-case.ts`, `*.service.ts`, `*.mapper.ts`; `useEffect`/`useCallback`/`useMemo`/`useId` are
  allowed, at most three of the first three. One function per file, its hook. Never touches Redux or adapters.
- **Service:** stateless, behind `I{Name}Service`, executes commands. Use cases call a service only for reads (`load*`) and
  drafts (`change*`); never put an intent in one. **Mappers** (`services/<name>.mapper.ts`, pure, tested) turn store models into
  view models; a use case doesn't map inline.
- **Command and handler:** at most **one dispatch per handler** (the bus throws on a second; every `commands/<name>.command.ts`
  has a test asserting the count). Middleware may dispatch more. A remote command's `type` is the operationId, its factory
  `GetServerInfoCommand`, its handler `createGetServerInfoHandler`. **A plain read** (call the adapter, dispatch the result once)
  is `defineReadCommand({ type, read, store, returns? })` (`core/commands/read-command.ts`, ADR-0018 amended 2026-12-08): the
  command's handler is `GetServerInfoCommand.handler(adapter)`, and it has no test of its own (the factory is tested once).
  Anything with more than that (a branch before the call, several dispatches, a write, a local command) stays a `defineCommand`
  with a handler and a handler test.
- **Adapter:** the only I/O (`fetch`, `EventSource`, `localStorage`… denied elsewhere; `openapi-fetch` only in
  `core/adapters/hub-api.adapter.ts`; generated API types only in `adapters/` and `types/`). Adapters throw `HubApiProblem` /
  `HubUnreachable`; the problem middleware makes a failed `CommandResult` plus a notice. Never catch them in handlers.
- **Boundaries:** `core` and `shared` never import `features` or `app`; `shared` imports nothing from `core` or the API types;
  `shared/ui` holds primitives only (anything that knows a feature's data is that feature's view). `app/` is the composition
  root, router, store, styles: no use cases or views. Features import each other only via `@/features/<name>` (`index.ts`).
  Use the `@/` alias, never `../../`.
- **Layout** (checked): `use-cases/` has only `use-<name>.use-case.ts`, `views/` only `<name>.view.tsx`, `services/` only
  `<name>.service.ts` and `<name>.mapper.ts`. Tests sit in `__tests__/` inside the layer they test.

## Invariants — do not break

- **Server changes enter the store only as `eventsReceived(batch)`** from the SSE adapter; slice `extraReducers` are the
  client-side projections. A remote command calls its adapter and dispatches at most one optimistic action; it never applies
  its own write. Snapshots only seed projections (`bootstrapReceived`, a feature's history reads) and can be older than an event
  that overtook them, so reducers merge (by id, newest wins) instead of replacing.
  **Event payloads are generated** (`EventPayloads` in the spec, #487): `isEventOfType(event, "message.posted")` narrows
  `event.payload` to the generated type, `HubEventOf<"message.posted">` types a parameter, `defineFeature`'s `eventTypes`
  and Playwright's `hubEvent()`/`eventOf()` only take types the spec knows. Never write a payload interface by hand;
  a field the server may omit or send as `null` is optional or `| null` there, so handle it. Non-event data (server info) stores the response.
- **Session:** `SessionGateView` renders the app only after `get_bootstrap` succeeds. Every projection slice resets on
  `signedOut`. Auth is the `hub_session` cookie; the API client sends `Hub-CSRF: 1` on every request (`packages/api/AGENTS.md`).
- **i18n:** no hardcoded user-facing text. Copy is each feature's `i18n/en.ts` (`core/i18n/en.ts` for the few keys no feature owns), merged in `app/i18n.ts`; Biome `noJsxLiterals` and `lint/no-hardcoded-ui-text.grit`
  catch JSX text and `aria-label`/`title`/`placeholder`/`alt`/`label`, not strings a use case builds without `translate()`:
  reviewers check those. API problems are `problem.<code>` keys.
- **Every user intent is an action, and every action is one command.** An action
  (`features/<name>/actions/<name>.action.ts`, `defineAction` from `core/actions`) has an id, a label key, a `group` (what it is about: `core/actions/action-groups.ts` holds the groups, their labels and order once; the
  command centre and the keyboard help list by it; TypeScript makes every action declare one), where it applies
  (`global` or a published context: `thread`, `inbox-item`, `ask`, `sub-agent`…), a default keybinding and `command(context)`,
  which returns exactly one command (or null). No logic in it: no `await`, dispatch, hooks, I/O or loops. Typing in a field is
  a command (a draft change) but not an action.
  - **Run one only through `IActionService`:** `runById(id, contextOf({...}))` (`request` when a view tracks it). Buttons,
    keybindings, links and the command centre alike; context data is strings only. Nothing calls a handler or dispatches directly.
  - **An `on…` handler** in a use case runs an action, executes a draft/selection command (`change*`, `publish`) or reads.
  - **Navigation is the bus too:** never render the router's `Link` or call `useNavigate`/`router.navigate` (forbidden outside
    `app/router.tsx`, `core/adapters/navigation.adapter.tsx`, the bootstrap). Use `CommandLink` (`shared/ui/command-link.tsx`, a real
    `<a href>` whose click runs `nav.open`) with hrefs from `shared/lib/paths.ts`; from a use case `actions.runById("nav.open", …)`.
  - **Run, then open:** one mechanism (`core/commands/then-open.ts`). An action that must open what its command made returns
    `withThenOpen(Command(…))` (or `thenOpenIf(data.open, …)`), a flag on the command's `meta`, never an `open` payload field.
    The feature says where the result lives (`container.resolve(ThenOpenRegistryToken).register(Command, (payload, result) =>
    path)`), and the then-open middleware executes a `NavigateCommand` through the bus after the command succeeded (a failure opens
    nothing). It keeps the action one command and the handler one dispatch with no navigate function, so features never receive
    the router; `router.navigate` exists once, in the bootstrap's `NavigateCommand` handler, and `architecture.test.ts` fails on a
    `navigate` parameter or another `router.navigate`.
  - **Publishing what is on screen:** a use case calls `IActionService.publish(scope, contexts, data)` (by view scope).
    Keybindings are chords (`g i`, `mod+k`); nothing fires while typing in a field unless the action says `whileTyping`.
    Two contexts may be on screen together unless `core/actions/action-contexts.ts` says they exclude each other; the registry
    refuses the same keys to contexts that may overlap (`lint/action-contexts.test.ts` registers every action).
  - **Optimistic commands** whose handler used its one dispatch are settled by middleware (`createSettleMiddleware`).
  - **New action:** add it to the feature's `actions/`, list the array in `actions` of its `<feature>.feature.ts`, add
    its label (`actions.*`) and, for a new context, `keyboard.where.*` + `keyboard-help.mapper.ts`, test it in
    `actions/__tests__/`, run `make gen-actions` (`lint/actions-inventory.test.ts` fails while the inventory is stale).
- **The command centre drill-down (command views).** A command that needs the person to **choose from or narrow a list** before
  it runs pushes a _view_ into the command centre (`defineCommandView`, `core/actions/command-view.ts`), not a page or dialog:
  `id`, `title`, `placeholder`, `source` (`local`: the command centre fuzzy-filters; `remote`: the feature's source answers,
  debounced and cancellable), optional `accessory` and `Detail`, `states` text and `useItems({ query, accessory })` returning
  `{ state, items, chips?, options? }`. Items carry actions as data (`{ actionId, data, label, stays? }`: `↵`, `⌘↵`, more in
  `⌘K`), run through `IActionService`. Register the view in `commandViews` of the feature's `<feature>.feature.ts`. Open one with
  `OpenCommandViewCommand` or `commandCentre.open|push` with `view`; a deep-link route renders `CommandViewLinkView`. Not for
  a command that runs at once (an action in the root list) or a form with several fields (a dialog). `j`/`k` don't move the
  highlight while the search box has focus: the arrows do.
  **Going back (#687):** every view has the root under it (`openStack(view)` is the view on top of an empty root; there is
  no floor). `Esc` goes back one level and closes only at the root; `Backspace` in an empty box and the bar's back button
  (`onBack` of `CommandCentreBarView`; a form view runs `commandCentre.back`) are the `back` change, which does nothing at
  the root. Each entry keeps the text the level below had (`below`): going back gives it back.
  **Resuming (#648):** closing the command centre keeps its stack (views, accessory, text, highlight) and `⌘K` restores it
  for 90 seconds; running an item, sign-out and a reload reset it. The handler stamps `at` and the `resumable` view ids into the
  change (`stampChange`), so the reducer stays pure and tests inject the clock. `resumable: true` on a view opts in; leave it off
  (the default) for a view that reads the action context of what is on screen (`references.linkIssue`, `handoff.agent`, the close
  confirmation, `repos.*`): resumed after moving to another thread it would act on the wrong one. Restoring drops
  non-resumable entries from the top down. Opening straight into a view resumes it only when it is on top of what was remembered.
- **The sidebar's rows have their own selection (#553).** The channels and direct conversations (and the threads unfolded under a channel,
  `features/channel-threads`) are one list for `j`/`k`/`↵`: `useSidebarRows` → `core/actions/use-sidebar-selection.ts` publishes the
  `sidebar-row` context (and the focused channel's own `channel` context) **only while focus is in the sidebar**; the nav's `onBlur`
  ends it. `sidebar-row` is declared exclusive with `list` and `thread` in `action-contexts.ts` because the shell registers its actions
  first. A channel unfolds with `→`/`←` (`channel.showThreads|hideThreads`, `UiPrefs.unfolded`); never a second place for the fold state.
- **State for one view lives in a slice, by view scope.** A use case takes a scope with `useId()` and ends it on unmount
  (`IViewScopeService.end` → `viewScopeEnded`); scoped slices drop its entries then. Read/write status:
  `IViewScopeService.track(scope, name, request)` with `useRequestStatusRepository` / `useLoadStatusRepository`. **Drafts,
  forms and pending confirmations** are a feature slice keyed by scope (`drafts`, `devLogin`, `askConfirmations`) changed by a
  local `change_*` command. DOM work a primitive can own (a caret) goes into `shared/ui`.
- **Lists have one selection model.** A list use case calls `useListSelection(scope, rows)` (`core/actions/use-list-selection.ts`)
  with rows in display order, spreads its `handlers`, gives the view `selectedId`; the view draws rows as `Selectable` / `ListRow`.
  The selection is a view-scoped slice; the `list.*` actions (`j`/`k`/`g g`/`G`/`enter`) move or open. Row actions are ordinary
  actions with their own context (`ListRow.itemContexts`/`itemData`).
- **Components and the workshop:** shared components live in `shared/ui` on Base UI with tokens (`field-styles.ts`); none holds
  copy, the caller passes labels. A menu item's `onSelect` is an action. A new component and its states go into the dev-only
  `/workshop` (`e2e/workshop.spec.ts` screenshots it in light, dark and high contrast; baselines are per platform:
  `UPDATE_WORKSHOP_BASELINES=1 make e2e` records the Darwin ones, `DOC_SCREENSHOTS=1` writes the only images a doc references).
  **Linux baselines (#845): before a web PR's first push run `make e2e-baselines-linux`** (Docker; ~2 min). It renders the workshop in
  the official Playwright image of the version `pnpm-lock.yaml` pins, on `linux/amd64`, the image CI's `web` job runs the whole
  suite in (`make e2e-image`), and writes only the `*-chromium-linux.png` that are new or changed (never a Darwin file). Commit
  those, and only those: a shot you didn't touch must not change; if one does, something else moved (look before you commit).
  The runner's own fonts differ from the image's, which is why CI doesn't render on the runner. Never copy baselines from CI's
  artifact; arm64 renders within Playwright's threshold of amd64 but not byte for byte, so the target always uses amd64.
  **A shot never depends on what is drawn above it (#831):** a specimen group is its own page, `/workshop?only=<group>`
  (`WorkshopView`: `components`, `reference-tags`, `scroll-area`, `command-results`, `new-thread`, …, `drilldown`), and a part is
  `&part=<part>` (every other `data-specimen-part` and the group's heading are hidden, so the part sits on whole pixels at the
  top). A spec opens it with `open(page, theme, group, part?)`; a new group is a `<Group name=… only={only}>` in `workshop.view.tsx`
  and an entry of `groupRoots` in the spec. A specimen that grows then fails its own shots only (grow one locally by 7.3px to
  check); never commit a baseline refresh of shots the change didn't touch. What a shot's element holds above it
  inside the group's own part still moves it: one shot per part keeps that small.
- **Design system:** tokens are DTCG in `src/shared/design/tokens.json`; the light, dark and high-contrast themes are generated
  (OKLCH, AA by construction) by `theme-generator.ts`; `make gen-tokens` writes `src/app/tokens.generated.css` (a test fails
  while stale). Use semantic classes (`bg-surface`, `text-ink`, `border-line`), never raw palette colours or `oklch()`. Icons
  only from `shared/ui/icon.tsx` (the only importer of `lucide-react`). The theme is an action (`features/theme`), applied as
  `data-theme` before paint. Nothing comes from any company's design system.
- **Narrow screens:** one cut at 768px (`narrowBreakpoint`), layout is CSS; `core/store/layout.slice.ts` (fed by
  `viewport.adapter.ts`, the only viewport listener) only tells use cases which shell to draw. Controls ≥ 44px, fields 16px.
  `make e2e E2E_ARGS="--project=phone"` runs `e2e/narrow.spec.ts` alone.
- **The e2e fixture and its rules:** specs import from `e2e/fixtures.ts`, mock every `/v1` call (`e2e/hub-mocks.ts`, typed
  from `schema.gen.ts`; `mockSession` signs in; `mockLiveEventStream` publishes events on the next reconnect). No
  `waitForTimeout` (a lint test forbids it): wait on state (`expect`, `expect.poll`, `waitForResponse`,
  `animationsDone`/`renderSettled`/`quietPeriod` from `e2e/settle.ts`). No `.first()` on role queries: name the match
  (`name`, `within`); the existing uses are counted per file in `lint/e2e-fixtures.test.ts` and can't grow. CI retries once,
  so the `web` job lists flaky tests (`make e2e-flaky`) and fails over a budget of 1. The e2e build sets `VITE_COMMAND_SPY=1`:
  `window.__hubCommands` holds the type of every command that ran (never payloads), see `e2e/actions.spec.ts`.
  **Speed (#827):** `fullyParallel` is on (any test of a file may run on any worker, so no spec may rely on another's state, and a
  file of 100 shots doesn't hold one worker), and the fixture ends a test as soon as the page has no timer due within 300 ms and
  no read in flight (at most 300 ms), instead of sleeping 300 ms after each of ~1000 tests. CI's `make e2e` step has its own
  `timeout-minutes` (shorter than the job's) and the screenshots artifact uploads `if: always()`, so a slow run still hands over
  its screenshots. **One page for the themes (#876):** a spec that shoots light, dark and high contrast opens the page once
  and uses `inEachTheme`/`showTheme` (`e2e/themes.ts`); a test per theme is three loads of the whole app for the same DOM
  (`lint/e2e-fixtures.test.ts` fails on `${theme}` in a test's name; the specs about the switch itself are excepted). A check
  that depends on the theme goes inside `inEachTheme`. `vite preview` serves uncompressed: gzip on every test's load was
  CPU the browsers needed. CI runs 4 workers (the runner's vCPUs; Playwright's default of 2 left half of them idle, #869). When the step is slow,
  read the job summary's "Slowest e2e tests" (and the `e2e-results` artifact) before touching a spec or a number: one run of the same suite
  varied by 30% from one runner to the next, so compare the summed test time, not just the step's minutes.
  **The suite is CPU-bound (#876):** 4 workers keep 4 CPUs at 100%, and about two thirds of that CPU is page loads (parsing and
  running the app's bundle, then React's first render). So only removing CPU work makes it faster: waiting is nearly free (a
  `goto` that waited in the page for the app to settle, to spare Playwright's `expect` backoff, made it slower), and Chromium
  or V8 flags and `DESIGN_SCREENSHOTS` made no measurable difference. Laptop percentages overstate what CI gets: prove it
  there. The e2e web server builds without a typecheck (`lint-web` has it), and CI fetches the image while the earlier steps
  run.

## Feature checklist

The pull request template carries the same list; tick what applies, say why for what doesn't.

- [ ] **Place:** the route is a place in `docs/design/05-information-architecture.md` (section 2 table and the `ia-routes` list; `lint/ia-routes.test.ts`), reload-safe URL, glossary-term title.
- [ ] **Actions and keys:** every intent is an action (in `⌘K` and the `?` help); `make gen-actions` run.
- [ ] **States:** empty (what lands here and the one next action), loading and error are designed, not blank.
- [ ] **i18n:** no literal UI text, copy in the feature's `i18n/en.ts`.
- [ ] **Themes:** checked in light, dark and high contrast (`make preview PR=<n>`; the CI artifact has screenshots, none are committed).
- [ ] **Workshop:** each new shared component and its states are in `/workshop`.
- [ ] **Docs:** the feature's section in `docs/design/web-features.md`.
- [ ] **Tests and roadmap:** Vitest for handlers (dispatch count), services and mappers, reducers (given events → state); Playwright for the view and its use case; `docs/ROADMAP.md` updated or `Roadmap: no change (<why>)`.

## Adding a feature

1. `src/features/<name>/{adapters,actions,commands,repositories,services,store,use-cases,views,types}` as needed, plus
   `index.ts` (public surface) and `<name>.feature.ts` (registers tokens and handlers).
2. `<name>.feature.ts` exports `<name>Feature = defineFeature({ name, reducers, eventTypes, actions, commandViews, settlers,
   register })` (`core/di/feature.ts`, every field optional); `index.ts` re-exports it. Add one line to `app/features.ts`:
   `bootstrap.ts` (action registry, command views, SSE event types, settlers, `register`) and `store.ts` (`RootState` and the
   reducers) iterate that list and are not edited for a feature. List order is registration order; `features.ts` says where
   it matters. Only the workshop, loaded on demand, is wired in `bootstrap.ts`.
3. Projecting events? Export the types (`channelEventTypes`) and list them as `eventTypes`. Reset the slice on `signedOut`;
   seed it from `bootstrapReceived` or a snapshot action if it needs history.
4. Copy into `features/<name>/i18n/en.ts` as `<area>.<thing>` keys, plus one import and one line in `app/i18n.ts` (it merges
   the files into one typed bundle, so `TranslationKey` stays the union of every key, and throws on a duplicate key).
   Intents are actions (above).

## Writing tests that don't flake

The rules are in the tdd skill (`.agents/skills/tdd/SKILL.md`, "Writing tests that don't flake"); for Playwright they come to
this: role-based locators scoped to a region (`within`), no `.first()` or `.nth()`, wait on state (web-first `expect`,
`expect.poll`, `e2e/settle.ts`), never on a timeout or on a count. The checks above (`lint/e2e-fixtures.test.ts`, `make e2e-flaky`) enforce them.

## Running things

Only `make` targets (root `AGENTS.md`): `make test-web` (Vitest), `make lint-web` (Biome + tsc + knip: an export nobody imports fails; `knip.json` lists the entry points), `make e2e` (Playwright
against `vite preview`, builds first), `make gen` (API types), `make gen-actions`, `make gen-tokens`, `make dev-web` (dev
server, proxies `/v1` to `HUB_SERVER`, default `http://127.0.0.1:8080`, so the cookie is same-origin), `make build`
(embeds the built app into `bin/hub-server` only; the `hub` client never carries it, ADR-0031).

## Pitfalls we hit

- **SSE frames are named** (`event: channel.created`), so `EventSource.onmessage` never fires. An event type nobody subscribes
  to never reaches the store (`Last-Event-ID` still advances, so resuming stays exact).
- **`EventSource` gives up on a non-200** (e.g. 401 on an expired session): status `closed`, no retry. Only network drops retry.
- **`unwrap` needs a body:** use `unwrapNoContent` for 204 operations.
- **StrictMode runs effects twice in dev:** keep reads safe to repeat, never execute a remote write from an effect (each run
  gets a fresh idempotency key).
- **Controlled inputs over store state need a synchronous dispatch:** a draft's `onChange` command must reach its dispatch
  before the first `await` (in the handler and in middleware), or the caret jumps.
- **Biome overrides don't merge rule options:** the last matching override wins; a new `noRestrictedImports` override must
  repeat the base patterns.
- **GritQL regexes:** a capturing group counts as a variable and breaks the plugin; use `(?:…)` and anchor with `^…$`.
- **Dynamic imports only** for Mermaid, vega-lite and Shiki (`*-renderer.ts`, `code-highlighter.ts`): a static import
  bloats the main bundle. Message bodies render only through `shared/ui/markdown.tsx` (sanitized, no raw HTML).
- **Markdown input is one component, `shared/ui/markdown-editor.tsx` (ADR-0040, #820).** Its rich field is a dynamic import too
  (`markdown-editor-rich.tsx`), and nothing outside `shared/ui/markdown-editor/` and that file imports Milkdown or ProseMirror
  (`lint/guardrails.test.ts` fails on it). Markdown is read through `shared/lib/markdown-pipeline.ts` only (the renderer's plugins too:
  never list `remarkGfm` again). A change to what the editor writes (`serializer.ts`) goes with a case in
  `shared/ui/markdown-editor/corpus/corpus.fixtures.ts`: the corpus (G1 to G4) and the generated-text properties in `__tests__/` are the judge.
  **In e2e the rich chunk is refused** (`e2e/fixtures.ts`): swapped in only while the field is empty or out of focus, it would meet a spec typing
  straight after load by chance. A spec of the rich field says `test.use({ richEditor: true })` and waits for `data-implementation="rich"`
  (`markdown-editor.spec.ts`, `composer-editor.spec.ts`, the workshop's). **Keys:** a ProseMirror view stops every `↵` and `Esc` it sees, so the
  app's key listener (which skips what is `defaultPrevented`) never gets them: a binding on `↵` (`⌘⇧↵`) is run by the caller's `onKeyDownCapture`.
- **Diagrams and charts** are drawn by `use-visualization-drawing.ts` (Mermaid strict mode, no HTML labels, inline-only
  Vega-Lite) for both the block in a message and the full-screen viewer (#551, `features/visualization`): the viewer never
  takes an SVG from anywhere else, and its zoom and pan only change the `viewBox` (`shared/lib/pan-zoom.ts`, pure). A
  block gets its expand button from `VisualizationProvider`; don't add another entry point that bypasses the
  `visualization.expand` action.
