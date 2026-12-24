 **In a channel** (#769): `run_command` also starts a thread: with `space` (a channel's id), `title` and `repo` it posts the root and records the invocation in one command and resolves to the new thread's id (`RunCommandCommand` returns it); `extensions.run` takes them as `spaceId`, `title`, `repo` and says a command needs a thread only when it names neither a thread nor a channel. The New thread form (`new-thread`) is what runs it; its fields are `ArgumentFieldsView`, which the command centre's form shares.# Web features: current state

What each feature of `apps/web/src/features/` shows, which operations and events it uses and where it starts. This is
the **current state**, not a history: when a feature changes, change its section. What an agent must know *before
changing web code* (layers, invariants, pitfalls) is in [`apps/web/AGENTS.md`](../../apps/web/AGENTS.md); the places and
routes are in [05-information-architecture.md](05-information-architecture.md), every action and key in
[actions.md](actions.md) (generated), the thread screen in [03-thread-ui.md](03-thread-ui.md).

Common to all of them: state arrives only as events (`eventsReceived`), a read of non-event data stores its response, and
a feature that reads something an event can change reads it again after that event (never polls).

## server-info
The reference feature (View → Use case → Service → Command → Handler → Adapter). Reads `get_server_info`, quietly, when the
page opens, when the event stream reconnects and after a long absence (`appView.longAbsences`). `versionChange` (ADR-0032's
window) decides: nothing, a Reload toast or a blocking dialog. `app.reload` is the only way to reload, never automatic; composers
keep their text per tab (`draft-storage.adapter`, session storage) so a reload brings it back.
Settings → About, "This hub" (`ServerInfoView`, #813): the version and `release` or `dev build` (`get_server_info`'s `build`, not dev *mode*, which keeps its badge),
then, for a release with a public URL, the one install command to copy (`machines`' `CommandView`) to add another machine; a dev build says it has no installer.

## session
Login gate (`SessionGateView`: Google and/or dev login as `list_login_providers` says; `?login_error=<code>` is shown as a
notice), sign-out and Settings → Profile. `session.setName` → `set_me` with `If-Match` = `user.version`; a 412
`user_version_mismatch` reads `get_me` and the form says so. Signing out runs the `ISignOutHooks` (core) before `delete_session`;
a hook that fails never blocks it.

**Names follow two events** (`user.profile_updated`, `agent.profile_updated`): `core/store/name-changes.ts` turns an event into
a `NameChange`, `shared/lib/actor-names.ts` applies it in every slice that holds actors, no refetch. A person's rename also
renames their agent while it carries the derived name. A named agent is never shown alone: `Agent` badge and "on behalf of
<owner>"; your own sidebar row stays "My agent".

## channels
Reference event projection of spaces (channels and direct conversations), threads and messages.
- A `Channel` has `isMember`, `memberCount` (`space.member_joined|left`) and `notify`. `join_channel` and `create_channel` predict
  nothing and take `open` ("run a command, then open the result").
- `toThreadTitle` and `toStateLabel` (a thread's title and its "Closed"/"Archived" mark) live here; the sidebar's thread rows (`channel-threads`) and
  the lists share them.
- A thread has a `state` (`open`, `closed`, `archived`) kept by `thread.closed|reopened|archived|unarchived` (a reply to an
  archived thread arrives as `unarchived` then `reopened`). `nothingOpen` is the hub's suggestion, withdrawn by a reply. Reopen
  predicts nothing (closing and archiving are the `thread-lifecycle` feature); `thread.leave` is `Esc`. Lists use `selectLiveThreadsInChannel`; "Archived" is `?archived=true`
  (first page only).
- Mute and follow: `Channel.notify` / `ThreadSummary.notify` (`normal`, `muted`, `following`, yours only) from
  `space.notify_set` / `thread.notify_set` (only events whose `actor_id` is who the web acts as). `NotifyMenuView` runs
  `channel|thread.toggleMute|toggleFollow` (`m`, `f`). A muted channel shows no count, only a dot while a mention or ask is open
  (`selectSpacesNeedingYou`).
- Messages: `message.edited` changes in place, `message.deleted` makes a tombstone, messages carry a `version` so an older snapshot
  never brings back an older one. Reactions (`reaction.added|removed`, idempotent per actor and emoji; a snapshot never drops
  what events brought) are the actions `reaction.pick` (`r`, on the message under pointer or focus; `message-scope.mapper.ts`),
  `reaction.add|remove|close`, nothing predicted.

## stars
Which channels and direct conversations you starred, on the hub, so a star follows you to every browser (#654, #663; IA decision 2).
- Operations: `set_channel_star`, `set_direct_conversation_star` (remote commands with one optimistic dispatch, `starSet`; a refused
  call is taken back by its settler, an accepted one is settled by the event). The action `sidebar.toggleStar` picks the command from
  its context (`spaceKind`: `channel` or `direct`, `starred`: now) and is run by the sidebar's star buttons, the header star
  (`SpaceStarView`) and `⌘K`.
- Event: `space.star_set` (your own unit only; only your own actor's are projected). The `stars` slice holds the starred space ids,
  seeded by the bootstrap's channels, `list_channels` (`channelsLoaded`) and `list_direct_conversations` (a settler on that command),
  and it reads as one list for channels and conversations: `useChatNav` and the header star read `useStarredRepository`.
- **The move** (#663): once the conversations' stars are known, `useMoveLocalStars` (mounted by the sidebar) runs `StarsService.loadLocalStars`:
  `take_local_stars` (local; reads the stars an older version kept in `localStorage` and drops `starred` from the preferences),
  then one star command per entry the hub doesn't have starred yet (a channel by id or by name for the oldest entries, a conversation by
  id; nothing is ever unstarred, so another browser's choices stand; entries that match nothing are dropped). `UiPrefs` has no `starred`.
- Entry points: `SpaceStarView`, `useStarredRepository`, `useMoveLocalStars`, `starsFeature`.

## channel-threads
A channel in the sidebar unfolds into its last threads (#553). Operation `list_threads` with `participant=me` and `limit=5` (your unit's
threads, by your unit's latest message), else without `participant` (the channel's most active), read by `ListThreadsCommand` with
`sidebar` (`sidebarThreadsLoaded`; the cursor of the channel view is untouched) only while the channel is unfolded; `get_thread_activity`
for the shown threads (the working mark). Event `message.posted` (the slice moves a thread of yours to the front: your or your agent's
message, or one that mentions either; a thread it doesn't know triggers a re-read), `thread.archived` and friends through the threads
projection. The fold is `UiPrefs.unfolded` (per channel, per browser; the local command `show_channel_threads`), the actions `channel.showThreads` (`→`) and
`channel.hideThreads` (`←`) in the `channel` context, which the open channel and a focused sidebar row both publish. `ChatNavView` nests
`ChannelFoldToggleView` and `ChannelThreadsView`; `useSidebarRows` gives the sidebar a keyboard selection (`core/actions/use-sidebar-selection.ts`:
the `sidebar-row` context exists only while focus is in the sidebar, then `j`/`k`/`↵`, `sidebar.*`, win over the list's).

## chat
The page of a channel or direct conversation (`ChatView`): with no thread open its timeline (`useTimeline`: top-level messages oldest first,
messages on their way, the header with its actions, and in a direct conversation the composer), with one open the `threads` feature's
`OpenThreadView`. A thread in a timeline opens by clicking anywhere on its row (`Selectable` `onOpen`, #552; the "N replies" link stays the
real link), `j`/`k`/`↵` move through the rows. `channel.toggleArchived` switches the channel's "Archived" filter.

## threads
The open thread (`OpenThreadView`, `useOpenThread`): it fills the page beside a compact list of the space's threads (`[` hides it) and opens
scrolled to `?message=<id>` (`FollowScroll` `focusId`). `ThreadReferenceStatesView` (thread-overview) wraps the thread's messages so a link to a
pull request or issue the hub knows shows as one reference tag with its state and CI (#729); the thread's rows come from `cards`' `toEventRuns`
(the hub's event lines apart and folded when many, #636). Actions: `thread.leave|next|previous|first|last|overview|toggleList`; an open thread
you are looking at is marked read (`useThreadActions`, #238).

## messages
Showing and sending a message. `MessageView` draws it with its author (`author.mapper.ts`, #160), reactions and cards: the `cards` feature
draws those (`CardView`, `toCardViewModels`), and `useApprovalCards` passes it who is looking, a pending answer and the approval handlers. A message
with `answers` (`asks`' `toAnswerLine` and `AnswerLineView`) shows "↳ answer to <question>: <label>" and links to the question (`?message=`);
deleting the question empties `question` on its answers. The answer's `note` (#406) shows under the choice as Markdown.
**A long message folds** (#886): `MessageBodyView` (also for a message on its way) puts the text in `shared/ui/long-content.tsx`. Text taller than 75rem shows its
first 40rem, fading out, and **Show more** / **Show less**; cards, reactions and the answer line stay outside it. Focus or find on something in the hidden part opens
it. Opening keeps your place (a thread stops following its end, `FollowScrollContext`), folding brings the message's start back. Whether it is open is the view's own, forgotten when you leave.
Bodies render only through `shared/ui/markdown.tsx` (sanitized, no raw HTML). ` ```mermaid ` and ` ```vega-lite ` fences are
`shared/ui/visualization.tsx` (ADR-0026; libraries load by dynamic import in `*-renderer.ts`; settings and the inline-only spec
check in `shared/lib/visualizations.ts`). Other fences are `shared/ui/code-block.tsx` (Shiki, dynamic import in
`code-highlighter.ts`, css-variables theme over `--color-code-*`). A drawn diagram or chart has an expand button
(`visualization.expand`, `shift+f` on the block under the pointer or focus): see `visualization`.
Sending is `message.send` (`post_message`, `post_direct_message`, `reply_to_thread`; optimistic `messageSending`, confirmed by
`message.posted`), a refused one stays with "Retry" and "Discard" (`usePendingSends`, `message.discard`). A new thread in a direct
conversation carries `addressed` (the handles of the agents it is for) when its composer shows chips: see `addressed`. The composer under
a thread or a conversation is `composer`'s `ComposerView` (#846); the page passes it where the message goes (`target`), the space and thread,
the label, where it is (`where`) and `startConversation`, how the first message to your own agent starts that conversation (`useSpace`).

## spaces
How you get to a space, and what a page of one reads about it (`useSpace`: its name, where a message goes, its threads and the older ones;
`SpaceLinkView`, `spacePath`).
- The sidebar lists starred spaces first (`starredNavEntries`, #655: channels, then conversations; a shortcut, not a move: #682, the spaces stay in their own sections too),
  then direct conversations (10 most recent, starred or not, plus unread, open: `directNavEntries`) and every channel you are in. A Starred copy has its own row key
  (`NavEntryViewModel.rowKey`, `starred:<spaceId>`) for the `j`/`k` selection and for the fold of its threads (`UiPrefs.unfolded`, `starredRowPrefix`), so unfolding or selecting one never touches the other; star and active mark show on both. `j`/`k` run Starred, Direct, Channels;
  `⌘K` offers `sidebar.toggleStar` ("Star or unstar this space") in a channel or conversation (the open space is published by `useSpaceStar`).
  Stars are the hub's (see `stars`); folds stay in this browser (`UiPrefs`).
  "New" opens the command centre in `chat.direct` (`conversation.new`, `g d`), "+" in `chat.channels` (`channel.browse`, `g c`:
  All / Joined / Not joined, `↵` opens or joins, `⌘↵` joins and stays, no match offers "Create #name"). There are no "All" pages:
  `/direct` and `/channels` redirect home.

The sidebar (`ChatNavView`, `MeNavView`) and the command centre's views of channels (`chat.channels`) and of people and agents (`chat.direct`,
reading `composer`'s `people`) live here.

## direct-conversations
Your direct conversations and who you are and act as: the projection (`list_direct_conversations`, `direct_conversation.created|participant_added`,
`message.posted` for the order; `useConversationsRepository`, `useChatMeRepository`, `conversationLabel`, which the command centre, search and the
scheduled list read). Actions `conversation.new` (`g d`), `conversation.start` (`create_direct_conversation`) and `conversation.loadOlderThreads`
(`list_direct_conversation_threads`).

## composer
Writing a message (moved out of `chat` in #846, behaviour unchanged). `ComposerView` is the always-visible composer under a conversation or an open thread, and `chat` and `threads` call it, through `index.ts`: `enter` sends, `shift+enter` adds a line, `@` suggests people and agents (`suggest`, over the `people` projection and `profiles`' mentionable agents), `/` at the start suggests the extensions' commands (`useSlashCommands`), the split Send button's menu holds Send later (`scheduled-messages`), a text over the message limit (40,000 characters; 4,000 when the reply answers an ask) is said to be too long, and by how much, before you send it (`toTooLong`, #885: Send is off, `↵` does nothing, the text stays), the "For Anna's agent" chip is `addressed`'s, and a quiet line says when the reply answers an open text ask (#271, `message.toggleAnswer`, `mod+alt+a`). **The input is one view**, `ComposerInputView`, on `MarkdownEditor` (#820, ADR-0040, PR 2): the draft's `text` is the Markdown string, the field is the suggestions' combobox (the `aria` prop), the toolbar is on, and it grows to about twelve lines. The editor tells the composer the text before the caret in its block (`onCaretText`: `before` and `atStart` in the draft, which is all `@` and `/` read; `/` only in the first block), a picked suggestion is `CompleteMentionCommand` (the editor replaces what was typed and reports the new text), and the open suggestions take the arrows, `↵`, `Tab` and `Esc` first (`onKeyDownCapture`). `⌘⇧↵` (Send later) is run by the composer itself, since a ProseMirror view keeps every `↵` from the page. **The editor adapter** (`adapters/composer-editor.adapter.ts`, by view scope) is the only layer that touches the mounted editor's handle; the view hands the handle over through `useComposerEditor` (`attach_composer_editor`). Actions: the nine **format actions** `composer.bold`, `italic`, `code`, `strike`, `link`, `bulletList`, `orderedList`, `blockquote` (the block quote; `composer.quote` is the other, below) and `codeBlock` (`⌘B` `⌘I` `⌘E` `⌘⇧X` `⌘⇧K` `⌘⌥L` `⌘⌥O` `⌘⌥Q` `⌘⌥C`, while typing in the composer), each one `FormatDraftCommand({ scope, kind })`: the key, the toolbar's button and `⌘K` run the same command, and the editor stops the key it handles so the binding does not run twice. `composer.mention` ("Add someone" in the thread panel) and `composer.quote` (#752) append to the published draft through `append_to_draft`, `message.toggleAnswer` changes it; the composer publishes the `composer` context (and `composer-ask`) with its draft `scope`. Sending runs `messages`' `message.send` through `IActionService` with the context `toSendContext` builds (also used by `messages`' retry), after marking the space's inbox items done. **State:** `drafts` (what is typed, by the composer's view scope; local commands `change_draft`, `restore_draft`, `append_to_draft` (it also puts the caret in the field); a draft holds `before` and `atStart` instead of a caret offset; kept per tab in session storage under `composer:<space>:<thread|new>`, #284), `people` (everyone in the org for `@`: `list_users`, kept live by `user.joined`; `spaces`' "start a direct conversation" view reads it too, through `usePeopleRepository` and `ListUsersCommand`) and `composerMe` (who you act as and your agent's handle, seeded from the bootstrap, follows a rename, #402; the composer keeps its own like `new-thread` does, so it never imports the pages). Operation: `list_users`. Events: `user.joined`. Public surface: `ComposerView`, `ComposerProps`, `toSendContext`, `SendTarget`, `Person`, `usePeopleRepository`, `ListUsersCommand`, `composerFeature`.

## addressed
Who a direct conversation's messages are for (#833). An agent counts as its owner in a direct conversation (ADR-0008), so a person who opens a conversation through `anna/agent` (the "message" action, `create_direct_conversation`) lands in the conversation with Anna, and a message there does not wake her agent unless it names it. The feature's settler (`addressedSettlers`, on `create_direct_conversation`) notes the agent handles the conversation was opened with, by conversation id (`addressed` slice), and the composer of a new thread there (`useAddressed`, called by `composer`'s `useComposer`; a reply, a channel and the conversation with your own agent have none) shows a removable chip "For Anna's agent" above the input (`AddressedChipsView`, on `shared/ui/removable-chip.tsx`). While it is there every message, and every scheduled one, sends `addressed: [anna/agent]` (`post_direct_message`; a failed message keeps it for the retry); removing the chip (`change_addressed`) makes the messages go to Anna only, and opening the conversation through her agent again brings it back. The chip is kept for the tab like a draft (`keep_addressed` writes, `restore_addressed` reads, session storage under the conversation, `adapters/addressed-storage.adapter.ts`). Typing `@anna/agent` keeps working as a mention. Operations: `create_direct_conversation`, `post_direct_message`. The specimens are their own feature, `addressed-specimens` (the chip alone, with several agents, on a phone; three themes).

## thread-lifecycle
Closing and archiving a thread (#287, #545, #584). Operations `close_thread`, `archive_thread` (both with `open_asks`), events
`thread.closed|archived` (the thread's state itself is the channels projection; this feature only ends a pending question).
Actions: `thread.close` (`x`) and `thread.archive` (`shift+e`) on the open thread (`thread` context), `thread.closeSelected` and
`thread.archiveSelected` on the thread selected in a channel's list (`thread-row` context, published by the chat timeline's rows),
and the header's Close button and Archive icon button (`ThreadLifecycleButtonsView`). The commands send `open_asks: refuse`
first: the adapter turns the 409 `thread_has_open_asks` into the open asks (so no problem notice), and the handler's one
dispatch is the confirmation (`closeConfirmations` slice, by thread). It shows as a banner in the thread
(`ThreadCloseConfirmationView`) with "Close anyway" (`thread.confirm`: the same command with `anyway`, `open_asks: cancel`) and
"Keep it open" (`thread.keepOpen`). Started in the command centre (it adds `origin: command-centre` to the context of what it
runs), it is asked there, in the `thread.closeConfirm` view, once (`thread.confirmShown` hands it to the thread). The events
`thread.closed|archived` end the question. Nothing is predicted: the state, the inbox marker (`inbox.item_done`) and the channel
list change when the events arrive.

## cards
Draws the cards a message carries (ADR-0026, GLOSSARY "Card"): `services/card.mapper.ts` maps a card's `type@version` and data to a
view model (a card of an unknown type or with data of the wrong shape isn't drawn: the message body stands for it), and
`views/card.view.tsx` picks the design-system component (`views/*-card.view.tsx`: approval, handoff, facts, link, table,
chart; an old `status@1` card is `status-note.view.tsx`, one line to the thread's Overview, #600; a `command_result@1` card is handed, with its message's id, to `command-runs`' `CommandResultCardView`, #752; a `design@1` card is handed its entries to `designs`' `DesignCardView`, #786). Copy is `card.*`. No events, commands or state of its own: the approval card's buttons call handlers `messages`' `useApprovalCards` gives (its
`answer_ask` actions and confirmation), and the `handoff@1` and `approval@1` cards arrive as `message.card_updated|posted`, which
`channels` projects. The hub-only `external_event@1` card (#636, ADR-0037 decision 2) is an **event line**: `external-event-card.view.tsx`
draws one compact, source-marked entry ("GitHub · merged", then the item as one reference tag with its title, its state now and, after a finished CI, its
outcome (#729, #835, `referenceTag` of `references`); a Linear comment names its issue in words instead and keeps the issue's title as a line (it has no tag); "withheld: secret
detected" says a title held a secret), never a person's message. `toEventRuns` turns a thread's messages into rows: event lines that follow
each other are one `events` row, folded into "N events from GitHub" (`<details>`, no state) from four on (`EVENT_FOLD_AT`); `EventRunView`
draws it, and the thread's `?message=` focus opens the fold it is in. Public surface: `CardView`, `EventRunView`, `toCardViewModels`, `toEventRuns` and the card types.

## repos
The org's repo list and the repo picker. Settings → Hub → Repos (#617, `ReposSettingsView`, `g h`, for everyone to read; Add and
Remove only for admins, read from `me.user.role`, the hub refuses anyone else) lists the repos (`list_org_repos` → name, short remote
with the whole one as hint, default branch, who added it and when from `list_users`, `repo.added`'s actor, and a rename) and what runners
report that no admin added (`list_repo_suggestions`, with the agents that report it; read again after a `repo.removed`, which may make a
repo a suggestion again). `repos.add` (`add_repo`: the form's `remote`, `name`, `defaultBranch`; a suggestion's Add sends only the remote;
the draft is per view scope) and `repos.askRemove` → `repos.remove` (`remove_repo`, a confirmation that says channels and threads keep the
repo and read it as removed) predict nothing: `repo.added` and `repo.removed` change the list and the pickers (`repos` slice) and flip
`repo_removed` on the channels and threads that keep the repo (`channels`, `threads` slices), so the channel header's repo tag and the
thread header say "removed". The server's errors (`invalid_repo`, `repo_already_added`) are the problem notice, with the hub's hint. `list_org_repos` (a read of `list_repos`, active ones, all pages: `unknown_repo` accepts only the org's list, what a
runner reports is just a suggestion) feeds two command views: `repos.channel` (`↵` is `channel.setRepo` → `set_channel_repo`, nothing predicted, the
header follows `channel.repo_set`) and `repos.composer` (`newThread.setRepo`, a change of the New thread form's draft, #769). `channel.chooseRepo` is in the channel
menu, `⌘K` and the repo tag after the channel's title (#604: `ChannelRepoTagView`, "No repo · Set repo" for members, nothing for a
viewer who isn't one); `newThread.chooseRepo` is the New thread form's Repo field (and `⌘K` while it is open). The draft's `repo`
("" follows the channel) is sent with `post_message` or `run_command` only when it differs. The thread header shows the repo short, remote as tooltip.

## placements
Settings → My agent → "Where your agent works" (#618, `PlacementsView`, under the swarm settings; the glossary's Placement, the UI never says
the word). Per runner of yours (`useRunnersRepository` from `agent`, which now also keeps `can_serve` and `managed_clones_bytes`) and per org repo
(`useOrgReposRepository` from `repos`): **Automatic** or **This folder** with a path field. Reads: `list_runners`, `list_repos`,
`list_runner_repo_placements` (one per runner, the `placements` slice; a runner registered while the page is open is read too). Intent:
`settings.runner.placement` (`set_runner_repo_placement`, person-only, no key): Save for a folder, and Automatic when a folder is saved;
choosing Automatic with nothing saved, or This folder, only changes a draft (`change_placement_draft`, per view scope and row, dropped when
the row's `runner.repo_placement_set` arrives). Nothing is predicted: `runner.repo_placement_set` (a new folder resets the check) and
`runner.repo_placement_checked` (the daemon's report: ok, not_found, not_a_repo, different_remote, or environment, which makes the row
read-only) change the slice; events of a runner not read are ignored, so another person's folder never lands. A saved folder shows
"Waiting for the daemon…" until the check, "offline" wording when the runner is; a typed change hides the old check until saved. Each runner
says the disk its clones use (`formatBytes`) and each row whether the repo is checked out, cloned at the first wake, or not available.
Empty: no runner; no org repos (a link to Settings → Repos). Loading and error with Try again.

## asks
How an ask looks to the person answering (#621, #609), and how a message that answers one says so (`toAnswerLine`, `AnswerLineView`, #387, drawn by `messages`): `AskView` (answers, confirmation, note field `AskNoteFieldView`, and the context) on
the inbox item, `AskContextView` and `toAskContextViewModel` shared with the `approval@1` card in `cards`. An agent's ask carries a
context, an analysis per option and a recommendation (the `Ask` resource, `ask.created`; the `inbox` slice keeps them as the ask's
`detail`, and `useAskDetailsRepository` hands them to the message cards by ask id). Folded: the recommendation (two lines at most) and
"Show context" (`aria-expanded`). Open: the context and each option's analysis (a grid, side by side where there is room), through
`Markdown`; `no_code_reason` as a quiet line. Below 768 px the open context is a `Dialog` sheet and the answers are **pinned at its
bottom**; an answer on its way folds it. State: `askContexts` slice (ask id → open), `change_ask_context` (local), action
`ask.context` (`space`, context `ask`: the inbox publishes it for the selected item). Asks without context (people's) have no
"Show context". An approval card whose ask the inbox doesn't have (a deep link before `list_inbox` loaded, an answered ask, an ask you may see
without being asked) reads it by id once, `get_ask` (`useAskReads`, `askReads` slice: ask id → what it carries, or null; a 404 only means
no "Show context"), and the inbox's ask wins where both have it. Once answered, the card shows the note the answer came with under its
status (#734, Markdown cut to four lines): the `askAnswerNotes` slice (ask id → note) from `ask.answered` (its `note` and the answer message's id)
and from `get_ask` (`Ask.answer_note`), dropped on `message.deleted` of the answer message (an ask read by id doesn't name it: a message
deleted in its thread by the person who answered drops it), so the note never outlives its answer (#406). Copy `asks.*`.

**Answering an ask (#292, #406, #90; moved here from `inbox` in #785).** Answering an ask that can be undone is queued:
`ask.answer|approve|deny` run `queue_answer_ask` (a `pendingAnswers` entry and a 5 s timer, `pending-answer-timers.adapter.ts`);
`PendingAnswersView` (toast: Undo `mod+z` as `ask.undo`, "Send now" as `ask.sendNow`) runs `undo_answer_ask` or
`send_answer_ask_now`; when the timer ends `answer_ask` goes out and the entry stays `sending` until `ask.answered` (a failed
send gives the ask back); `pagehide` sends what waits. Irreversible asks confirm first (`change_ask_confirmation`, the
`askConfirmations` slice by view scope) and run `answer_ask` at once. A choice or approve ask takes a note: "Add a note"
(`ask.note`, `n`) opens a field, the text is a draft (`change_ask_note`, the `askNotes` slice by ask id) that goes with the
answer as `note`; the draft leaves with the answer, so Undo takes the note back with it, and the toast says "Answered: B, with a note". The inbox and the message cards read these
through `useAskConfirmationRepository`, `useAskNotesRepository` and `usePendingAnswersByAskRepository` and change them through
`AsksService`.

## inbox
Projects `inbox.*`. An open thread reads itself while the app is in view: `thread.markRead` → `mark_thread_read` up to the sync
cursor plus `notifications.closeThread` (`core/adapters/app-view.adapter.ts` reports visibility and focus). Items leave
optimistically, asks never. Answering an ask is `asks`' (below): the inbox item draws the buttons and its note field and publishes the selected ask for
`ask.answer|approve|deny|note`. "Add a note" (#406, #587) opens a field below the options, on the inbox item and on the `approval@1`
card (`AskNoteFieldView` in `cards`). `ask.approve`/`ask.deny` (`a`/`d`) send the note typed so far too: the selected item
publishes it as `note` (#734).
`ThreadLinkView` resolves `/threads/$threadId` (a push names only the thread).
An item of kind `scheduled_message_failed` (#309) tells you a message you scheduled wasn't posted. It is about no message: `list_inbox`
embeds `scheduled_message` (a live one gets its text and reason from your own `message.scheduled|schedule_edited|schedule_failed|
schedule_cancelled` events, the `scheduledNotes` of the `inbox` slice, forgotten when posted or cancelled). The row has an icon, "Couldn't
send your scheduled message", where it was going, the reason in plain words per failure code (`inbox.scheduled.reason.*`; an unknown code
shows the hub's message) and the start of the text. "Open scheduled messages" goes to `/scheduled`, not to a thread; it marks no space
or thread unread, and marking a thread read never takes it away. Cancelling the scheduled message makes it done.

## notifications
Queues new `inbox.item_created` items (never a snapshot's backlog) and shows them through the browser notifier when the person
opted in and the app is not in view. **Web Push** is the second opt-in: `get_push_config` (read quietly, `push` slice) shows
"When AI Hub is closed" in Settings → Notifications only when the hub has VAPID keys. `push.enable` runs `add_push_subscription`
(permission, register `public/push-sw.js`, subscribe, send `toJSON()`; a browser that says no is a state, a hub that refuses
drops the subscription), `push.disable` runs `remove_push_subscription`. The subscription id is kept per browser and per person
(`push-browser.adapter`); the sign-out hook removes it while the session can still authorize that. The worker is a plain file (no
build, tokens, cookies, caching or requests): it picks text from the push's `kind` (a push never carries content), with its texts
passed in its URL (`/push-sw.js?t=<json>`, `toPushTexts`) so the words stay in `translate`. It also owns the mute and follow menu of a channel or thread (#295: `NotifyMenuView`, `toNotifyViewModel`, copy `notify.*`), which `chat` and `threads` draw in their headers and `spaces` in the sidebar.

## references
The pull requests and issues a thread references (#636, ADR-0037), as the Overview lists them and as the tags of their links. `references` of
`get_thread_overview` carry `state` (open, draft, merged, closed; `unknown` when neither the org's GitHub connection nor a `link@1` card
says), `source` (`webhook`, `fetch`, `card`), `title`, `author`, `reviewers`, `withheld` and `linked_by`. `referenceRow` words them
("Opened by anna · Review asked of bob, carol", "Linked in a message", "withheld: secret detected"); `referenceTag` makes each one
reference tag's view model (#729, `shared/ui/reference-tag.tsx`: a pull request split, label | title | state | CI; an issue, GitHub or Linear, a
rail with the circle dot, the check once done; no state part while it is unknown), which the Overview's row draws around its link.
The tag's label is short (#754): a GitHub or Linear mark and `web-app#812`, `#826` or `ENG-1235`, the full name ("acme/web-app#812, pull
request on GitHub") its tooltip and accessible name, the repo cut before the number; the tag draws it inside the link its caller gives
(`LinkedReferenceTag` for a `Reference`). An issue's state is its `status` in GitHub's or Linear's word, its tone and glyph from `state_type`
(GitHub's category or Linear's state type, #761; never the name), open or closed without one;
The tag's `title` (#835) is the item's, cut with an ellipsis at `--reference-title-max` (24ch) and by the width the line has, before the repo, never the number, state or CI; its full text joins the name ("acme/web-app#812 Fix the login, pull request on GitHub"); null while unknown or when `withheld` includes `title`, and the tag is as it was. It is the one place a title is drawn: the Overview's row, an event line, the command result card and the `⌘K` reference picker have no second copy, and a rename (`thread.linked_item_changed`) moves it live.
`toReferenceStates` keys the tags of the known states by repo and number (`itemKey`) for `shared/ui/reference-link.tsx`'s
`ReferenceWithState` (`ReferenceStatesProvider`, drawn by `Markdown`).
A commit (#850, `kind: commit`, `sha`, number 0) is a split tag with no state or CI, keyed by `commitKey` (repo and sha) instead; see `pull-request-diffs` below.
`withLinkedItemChange` applies `thread.linked_item_changed` to the references a thread holds. No state of its own (the slice is
`thread-overview`'s), no commands. Copy is `overview.references.*`.

## work
The home page `/`: work in progress (`get_work_status`, derived by the hub from sessions, asks and handoffs; session, ask,
handoff and card events make it read again), plus your agent's swarms at work (`list_swarms`; "stop sub-agent" is `stop_swarm`
with `sub_agent`). "Stop session" is `stop_thread_session` (a running turn is asked to stop; an unheld one ends).
`session.choose`, `subAgent.choose` and `grant.choose` (in `agent`) open the command views `work.sessionsToStop`,
`work.subAgentsToStop`, `agent.grants`. `↵` on a session or sub-agent is `…confirmStop`, which sets `work.stopConfirmation` so
`StopConfirmationView` asks first; `↵` on a grant is `grant.revoke` at once. `shift+x` on a selection is the same stop.
A session of your own agent that acted before saying what it would do (#608) carries a quiet note (`ActedNoteView`, from `agent`), the tool on hover; it comes from the cockpit's sessions, not from `get_work_status`, so `thread_session.acted_before_saying` doesn't make the work read again.
Entry point of onboarding: `GetStartedCardView`.

## agent
Your agent's cockpit `/agent`: shows "acted before saying what it would do" (#608) per session and, above the list, how many open sessions have it (ended ones aren't counted); projects `thread_session.acted_before_saying` (+1 turn, last tool) and `runner.*`, `thread_session.*`, `wake.grant_*` (your thread grants; a new grant is read
again). Others' presence: `get_agent_presence`, read again on `runner.presence_changed`. Your agent's runners (`list_runners`, kept current by `runner.*`, no polling;
the hub derives each one's `health` when it reads the runner and no event carries it, so `runner.inventory_reported` (a daemon's new version or checks), `runner.registered` and a runner going offline mark them stale and
the list is read again after a short pause)
are `RunnerListView`: the `machines` rows with loading, failed (retry) and empty (`RunnerCommandsView`); `/agent` shows it under "Runners" and Settings → My agent as the
"Your machines" card (`YourMachinesCardView`, #813).

## machines
One row for a machine your agent runs on (#813, `MachineRowView`): name, online/offline with since (or, offline, last seen), harnesses, sandbox, repos, the `hub` version, the setup checks
(`MachineChecksView`: each ✓ or ✗ with what was found and, for a ✗, the command that fixes it; when the hub says all pass, one quiet "All checks pass" line instead) and the keep-awake switch. A leaf feature: `agent` draws the list from the runners
it holds, `onboarding-proof` draws the same check lines (and `FactView`, `CommandView`) in Get started, so the three never differ. The hub decides every ✓ and ✗ (ADR-0018):
`MachineSource.version`, `.checks` and `.healthy` carry it (the runner's `setup.version` and `health`), and the row shows none of them while they are absent.
The workshop's specimens (`machines-specimens`): online, offline, outdated with `hub update`, a failing check with its detail and fix, nothing reported, no machine, a phone's width.

## profiles
`/agents/$agentId` (`get_agent_profile`; `agent.profile_updated` changes name and written part, the hub derives the repos),
read-only with "Edit in Settings" for the owner. The one editor is `AgentProfileEditorView` in Settings → My agent (the name,
"" returns to the derived one; `name_taken` shows its hint at the field through the draft's `problem`).

## swarms
`/swarms/$swarmId`: a swarm channel, read-only (`get_swarm`, `get_thread` per sub-agent; any `swarm.*` or message event reads it
again; only the swarm writes). `/agent/settings`: models and the sub-agent limit (`get_swarm_settings`, owner-only
`set_swarm_settings`, drafts by view scope; `swarm.settings_updated` changes them in place).

## onboarding
"Get started" `/get-started` (`get_onboarding`, `dismiss_onboarding`). The hub derives it from events, so the client never
predicts: an event that can tick an item, or returning to the tab (`hub login` leaves no event), reads it again. Other features
embed its empty states (`SelfChatEmptyView`, `InboxEmptyView`, `RunnerCommandsView`). Commands come from the hub, never the app.
The page shows the proof steps (below) in place of the items they prove (`hub_login`, `runner`, `first_message`, `first_answer`), and
All set after the list; the card on the home page keeps counting the hub's items.

## onboarding-proof
The checklist's proof steps (#800): **Set up your machine** (the one `curl -fsSL <hub>/install | sh`, copyable; ✓ when the
CLI signed in and a runner is registered; a hub that isn't a release build has no installer, and the step says to build hub from a checkout),
**Your agent is running** (live: online, last seen, the daemon's `setup` checks each ✓/✗ with its fix command, drawn by `machines`' check lines (`MachineChecksView`), plus the `versions` check the
hub derives; ✓ only online with every check passing, and it shows again if that breaks), **Test it** (a prefilled, editable first
message to your agent; then four stages, waiting for your machine → picked up by `<runner>` → your agent is
working → answered in `N` s; a stalled stage says why: machine offline → `hub daemon status`, session failed → its error and
`hub doctor`, usage limit → a link to the inbox, where the ask is), then **All set** (hub version, runner, harness).
The hub decides every ✓ (`get_onboarding_proof`, mapped in `adapters/proof.adapter.ts` to `OnboardingProof`, `types/proof.types.ts`); the web
words it. **The page reads the proof, it doesn't poll it**: when it opens, when an event that can change it arrives (`store/proof-events.ts`:
the runner registers, goes offline or reports its setup; the test's session starts, works, fails or is released; a message or an ask is
posted), when the person comes back to the tab (`hub login` leaves no event), and once right after sending the test. **Test it is a normal
message**: the use case starts the conversation with your agent (`conversation.start`, which finds the one that exists) and posts into it
(`message.send`), as the composer does; there is no verb of its own. `me` (who the message is from and to) seeds from the bootstrap.
The specimens are their own feature, `onboarding-specimens` (`OnboardingSpecimensView` in the workshop, drawn from
`services/proof-samples.mapper.ts`): each step ✓ and ✗, the stages, a stall for each reason, All set and a phone's width.

## handoffs
"Hand off" in a channel thread's header. `handoff.choose` (button, and "Hand off a thread…" in `⌘K` while a channel thread is
open) opens the `handoff.agent` command view (other people's agents from `list_agents`, never your own, none without an owner;
fuzzy over name and expertise; detail pane is the profile; `⌘K` has "Open profile"). `↵` is `handoff.compose`: a dialog kept per
thread (`handoffs.drafts[threadId]`); `handoff.create` sends `create_handoff`. Nothing is predicted: the `handoff@1` card arrives
as `message.card_updated|posted` and `cards` draws it (`handoff-card.view.tsx`; the PR link is a link only when http(s)).

## activity
What agents do in a thread, under its last message. `get_thread_activity` seeds it (quiet), then
`thread.agent_activity_changed` carries each agent's whole state (unknown states are ignored, idle removes the line).
`toActivityIndicator` derives one line per agent (max 3, then "+N more"), our verbs `indicator.verbs.*` shuffled per turn; the
rotation and clock live in `shared/ui/working-indicator.tsx` (none under `prefers-reduced-motion`), so the view model has no timers.
"Try again" under a failed turn is `message.send` of a reply mentioning the agent, so the hub decides again.

## thread-overview
The thread's Overview (#548, #652): `get_thread_overview` (the status and goal, agents, waiting on, PRs and issues (`references`, #636: live state, who opened it and who was asked to review, "No live events" while the connection's `live_events` is false), participants, topics), read
when the panel opens and, after a 400 ms pause, when an event in `threadOverviewEventTypes` arrives (the slice only counts them
per thread, `revisions`, and `anyRevision`; the overview is never projected, with one exception: `thread.linked_item_changed` (#636) is applied to the thread's `references` in place by the slice (`withLinkedItemChange`) and makes no read follow, so a tag moves from open to merged live). The web asks for no activity (`activity_limit=0`); the API keeps it for `hub read --overview`. With no Overview read yet (the panel isn't shown, below `xl`) `ThreadReferenceStatesView` reads one after a pause the panel's own read cancels, for the tags in the messages.
The head (`SummaryHead`, beside the thread and in the phone's sheet): one row, **Overview** (not the thread's title; the sheet's own title says it on a phone, where the row starts with the status), the status badge and the hide button, each centred in the icon button's height; the tags under it: `Agents: n · n working` (#690: every agent that took part, the agents among `participants` joined with `agents` by id, each once, plus the sub-agents at work (`requested`, `running`, `stopping`) of the swarms led from the thread (`sub_agents`, #612); `· n working` counts the agents in a turn (the activity, except a failed or stalled one) and the running sub-agents, and is left out when none is; neutral, amber when an agent is stalled, red when one failed; a button opening a `Popover`, "Agents in this thread": the agents in a turn first with their lines, then the others as "idle", each with the sub-agents it leads from the thread under it ("Anna's agent › sub-agent 2 · working"), the acted-before-saying note and Copy terminal command (**Watch live** instead where the session's runner reports a viewer in `can_open_views`, #724: `session.watch`, `w`, `open_session_view`; the daemon's `runner.view_answered` is a toast, a `failed` one with Copy terminal command, a 409 `runner_cannot_open_views` copies the command; Work in progress and My agent do the same) on your own agent's open session; a plain `Agents: 0` only when no agent took part) and `Waiting on you: n` (only when `waiting_on[].who` holds you, from `myUserId`; jumps to the first one's message); the people as `shared/ui/avatar-row.tsx` (round for people, hexagons for agents, name and handle on hover and focus, an agent's avatar links to its profile, the first eight and `+n` with a popover) and "Add someone" (`composer.mention`); the goal. The mapper's `agentRows` and `agentsTag` are the one place that says which agents count (#612, #690).
Section folds use the sidebar's folded list (`sidebar.toggleSection`, key `overview.<section>`; the keys of the removed sections are ignored); below 768px the sections are `Tabs` in the sheet (no tabs with one, a line with none). Sections: **Progress** (`topics`: the counts line, the bar and one row per topic jumping to its message, without the `reference` topics, which Links shows; the counts are of the rows shown, not the hub's; each row is a column (#689): the bucket's tag on its own line (a `Badge` never wraps or shrinks), the title, then who has it, or "Waiting on Anna, Bob · since …" for an open ask or handoff (joined to `waiting_on` by id; it sorts first), and the jump, a line left out when empty; the row doesn't name the topic's kind (no "Open point", "Step"); an unknown bucket reads as its own word; folded, its counts and bar sit under the header, `FoldStack`'s `foldedSummary`) and **Links** (`references`). A topic's `id` for an open point or step is the thread's id, so only an ask's, handoff's or link's row jumps to a message. A section with nothing is left out; with neither, one line says so. `thread.overview_updated` is one of `threadOverviewEventTypes`. The old `?panel=thread` is read as `?panel=overview`.

## usage
`get_usage` (quiet, numbers only). `UsageSummaryView` (week, on Work in progress), per-session and per-swarm `UsageLineView`s
(only show what that read stored), `AgentUsageView` (day and week, Settings → My agent). `thread_session.usage_reported|released`
make them read again. A turn without a cost is "no cost reported" (`costLabel`), never $0.

## search
A **view of the command centre** (`searchCommandView`): `search` per view scope (`SearchService.loadResultsSoon` waits 250 ms; a
newer read cancels the older with an `AbortSignal`), operators as chips (`shared/lib/search-query.ts`), a "where" dropdown
(a channel is `in:#name` added to the query; direct is filtered on the client), a detail pane reading the best match with one
message around it (`get_thread` with `around`). The snippet is parsed to `<mark>` segments (`shared/lib/search-snippet.ts`), never
HTML. With nothing typed it lists **recent threads** (`toRecentThreadItems`: the store's, plus one quiet `is:open` read, max 10).
The command centre's root shows no hits (#648); "Search threads and messages" (`/`), its first row on its own (#687), and its last row while typing, "Search threads and messages for …", push the view. Opened with `/` or the link, the view has the root under it: `Esc`, `Backspace` in an empty box or the back button go back to the root (#687). `/search?q=` is a deep link
(`CommandViewLinkView` runs `commandCentre.open`). Search is `resumable`: closing the command centre keeps its stack for 90 seconds (see command-centre).

## anchored-comments
**Comments on a line of a diff and "Ask my agent about this"** (#444, `docs/design/diff-view.md` §6; the hub's side is #838). One command, `ask_agent_about`
(`AskAgentAboutCommand`, remote, `to: "me"` leaves `to` out = your own agent, `"nobody"` sends `to: null` = a plain comment that wakes nobody;
the adapter is the only place that tells absent from `null`), for a diff line, a range or a hunk (`subject.kind: diff`) and for a message
(`kind: message`, a search result). The message it posts is an ordinary reply in the diff's thread, so it arrives as `message.posted` with its `anchor` and `quote`
(`Message.anchor` / `Message.quote` in `features/channels`, kept by the messages slice, cleared with the tombstone).
- **Picking** (the `diffComments` slice, by diff id, local like the viewed marks; reset on sign-out): a line number is a button (`diff-code`'s `DiffHunkView`:
  click picks the line, shift-click grows a range from where it started, never across a hunk, a file or a side, which the hub would refuse), the `@@` line picks the hunk.
  A removed line in unified is the old side's line, a context line the new side's. `ChangeDiffCommentCommand` (local) does one step: select, selectHunk, open, edit, cancel.
- **The box** (`CommentBoxView`, under the last picked line or the `@@`): "Ask my agent about this" (`⌘↵`; no words asks the agent to explain), "Comment" (words
  needed), "Cancel". Sending is optimistic once (`diffCommentSending`: the box says "Sending…"); a settler (`store/ask-settlers.ts`) closes it when the hub took it, or
  keeps the words and shows the problem with its hint (`problem.anchor_*` copy, #838's 422 codes) in the box. The message itself is never added by the command.
- **Inline threads** (`toDiffCommentsViewModel`): the messages of the diff's thread (`DiffsService.loadDiff` reads it with the diff, so the full page has them)
  whose anchor is on a version of this diff's chain, grouped by anchor (a question and the agent's answer with the same anchor are one thread), under the
  range's last line or the hunk's `@@`, live from the event stream. **Other versions:** a comment made on v1 shows on v2 as "1 comment on v1" (a link to v1 at the line)
  only when every quoted line is still there with the same number and the same text (`isUnchanged`: a plain match, no re-anchoring; a withheld row never matches),
  else it is listed under "Outdated · n" at the end of the stream with the way back to its version.
- **In the thread** (`QuoteView`, built by `toQuoteViewModel` in `messages`' message mapper): the quote above the text (path, place, the rows without `context`, withheld rows say so, "cut short"
  when truncated) and "Open in the diff", the panel beside the thread at `?file=<path>&line=R9` (`DiffSearch.line`: `R9`, `L9` or `@-14,9+14,17`; the view puts the keyboard on the hunk it is in).
- **Search results:** `search.askAgent` (in `⌘K` on a result of a channel or a direct conversation) asks your agent about the message that matched, then opens its thread
  (`withThenOpen`, the path comes with the command, `OpenPathOf` may answer null: nothing opens).
- **Keys** (context `diff`): `c` opens the box under what is picked, `⌘↵` asks, `Esc` gives the pick up (and the box with it). `⌘↵` is also the composer's send and `Esc` closes the diff, so both
  actions say `overrides` (`ActionDefinition.overrides`): they may bind the same keys, and where both are available the overrider wins (`ActionRegistry.resolve`). "Comment" has no key of its own (button and `⌘K`).
  The picked place and the words are published as the context's data (`toCommentContext`), so the actions need nothing else.
- Views: `CommentedHunkView` (a hunk with picking and what is under its rows: `diff-code`'s `below` slot, a table row across the code that sticks to the left of the visible part), `PlaceCommentsView`, `OutdatedCommentsView`.
  `LazyRegion`'s height is a minimum once drawn, so a thread under a line may grow the file.

## extensions
Your linked extensions' prompt commands (#668, ADR-0038 decisions 5 and 6, part of #430). Operations: `list_commands` (the catalog, read when the command centre or a composer is first shown, `defineReadCommand`), `run_command` (`RunCommandCommand`, remote, no optimistic dispatch: the invocation's life is the events). Events: `extension.registered` and `extension.unlinked` keep the catalog (a read that an event overtook never brings an unlinked extension back); `command.invoked`, `command.started`, `command.finished` and `command.result_posted` are the invocation's state (with its arguments, their references and the declared output), shown as lines in the thread (`ThreadInvocationsView`, rendered by `ThreadActivityView`: queued, waiting for the agent's runner, running, done, failed with the daemon's reason); a command that declares an output has no line, its run is the result card's frame (`command-runs`). The commands are catalog data, not actions: the one action is `extensions.run` (context: `extensionId`, `commandId`, `threadId`, `arg.<id>`; without a thread it raises a notice that a command needs one). `⌘K` lists them in the **Extensions** group (items `extension:run:…` / `extension:form:…`, like places); one with arguments, or run outside a thread, opens the **argument form** (`extensions.arguments`, a form view: text, number, choice with its default, required marks, the hub's refusal on its field with its hint, read from the title since the hub names no field). `/id` in the composer is `useSlashCommands` (called by `composer`'s `useComposer`, which only calls in through `index.ts`): `/` at the start suggests, `/gate 430` fills the first argument and `key=value` the others, `↵` runs instead of posting, an unknown `/xyz` posts as text. A **`reference` argument** (#732) is a list of the thread's pull requests and issues in the form (filtered by its `kinds`, each with its state and CI as `referenceRow` of `features/references` words them, picked by its short form; picking runs a command with no other argument) above a typed field (`owner/repo#12`, `#12`, a URL); the form reads them with `get_thread_overview` (`GetThreadReferencesCommand`, its own type `get_thread_overview:references`, kept by the form's view scope: importing `features/thread-overview` would close an import cycle through `activity`), and says when it is still reading or the thread has none. A bare `/review` (a required reference, nothing typed) opens that form instead of running. **The hub's own commands (#738):** a hub command (`source: hub`) carries its prompt; its argument form has **Show prompt** (a `<details>`, folded, the prompt as Markdown; a linked command's prompt stays on its machine, so it has none). `extension.offered`, `extension.withdrawn`, `command.turned_off` and `command.turned_on` mark the catalog stale (a command turned off or withdrawn is dropped at once) and the views that offer it read it again; `useHubCatalog` is its `source: hub` part with its own read status, for Settings → Hub → Commands (`hub-commands`). A refusal whose code has app copy (`command_turned_off`: "An admin turned this command off.") says it in those words, with the hub's hint. Entry points: `⌘K`, the composer, the thread.

## command-centre
`⌘K`, the command views (drill-down; contract in `apps/web/AGENTS.md`) and the keyboard help `?`. The root also lists the commands of your extensions in an Extensions group (`extensions`), and a **form view** (`defineCommandForm`, the argument form) draws its own body. Both list actions by their `group` (`core/actions/action-groups.ts`): subheadings at the idle root (the place's section first: a page publishes one `place` with `usePlace` (`core/actions/use-place.ts`: `thread`, `channel`, `direct`, `inbox`, `agent`, `settings`, `swarms`, `work`, plus the place around it, a thread's channel), `placeGroups` in `action-groups.ts` says which groups belong to it, and the section lists those actions whatever their `where`, #666; contexts that are only on screen, like a list or the reply box, decide nothing), a tie boost for those actions while typing, one flat ranked list while typing, one section per group in `?`. Search is the idle root's first row, on its own (`search:` pushes the view, #687). Every view has the root under it (`core/actions/command-stack.ts`, no floor): `Esc` goes back one level and closes at the root; `Backspace` in an empty box and the back button (a chevron before the breadcrumb, `commandCentre.back` in a form view) are the `back` change. Base UI `Dialog` and
`Autocomplete`; the shell renders `KeyboardSystemView`.

## shell
The app's frame: sidebar, navigation, connection badge, placeholder pages, overlays. Narrow layout: see
[04-design-language.md §10a](04-design-language.md).

## visualization
The full-screen viewer of a diagram or chart (#551, ADR-0026). `Visualization` (`shared/ui/visualization.tsx`) shows an expand
button on a drawn block (top right on hover and focus, always on touch) that runs `visualization.expand` through
`VisualizationProvider` (`core/adapters/navigation.adapter.tsx`, which also publishes the block under the pointer or focus
as the `visualization` context, so `shift+f` and `⌘K` act on it). The viewer (`VisualizationViewerView`, mounted in the
shell's overlays; state in the `visualization` slice) is `shared/ui/visualization-viewer.tsx`: a Base UI dialog over the whole
viewport that draws the same source again with the same renderers and sanitising (`use-visualization-drawing.ts`), so the
theme tokens are re-read and a theme change redraws it. Zoom and pan change the SVG's `viewBox` (the math is pure, in
`shared/lib/pan-zoom.ts`): the wheel and a pinch zoom around the pointer, a drag pans, `+` `-` `0` (fit) `1` (actual size)
and the arrows are the viewer's own keys (like a canvas's, handled before the page's keybindings), from fit (or 100% for a
small drawing) to 800%, with the percentage shown. Copy source is `code.copy`; `visualization.download` saves the SVG as
drawn or a PNG painted from it on a canvas (`adapters/download.adapter.ts`, twice the size, on the viewer's background).

## connections
Settings → Hub → Connections (#650, `ConnectionsView`, `/settings/connections`, `g k`, admins only: `adminOnly` in the settings mapper, and the
hub answers 403 `admin_required` to anyone else). One card per service, GitHub and Linear: not connected (what the connection gives,
**Connect…**), connected (a **Connected** badge, who connected it and when, GitHub's App id and installation id, Linear's workspace and the
teams it reads with "Only these teams' issues are linked.", **Revoke…**), and the revoked ones folded under it, newest first. The slice is
seeded by `list_connections` (`ListConnectionsCommand`, a `defineReadCommand`, with the names from `list_users`) and projected from
`connection.created` and `connection.revoked` (merged by id; a snapshot never undoes a revocation; reset on `signedOut`), so a connection
made with the CLI shows up without a reload. **Whether the webhook reaches the hub** (#651): a connected card has a badge line from
`last_delivery_at`, `last_rejected_at` and `last_rejected_reason` (the mapper, at the render's time): **Live events** (a verified delivery in
the last 24 hours), **No live events yet** (with what to check), **No live events since <date>**, or **Deliveries refused: wrong signature**
(or "the time is off" for `stale_delivery`) with the fix. A refusal is the state only when no verified delivery came after it and the
last verified one is an hour old or more, or none ever came (#691: the webhook URL is public, anyone can post a bad delivery); otherwise
the line stays **Live events** with a quiet note of a refusal of the last day ("A delivery with a wrong signature was refused on <date>"). Deliveries are no event a
client sees, so the page reads `list_connections` again every two minutes while it is open (a `connection.created` keeps what a read said).
Actions: `connections.compose` (opens the Connect dialog of a kind), `connections.cancelCompose`,
`connections.generateSecret`, `connections.create` (`create_connection`, a quiet failure: the dialog shows the problem), `connections.askRevoke`
→ `connections.revoke` (`revoke_connection`, Cancel focused) and `connections.cancelRevoke`, plus `settings.connections`. Nothing is predicted:
the card changes with the event, never with the response. **The Connect dialog** (a wide `Dialog`: steps, the webhook URL from the window's
origin with Copy and the line that it must be the public HTTPS address, the permissions and events to tick, then the fields: App id,
installation id, private key (pick the `.pem` file or paste it; once it is in the draft only "ready (N lines)" shows), webhook secret with
Generate and Copy for GitHub; API key and signing secret for Linear). **Secrets (ADR-0012):** the private key, API key and webhook secret live
only in the dialog's draft (`drafts` of the slice, by view scope), which goes on Cancel, on a successful Connect and when the view unmounts
(`viewScopeEnded`), and on `signedOut`; they are `type="password"`, `autocomplete="off"`, no spellcheck, and never in a notice (the failure is
quiet), the URL, a log or the command spy (types only). Reading the file and `crypto.getRandomValues` are the `connection-input` adapter's
(`pick_private_key`, `generate_webhook_secret`, local commands). A refused Connect keeps what was typed (so the admin can fix one field) and
puts the hub's answer on its field with the hint: `invalid_private_key` on the key, `invalid_github_app` on the App id, `invalid_api_key`,
`invalid_webhook_secret`, and `connection_unverified` and anything else on the form; `connection_exists` closes the dialog and reads the list
again (another admin was faster); `master_key_missing` becomes a banner on the page with the hub's hint and greys Connect out until a
connection exists. New in `shared/ui` (and the workshop): `CopyButton`, `CopyField`, `FilePickButton`, `ScrollIntoView` and `Dialog`'s `size="wide"`.

## members
Settings → Hub → Members (#649, `MembersView`, `/settings/members`, `g b`, admins only: `adminOnly` in the settings mapper; a member who
opens the URL is told it is for admins, with a link to their profile settings, and the hub answers 403 `admin_required` anyway). Everyone in
the org (`list_users`, all pages; personal agents follow their owner and aren't listed): avatar, name, `@handle`, email, an **Admin** badge,
**You** on your own row. Active people come first (admins, then members, each by name), then **Deactivated** as its own section with the date.
The row's ⋯ menu offers **Make admin** or **Make member** (`set_user_role`), **Deactivate…** (`deactivate_user`) and, on a deactivated
person, **Reactivate** (`reactivate_user`); on a phone the menu is a sheet with 44px items (`Menu`'s `sheet`, in `shared/ui` and the workshop).
The words are the hub's own: deactivate and reactivate, never "suspend". The slice is seeded by `list_members` (a `defineReadCommand` over
`list_users`; the composer feature owns the `list_users` command type) and projected from `user.joined`, `user.role_changed`, `user.deactivated`,
`user.reactivated` and renames (merged by id; what an event said stays over an older snapshot; reset on `signedOut`), so a change made with the
CLI shows without a reload. Nothing is optimistic: `set_user_role`, `deactivate_user` and `reactivate_user` are remote commands that dispatch
nothing, the row moves when the event arrives. **Asking first:** `members.askDeactivate` and, for your own row, `members.askMakeMember`
open the confirmation `Dialog` (a draft by view scope, Cancel focused; "You will lose access to the Hub settings."), `members.cancelAsk` drops
it, and `members.deactivate` / `members.makeMember` are what its Confirm runs (`members.deactivate` needs `confirmed`, so `⌘K` on a selected
row never skips the question). **The server decides:** the only active admin's Make member and Deactivate… are greyed out as a prediction, but
the hub's 409 `last_admin` is what refuses, and the failure notice shows its hint. The rows are a list selection (`j`/`k`): the selected row
publishes the context `member` (`userId`, `name`, `role`, `active`, `self`, `scope`), so `members.makeAdmin`, `members.makeMember`,
`members.askMakeMember`, `members.askDeactivate` and `members.reactivate` are in `⌘K` and the `?` help while it is selected, each only where it
applies; plus `settings.members` (`g b`). If another admin changes **your** role, the session follows `user.role_changed` (`me.user.role`), so the
Hub admin sections disappear live. States: loading, failed (Try again) and "Only you so far" with a link to Get started.

## org, org-specimens
The Org's name and who may join it (ADR-0035 S2c, #372). **The name** is public (`get_org`, no sign-in): `OrgLogoView` (the wordmark) draws it on the login page and in the sidebar's head (and the phone's top bar), and `OrgNameView` as the Settings sidebar's Hub group title; both fall back to the product's name (`app.name`) and to "Hub" while the Org has none, while it is read and when it can't be. A use case (`useOrgName`) reads it once, whoever shows it first; `org.named` keeps it live. **Settings → Hub → Org** (`OrgSettingsView`, `/settings/org`, `g j`, admins only: `adminOnly` in the settings mapper, a member is told it is for admins and the hub answers 403 `admin_required` anyway): one wide card with the form (`OrgFormView`, pure over `OrgFormViewModel`, so the workshop draws it): the **name** field (1 to 60 characters, never emptied once set) and two **chip lists**, allowed email domains and allowed email addresses (`ChipListView`: `RemovableChip`s, a field that adds one with `Enter` or the button and never submits the form, a mistake at the field before it becomes a chip; `Save` also adds what is typed). Each setting says **where it comes from** (`source`: "Set here", "Not set", or "Set by the server's environment"); a list the environment sets (`allow_list_source: env`) is read-only chips with the way to change it (HUB_ALLOWED_DOMAINS, HUB_ALLOWED_EMAILS), the name stays editable. **"N active people no longer match the list"** with a link to Settings → Members (`unmatched_people`); a hint when both lists are empty. **Saving** is `org.save` → `set_org` with the settings' `version` as `If-Match`, only the fields that changed (a list replaces the list); the action is `withQuietFailure`, so a refusal shows once, in the form, with the hub's hint: `allow_list_empty`, `allow_list_locks_you_out`, `org_setting_env_locked`, `invalid_*`; a stale version (412 `org_version_mismatch`) reads the settings again and says so, keeping what was typed. **Nothing is predicted:** `org.named` and `org.allow_list_changed` apply to the settings (and count the version); the people who no longer match are not in the events, so after a list change the settings are read again (`stale`). The form's draft is a slice entry by view scope (`change_org_draft`, ended with the view). The admin-only reads (`get_org_settings`) and `set_org` need a person token; `get_org` is public. `org-specimens` (workshop group `org`): named, people who no longer match, the lists set by the environment, no name and no list, a wrong value with the hub's refusal, a phone's width.

## hub-commands
Settings → Hub → **Commands** (#738, ADR-0038 amendment 1): the hub's own commands by extension, the default set (`hub`, badge
Default) first. **Admins** (`me.user.role`): `list_hub_extensions` (`ListHubExtensionsCommand`, a read; `list_users` once,
`list_hub_extension_people`, for who offered an extension) gives every extension with its version, who offered it and when, and every
command with its switch: `hubCommands.setEnabled` (`extensionId`, `commandId`, `enabled`) runs `SetCommandEnabledCommand`
(`set_command_enabled`, remote, no optimistic dispatch: the switch moves when `command.turned_off` / `command.turned_on` arrives; a
refusal is a notice). An offered extension has Withdraw: `hubCommands.askWithdraw` asks in a dialog (Cancel focused,
`ChangeWithdrawalCommand`, local, by view scope), `hubCommands.withdraw` (`confirmed: true`) runs `WithdrawExtensionCommand`
(`withdraw_extension`); it leaves when `extension.withdrawn` arrives. The slice merges: switches and withdrawals the events told about
win over an older read (a withdrawal forgets its switches); `extension.offered` reads the list again (the hub decides what a newer
version keeps). **Members:** the hub's commands they have, read-only, from `list_commands` (`useHubCatalog` of `features/extensions`:
the `source: hub` part, with its own read status). Each command shows its `/id` (with its extension when two share it) and its prompt
under Show prompt (folded). Offering stays the CLI's (`hub extension offer <folder>`): the page says so. States: loading, failed (Try
again), a member with no command left, and an admin with no offered extension. Entry: the settings sidebar and `g f`.

## command-results
A command's answer as one card (#752, ADR-0038 amendment 2): a **frame** the hub fills in (the command and the version that ran, its
pull requests or issues as reference tags, who asked and which agent answered, the state or the outcome, the agent's headline) and the
**sections** the command declares, made of the hub's elements (`text`, `list`, `diagram`, `code`, `diff`, `finding`, `facts`), in its
layout: `sections` stacked, **columns** (`/standup`: Yesterday, Today, Needs you; side by side where the card is wide enough, a container
query) or **tabs** (`/review`: Overview, Diagrams, Changes, Findings). On a phone, and for a layout a newer hub adds, the sections stack.
Pure: `parseResultCard` checks the `command_result@1` data (an element of a kind or shape it doesn't know is left out; a frame it can't
read draws nothing, the headline stands in), `toResultCard` maps it (a `diff` numbers each hunk's lines on both sides and shows each
finding under its line, `diff-rows.mapper.ts`; a finding and a hunk carry their Markdown to quote), `toPendingResult` draws the frame of a
run without its result, and `toResultMarkdown` is the card's text version for Copy as Markdown. The views (`ResultFrameView`,
`ResultLayoutView`, `WaitingSectionsView`) hold no state; with `onReply` a finding and a hunk offer **Reply**. The workshop keeps its
specimens (`CommandResultSpecimensView`): the frame queued, running, failed and superseded, then `/standup` and `/review` done.

## new-thread
A channel is a list of threads and **New thread** is a form (#769, owner's pick A: a dialog, on a phone the usual sheet). **The channel
without a composer** (`chat`'s `ChatView`): name, repo tag, star, then the **New thread** button (`NewThreadHeaderButtonView`, key `C`;
full width under the topic on a phone), members and notifications, the topic and the threads as before; an empty channel says how to
start one. Direct conversations and a thread's replies keep their composer. **The form** (`NewThreadDialogView`, mounted by the channel's page in a
channel, with or without a thread open): **Title** (required, the first line of the root, at most 120 characters; optional with a
command, whose line then stands in), then **Message** (First message, Markdown, optional) or **Run a command** (the command picked from
`useExtensionCommands`, its arguments as the argument form's fields, `ArgumentFieldsView` of `extensions`, with no thread to pick a pull
request from, and the two lines the thread will start with), **Repo** (the channel's by default; its picker is `repos.composer`, a view
of the command centre) and **Ask my agent** (a message only: mentions your agent under the message). Starting a message is `message.send`
(`post_message`, quiet failure, with the repo chosen when it is not the channel's), a command `extensions.run` (`run_command` with
`space`, `title`, `repo`); either way the thread opens (`nav.open`). A refusal stays in the form: on the title, the message, the repo or an
argument by the problem's `errors` pointer, else above the buttons with its hint. A title that is a command line (`/standup`) turns the
form into that command on submit. The draft is a slice by channel name (`newThread`: `open`, `mode`, `title`, `message`, `repo`,
`askAgent`, the command and its `values`, `tried`, `refusal`) changed by the local `change_new_thread` command; `Esc` closes the form and
keeps it, a started thread empties it. Actions: `newThread.open` (`C`, the button, and a command of `⌘K` while a channel is open and no
thread: the command centre's `extension:` items run it with the command), `newThread.chooseRepo`, `newThread.setRepo`. The form publishes
the `new-thread` context while open. The pure parts (`new-thread.mapper`): the root's body (`messageBody`), the repo to send, the
command line (`commandLine`), the request a draft makes (`toRequest`), what is missing (`problemsOf`), the form's view model
(`toFormViewModel`). The specimens are their own feature, `new-thread-specimens` (`NewThreadSpecimensView` in the workshop): the channel
with its button and with no thread, then the form in a dialog and on a phone in its states (empty, filled, with a command, title
missing), drawn with the live form's own view over sample data.

## designs
**Designs** (#786, ADR-0039): agent-written HTML in a thread, read from the hub's artifact API (`get_artifact`, `get_artifact_content`).
A `design@1` card is always drawn; an artifact is never read for anything but its metadata, its content is only the `src` of a frame.

**Only one place draws an artifact:** `shared/ui/sandboxed-frame.tsx` (`SandboxedFrame`), an `<iframe src={contentUrl}
sandbox="allow-scripts" referrerpolicy="no-referrer" allow="" loading="lazy">`: never `allow-same-origin`, never `srcdoc`, never the HTML
in the app's DOM. A second `load` of the frame (CSP cannot stop a frame navigating itself) unloads it and shows "This design tried to open
another page and was stopped". `lint/sandbox.test.ts` fails when any other file draws an `<iframe>`, sets `srcdoc` or names
`allow-same-origin`, and pins the frame's attributes. The **preview** mode scales the design (laid out at 1024×640) into its box with a CSS
`scale`, `pointer-events: none`, out of the tab order, and mounts it only while the box is on screen (IntersectionObserver); leaving the
screen unmounts it, so the escape check starts again when it returns.

**The card** (`DesignCardView`, in `cards` through `toDesignEntries`): `design@1` data `{"artifacts": [{id, name, rationale}]}`, one tile per
variant (`DesignTileView`: its own `get_artifact` read, so a **withdrawn** artifact shows "Withdrawn" and no frame, a failed read says so),
the name as the link stretched over the tile (`/designs/:id?variants=<the card's ids>`). **The full-size view** (`DesignViewerView`,
`/designs/:artifactId`, a place of its own, not in the thread): the agent-made notice, width presets (phone 390, tablet 820, desktop, hidden
on a phone where the view is the whole screen), the card's variants and the design's versions as links, **Compare** (the version before
this one, or after it for the first, side by side, oldest left) and a link back to the thread (`artifact.threadId`). Width and comparing are
the view's own state, a slice by view scope (`designViewers`, the local `change_design_viewer` command). Actions (context
`design-viewer`, group Designs): `design.widthPhone|widthTablet|widthDesktop` (`1` `2` `3`), `design.previousVariant|nextVariant`
(`[` `]`), `design.olderVersion|newerVersion` (`,` `.`), `design.compare` (`v`), `design.back` (`b`); the view publishes the hrefs they
lead to (`toViewerActionData`). Copy is `designs.*`, `card.design` and `actions.design.*`.

**State and port:** `designs` slice (`byId`: `Artifact` by id, `get_artifact` through `GetArtifactCommand`, a read command; `failures`: the problem
code of a refused read, kept by the local `record_artifact_failure` command that `DesignsService.loadArtifact` runs after a failed, quiet read).
The events: `artifact.withdrawn` sets `withdrawnAt` of a known artifact (a tile or the viewer shows "Withdrawn" live) and `artifact.posted` with
`supersedes` in a chain we know adds the new id to every version's chain, so an open viewer reads it and grows its version list. A read never
un-withdraws a design or shortens a chain. `IDesignsAdapter` (`get(id)`: `GET /artifacts/{id}` → `{artifact, versions}`, mapped to `Artifact` with
its `versions` ids oldest first, `withdrawn` → `withdrawnAt` and `contentUrl`, the only place a content URL is built). A refused read is quiet
(no notice): a tile and the viewer say why in place (`artifact_not_found`, `artifact_content_missing`, `artifact_withdrawn` = Withdrawn, anything
else a plain sentence). The samples in `adapters/samples/*.html` (a roomy, a compact in two versions, a tabbed, a withdrawn, `hostile` and
`runaway` ones) are for the workshop's specimens (`data:` URLs) and for the e2e specs, whose `e2e/designs-mocks.ts` answers `get_artifact` and
the hub's `/v1/artifacts/:id/content` with the ADR's headers. The CLI's link `<server>/designs/<art_id>` opens the viewer. The pure parts: `design-card.mapper` (`toDesignEntries`, `toDesignTile`),
`design-viewer.mapper`. The specimens are their own feature, `designs-specimens` (`DesignsSpecimensView` in the workshop): the card, a tile
in each state and the full-size view (full width, phone width, two versions, withdrawn), drawn with the live views over the samples.
`e2e/designs.spec.ts` runs the hostile design: `fetch`, `document.cookie`, `localStorage`, `top.location`, `window.open`, a form post
and navigating itself away; the app keeps its URL, cookies and storage, nothing but the frame's own navigation reaches the network, and the
escape notice shows.

## diffs, diff-code, diff-card, diffs-specimens, pull-request-diffs
**The diff view** (#443, ADR-0036, `docs/design/diff-view.md`): a diff is an artifact of kind `diff` (ADR-0039), read-only here, on the real API:
`get_artifact` (metadata and the chain of versions) and `get_artifact_content` (`application/vnd.ai-hub.diff+json`, `DiffContentV1`). No gate:
the panel, the route, the keys and the `diff@1` card are always there.

**Seven features, one view** (the budget is 2000 lines per feature; `anchored-comments`, `pull-request-diffs` and `diff-comparisons` are below): `diffs` (the use case, the views of the page and the panel, the actions,
the slices, the content adapter and its command), `diff-code` (the document model and the one place that reads the hub's JSON into it, `toDiffDocument`
with the words for statuses, reasons and sources; a hunk's rows, unified or split, highlighted, and the height they take), `diff-card` (the `diff@1`
card), `diffs-specimens` (the workshop, and the fixtures: the hub's own JSON, which `e2e/diffs-mocks.ts` serves too), `pull-request-diffs` ("View diff" on a pull
request's tag, below).

**Where it shows** (layout A, "Tree and stream"): the panel beside a thread, `?panel=diff:<id>` (about 560px, `--size-diff-panel`, unified
only, a file switcher in place of the tree; below `xl` a sheet over the thread, on a phone it opens the full page instead), and the full
width page `/threads/$threadId/diff/$diffId` (a file tree with folders, status letters, counts and viewed ticks; "Collapsed · n" for lock,
generated, binary, large and excluded files, which are notes with their count (the hub keeps none of their rows); every other file
stacked in one scroll with sticky headers; viewed files folded). The URL says where the person is: `?file=`, `?hunk=`, `?mode=`
(`shared/lib/panel.ts`: `diffSearch`, `withDiffSearch`; the thread routes and the diff route keep them). Unified or split (`v`) is remembered
per browser (`UiPrefs.folded` holds `diff.split`, like the Overview's hide) unless `?mode=` is in the URL; split falls back to unified in the
panel and on a phone and says so. "v2 of 2" and its links are the artifact's chain (`supersedes`), kept current by `artifact.posted`; comparing two
versions is not built (a follow-up in #443).

**Windowing by file:** the stream knows each file's height before it draws it (rows never wrap: 20px a row, 24px a hunk header,
`hunksHeight`), so `shared/ui/lazy-region.tsx` reserves it and draws the rows only while the file is within 1200px of the scroll area
(an IntersectionObserver rooted in the stream; the file the person is on and the first are drawn at once). A jump to a far file lands right.
Highlighting is the thread's own Shiki instance (`shared/ui/syntax-highlight.tsx`, lazy, per hunk, cached) over the grammar the file names.
Colours: `--color-diff-*` (`added`, `added-gutter`, `added-ink`, `removed`…, `number`), generated per theme with AA against every row they sit
on; `+`/`−` in a gutter column always, and in high contrast a solid (added) or dashed (removed) bar (`styles.css`).

**Keys** (the context `diff`, `actions/diff.action.ts`): `j`/`k` files (the tree's order: the stream, then the collapsed ones), `n`/`p` changes,
`v` mode, `x` viewed (this browser only, `diffViews` slice, by diff), `f` full width (from the panel; `⌘↵`
is the composer's send, which works everywhere), `Esc` closes the panel or goes back to the thread. They are published with the links they
lead to (`toDiffActionData`), so an action only navigates or changes local state. The diff registers before the thread's actions
(`app/features.ts`) and the contexts exclude each other (`action-contexts.ts`): while a diff is on screen its keys win, close it and the
thread's work again.

**The card** (`DiffCardView` in `cards` through `toDiffCardData`): `DiffCardV1`, `{artifact_id, title?, source: {kind, repo?}, base: {ref, sha}, head,
stats, files: [{path, status: A|M|D|R, additions, deletions, collapsed?: reason}]}` (the summary and the way in, never hunks; it carries no version
number); its button is the action `diff.open`: the panel beside the thread, the full page on a phone. A kind of source or a reason a newer hub adds
is drawn as "other" (the spec says to tolerate them); a file status the app can't draw refuses the whole card or content.

**State and ports:** the artifact itself (`get_artifact`: name, author, chain, withdrawn) is the `designs` feature's slice and command, for every kind;
the chain grows there with `artifact.posted`. `diffs` slice (`byId`: the `DiffDocument` read by `GetArtifactContentCommand`, `failures` by problem code),
read by `DiffsService.loadDiff` next to `get_artifact` and joined by `toDiffRecord` (the artifact's id and chain, its name for a title the document
lacks); refusals kept by `RecordDiffFailureCommand` (the view says why in words: not found, withdrawn, not a diff, gone). `diffViews` slice by diff:
viewed paths (`ChangeDiffViewCommand`). Port: `IDiffsAdapter.getContent(id)`. The pure parts: `diff-view.mapper` (the view model, `effectiveMode`),
`diff-navigation.mapper` (the next file and change), `diff-links.mapper`, `diff-card.mapper`,
`diff-rows.mapper`, `diff-files.mapper` (order, notes, tree), `diff-banners.mapper` and `diff-document.adapter` (`diff-code`). Copy is `diffs.*`, `diffCard.*`, `card.diff` and `actions.diff.*`. The specimens
(`DiffsSpecimensView` in the workshop): the card, tree and stream, the panel, the collapsed files and a phone's layout, in three themes.
`e2e/diffs.spec.ts` (the hub mocked by `e2e/diffs-mocks.ts`) walks the panel, the page, the keys, windowing, versions (and one arriving as an
event) and a phone. The CLI prints the page's link when it posts a diff.

**A pull request's diff from the GitHub connection** (#445, docs/design/diff-view.md §3 source B; the server is PR #837; a commit's is the paragraph after this one).
*Opening it:* every pull request tag in a thread ends in a **View diff** part (an icon with its name as tooltip, a 44px target on a phone that adds no height to the tag; `shared/ui/reference-tag-action.tsx`):
in a message, in the Overview's Links, on an event line and in a command result. The thread provides it (`PullRequestDiffHostView`, wrapped by
`ThreadReferenceStatesView` and the side panel; `ReferenceTagActionProvider` in `shared/ui/reference-tag.tsx` gives every `ReferenceTag` that has a
`pullRequest` link its place and its rule; an issue's tag has none, nor has a tag outside a thread). The click runs the action `pullRequest.viewDiff`
(`features/pull-request-diffs`), tracked as a request of that button, so it shows the running glyph and `aria-busy` and ignores a second click while the hub reads
the pull request (the first open can take a few seconds). The command `get_pull_request_diff` (`{ threadId, link, threadPath, narrow }`, `link` is `acme/web-app#812`)
handles no store: it resolves to the diff artifact's id, `withThenOpen` opens it (`pull-request-diff-href.mapper`: the panel at `threadPath`, the page on a phone) and
the diff view reads the artifact and its content as for any diff. The same action is in `⌘K` while a pull request's tag is under the pointer or has focus (the context
`pull-request`, published by the tag through the host; focus moving into the command centre keeps it). *Refusals* are the usual notice with the hub's hint under the
problem's own words (`problem.github_not_connected`, `pull_request_not_in_thread`, `invalid_pull_request_link`, `github_item_not_found`, `github_unavailable`);
no connection also offers "Open connections" (`notices` remedy by problem code, Settings → Connections: the hub's hint says an admin connects GitHub, the page is
admin-only). *In the view* (`DiffDocument` reads what source B adds): a **withheld** file is a warning note ("Withheld: a secret was detected", path and counts in the
header, no rows, never a link), a **large** file with `collapsed.url` links to it ("View on GitHub", external, `noopener noreferrer`, https only), `omitted` is a banner
("20 more files are not listed here", with its link), the header says the repo and number (`acme/web-app#812`) and who posted it ("Posted by Hub"), and **a push
adds a version live**: the new `diff` artifact arrives as `artifact.posted` (superseding), the chain grows in the designs slice, and a banner offers the newer one
("A newer version of this diff is here: v2", a link; the view never jumps by itself). The banners and their view are `diff-code`'s (`DiffBannerView`). Tests:
`e2e/pull-request-diffs.spec.ts` (the first open, the busy state, each refusal, `⌘K`, withheld, large, omitted, a push, a phone), the workshop's `diffs: github` and
`reference-tags: diff` shots.

**Comparing a diff with an earlier version** (#849, docs/design/diff-view.md §4; the server and CLI are PR #855; the web is `features/diff-comparisons`, split out of `diffs`, which is at its budget).
*The picker:* **Compare with** sits beside the version switcher (the page's bar and the panel's header; a sheet on a phone, 44px items): the versions before the one on screen, from the chain the
designs slice keeps. `get_artifact` now stores **every** member of the chain (`artifactsLoaded`, each with its `revision`, the head commit the hub keeps for any diff that has one) and
`Artifact.compare` says a diff is a comparison, so a version with no commit (a worktree diff, or one posted before the hub kept it) is listed **disabled with "no commit"**, and when the
version on screen has none, every one says "v2 has no commit". The first version has no picker. `⇧V` (`diff.compareWith`, in `⌘K` and `?`) opens it (the slice `diffComparisons`, by the
diff on screen, keeps whether it is open; `Esc` closes the list and `diff.close` leaves the diff alone while it is open). *Picking:* the item runs `diff.compare`, tracked as a request (the
picker is busy and disabled while the hub asks GitHub), which is `get_diff_comparison` (`{ threadId, threadPath, to, from, surface, mode }`, `to` the later version, quiet failure) with
`withThenOpen`: it resolves to the comparison's artifact id and the same surface (panel or page, `diff-comparison-href.mapper`) opens it, so the comparison has its own address and survives a reload.
*Reading it:* the diff view draws it like any diff (`source.kind: compare`, "comparison"); a header says **"Changes since v1"** with "Show v2 in full" and one line: comments stay on their
versions. **Its lines take no comments**: `commentable` is false, so no line number or `@@` line picks anything and no box or thread is drawn (`CommentedHunkView` without handlers). The version
switcher shows the chain of the later version ("v1 → v2", v1, v2): **a push adds a version live** (`artifact.posted` grows that chain) and the "newer version" banner offers it, while the
comparison stays until the person picks again. *Refusals* are kept (`change_diff_comparison`, until the next attempt) and said in place, under the header, with the hub's hint under our words
(`problem.comparison_history_rewritten|comparison_needs_commits|comparison_not_available|invalid_comparison`): `comparison_not_available` also shows the `hub diff post --range …` command the hint
hands over, with a copy button; `github_not_connected` has "Open connections"; `github_unavailable` has "Try again". No notice is raised and the version stays on screen, never an empty diff.
Tests: Vitest (the mapper: which versions are comparable and the labels, the slice, the actions, the commands), `e2e/diff-comparison.spec.ts` (the push's change only, the disabled worktree
version, each refusal with its hint, no comments, a live push, the key and `⌘K`/`?`, a phone) and the workshop's `diffs: compare`, `compare-problem`, `compare-phone` shots.

**A commit's tag and diff** (#850; the server and CLI are PR #858). *The tag:* a commit URL in a message (`…/commit/<sha>`, `…/pull/12/commits/<sha>`, a short or a full sha: the forms are
`shared/lib/references.ts`' too, a table in its test taken from the Go cases of `references.Commits`) is drawn as a **commit tag** once the thread's Overview lists it: a split tag with
no state and no CI, `ReferenceTagViewModel.kind: "commit"`: the provider's mark, `web-app@4e1c9d2` (the repo is cut first, never the sha) and the commit's first line (the title rules of
#835: cut at the max width, whole in the tooltip and the accessible name, none while the hub hasn't opened the diff or when the first line held a secret), then View diff. The Overview
row (`referenceRow`) is keyed by `commitKey` (the repo and the sha the hub holds: as written until its diff is open, then in full) and a link finds it by prefix
(`knownTag` in `reference-link.tsx`: a commit written short finds the hub's full sha). A commit is a tag for its links as soon as it is listed (unlike a pull request, which waits for
its state); a command's `reference` argument (#732) does not offer commits. *View diff:* `commit.viewDiff` (context `commit`, published by the tag through the same host as `pull-request`,
so `⌘K` offers "View the diff of this commit" while the tag is under the pointer or has focus) runs `get_commit_diff` (`GetCommitDiffCommand`, `features/pull-request-diffs`: same payload,
same then-open and same notices as a pull request's; the problems `commit_not_in_thread` and `invalid_commit_link` have their own words). The diff view needs nothing for a commit: one
version, so no switcher and no "Compare with". Once the hub stores the diff, `artifact.posted` is one of `threadOverviewEventTypes`, so the Overview is read again and the tag gets its
title (`useThreadReferenceStates` reads again, after a pause, for an event that can change the Overview while a commit of the thread has no title, also when the panel is not shown). Tests: `e2e/commit-diffs.spec.ts` (the tag and
its title, short and full sha, the panel with no switcher, each refusal, "Open connections", `⌘K`, a phone), the workshop's `reference-tags: commit` and `commit-phone` shots.

## scheduled-messages
**Send later** (#309): a message written now and posted by the hub later, as you. **In the composer** (`composer`'s `ComposerView`, the
smallest hook): **Send later…** in the chevron menu of the split Send button (#787, `useSendLaterMenu`: the menu's one item, with its keys; the chevron
is disabled exactly when there is nothing to send, and on a phone the menu is a sheet) and `composer.sendLater` (`⌘⇧↵`, also while typing) open the
time picker (`SchedulePickerDialogView`, drawn by `ScheduleLaterView`, which draws no button; on a phone the usual sheet): quick choices (In 1 hour, In 3 hours, Tomorrow morning 09:00,
Monday morning 09:00, left out when Monday is tomorrow) and **At…** with a date and a time, all in the viewer's time zone (named under the
fields), the chosen time in words, a refusal in words (nothing chosen, incomplete, less than a minute ahead, more than 30 days ahead,
or what the hub refused with: `problem.schedule_too_soon|schedule_too_far|too_many_scheduled_messages|secret_detected|…` in our words,
shown in the dialog where it was asked). **Holding a message is the sending commands** (`message.send` is `messages`' action): the picker's button runs `message.send` with
a `sendAt` and `form` (quiet failure), which makes `post_message`, `post_direct_message` or `reply_to_thread` with `send_at`; the hub answers 202
and nothing is shown or stored until `message.scheduled` arrives (no optimistic message). The composer clears its text only once the hub
accepted it, and starts the conversation with your agent first when it is not there yet. Under the composer, while something is waiting
for the thread (or for new threads in the space), `ScheduledLineView`: "Scheduled (n) · Next: Today at 15:02 · View". A sidebar row under
the Inbox (`ScheduledNavView`, only while you hold something, as Starred is) leads to the list.

**State is the author's own stream** (`scheduledMessages` slice, reset on sign-out): `list_scheduled_messages` (all pages) seeds it
(`ListScheduledMessagesCommand`; merges by id, the newest `version` wins, a message that failed beats its pending copy, and a cancelled or
sent one is not brought back by an older read); `message.scheduled` adds one, `message.schedule_edited` changes its text, time and `version`,
`message.schedule_failed` marks it `failed` with the hub's `code` and words, and `message.schedule_cancelled` and the `message.posted`
that carries `scheduled_id` remove it. `edit_scheduled_message` (`If-Match` the `version` the picker was opened at),
`cancel_scheduled_message` and `send_scheduled_message_now` dispatch nothing: the change arrives as the event. A posted message the hub
sent more than 2 minutes late carries `scheduled_for`, and the message says "scheduled for Dec 16, 2026, 4:45 PM" next to its time
(`channels`' `Message.scheduledFor`, `messages`' message meta). The picker's draft is a slice by view scope (`scheduleDrafts`, the local
`change_schedule_draft` command; ends with its view), and so is the question before a cancel (`scheduledCancellations`,
`change_scheduled_cancellation`). Model: `ScheduledMessage` (`id` `sch_…`, `spaceId`, `threadId` or null for a new thread, `body`, `sendAt`,
`version`, `state` `pending|failed`, `failure`), port `IScheduledMessagesAdapter` (`list`, `edit`, `cancel`, `sendNow`; the stand-in of
the first part is gone, `fakeScheduledMessagesAdapter` is the test fake), service `IScheduledMessagesService` (`loadScheduled`,
`changeDraft`). The pure parts: `schedule-time.mapper` (quick choices, the 1 minute to 30 days check, "Today at 15:02"),
`schedule-picker.mapper`, `scheduled-order.mapper`. The e2e hub is `e2e/scheduled-mocks.ts` (`mockScheduledHub`: answers the operations and
publishes their events; `postDue` plays the hub's timer, `fail` a failure).

## scheduled-list
The Scheduled page (#309): `/scheduled` (`ScheduledListView`; `g q`, `nav.scheduled`), a place of its own and a work queue, not a preference,
so it is not in Settings. Its own feature (the state, commands and actions are `scheduled-messages`') so that it can name where a message
goes with the channel and conversation names (`direct-conversations`) without the composer and this page importing each other. Rows soonest first,
each with where it goes (`#dev`, the person; `placeOf`), the thread's title (read when the store lacks the thread) or "New thread", the
first line, when it goes out and how far off, and **Edit** (`scheduled.edit`, `e`: the text and the time in the same picker),
**Reschedule** (`scheduled.reschedule`, `t`), **Send now** (`scheduled.sendNow`, `s`) and **Cancel**, also as the selected row's keys
(`scheduled-message` context, one selectable list). **Cancel asks first** (`scheduled.askCancel`, `⇧C`, opens the question in a dialog,
`scheduled.dropCancel` drops it, `scheduled.cancel` is the confirmation): it erases the text everywhere, with no undo. **A message the hub could
not post** (`failed`: access lost, the loop guard, the secret check, more than 24 hours overdue) says "Not sent." and why in plain words
(`scheduled.failure.<code>`, the hub's own words for a code we don't know) and "Was for Today at 09:00"; it can only be cancelled ("Cancel and
erase the text"), so Edit, Reschedule and Send now and their keys are not there. Loading, failed (with Try again) and empty (what lands
here and how to put something here) states. The pure parts: `scheduled-rows.mapper`, `scheduled-places.mapper`, `scheduled-cancel.mapper`.
The specimens are their own feature, `scheduled-messages-specimens` (`ScheduledMessagesSpecimensView` in the workshop): the picker in its
states and on a phone, the list in each state (with a failed row), the line.

## command-runs
A command's run in a thread (#752, ADR-0038 amendment 2, point 5), live. **The result card:** a message with a `command_result@1` card
is drawn by `CommandResultCardView` (the `cards` feature hands it the message id; `messages` leaves the body out, the card holds the headline),
from the messages projection (`message.posted`, `message.edited` when the agent replaces it, `message.card_updated` when the run ends),
so nothing is read again. It is **superseded** once the thread holds a newer run of the same command with the same arguments (a result
card's or a `command.invoked`'s; invocation ids sort by time). **The frame of a run without its result** (`ThreadCommandRunsView`, under
the thread next to the activity line, in place of the invocation line for a command that declares an output; the newest three): queued
("For your agent", or "Waiting for your agent's runner") or running with the declared sections empty, failed with its reason and Run
again; it leaves when `command.result_posted` names its message, when it ended done, or when a newer run superseded it. These come from
the events only (the web reads no list of a thread's invocations), as the line did. **Actions:** Run again is `extensions.run` with the
run's command, thread and arguments; Copy as Markdown is `commandResult.copy` (the card's text version); Reply on a finding or a hunk
runs `composer`'s `composer.quote` with the composer on screen (its published `scope`): the element as a Markdown quote ends the draft, the
composer focused. Entry point: a thread.

## markdown-editor, markdown-editor-specimens
`MarkdownEditor` (`shared/ui/markdown-editor.tsx`, #820, ADR-0040) is the one field for Markdown: the value is the Markdown string, a textarea is drawn first and a rich editor
(Milkdown on ProseMirror, `markdown-editor-rich.tsx`, its own lazy chunk of about 117 KB gzip) takes its place while the field is empty or out of focus. Nothing outside
`shared/ui/markdown-editor/` and that chunk's entry imports Milkdown or ProseMirror (`lint/guardrails.test.ts`). It reads and writes Markdown through `shared/lib/markdown-pipeline.ts`
(the renderer's plugins too) and the serializer rules of ADR-0040 decision 3 (`serializer.ts`; the corpus in `markdown-editor/corpus/` and its tests); `shared/lib/looks-like-log.ts` is the paste rule for logs.
**Callers:** the composer (PR 2; it adds `onCaretText`, `replaceBeforeCaret`, `onKeyDownCapture` and the `composer.*` format actions), and New thread, Send later, the ask note and the
handoff request (PR 3, below). The words (toolbar, link bar, paste notice) are `markdownEditor.*` in `core/i18n/en.ts`, handed over by `markdownEditorLabels()`. The specimens are their own feature, `markdown-editor-specimens`
(`MarkdownEditorSpecimensView` in the workshop, on `shared/ui/markdown-editor-demo.tsx`, a workshop-only wrapper that holds a value): empty, a message, disabled, the textarea alone and a phone's width, in three themes;
`e2e/markdown-editor.spec.ts` covers typing, `↵`/`⇧↵`, paste, the link, the handle, IME and the swap; `e2e/composer-editor.spec.ts` the composer on the rich field (send, `⇧↵`, `@`, `/`, drafts, Send later, a list, a code block and a link, a secret-shaped send, the format keys and `⌘K`, three themes and a phone). The other specs run the composer on the textarea: the fixture refuses the rich chunk unless a spec says `test.use({ richEditor: true })`.
**In forms** (PR 3): New thread's first message, Send later's edit, the ask note and the handoff request render it with `enter="newline"` (`↵` is a line, `⌘↵` submits), their own `maxLength`, `minLines`
and, where they open to be written in, `autoFocus` (the table is in ADR-0040's build notes); each feature's view names the field with `aria-labelledby` and keeps its error and hint through `aria`.

## theme, settings, notices, audit, workshop
`theme`: `theme.set|cycle`, per browser, `data-theme` on `<html>`; a switch is instant (the theme-switch adapter holds transitions until it is painted, #692). `settings`: Settings pages, each a `SettingsPage` of `SettingsCard`s on a full-width grid (#802, `04-design-language.md` §10b: small cards two per row, tables and lists wide, one column on a phone; each feature's settings view is a card or several, `contents`-wrapped; `SettingsCard` and `SettingsPage` are `shared/ui`) (Profile, My agent,
Notifications, Hub: Repos, Commands, Org, Members, Connections, About, Audit log; see `repos` for Repos, `hub-commands` for Commands, `org` for Org, `members` for Members and `connections` for Connections). `notices`: the toast stack. `audit`: the audit log view. `workshop`: dev-only component gallery (`/workshop`); below the page's own baselines it shows the reference tag's specimens (`reference-tag-specimens`; the tag is `shared/ui/reference-tag.tsx`, #729: every pull request state × CI as a split tag, every issue state and GitHub issue status as a rail, a long repo name, in a message and in an Overview row; parts `states`, `titles` (#835: a long title cut, a short one, none, withheld, a long repo with a long title, in a sentence and in the Overview's column), `diff` and `diff-phone` (#445: View diff at the end of a pull request's tag, idle and with its read on its way), `commit` and `commit-phone` (#850: a commit's tag with and without its first line, withheld, a long repo, with View diff) and `phone`), the command result card's specimens (`command-results`, #752), the New thread form's (`new-thread-specimens`, #769: the channel without a composer and the form in a dialog, in its states and on a phone), Send later's (`scheduled-messages-specimens`, #309: the time picker, the Scheduled list in each state, the line under a composer), the Get started proof steps' (`onboarding-specimens`, #800: each step ✓ and ✗, the test's stages and a stall for each reason, All set, a phone's width), a machine's row (`machines-specimens`, #813: online, offline, outdated, a failing check, no machine, a phone's width), the Markdown editor's (`markdown-editor-specimens`, #820: empty, a message, disabled, the textarea alone, a phone's width; see `markdown-editor`), the Org settings' form (`org-specimens`, #372: named, people who no longer match, lists set by the environment, no name and no list, a refusal, a phone's width), the split button's (`split-button-specimens`, #787: each state, its menu, and the menu as a sheet on a phone), the addressed chip's (`addressed-specimens`, #833: one agent, several, a phone's width), and the scroll area (`shared/ui/scroll-area.tsx`, #754: at the top, scrolled, at the end, sideways, nothing to scroll).
