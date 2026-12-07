# web/ — the React app

Layered clean architecture ([ADR-0018](../../docs/adr/0018-web-layered-clean-architecture.md)), i18n from day one
([ADR-0019](../../docs/adr/0019-i18n-from-day-one.md)), our own design system ([ADR-0003](../../docs/adr/0003-independent-of-any-company-codebase.md)).
`features/server-info` is the reference feature (View → Use case → Service → Command → Handler → Adapter); it also notices a new hub
version (#284): `useVersionNotice` reads `get_server_info` quietly (`withQuietFailure`: no notice on failure) when the page opens, when
the event stream reconnects (`streamReconnected`, `sync.reconnects`) and after a long absence (`appView.longAbsences`), keeps the first
read as `loaded`, and `versionChange` (ADR-0032's window) decides: nothing, a Reload toast (leading the notices stack) or a blocking
dialog. `app.reload` is the only way to reload, never automatic; composers keep their text per tab (`draft-storage.adapter`, session
storage) so a reload brings it back;
An answer to an ask that can be undone (#292) is not sent at once: `ask.answer`/`ask.approve`/`ask.deny` run `queue_answer_ask`, which stores a `pendingAnswers` entry and starts a 5 s timer (`pending-answer-timers.adapter.ts`); `PendingAnswersView` (a toast in the shell: Undo, `mod+z`, "Send now") runs `undo_answer_ask` (nothing is ever sent) or `send_answer_ask_now`; when the timer ends `answer_ask` goes out and the entry stays `sending` until `ask.answered`. Cards and inbox items show "not sent yet" and no buttons meanwhile. Irreversible asks keep their confirmation and run `answer_ask` at once (`now`). `pagehide` sends what waits, best effort.
`features/repos` (#522) is the repo picker: the repos the hub knows (`list_known_repos`, a read of `list_agents` that unions the agents' derived repos: the hub has no repo list of its own, and `unknown_repo` accepts exactly what a runner reported) as two command views, `repos.channel` (items: repos, the current one marked, "No repo"; `↵` is `channel.setRepo` → `set_channel_repo`, nothing predicted: the header follows `channel.repo_set`; `unknown_repo` shows its hint as a notice) and `repos.composer` (`↵` is `composer.setRepo`, a draft change). The views read what they mark from the context the screen behind published (`channelId`/`channelRepo` from the channel's thread list, `composerScope`/`composerRepo` from the composer): `channel.chooseRepo` is in the channel header's menu (`ChannelMenuView`) and `⌘K`, `composer.chooseRepo` (`⌘⇧G`) is the composer's repo chip, shown only when a new thread starts in a channel. The draft's `repo` ("" follows the channel's repo) is sent as `repo` with `post_message` only when it differs from the channel's, kept on the pending message for a retry, and reset after sending. The thread header shows the thread's repo in short form with the remote as tooltip.
`features/channels` is the reference event projection. A `Channel` knows `isMember` and `memberCount`, kept live by `space.member_joined`/`space.member_left` (yours change `isMember`, anyone's the count; `join_channel` and `create_channel` predict nothing). The sidebar (#282) holds your direct conversations (the 10 most recent, plus unread, starred and open ones; `directNavEntries`) and the channels you are in; "New" opens the command centre in the `chat.direct` view (`conversation.new`, `g d`, #447) and "+" the command centre in the `chat.channels` view (`channel.browse`, `g c`, #448: every channel you may see, All / Joined / Not joined, `↵` opens or joins then opens, `⌘↵` joins and stays, no match offers "Create #name"; `join_channel` and `create_channel` take `open`, the "run a command, then open the result" pattern). There are no dialog pickers any more (the picker slice, `ChangePickerCommand` and `picker.*` actions are gone). There are no "All" pages: `/direct` and `/channels` redirect home.
A thread has a `state` (`open`, `closed`, `archived`, #287), kept live by `thread.closed|reopened|archived|unarchived` (a reply to an archived thread arrives as `thread.unarchived` then `thread.reopened`); `nothingOpen` is the hub's suggestion, read with the thread and withdrawn by a reply. Close and reopen predict nothing (`thread.close`/`thread.reopen`; `thread.leave` is `Esc`). Mute and follow (#355, #295) are the same: `Channel.notify` and `ThreadSummary.notify` (`normal`, `muted`, `following`, yours only) are read with the channel or thread and kept live by `space.notify_set`/`thread.notify_set` (only events whose `actor_id` is who the web acts as: your agent's setting is separate); `set_channel_notify`/`set_thread_notify` predict nothing. `NotifyMenuView` (a bell: sidebar row on hover, channel header, thread header) runs `channel.toggleMute|toggleFollow` / `thread.toggleMute|toggleFollow` (`m`, `f`; muting a muted target makes it normal again). A muted channel's sidebar row has no count, only a dot while a mention or ask is open there (`selectSpacesNeedingYou`, `unreadMarker`). Lists use `selectLiveThreadsInChannel` (never archived ones); the channel's "Archived" filter is `?archived=true` (`list_threads` with `archived=true`, first page only).
`features/channels` projects threads and messages of every space (channels and direct conversations; `reaction.added|removed` change a message's `reactions` in place (#359: the event's actor reacted, idempotent per actor and emoji, a tombstone has none; a snapshot never drops reactions its events brought). Reactions are `reaction.pick` (`r`, on the message the pointer or focus is on: the open thread publishes `messageId` and `reactScope`, both view-scoped selections kept by `message-scope.mapper.ts`), `reaction.add`, `reaction.remove` and `reaction.close`; nothing is predicted, the row changes with the event. A
`message.edited` changes a message in place and a `message.deleted` turns it into a tombstone, and an older snapshot
never brings back an older version: messages carry a `version`); `features/chat`
shows them as chats and posts (optimistic `messageSending`, confirmed by `message.posted`); an open thread fills the
page beside a compact thread list (`docs/design/03-thread-ui.md`); `features/inbox` projects
`inbox.*` (an open thread reads itself while the app is in view, #238: `useThreadActions` runs `thread.markRead` → `mark_thread_read` up to the sync cursor and `notifications.closeThread`; the items leave optimistically, asks never; `core/adapters/app-view.adapter.ts` reports tab visibility and focus into the store); `features/notifications` queues new `inbox.item_created` items (never a snapshot's backlog) and shows them
through the browser notifier while the person has opted in and the app isn't in view. **Web Push** (#427, #104) is the same feature's second opt-in, for when no tab is open: `get_push_config` (read quietly with the browser's state, `push` slice, not an event projection) shows "When AI Hub is closed" in Settings → Notifications only when the hub has VAPID keys; `push.enable` runs `add_push_subscription` (permission, register `public/push-sw.js`, `pushManager.subscribe`, send `toJSON()`; a browser that says no is a state, not a failure; a hub that refuses drops the browser's subscription again) and `push.disable` runs `remove_push_subscription`. The subscription id is kept per browser _and per person_ (`push-browser.adapter`), so someone else signing in doesn't see yours as on. The worker is a plain file (no build step, no tokens, no cookies, no caching, no requests): it chooses the text from the push's `kind` (a push never carries content), and gets its translated texts from the app in its own URL (`/push-sw.js?t=<json>`, `toPushTexts`), so the words stay in `translate`. Signing out runs the `ISignOutHooks` (core) before `delete_session`, and notifications adds its hook there: the browser's subscription is removed while the session can still authorize it; a hook that fails never blocks signing out. A click opens `/threads/$threadId` (`ThreadLinkView` in the inbox feature: a push names only the thread, so it reads your inbox and channels, then replaces itself with the thread's page or the inbox; `nav.open` takes `replace`). `features/agent` projects `runner.*`,
`thread_session.*` and `wake.grant_*` (your thread grants, #156; a new grant is read again) into your agent's cockpit (`/agent`); others' agents' presence is read with `get_agent_presence` and read
again when `runner.presence_changed` marks it stale (an agent's presence is the best of all its runners'). `features/profiles` shows an agent's profile at `/agents/$agentId` (read with `get_agent_profile`; `agent.profile_updated` changes the written part and the name in place, the repos are derived by the hub), read-only with "Edit in Settings" for the owner; the one place to edit is `AgentProfileEditorView` in Settings → My agent (#402: the agent's name, `""` returns to the derived one, `name_taken` shows its hint at the field through the draft's `problem`, plus the profile). Settings → Profile (`features/session`) changes your own name with `session.setName` → `set_me` (`If-Match` is `user.version`, which `user.profile_updated` raises by one; a 412 `user_version_mismatch` runs `get_me`, a snapshot `meRefreshed`, and the form says so). **Names follow two events** (`user.profile_updated`, `agent.profile_updated` with `display_name`/`name`): `core/store/name-changes.ts` turns an event into a `NameChange` and `shared/lib/actor-names.ts` (`renamedActor`, `derivedAgentName`, the hub's own rule) applies it, in every slice that holds actors (messages, thread roots, conversations' actors and `me`, people, inbox items' messages, profiles, session `me`), with no refetch; a person's rename also renames their agent while it still carries the derived name. A named agent is never shown alone: `Agent` badge and "on behalf of <owner>"; your own sidebar row stays "My agent" with the name as subtitle. `features/work` is the home page (`/`): your work in progress at a glance (`get_work_status`, derived by the hub from sessions, asks and handoffs; thread-session, ask, handoff and card events count as changes and the page reads it again; the overview also lists your agent's swarms at work with their sub-agents (`list_swarms`; "stop sub-agent" is `stop_swarm` with `sub_agent`); "stop session" is `stop_thread_session` (#191): a running turn is asked to stop (`stop_requested`, the daemon sees it and stops the harness), an unheld session ends); #450: from anywhere, `session.choose`, `subAgent.choose` (`features/work`) and `grant.choose` (`features/agent`) open the command-centre views `work.sessionsToStop`, `work.subAgentsToStop` and `agent.grants`, whose rows are always listed in `⌘K`. They read the work store (read once when it is empty and again after an event that changes the work, never polled) and the grants store; `↵` on a session or sub-agent is `session.confirmStop` / `subAgent.confirmStop`, which set `work.stopConfirmation` so `StopConfirmationView` (the app shell's overlays) asks first: its Stop runs `session.stop` / `subAgent.stop` after `stop.dismiss`, Cancel is `stop.dismiss`; `↵` on a grant is `grant.revoke` at once (reversible); `⌘K` opens the thread (a grant's thread through its channel when the app knows it, else `/threads/<id>`) or the swarm. `shift+x` on a selection is unchanged. A grant's label is its thread's title when the thread is loaded, else its id). `features/swarms` shows a swarm channel read-only at `/swarms/$swarmId` (`get_swarm` and `get_thread` per sub-agent; any `swarm.*` or message event reads it again; nothing there can post, only the swarm writes) and the owner's swarm settings at `/agent/settings` (models and the sub-agent limit: `get_swarm_settings`, `set_swarm_settings` is owner-only, the form keeps drafts by view scope; `swarm.settings_updated` changes them in place). `features/onboarding` is the "Get started" checklist (#260) at `/get-started` (`get_onboarding`, `dismiss_onboarding`; the hub derives it from events, so the client never predicts it: an event that can tick an item only makes the views read it again, and so does coming back to the tab, because `hub login` leaves no event). Its entry point is `GetStartedCardView` on the home page, one place to move when the sidebar is decided (#252); the empty states that point to it (`SelfChatEmptyView`, `InboxEmptyView`, `RunnerCommandsView`) are exported views other features embed. Commands shown there come from the hub (its URL and version), never from the app. `features/activity` shows what agents are doing in a thread under its last message (#279): `get_thread_activity` seeds it when the thread opens (read quietly), then `thread.agent_activity_changed` events carry each agent's whole state (a state the web doesn't know is ignored, idle removes the line); `toActivityIndicator` derives one line per agent (at most 3, then "+N more") and shuffles our own verb list (`indicator.verbs.*`) per turn from a seed; the rotation (every ~3 s, 160 ms fade) and the running clock are `shared/ui/working-indicator.tsx` (no rotation under `prefers-reduced-motion`), so the viewModel has no timers. "Try again" under a failed turn is the thread's `message.send` of a reply that mentions the agent, so the hub decides again (policy, wake ask, loop guard). `features/thread-overview` (#390) is the thread panel's content: `get_thread_overview` (agents at work, waiting on, pull requests and issues, participants, activity) is read when the panel opens (`ThreadOverviewService.loadOverview`, tracked as `overview`, quiet) and again, after a 400 ms pause, when an event that can change it arrives (`threadOverviewEventTypes`; `thread-overview.slice` only counts them per thread, `revisions`, and for events that name no thread, `anyRevision`; the use case reads again when the count moves, the overview itself is never projected from events). "Show more" raises the activity limit (`change_activity_limit`, 20 → 100). A section's fold is remembered through the sidebar's per-browser folded list (`sidebar.toggleSection`, key `thread-panel.<section>`); below 768px the sections are the sheet's `Tabs`. Jump to a message is `nav.open` with `?message=`, "Add someone" is `composer.mention` (the composer publishes its draft scope in the `composer` context; `start_mention` puts an `@` at the end of the draft, so the composer suggests people). Summary (#302) is the first section: the overview's `status` (the thread's newest `status@1` card: title and state, goal, decisions that jump to their message, open points with state and owner as plain text; unknown states read as open, no card says so in one line); Progress (#278) follows it: the overview's `topics` (counts and items, derived by the hub) as a counts line ("7 topics · 3 done · …", empty buckets left out), a decorative segmented bar and one row per topic (bucket badge, kind, title, who; a row jumps to its `message_id`, or to its `id` when that is a message; unknown kinds and buckets read as their own word). No filter by bucket yet. `features/usage` (#322) shows what your agent's sessions used (`get_usage`, read quietly, numbers only: tokens, cache, cost): `UsageSummaryView` (the week's total) reads it on Work in progress and the per-session and per-swarm `UsageLineView`s only show what that read stored; `AgentUsageView` (day and week) is in Settings → My agent; `thread_session.usage_reported` and `thread_session.released` make the views read again (no polling). A turn without a cost is "no cost reported" (`costLabel`), never $0. `features/search` (#314, #403) is search, a **view of the command centre** (`searchCommandView`, below): `search` read per view scope (`SearchService.loadResultsSoon` waits 250 ms, a newer read cancels the one before it with an `AbortSignal`), the operators in the query shown as chips (`shared/lib/search-query.ts`), a "where" dropdown (everywhere, direct conversations, a channel: a channel is `in:#name` added to what is sent, direct is filtered on the client because the hub has no operator for it) and a detail pane that reads the best matching message with one message before and after it (`get_thread` with `around`, command `get_thread_around`); the server's snippet is parsed into `<mark>` segments, `shared/lib/search-snippet.ts`, never injected as HTML. With nothing typed the view lists your **recent threads** (#451, `toRecentThreadItems`: the threads the app holds, plus one quiet read of `is:open` for a fresh page, newest activity first, at most 10, the same actions as a result) above the query help. The command centre's own list also shows the first few hits under its matches; its "Search messages for …" item pushes the view. A hit's path ends in `?message=<id>`: the three thread routes pass it to `ChatView`, whose thread opens scrolled to that message (`FollowScroll` `focusId`, `data-focus-id`). `/search?q=` is a deep link: the route renders the home page and `CommandViewLinkView`, which runs `commandCentre.open` with the view and the query. `features/shell`. `features/work` is the home page (`/`): your work in progress at a glance (`get_work_status`, derived by the hub from sessions, asks and handoffs; thread-session, ask, handoff and card events count as changes and the page reads it again; "stop session" is `release_thread_session` with `ended`, only for sessions no process holds). `features/handoffs` is the "Hand off" action in a channel's thread header (#187, #449): `handoff.choose` (header button, and "Hand off a thread…" in the command centre while a channel's thread is open: the thread publishes `threadId` and `threadInChannel`) opens the command centre in the `handoff.agent` view (`handoffAgentCommandView`, local: other people's agents from `list_agents`, never your own, never one without an owner; the hint is their expertise, fuzzy-filtered over name and expertise; the detail pane is their profile summary; `⌘K` has "Open profile"); `↵` is `handoff.compose`, which opens the form, a dialog kept per thread (`handoffs.drafts[threadId]`) with the agent as fixed text; it says what to do and `handoff.create` sends `create_handoff`; nothing is predicted, the hub's `handoff@1` card arrives as `message.card_updated`/`message.posted` and `features/chat` draws it (`handoff-card.view.tsx`; the PR link is a link only when it is http(s))
is the app's frame (sidebar, navigation, connection badge, placeholder pages); the cards a message carries are drawn
by `features/chat/views/*-card.view.tsx`. A message with `answers` (#387, `features/chat/services/answer-line.mapper.ts`) shows "↳ answer to <question>: <label>" instead of its body (an answer by reply, whose body is the answer, keeps its words under a small link); the question links to `?message=<question_message_id>` in the same thread (`CommandLink`, so the jump is `nav.open`); `message.deleted` of the question empties `question` on its answers. Message bodies render only through `shared/ui/markdown.tsx` (sanitized, no raw HTML). Its ` ```mermaid `
and ` ```vega-lite ` fences are drawn by `shared/ui/visualization.tsx` (ADR-0026): the libraries load only by
dynamic import (`*-renderer.ts`, never import them statically), and their locked-down settings and the inline-only
spec check live in `shared/lib/visualizations.ts` with tests. Every other fence is a `shared/ui/code-block.tsx`: Shiki loads only by
dynamic import (`code-highlighter.ts`, one shared highlighter, one grammar chunk per language, never import it
statically), with the css-variables theme over our `--color-code-*` tokens.

## Invariants — do not break

- **Server changes enter the store only as `eventsReceived(batch)`** from the SSE adapter; slice `extraReducers` are the
  client-side projections of the event log. A remote command calls its adapter and dispatches at most one optimistic
  action; it never applies its own write. Snapshots only seed projections: `bootstrapReceived` (`get_bootstrap`, which
  then starts the stream from its `seq`) and a feature's history reads (`channelThreadsLoaded`, `threadLoaded`). A
  snapshot can be older than an event that overtook it, so reducers merge (by id, newest activity wins) instead of
  replacing. Reads of non-event-sourced data (server info) store the response.
- **Session:** `SessionGateView` renders the app only after `get_bootstrap` succeeds, else the login screen: "Sign in
  with Google" (a plain link to `/v1/auth/google/start`; the hub redirects back with the cookie set, or with
  `?login_error=<code>`, shown as a notice) and/or dev login, as `list_login_providers` says. Every
  projection slice resets on `signedOut`. The browser is authenticated by the `hub_session` cookie, and the API client
  sends `Hub-CSRF: 1` on every request (the hub rejects unsafe cookie requests without it; see `packages/api/AGENTS.md`).
- **At most one dispatch per handler.** The bus throws on a second one, and every `commands/<name>.command.ts` needs a
  `commands/__tests__/<name>.command.test.ts` asserting the dispatch count (`lint/architecture.test.ts`). Middleware
  may dispatch more.
- **One vocabulary:** a remote command's `type` is the operationId (`get_server_info`), its factory is
  `GetServerInfoCommand`, its handler `createGetServerInfoHandler`.
- **Only adapters do I/O.** `fetch`, `EventSource`, `localStorage`… are denied outside `adapters/`; `openapi-fetch` only
  in `core/adapters/hub-api.adapter.ts`; generated API types (`@/shared/api`) only in `adapters/` and `types/`.
  Adapters throw `HubApiProblem` / `HubUnreachable`; the problem middleware turns them into a failed `CommandResult`
  plus a notice. Never catch them in handlers.
- **Boundaries** (Biome `noRestrictedImports`, see `biome.json`): `core` and `shared` never import `features` or `app`;
  `shared` imports nothing from `core` or the generated API types, and `shared/ui` holds primitives only (button, input, textarea,
  select, combobox, checkbox, switch, dialog, popover, menu, tooltip, toast, tabs, avatar, badge, list, side panel, selectable, card, markdown, code block, visualization, key caps, key sequence listener): anything that knows a feature's data is a view of that feature. `app/`
  holds the composition root, router, store and styles: no folders, use cases or views. Features import each other only via `@/features/<name>` (their `index.ts`).
  Cross-folder imports use the `@/` alias; `../../` is rejected so the rules can see the real target.
- **Views** use one use case and no other hooks, store, services or DI. Static copy is `translate("key")` in the view;
  anything data-dependent arrives formatted in the `viewModel`. Use cases and services never touch Redux or adapters.
  View-model types a view needs (`MessageViewModel`) live in `types/`, because views can't import `services/`.
- **Use cases hold no state.** They wire repositories (reads), services (writes) and handlers. Biome denies `useState`,
  `useReducer`, `useRef`, `useLayoutEffect`, `useContext`, `useSyncExternalStore`, `use`… in `*.use-case.ts`,
  `*.service.ts` and `*.mapper.ts`; a use case may call `useEffect` (start a read, end its view scope), `useCallback`,
  `useMemo` and `useId`, and at most three `useEffect`/`useCallback`/`useMemo` in all. A use-case file defines one
  function, its hook (`lint/architecture.test.ts`).
- **State for one view lives in a slice, by view scope.** A use case takes a scope with `useId()` and ends it on
  unmount (`IViewScopeService.end` → `viewScopeEnded`); scoped slices drop the scope's entries then, so the state lives
  exactly as long as the view did with `useState`. A read's or write's status: `IViewScopeService.track(scope, name,
  request)` and `useRequestStatusRepository` / `useLoadStatusRepository` (only the latest run settles it). A draft,
  form or pending confirmation: a feature slice keyed by scope (`drafts`, `devLogin`, `askConfirmations`) changed by a
  local `change_*` command. DOM work a primitive can own (placing a caret) goes into `shared/ui` (`Textarea`).
- **Mappers are services.** Pure functions that turn store models into view models (and predict, e.g. suggestions)
  live in `services/<name>.mapper.ts`, tested in `services/__tests__/`. A use case calls them; it doesn't map inline.
- **No hardcoded user-facing text.** Biome `noJsxLiterals` catches JSX text; `lint/no-hardcoded-ui-text.grit` catches
  literals in JSX children and in `aria-label`/`title`/`placeholder`/`alt`/`label`. It can't see strings a use case
  builds without `translate()`: reviewers check those. Translate API problems with `problem.<code>` keys.
- **Every user intent is an action, and every action is one command on the bus (ADR-0033, #220).** A discrete intent
  (send a message, open a thread, mark an item done, stop a session, sign out, save a form, copy a code block…) is an
  action (`features/<name>/actions/<name>.action.ts`, `defineAction` from `core/actions`): an id, a label key, where it
  applies (`global` or a context a view published: `thread`, `inbox-item`, `ask`, `sub-agent`), a default keybinding and
  `command(context)`, which returns exactly one command from `commands/` (or `@/core/commands/*.command`), or null when
  the context lacks what it needs. It holds no logic: no `await`, dispatch, hooks, I/O or loops; at most a choice between
  commands of one operation or flattening strings into a payload. `lint/architecture.test.ts` checks its imports and
  body, that its command has a handler, that the registry accepts all actions (duplicate ids and keybinding conflicts
  throw, also at startup in `app/bootstrap.ts`) and that every exported action list is registered in `app/bootstrap.ts`.
  **Typing in a field is a command (a draft change) but not an action.**
  - **Command views (the drill-down, #403).** A command that needs the person to choose from a list, or narrow one, before
    it can run pushes a **view** into the command centre instead of getting a page or a dialog. `defineCommandView`
    (`core/actions/command-view.ts`) declares: an `id`, a `title` (the breadcrumb), a `placeholder`, `source` (`local`: the
    view lists everything and the command centre fuzzy-filters it; `remote`: the feature's own source answers the query,
    debounced and cancellable, no filtering here), an optional `accessory` dropdown, an optional `Detail` pane (shown only when
    the screen is not narrow), the `states` text (idle with help, empty, loading, failed) and `useItems({ query, accessory })`,
    a hook (the feature's use case) that returns `{ state, items, chips?, options? }`. Each item carries its actions as data
    (`{ actionId, data, label, stays? }`: primary `↵`, secondary `⌘↵`, more in `⌘K`): the command centre runs them through
    `IActionService` like any button, so every intent stays an action and one command. A feature registers its view through
    its `index.ts` (`searchCommandView`) and `app/bootstrap.ts` adds it to the `CommandViewRegistry`. The stack is
    `core/actions/command-stack.ts` (pure: `push` carries the typed text over, `pop` keeps it, `Esc` pops and closes at the
    root, or closes at once for a command centre opened straight into a view). Open one with `OpenCommandViewCommand`
    (`@/core/commands`, what `search.open` creates on `/`) or `commandCentre.open` / `commandCentre.push` with `view` (and
    `query`) in the context; a route that is a deep link renders `CommandViewLinkView`. **Use a view when** a command needs
    a list to choose from or narrow; **don't** for a command that runs at once (an action in the root list) or a form with
    several fields (a dialog). `j`/`k` can't move the highlight while the search box has the focus (they are letters): the
    arrows do. The workshop has two demo views (`workshop.local`, `workshop.server`).
  - **Running one is always `IActionService`:** `runById(id, contextOf({ ... }))` (`request` when a view tracks it with
    `IViewScopeService.track`: it is a failed result, never null, when the action can't run). A button, a keybinding,
    a link and the command centre alike. The values the command needs (strings only; flatten ids, bodies, lists) go in the
    context's data. Nothing calls a handler or dispatches directly.
  - **Use cases:** an `on…` handler runs an action, executes a draft/selection command (`changeDraft`,
    `changeConfirmation`, `changeDevLogin`, `change*`, `publish`) or reads (`load*`, `scopes.track` around a read). A
    use case calls a service only for reads and drafts: `lint/architecture.test.ts` fails on any other service method
    (and on a handler that does none of the above). Services keep `load*` and `change*`; never put an intent in one.
  - **Navigation goes through the bus too.** Never render the router's `Link` or call `useNavigate`/`useRouter().navigate`:
    Biome's `noRestrictedImports` forbids them everywhere except `app/router.tsx` and
    `core/adapters/navigation.adapter.tsx` (and a test forbids `router.navigate` outside those and the bootstrap). Use
    `CommandLink` (`shared/ui/command-link.tsx`): a real `<a href>` (middle click, new tab, screen readers) whose plain
    click runs the `nav.open` action → `NavigateCommand`. Build the `href` with `shared/lib/paths.ts`; give the current
    page's link `activeClassName` (and `exact` when only the exact path counts). `NavigationProvider` (root route) tells
    it what "open" means and which path is shown; shared never imports core. Going somewhere from a use case is
    `actions.runById("nav.open", contextOf({ path }))`.
  - **Commands whose handler already used its one dispatch** (an optimistic message) are settled by middleware:
    `createSettleMiddleware` with the feature's settlers (`pendingMessageSettlers`), outside the problem middleware.
  - A view tells the action system what is on screen with `IActionService.publish(scope, contexts, data)` from its use
    case (by view scope, so it ends with the view): `ThreadActionsView` (close, list, `j`/`k`/`g g`/`G` moves),
    the inbox's focused item (`inbox-item`, `ask`), the overview's focused sub-agent. Keybindings are chords (`g i`,
    `mod+k`, `escape`; `shared/lib/chord.ts`), resolved by `ActionRegistry.resolve` (nothing fires while typing in a field
    unless the action says `whileTyping`; only those fire while an overlay is open); `KeySequenceListener`
    (`shared/ui`) keeps the sequence. The composer sends on `enter`/`mod+enter` in its own field (its `onKeyDown`
    runs `message.send`). The command centre and the keyboard help live in `features/command-centre` (Base UI `Dialog`
    and `Autocomplete`; the shell renders `KeyboardSystemView`). `ActionRegistry.rebind` is how people will change keys
    later.
  - **The inventory** (every action, its keys, where it applies, its command) is generated into
    `docs/design/actions.md` from the registry: run `make gen-actions` after adding or changing an action
    (`lint/actions-inventory.test.ts` fails while it is stale). The keyboard help (`?`) lists the same actions.
  - **New action:** add it to its feature's `actions/`, export the array from the feature's `index.ts`, register it in
    `app/bootstrap.ts`, add its label (`actions.*`) and, for a new context, `keyboard.where.*` + `keyboard-help.mapper.ts`,
    test it in `actions/__tests__/`, run `make gen-actions`.
- **Lists have one selection model (#222).** A list view's use case calls `useListSelection(scope, rows)`
  (`core/actions/use-list-selection.ts`) with its rows in the order shown (several sections are one list), spreads
  its `handlers` (`onSelect`) into its own and gives the view `selectedId`; the view draws each row as a `Selectable`
  (`shared/ui/selectable.tsx`, or `ListRow`), which makes the selected row visible (`data-selected`, `aria-current`),
  moves DOM focus and scroll to it and tells the list when focus or a click arrives inside it. The selection is a
  view-scoped slice (`core/store/selection.slice.ts`, `ChangeSelectionCommand`, `ISelectionService.changeSelection`:
  a `change*` like a draft), the hook publishes the `list` context (`listScope`, `listIds`, `openPath`) plus the
  selected row's own contexts (`inbox-item`, `ask`, `sub-agent`, `work-session`, `grant`) and values, and the `list.*`
  actions (`j`/`k`/`g g`/`G`/`enter`, `features/shell/actions/list.action.ts`) move the selection or open the row. A row's
  own actions are ordinary actions with their own context (`inbox.done` on `inbox-item`); give a new list its rows'
  contexts through `ListRow.itemContexts`/`itemData`. `enter` on a link or button is theirs, not the list's
  (`KeySequenceListener`). The open thread's list keeps `thread.*` (the selection is the open thread).
- **Components and the workshop (#214):** every shared component is in `shared/ui` on Base UI (behaviour) with tokens
  (`field-styles.ts` holds the shared field, popup and popup-item looks); none holds copy, the caller passes labels
  (`translate`). A menu item's `onSelect` is an action run through `IActionService`, like any button. The dev-only
  **workshop** (`/workshop`, `features/workshop`, only the dev server and a `VITE_WORKSHOP=1` build; the e2e build has it)
  shows every component in every state; `e2e/workshop.spec.ts` checks and screenshots it in light, dark and high
  contrast (`DOC_SCREENSHOTS=1` writes `docs/screenshots/214-workshop-*.png`, the only images a doc references, `UPDATE_WORKSHOP_BASELINES=1` records this
  platform's baselines; baselines are per platform and compared only where they exist). Add a component → add its states
  to the workshop. The thread's side panel (`ThreadSidePanelView`, from `xl`) is built from `SidePanel`.
- **Design system:** the design language is `docs/design/04-design-language.md`. Tokens are three layers (DTCG) in
  `src/shared/design/tokens.json`; the colours of the light, dark and high-contrast themes are generated in OKLCH from
  base, accent and contrast by `src/shared/design/theme-generator.ts` (AA by construction, tested). `make gen-tokens`
  writes `src/app/tokens.generated.css` (a test fails while it is stale); `src/app/styles.css` only imports it and holds
  the base layer. Components use semantic classes (`bg-surface`, `text-ink`, `bg-accent`, `border-line`), never raw
  palette colours or `oklch()` literals. The theme is an action (`theme.set`, `theme.cycle`; `features/theme`), kept per
  browser and applied as `data-theme` on `<html>` (an inline script in `index.html` applies it before paint). Fonts are
  self-hosted (`app/fonts.css`), icons come from `shared/ui/icon.tsx` (Lucide, the only importer of `lucide-react`).
  Base UI (ADR-0033; `@radix-ui/react-slot` stays for `asChild`) provides behaviour; nothing comes from any company's
  design system, theme or branding.

## Narrow screens (#292)

One cut at 768px (`narrowBreakpoint`, Tailwind's `md`), docs/design/04 §10a. Layout is CSS; `core/store/layout.slice.ts` (`narrow`,
`drawerOpen`, reported by `core/adapters/viewport.adapter.ts`, the only listener of the viewport) only tells use cases which
shell to draw. `AppShellView` draws the sidebar beside the page, or below 768px a top bar with ☰ and the sidebar in a drawer
(`Dialog placement="drawer"`, kept mounted: its content loads what links use). The thread's side panel is a bottom sheet
(`placement="sheet"`: scrim, ✕, `Esc`, drag the grabber down). The drawer is the `drawer.open`/`drawer.close` actions
(context `narrow`, `g m`). `--app-height` (the visible height, `startVisibleHeightAdapter`) keeps the composer above the
on-screen keyboard. Controls are at least 44px (rules at the end of `styles.css`), fields 16px. `e2e/narrow.spec.ts` is
the `phone` Playwright project (390×844, touch); `make e2e E2E_ARGS="--project=phone"` runs only it.

## Feature checklist (D2, #234)

The pull request template carries the same list; tick what applies, say why for what doesn't.

- [ ] **Place:** the feature's route is a place in `docs/design/05-information-architecture.md` (section 2 table and the `ia-routes` list; `lint/ia-routes.test.ts` fails otherwise), with a reload-safe URL and a glossary-term title.
- [ ] **Actions and keys:** every intent is an action with a `nav.*`/command entry, so it is in `⌘K` and the `?` help, and `make gen-actions` is run (see Actions above, `docs/design/actions.md`).
- [ ] **States:** empty (what lands here and the one next action), loading and error are designed, not blank (`docs/design/04-design-language.md`).
- [ ] **i18n:** no literal UI text, copy in `core/i18n/en.ts` (ADR-0019).
- [ ] **Themes:** checked in light, dark and high contrast; the CI preview artifact has the screenshots (`make preview PR=<n>`), none are committed.
- [ ] **Workshop:** each new shared component and its states are in `/workshop` (Components and the workshop above).
- [ ] **Tests and roadmap:** Vitest/Playwright per step 6 below; `docs/ROADMAP.md` updated or `Roadmap: no change (<why>)`.

## Adding a feature

1. `src/features/<name>/{adapters,commands,repositories,services,store,use-cases,views,types}` as needed, plus
   `index.ts` (public surface) and `<name>.feature.ts` (registers tokens and handlers). The layout is checked:
   `use-cases/` holds only `use-<name>.use-case.ts`, `views/` only `<name>.view.tsx`, `services/` only
   `<name>.service.ts` and `<name>.mapper.ts`.
2. Register it in `app/bootstrap.ts`; add its reducer to `RootState` and `createAppStore` in `app/store.ts`.
3. Projecting events? Export the types (`channelEventTypes`) and pass them to the SSE adapter in `app/bootstrap.ts`.
   Reset the slice on `signedOut`; seed it from `bootstrapReceived` or a snapshot action if it needs history.
4. Copy goes into `core/i18n/en.ts` as `<area>.<thing>` keys.
5. Every discrete user intent the feature adds is an **action** (`actions/`, see above): its buttons, menus and links
   run it (`actions.runById`, `CommandLink`), never a service or the router directly. Register it, then `make gen-actions`.
6. Vitest for handlers (dispatch count), services and mappers, reducers (given events → state), each in a
   `__tests__/` folder inside the layer folder it tests (`store/__tests__/x.slice.test.ts`); a test reaches the rest
   of its feature with `../../<layer>/…`. Playwright for the view and its use case.

## Pitfalls we hit

- **SSE frames are named** (`event: channel.created`), so `EventSource.onmessage` never fires. An event type nobody
  subscribes to never reaches the store (the browser's `Last-Event-ID` still advances, so resuming stays exact).
- **`EventSource` gives up on a non-200** (e.g. 401 when the session expired): the status goes to `closed` and stays
  there. Only network drops are retried by the browser (`reconnecting`).
- **`unwrap` needs a body:** use `unwrapNoContent` for 204 operations (`delete_session`).
- **StrictMode runs effects twice in dev**, so a use case that loads on mount executes its command twice. Keep reads
  safe to repeat, and never execute a remote write from an effect (each execution gets a fresh idempotency key).
- **Controlled inputs over store state need a synchronous dispatch:** a draft's `onChange` executes a local command,
  and the bus reaches its handler (and the dispatch) before the first `await`, so React re-renders the input in the
  same event and the caret stays put. Don't put an `await` in front of a local handler's dispatch, in middleware or
  in the handler.
- **Biome overrides don't merge rule options:** for the same rule the last matching override wins. A new
  `noRestrictedImports` override must repeat the base patterns or it silently drops them.
- **GritQL regexes:** a capturing group counts as a variable and breaks the plugin; use `(?:…)` and anchor with `^…$`.
- **The e2e build records commands:** `playwright.config.ts` builds with `VITE_COMMAND_SPY=1`, which makes
  `app/bootstrap.ts` push the type of every command that ran (never payloads) onto `window.__hubCommands`: assert
  "a click navigated through the bus" with it (`e2e/actions.spec.ts`).
- **No fixed waits, no `.first()` on role queries in e2e:** wait on state (`expect(...)`, `expect.poll`,
  `waitForResponse`, or `animationsDone`/`renderSettled`/`quietPeriod` from `e2e/settle.ts`), never `waitForTimeout`
  (a lint test forbids it). `getByRole(...).first()` picks one of several matches silently; name the one you mean
  (`name`, `within`). 55 existing uses are counted per file in `lint/e2e-fixtures.test.ts` and can't grow. CI retries
  once, so a flaky test is a green run: the `web` job lists them in its summary (`make e2e-flaky`) and fails over a
  budget of 1.
- **Playwright runs against `vite preview` with no API proxy:** mock every `/v1` call (`e2e/hub-mocks.ts`, typed from
  `schema.gen.ts`); `mockSession` signs the page in. Playwright answers a request only as a whole, so
  `mockLiveEventStream` publishes events on the browser's next reconnect (a short `retry`). `make dev-web` proxies `/v1`
  to `HUB_SERVER` (default `http://127.0.0.1:8080`), so the session cookie is same-origin. `make build` embeds the
  built app into `bin/hub` (`hub-server serve` serves it at `/`; `make build-web` copies `dist/` into the hub's package
  `webembed`, build tag `webembed`).
