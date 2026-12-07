# Command-centre audit (#404, step 1)

<!-- The table is generated from `actions.md` (the action registry, `make gen-actions`); the verdicts are written by hand. -->

Every action of the web app against the drill-down of the command centre ([ADR-0033](../adr/0033-design-system-foundations.md),
#403, [04-design-language](04-design-language.md) "Drill-down", `apps/web/AGENTS.md`). The registry has **96 actions**
(the issue said 91; it has grown). Verdicts: **10 drill-down** (in 7 views; `theme.set` is contested), **80 stay direct**, **6 stay a dialog or page**.

## The gate, per action

A command becomes a drill-down only when it passes all three:

1. It **needs a choice from a list, or a narrowed list**, before it can run (not a toggle, a fixed go-to or a key on the selection).
2. The view **removes** something: a dialog, a page, a second picker, or a "go there and select first" step. If it only adds a second way to reach something that stays, the verdict is *stays direct* or *stays page*.
3. It runs **at once** after the choice (one action, one command); a form with several fields stays a dialog or page, the view only picks what goes into it.

Every converted command keeps its keybinding, and an item's `↵` / `⌘↵` / `⌘K` entries are registered actions (the view runs them through `IActionService`).

## The table

| Action | What it does today | Keys | Needs a choice? | Verdict | Why |
|---|---|---|---|---|---|
| `channel.loadOlderThreads` | Load older threads of a channel |  | no | stays direct | A page's “load more”; no choice. |
| `channel.join` | Join a channel |  | yes: a channel | **drill-down** | Becomes `⌘↵` of the `chat.channels` rows (the command centre stays open). |
| `channel.create` | Create a channel |  | no: a name (the typed text) | **drill-down** | The empty state of `chat.channels` offers “Create #name”; topic is optional and set later. Removes the create form inside the picker dialog. |
| `channel.toggleMute` | Mute or unmute the channel |  | no | stays direct | Toggles on what is on screen; runs at once. |
| `channel.toggleFollow` | Follow or unfollow the channel |  | no | stays direct | Toggles on what is on screen; runs at once. |
| `reaction.close` | Close the reaction picker |  | no (the emoji picker is in the message) | stays direct | The reaction picker is anchored to a message, not a list to search. |
| `reaction.add` | Add your reaction to a message |  | no (the emoji picker is in the message) | stays direct | The reaction picker is anchored to a message, not a list to search. |
| `reaction.remove` | Take your reaction back |  | no (the emoji picker is in the message) | stays direct | The reaction picker is anchored to a message, not a list to search. |
| `message.send` | Send the message | `mod+enter` | no | stays direct | Acts on the draft or message at hand. |
| `message.discard` | Discard a message that wasn't sent |  | no | stays direct | Acts on the draft or message at hand. |
| `conversation.start` | Start a direct conversation with these people |  | yes: the people | **drill-down** | Becomes the `↵` action of the `chat.direct` rows; no view of its own. |
| `conversation.loadOlderThreads` | Load older threads of a direct conversation |  | no | stays direct | A page's “load more”; no choice. |
| `commandCentre.open` | Open the command centre | `mod+k` | no | stays direct | The command centre's own mechanics. |
| `commandCentre.push` | Open a view in the command centre |  | no | stays direct | The command centre's own mechanics. |
| `keyboardHelp.open` | Show the keyboard help | `?` | no | stays direct | The command centre's own mechanics. |
| `handoff.create` | Hand off a thread to another agent |  | yes: an agent, then a form | **drill-down** | First step only: pick the agent (expertise in the detail pane), then the existing handoff form stays as it is. Removes typing a handle. |
| `ask.sendNow` | Send the answer just given now |  | no | stays direct | Acts on the ask at hand; answering is a one-tap or inline form in the thread. |
| `thread.markRead` | Mark a thread you read as read |  | no | stays direct | Runs at once, or is run by the app itself. |
| `notice.dismiss` | Dismiss a notice |  | no | stays direct | Runs at once, or is run by the app itself. |
| `notifications.enable` | Turn on notifications |  | no | stays direct | Runs at once, or is run by the app itself. |
| `notifications.disable` | Turn off notifications |  | no | stays direct | Runs at once, or is run by the app itself. |
| `notifications.closeThread` | Close the browser notifications of a thread you read |  | no | stays direct | Runs at once, or is run by the app itself. |
| `onboarding.dismiss` | Hide the Get started checklist |  | no | stays direct | Runs at once, or is run by the app itself. |
| `agents.filter` | Narrow the agents |  | yes: expertise and repo (two fields) | stays dialog/page | Contested (Q5). The directory page is the filter; a view would be a second way to the same list. |
| `profile.save` | Save my agent's profile |  | no: a form | stays dialog/page | Several fields; stays a form on its page. |
| `search.open` | Search messages | `/` | no | stays direct | Opens the `search` view (#403); the view exists. |
| `search.goTo` | Go to search | `g /` | no | stays direct | Opens the `search` view (#403); the view exists. |
| `search.openResult` | Open the thread at the message |  | no | stays direct | Item actions of the existing `search` view. |
| `search.openResultInPanel` | Open the thread in the side panel |  | no | stays direct | Item actions of the existing `search` view. |
| `search.copyLink` | Copy the link to the message |  | no | stays direct | Item actions of the existing `search` view. |
| `session.devSignIn` | Sign in with the dev login |  | no | stays dialog/page | Sign-in and name edit are page forms or one-off; not a list to choose from. |
| `session.setName` | Change my display name |  | no | stays dialog/page | Sign-in and name edit are page forms or one-off; not a list to choose from. |
| `session.signOut` | Sign out |  | no | stays dialog/page | Sign-in and name edit are page forms or one-off; not a list to choose from. |
| `settings.profile` | Go to profile settings | `g s` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `settings.open` | Open settings | `mod+,` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `settings.appearance` | Go to appearance settings | `g l` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `settings.notifications` | Go to notification settings | `g n` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `settings.agent` | Go to my agent's settings | `g e` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `settings.about` | Go to the hub's about page | `g o` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `settings.audit` | Go to the hub's audit log | `g u` | no (a section) | stays direct | Contested (Q2). Each runs at once and keeps its `g` chord; a Settings view only hides them from the root list. |
| `app.reload` | Reload the app |  | no | stays direct | Runs at once, or is run by the app itself. |
| `code.copy` | Copy a code block |  | no | stays direct | Runs at once, or is run by the app itself. |
| `drawer.close` | Close navigation |  | no | stays direct | Layout of the narrow screen. |
| `link.open` | Open a mentioned pull request or issue |  | yes: one of a thread's links | stays direct | Contested (Q4). The links are cards in the thread; a view removes no step, only a scroll. |
| `nav.open` | Open a page |  | yes: where to (a path) | stays direct | Contested (Q3). The plumbing action links and places run; the view for threads is `search` with recents on idle, not a new view. |
| `nav.work` | Go to work in progress | `g w` | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `nav.inbox` | Go to the inbox | `g i` | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `nav.sessions` | Go to my agent's sessions | `g x` | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `nav.me` | Go to my agent | `g a` | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `nav.swarms` | Go to my agent's swarms | `g r` | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `nav.agents` | Go to the agents | `g p` | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `nav.getStarted` | Go to get started |  | no | stays direct | A go-to with a fixed target: runs at once, keeps its chord. |
| `sidebar.toggleStar` | Star or unstar a space |  | no | stays direct | A toggle on what is on screen. |
| `sidebar.toggleSection` | Fold or open a sidebar section |  | no | stays direct | A toggle on what is on screen. |
| `picker.direct` | Start a direct conversation | `g d` | yes: a person or agent | **drill-down** | Pushes `chat.direct`; replaces the #282 dialog picker, so one picker less. |
| `picker.channels` | Browse, join or create channels | `g c` | yes: a channel | **drill-down** | Pushes `chat.channels`; replaces the second dialog picker. |
| `picker.close` | Close the picker |  | no | stays direct | Deleted with the dialogs (`Esc` pops the view). Not an action any more. |
| `swarmSettings.save` | Save the swarm settings |  | no: a form | stays dialog/page | Several fields; stays a form on its page. |
| `theme.set` | Choose a theme |  | yes: one of four | **drill-down** | Contested (Q1). Four fixed options, preview as you move; `theme.cycle` already is the fast way. |
| `theme.cycle` | Switch theme (system, light, dark, high contrast) | `g t` | no | stays direct | One chord cycles four values; runs at once. |
| `grant.revoke` | Revoke a thread grant | `shift+x` | yes: an active grant | **drill-down** | Lists active thread grants; today it needs a selected grant on the agent page. `shift+x` stays. |
| `session.copyTailCommand` | Copy terminal command | `c` | no | stays direct | Copies for the session on screen. |
| `thread.toggleMute` | Mute or unmute the thread | `m` | no | stays direct | Toggles on what is on screen; runs at once. |
| `thread.toggleFollow` | Follow or unfollow the thread | `f` | no | stays direct | Toggles on what is on screen; runs at once. |
| `reaction.pick` | React to the message | `r` | no (the emoji picker is in the message) | stays direct | The reaction picker is anchored to a message, not a list to search. |
| `thread.close` | Close the thread (it is done) | `x` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.reopen` | Reopen the thread | `shift+r` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.leave` | Leave the thread | `escape` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.next` | Open the next thread in the list | `j` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.previous` | Open the previous thread in the list | `k` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.first` | Open the first thread in the list | `g g` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.last` | Open the last thread in the list | `shift+g` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.panel` | Show or hide the thread details | `]` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `thread.toggleList` | Hide or show the thread list | `[` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `channel.toggleArchived` | Show or hide a channel's archived threads |  | no | stays direct | Toggles on what is on screen; runs at once. |
| `composer.mention` | Mention someone in the reply |  | yes: a person or agent | stays direct | Contested (Q4). The composer's inline suggestions are already the picker; a view would be a second one. |
| `message.toggleAnswer` | Answer the ask with this reply, or reply without answering | `mod+alt+a` | no | stays direct | Acts on the draft or message at hand. |
| `ask.answer` | Answer an ask |  | no | stays direct | Acts on the ask at hand; answering is a one-tap or inline form in the thread. |
| `ask.approve` | Approve the selected ask | `a` | no | stays direct | Acts on the ask at hand; answering is a one-tap or inline form in the thread. |
| `ask.deny` | Deny the selected ask | `d` | no | stays direct | Acts on the ask at hand; answering is a one-tap or inline form in the thread. |
| `ask.undo` | Undo the answer just given | `mod+z` | no | stays direct | Acts on the ask at hand; answering is a one-tap or inline form in the thread. |
| `inbox.open` | Open the thread of the selected inbox item | `o` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `inbox.done` | Mark the selected inbox item done | `e` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `agents.panelClose` | Close the agent's summary | `escape` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `settings.back` | Leave settings and go back to the app | `escape` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `drawer.open` | Open navigation | `g m` | no | stays direct | Layout of the narrow screen. |
| `list.next` | Select the next item in the list | `j` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `list.previous` | Select the previous item in the list | `k` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `list.first` | Select the first item in the list | `g g` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `list.last` | Select the last item in the list | `shift+g` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `list.open` | Open the selected item | `enter` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `list.preview` | Show the selected item in the side panel | `space` | no | stays direct | Keys on the selection or position on screen; no list to narrow. |
| `swarms.live` | Show the swarms at work | `1` | no: a tab of a page | stays direct | Tabs on a page people work on (`1`/`2`); a view would be a second way to the same list. Contested (Q5). |
| `swarms.archived` | Show the archived swarms | `2` | no: a tab of a page | stays direct | Tabs on a page people work on (`1`/`2`); a view would be a second way to the same list. Contested (Q5). |
| `subAgent.stop` | Stop the selected sub-agent | `shift+x` | yes: a running sub-agent | **drill-down** | Same as `session.stop`, for a swarm's sub-agents; `↵` asks to confirm. |
| `session.stop` | Stop a session | `shift+x` | yes: a running session | **drill-down** | Lists running sessions with state and age; today it only exists when one is selected on the Sessions page. `shift+x` on a selection stays. |

## The drill-down views

All items run existing actions; **removes** lists what goes away. Views are `local` unless noted. On a phone the detail pane is absent and the views still work.

### `chat.direct`: `picker.direct` (`g d`), `conversation.start`
- **Items:** every person and agent you can talk to (name; hint: handle, and "agent of …"); fuzzy-filtered.
- **Accessory:** People / Agents / All (default All).
- **Detail pane:** the last messages of the existing conversation with them, or "No conversation yet".
- **`↵`** `conversation.start` with `handles` (opens the conversation); **`⌘↵`** none (a group conversation needs several people, left out of this slice); **`⌘K`:** open profile (`nav.open`).
- **Removes:** the direct-picker dialog (`direct-picker.view`, `use-direct-picker`, its dialog state) and `picker.close` for it. `g d` now opens the command centre in `chat.direct`. The picker has no route, so no redirect.

### `chat.channels`: `picker.channels` (`g c`), `channel.join`, `channel.create`
- **Items:** all channels (name; hint: topic).
- **Accessory:** All / Joined / Not joined (default All).
- **Detail pane:** topic and the latest threads of the channel.
- **`↵`** `nav.open` to the channel (joined) or `channel.join` then open (not joined); **`⌘↵`** `channel.join` for a not-joined channel (the command centre stays open); **`⌘K`:** mute / follow.
- **Empty state:** "Create #{query}" as the only row; `↵` runs `channel.create` with `name` = the typed text (topic empty, set on the channel afterwards).
- **Removes:** the channel-picker dialog with its create form (`channel-picker.view`, `use-channel-picker`) and the second picker. No route, no redirect. The onboarding step that runs `picker.channels` keeps working (it opens the view).

### `handoff.agent`: `handoff.create` (the picking step only)
- **Items:** agents of other people (name; hint: expertise); fuzzy-filtered over name and expertise.
- **Accessory:** none (the typed text matches expertise).
- **Detail pane:** the agent's profile summary (expertise, repos, current work).
- **`↵`** opens the existing handoff form with the agent set (the form, with `what` and `repo`, stays a dialog and still runs `handoff.create`); **`⌘K`:** open profile.
- **Removes:** typing an agent handle by hand in the handoff form (the agent field becomes fixed text). No route.

### `work.sessions-to-stop` and `work.sub-agents-to-stop`: `session.stop`, `subAgent.stop`
- **Items:** your agent's running sessions (label, harness; hint: state and age), or the running sub-agents of your swarms (hint: swarm, state, age), from the existing work store.
- **Accessory:** none.
- **Detail pane:** the thread it works on and its last activity (sessions); the swarm and its brief (sub-agents).
- **`↵`** asks to confirm (a dialog naming what is lost, as today), then runs `session.stop` / `subAgent.stop`; **`⌘K`:** open the thread.
- **Removes:** no dialog or page, but the step "navigate to the page, select the item, then stop". `shift+x` on a selection stays. The root rows "Stop a session…" and "Stop a sub-agent…" are always listed (today only when something is selected).

### `agent.grants`: `grant.revoke`
- **Items:** active thread grants (thread title; hint: agent, granted when).
- **Accessory:** none.
- **Detail pane:** the thread's last message and what the grant allows.
- **`↵`** runs `grant.revoke` (reversible by granting again, so no confirm, as today); **`⌘K`:** open the thread.
- **Removes:** "go to the agent page, select the grant". `shift+x` stays.

### `theme.set`: contested, see Q1
- **Items:** System, Light, Dark, High contrast (the current one is marked); **no** accessory or detail pane. The app previews the highlighted theme live; `Esc` restores the current one.
- **`↵`** `theme.set`.
- **Removes:** nothing (the Appearance setting stays), it only adds a second way. That is why it is contested; the table counts it as a drill-down only if the owner picks Q1 B or C.

## Contested rows

Each is one question for the owner, answerable from a phone. Five, grouped.

**Q1: Choose a theme (`theme.set`).** Should it become a live-preview drill-down?
- A. **No**: keep `g t` cycling and the Appearance setting. *(my recommendation: it removes nothing, and gives one setting two ways)*
- B. Yes, a four-row view with live preview, and `g t` opens it instead of cycling.
- C. Yes, as an extra root row; `g t` keeps cycling.

**Q2: Settings sections (`settings.*`, `g s` `g l` `g n` `g e` `g o` `g u`, `⌘,`).** Seven rows in the root list today.
- A. **Keep them direct** *(recommended: each runs at once, the chords stay, no step removed)*.
- B. One "Settings ›" root row that pushes a sections view; the chords stay.
- C. As B, and hide the seven rows from the root list.

**Q3: Going to a thread (`nav.open`).** How do people jump to a recent thread from `⌘K`?
- A. **Fill the idle state of the `search` view with recent threads** (grouped by space), no new view *(recommended: one view, no new concept; `/` is already the way in)*.
- B. A separate "Go to thread ›" view with recents by space and a space accessory.
- C. Neither: sidebar and the inbox are enough.

**Q4: Mention and links (`composer.mention`, `link.open`).** The composer already suggests people inline and links are cards in the thread.
- A. **Both stay as they are** *(recommended: a view would be a second way to what the composer and the thread already do)*.
- B. A "Links in this thread ›" view for `link.open` only.
- C. Both as views.

**Q5: Agents and swarms lists (`agents.filter`, `swarms.live`, `swarms.archived`).** These are filters on pages people work on.
- A. **Keep the pages as the way** *(recommended)*.
- B. Add "Find an agent ›" (by expertise, `↵` opens the profile) and "Swarms ›" (accessory live / archived, `↵` opens the swarm channel) views next to the pages.
- C. As B, and the views replace the filter form and the tabs.

Answers other than the recommended ones change the matching table rows; B or C answers add a slice after slice 5.

## The slices

Order: pickers first (they remove dialogs), then "pick something to act on", then go-to lists. Each PR carries its Playwright test (by keybinding and from the root of `⌘K`) and screenshots, and updates `docs/design/actions.md` (`make gen-actions`) and the patterns catalog. Ready to file under #404, milestone D2.

### Slice 1: `chat.direct`, `g d` as a drill-down
- **Problem:** to start a conversation you open a dialog picker that is separate from the command centre: one more picker to learn, no preview, and `picker.direct` plus `picker.close` state stay alive.
- **Why not simpler:** leaving the dialog keeps two pickers. Restyling it would still not search, preview or share the footer keys. It needs only #403's view.
- **Done when:** `g d` and the root row "Start a direct conversation" open the view; the dialog and its use case are deleted.

### Slice 2: `chat.channels`, `g c` as a drill-down
- **Problem:** browsing, joining and creating channels is a second dialog picker with its own create form.
- **Why not simpler:** keeping the dialog leaves one place with a picker of its own, and join/create stay hidden. It is the same pattern as slice 1, so it is cheap after it.
- **Done when:** `g c` opens the view with accessory; `↵` opens, `⌘↵` joins, the empty state creates; the dialog is deleted; the onboarding step still works.

### Slice 3: `handoff.agent`, pick the agent first
- **Problem:** a handoff asks you to type an agent handle you may not remember, and the expertise (the reason to choose one) is not visible.
- **Why not simpler:** a dropdown in the form gives no search over expertise and no detail. Putting the whole form in a view fails the gate: it has several fields, so it stays a dialog.
- **Done when:** "Hand off a thread…" opens the view, then the form with the agent set.

### Slice 4: stop and revoke (`session.stop`, `subAgent.stop`, `agent.grants`)
- **Problem:** these commands exist only after you navigate to a page and select the item; from anywhere else `⌘K` does not offer them.
- **Why not simpler:** a shortcut to the page still needs navigating and selecting. One slice for three views because they share one shape (local list, confirm, run).
- **Done when:** each root row is always listed, the confirmation stays, `shift+x` on a selection is unchanged.

### Slice 5: go-to lists (only what the owner chose in Q1 to Q5)
- **Problem:** getting to a recent thread from `⌘K` needs a typed search today.
- **Why not simpler:** recents in the idle state of `search` (Q3 A) costs one idle list and no view; a separate view only if the owner picks B.
- **Done when:** the chosen answers are built; with every recommendation taken, this slice is only the idle recents of `search`.
