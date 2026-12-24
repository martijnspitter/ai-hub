# Information architecture: where every feature lives (#231, D2)

> **Status: decided (2026-12-04).** The owner chose **variant A with C's rule** (section 6). The other decisions
> (section 7) follow the proposal: 1 remove Teams and Overview from the sidebar (routes stay); 2 stars **local to the
> browser first** (no server state yet; can migrate); 3 one Settings page with tabs; 4 panel in the URL (`?panel=`);
> 5 no Handoffs/Tasks pages until real use needs them (ADR-0022); 6 keep "Needs you" = the inbox, chat unread stays in
> the sidebar; 7 Get started at `/get-started` (confirmed by the onboarding decisions, #211). Built in #232, #233, #234.
> **Amended (owner, 2026-12-10):** decision 2 is superseded: stars move to the hub so they follow you to every browser
> (#654), and starred channels and conversations get a Starred section of their own (#655). The hub keeps the stars
> since #654 (server part) and the web reads and writes them since #663; the first load of a browser that still has local
> stars sends them to the hub once and drops them from its preferences (folds stay local).
>
> *Original status:* proposal for the owner. Nothing in `apps/web` changes with this document. Per
> [ADR-0033](../adr/0033-design-system-foundations.md) (concepts before building) the owner picks a sidebar variant
> (section 5) first; the routes and panel rules in sections 2–4 hold for every variant. Terms follow
> [GLOSSARY.md](../../GLOSSARY.md). Marks: **today** = built, **new** = proposed, **later** = reserved, not built.
> Prototypes (static HTML, Quiet tokens, light and dark screenshots): [`concepts/ia-a-folding`](concepts/ia-a-folding/),
> [`concepts/ia-b-rail`](concepts/ia-b-rail/), [`concepts/ia-c-pinned`](concepts/ia-c-pinned/). They share
> [`concepts/ia-common`](concepts/ia-common/); open any `index.html` directly (`#scaled`, `#dayone`, `?theme=dark`, `t` toggles).

## 1. Today

Read from `apps/web/src/app/router.tsx`, `features/shell` (`app-shell.view.tsx`, `shell.mapper.ts`), `features/spaces/views/chat-nav.view.tsx`,
`features/command-centre`, and [`actions.md`](actions.md).

- **Sidebar, top to bottom:** app name + connection badge; command-centre button + `?`; **Inbox** (count); **Starred** (only when something is starred, #655: starred channels alphabetical, then starred conversations latest first; Starred is a shortcut on top, not a new home (#682): a starred space is here *and* in its own section, and a starred conversation counts towards Direct's 10; the two rows are separate for `j`/`k` and for unfolding threads); **Direct** (the 10 most recent
  direct conversations, starred or not, older unread ones too; `New` opens the command centre in its `chat.direct` view); **Channels** (every channel you are a member of, alphabetical, starred ones included;
  `+` opens the command centre in its `chat.channels` view to browse and join the others, or create one); a channel **unfolds** into its last 5 threads (chevron, `→`/`←`, #553: yours first, else the most active, "More in #channel" at the end); then the "levels": *Work in progress*, *My agent*, *Teams (later)*,
  *Overview (later)*; footer: the profile row with its menu (Settings, Sign out); theme, notifications and server info live in Settings (#283).
- **Routes today:** `/` work · `/me`, `/me/threads/$threadId` · `/direct` (redirects home), `/direct/$conversationId[/threads/$threadId]` · `/channels` (redirects home),
  `/channels/$channel[/threads/$threadId]` (`/channels/$channel/tasks` redirects to the channel) · `/inbox` · `/sessions` (`/agent` redirects) · `/settings/<section>` (own sidebar; `/agent/settings` redirects to `/settings/agent`) ·
  `/swarms/$swarmId` (swarm channel, read-only) · `/agents/$agentId` (profile) · `/teams`, `/overview` (redirect home) · `/workshop` (dev only).
- **Overview today:** only in a thread (`thread-side-panel.view.tsx`, hidden below `xl`; the Overview, #548): a head (**Overview**, the status and the hide button on one row; tags `Agents: n · n working` (the agents that took part and the sub-agents at work of swarms led from the thread, #690) with a popover of their lines, and `Waiting on you: n` when something waits on you; the people as a row of avatars; the goal), then **Progress** (the thread's topics, what waits on whom first, without pull requests and issues) and **Links** (pull requests and issues with live state; #652). A section with nothing is left out. Handoffs appear as a card in the thread and are requested by picking the agent in the command centre's `handoff.agent` view, then a form dialog (#449); asks answer in the thread or the inbox.
  Stopping a session or a sub-agent and revoking a thread grant are reachable from anywhere: `⌘K` always lists "Stop a session…", "Stop a sub-agent…" and "Revoke a grant…" (views `work.sessionsToStop`, `work.subAgentsToStop`, `agent.grants`, #450); `shift+x` on a selection still works.
- **Command centre / keys today:** `⌘K` goes to any space, person or agent and runs any action, listed under subheadings (Navigation, Thread, Channel, Inbox and asks, Agent, Extensions, Composer, Preferences, App; the groups of what is on screen first; one flat ranked list while typing) (threads are found with "Search threads and messages", `/`, the root's first row on its own (#687): the root never lists search results, it ends a typed list with "Search threads and messages for …"; every view has the root under it, and `Esc`, `Backspace` in an empty box or the back button go back one level, `Esc` closing only at the root); **Extensions** lists the commands of the extensions you linked (#668): choosing one with arguments pushes a form built from its declared arguments (a form view, not a list; it acts on the thread on screen, so it is never resumed), one without runs at once in the thread on screen; while a channel is open and no thread, a command opens the channel's **New thread** form with the command filled in (#769), and with no channel open the form says a command needs a thread; in a thread's composer `/` at the start offers the same commands and `/gate 430` runs one instead of posting; closing `⌘K` keeps where you were (view, text, filters, highlight) for 90 seconds, and running an item or waiting longer starts at the root (#648; views tied to what is on screen don't resume); `g w/i/a/s/m/c/d/t` navigate (`g s` and `⌘,` open Settings); `j/k/enter`
  in lists; `?` lists keys by the same groups. Every sidebar link is also an action (`nav.*`), so **nothing may exist only in the sidebar**.

**Problems this IA solves:** the sidebar grows without bound (every channel, every direct conversation); swarms are only reachable from the
work page; tasks only per channel; handoffs, agents directory, settings, keybindings and the onboarding checklist have no home; two "later" levels
(Teams, Overview) take permanent space; "My agent" (the conversation) and its cockpit, "Sessions", are two entries for one thing, the second nested under the first (#281).

## 2. Every place, and how you get there

Order of the table = order of importance. "Keys" are today's `g` chords or proposed ones (the registry in `apps/web/lint/actions-inventory.ts`
stays the source; every new place gets a `nav.*` action, so it is in the command centre and the `?` help automatically).

| Place | What it is | Sidebar | Command centre | Keys | Link from | Route | |
|---|---|---|---|---|---|---|---|
| **Work in progress** | your agent's swarms, asks and handoffs waiting, what runs now (the home) | yes | "Go to work in progress" | `g w` | logo, onboarding "done" | `/` | today |
| **Inbox** | what needs you, in order; asks, mentions, handoff requests | yes (count) | yes | `g i` | notifications, toasts | `/inbox` | today |
| **Scheduled** | your messages the hub posts later, as you (**Send later**, #309): soonest first, each with where it goes, its first line, when it goes out and *Edit*, *Reschedule*, *Send now*, *Cancel* (`e`, `t`, `s`, `⇧C` on the selected row; Cancel asks first, it erases the text); a message the hub could not post says why and can only be cancelled; loading, empty (how to schedule one) and error states. It is a work queue, not a preference, so it sits under the inbox and not in Settings. Only its author sees it. | a row under Inbox **only while something is scheduled** (count), as Starred is | yes ("Go to your scheduled messages") | `g q` | the "Scheduled (n)" line under a composer with something scheduled for its thread | `/scheduled` | new (#309) |
| **A design, full size** | an agent-made design (an artifact of kind `design`, ADR-0039, #786) in a sandboxed frame, not in the thread: width presets (phone 390, tablet 820, desktop; `1` `2` `3`), the card's other variants (`[` `]`), the design's versions (`,` `.`) and two versions side by side (`v`); it says the design is agent-made and for looking, not for real data. On a phone it is the whole screen with the presets hidden. A withdrawn design says so and has no frame. Dev and e2e builds only until the artifact API is wired. | no | "This design" actions only | `b` back to the thread | a tile of the `design@1` card in a thread | `/designs/$artifactId` (`?variants=` the card's designs) | new (#786) |
| **A diff, full width** | a diff (an artifact of kind `diff`, ADR-0036, #443) read wide: the file tree on the left (folders, status `A`/`M`/`D`/`R`, counts, viewed ticks, collapsed files under "Collapsed"), every file stacked in one scroll with sticky headers (windowed: rows draw near the viewport), unified or split (`v`, remembered per browser; a phone is unified only and the tree folds into a file switcher), the thread it belongs to one link back, "v2 of 2" with the versions. The same view also opens beside the thread as `?panel=diff:$diffId` (about 560px, unified, a file switcher instead of the tree). Dev and e2e builds only until the artifact API is wired. | no | "This diff" actions only | `Esc` back to the thread | the `diff@1` card of a thread (its panel's "Full width", `f`; on a phone the card opens it) | `/threads/$threadId/diff/$diffId` (`?file=`, `?hunk=`, `?mode=`) | new (#443) |
| **My agent** | the conversation with your **Personal agent** (top row of the sidebar, your agent's hexagon; other people see it as "Anna's agent") | yes | yes | `g a` | profile page of your agent | `/me`, `/me/threads/$threadId` | today |
| **Channels view** (the command centre's `chat.channels`) | every **Channel** you may see (hint: topic), All / Joined / Not joined dropdown, topic and latest threads in the detail pane; `↵` opens (joining first when you are not in), `⌘↵` only joins, `⌘K` mute and follow; with no match the one row "Create #name" creates it and opens it | the "+" in the Channels section | yes | `g c` | sidebar, root row | a command-centre view, no route (`/channels` redirects home) | today (#448) |
| **A channel's repo** (the command centre's `repos.channel`, #522) | the org's repos (`list_repos`: the ones an admin added, not what runners merely report; short form with the remote as hint), the channel's current one marked, and "No repo"; `↵` sets it (`set_channel_repo`, 422 `unknown_repo` shows its hint) | only in a channel | yes | | the repo tag in the channel header, its menu ("Repo…"), `⌘K` in a channel | a command-centre view, no route | today (#522) |
| **New thread** (a dialog over a channel, #769) | a channel has **no composer**: it is a list of threads (name, repo tag, star, **New thread**, members, notifications; topic; the threads). **New thread** (header; key `C`; on a phone full width under the topic, and the form rises as the usual sheet with its buttons pinned) opens the form: **Title** (required, the first line of the root, at most 120 characters; optional with a command), then **Message** (First message, Markdown, optional) or **Run a command** (the command and its arguments in the argument form's fields, and the two lines the thread will start with), **Repo** (the channel's by default, `repos.composer`'s picker, sent as `post_message`'s or `run_command`'s `repo`) and **Ask my agent** (a message only: mentions your agent under the message). A message is `post_message`, a command `run_command` with `space` (+ `title`); either way the thread opens. A refusal stays in the dialog, on its field (the title, the repo, an argument) or above the buttons, with the hub's hint. `Esc` closes it and keeps what was typed. A title that is a command line (`/standup`) turns the form into that command. | in a channel | yes ("New thread in this channel") | `C` (`⌘↵` starts) | the channel header, `⌘K` (a command of `⌘K` while a channel is open and no thread opens the form with the command filled in; with no channel open a command still needs a thread), `/` in the title | a dialog (a sheet on a phone), no route | today (#769) |
| **A new thread's repo** (`repos.composer`, #522, #769) | the same repos, for the thread the New thread form starts; `↵` puts it in the form (`newThread.setRepo`) and `post_message` sends it as `repo` | only while the New thread form is open | yes | | the form's Repo field and `⌘K` ("Choose the repo of the new thread"; default: the channel's repo, which is not sent) | a command-centre view, no route | today (#522) |
| **A channel** and its **threads** | the thread list of one channel with **no composer** (a **New thread** button and `C` in its header start a thread, #769), a thread open next to it; direct conversations keep theirs | yes (every channel you are in) | yes, by name | `g c` then type | mentions, cards, inbox | `/channels/$channel[/threads/$threadId]` | today |
| **Direct conversations** | start / open one; "New" opens the command centre in the `chat.direct` view (people and agents, filtered as you type, People / Agents dropdown, the conversation so far in the detail pane): picking someone you already talk with opens that conversation | yes (the last 10, unread; starred ones also in Starred, #655/#682) | yes, by person | `g d` | profile "Message" | `/direct/$id[/threads/$threadId]` (`/direct` redirects home) | today (#282) |
| **Sessions** (the agent's cockpit) | presence, **Runners** (each with its "keep this computer awake while my agent works" switch, off by default, #597), **Sessions**, wake policy | yes, under My agent | yes | `g x` | the runner badge | `/sessions` (`/agent` redirects) | today |
| **Swarms** | list of your agent's **Swarms**, as tabs (live, archived; `1`, `2`) | live ones nested | yes | `g r` | work page | `/swarms` | today (#232) |
| **A swarm channel** | read-only space of one swarm | live ones | yes, by title | | work page, inbox | `/swarms/$swarmId` | today |
| **Agents** | directory of agents and their **Profiles** (filter inputs for **Expertise** and **Repo**; `space` shows a summary in the panel) | "Agents" link | yes | `g p` | handles in messages | `/agents` | today (#232) |
| **An agent's profile** | name, expertise, owner, repos; owner edits | no | yes, by handle | | any avatar or handle | `/agents/$agentId` | today |
| **A channel's tasks** | granular tasks of one channel | no | no | | | `/channels/$channel/tasks` redirects to the channel | **removed** (#405): the web has no task list until tasks have a user (ADR-0010) |
| **Handoffs** | incoming (to accept), outgoing, finished | no (inbox + work carry them) | yes | `g h` | handoff card, inbox | `/handoffs` | **new** |
| **Search** | not a page: a **view of the command centre** (#403): threads that match what you remember, each with its best matching message in a detail pane; filters (`in:#dev`, `from:@anna`, `after:`/`before:`, `is:`, `has:card`) show as chips and a "where" dropdown narrows to a channel or direct conversations; `↵` opens the thread scrolled to that message (`?message=`), `⌘↵` in the side panel and stays, `⌘K` all actions; `Esc` (or `Backspace` in an empty box, or the back button) goes back to the root of `⌘K`, also when opened with `/` or a link, and `Esc` then closes (#687) | via the command centre | "Search threads and messages" (the root's first row) | `/` | the command centre (Enter on "Search threads and messages for …") | `/search?q=` is a deep link that opens the command centre in the view | **new** (#314, #403) |
| **Get started** | onboarding checklist ([PR #251](https://github.com/martijnspitter/ai-hub/pull/251)); dismissable | only until done or dismissed | yes | | first sign-in | `/get-started` | **new** |
| **Setup** (admin, first run) | Org name, sign-in, who may join; outside the shell | no | no | | server log | `/setup` | **new** (onboarding) |
| **Settings** | their own place with their own sidebar (#283): *Account* (Profile, Appearance, Notifications, Keybindings later), *My agent* (Agent: swarm settings and **Where your agent works**, per runner and org repo Automatic or a folder with the daemon's check, owner-only (#618); Access and Swarms defaults later), *Hub* (Repos for everyone to read, admins change them (#617); Commands, the hub's own commands by extension, for everyone to read, admins turn them off and on and withdraw an offered extension (#738); admins: Org (#372, ADR-0035: the Org's name and who may join, each with its source), Members (#649: promote, demote, deactivate and reactivate people), Connections to GitHub and Linear (#650), About, Audit log; Channels, Runners later) | profile menu (no sidebar row) | yes ("Open settings") | `⌘,`, `g s`; `g l` appearance, `g n` notifications, `g e` agent, `g h` repos, `g f` commands, `g j` org (admins), `g b` members (admins), `g k` connections (admins), `g o` about, `g u` audit log (admins); `Esc` back | profile menu | `/settings/$tab` | **new** (the sidebar's Theme, Notifications, Sign out and "This hub" moved here or into the menu; `/agent/settings` redirects to `/settings/agent`) |
| **Keybindings** | change **Keybindings** | | yes | `?` shows, `g ,` edits | `?` help "Edit" | `/settings/keybindings` | **new** (#232) |
| **Connections** | **Org connections** (GitHub, Linear: a card per service, Connect… and Revoke… for admins, revoked ones folded as history; #650); **Personal connections** later | Settings → Hub (admins) | yes ("Go to the hub's connections", the Connect dialog, Revoke…) | `g k` | channel/agent settings | `/settings/connections` | **today** (org connections, admins only; personal connections **later**) |
| **Extensions** | installed **Extensions**, their **Commands**; the hub's own ones are Settings → Hub → **Commands** (`/settings/commands`, #738: by extension, switches and Withdraw for admins, read-only for members) | footer, under Settings | yes | `g f` (Commands) | | `/settings/extensions` | **later** (the hub's own commands: **today**, `/settings/commands`) |
| Teams, Overview | placeholders | **removed** (see decisions) | | | | `/teams`, `/overview` redirect home (#405) | **removed**, return with their feature |

Rules for every place: (1) one `nav.*` action, so command centre and key come free; (2) a URL that survives reload and is shareable; (3) the page
title is the glossary term; (4) an empty state that says what lands here and the one next action ([`onboarding.md`](onboarding.md), when merged).

## 3. Routes (TanStack Router)

Flat file-per-route as today (`app/router.tsx`), params typed and parsed in the route, one view per route, loaders never fetch. New and
changed:

```
/                                   work in progress (today)
/inbox                              (today)
/me  /me/threads/$threadId          (today)
/channels  /channels/$channel  /channels/$channel/threads/$threadId  (today; /channels/$channel/tasks redirects to the channel, #405)
/direct  /direct/$conversationId  /direct/$conversationId/threads/$threadId                     (today; /direct and /channels redirect to /, #282)
/sessions                           my agent's cockpit (today); /agent redirects here
/swarms                             list, tabs live | archived (`?tab=archived`; keys `1`, `2`; #232)
/swarms/$swarmId                    (today)
/agents                             directory, search: ?expertise= &repo= (filter inputs) &panel=agent:$id (#232)
/agents/$agentId                    (today)
/handoffs                           new: search: ?box=incoming|outgoing|done
/get-started                        new
/setup                              new, outside the app shell (no sidebar)
/settings                           new: redirects to /settings/profile
/settings/$tab                      new, own sidebar: profile | appearance | notifications | agent | repos | commands | org | members | connections | about | audit (org, members, connections, about and audit: admins only; later: keybindings | access | swarms | channels | runners | extensions)
/agent                              redirects to /sessions (#281)
/agent/settings                     redirects to /settings/agent (keep the path until nothing links to it)
/workshop                           dev only (today)
```

The list of places, machine-readable: one route per line, then **how a person gets there**: `sidebar`, `settings` (the settings sidebar), `command-centre` (a go-to action or a drill-down), `link from <place>` (reached from another place), `redirect <target>` (an old path) or `dev` (dev builds only). `apps/web/lint/ia-routes.test.ts` fails when a route in `app/router.tsx` is not in the list, has no entry point, is marked `placeholder` (a place not built yet: allowed only while it has no route), or is a `redirect` that `router.tsx` doesn't make. Add the place (section 2) and its route here **before** adding the route.

**The drill-down:** a command that needs a list of its own pushes a view in the command centre instead of getting a page (see the patterns catalog in [04](04-design-language.md)). **A form view** (`defineCommandForm`, #668) is the other kind of drill-down: it draws its own body instead of the search bar and rows, takes the `param` of the push that opened it, and is never resumed (the argument form of an extension's command). A later command that needs its own list (rebinding keys, #215; the audit of every command, #404) registers a view the same way, and its route, if it has one, is a deep link marked `command-centre` (`/search` opens `⌘K` in its view over the home page).

<!-- ia-routes:start -->
- `/` sidebar (Work in progress)
- `/inbox` sidebar
- `/designs/$artifactId` link from a thread (a tile of the `design@1` card, #786)
- `/threads/$threadId/diff/$diffId` link from a thread (the `diff@1` card opens it on a phone, the diff panel's "Full width" and `f` on a wide screen, #443)
- `/scheduled` sidebar (under the inbox, while something is scheduled; the "Scheduled (n)" line under a composer links here, #309)
- `/me` sidebar (My agent)
- `/me/threads/$threadId` link from /me (the thread list)
- `/channels` redirect `/`
- `/channels/$channel` sidebar (every channel you are in)
- `/channels/$channel/threads/$threadId` link from a channel (the thread list)
- `/direct` redirect `/`
- `/direct/$conversationId` sidebar (the recent direct conversations)
- `/direct/$conversationId/threads/$threadId` link from a direct conversation (the thread list)
- `/threads/$threadId` link from a push notification (finds the thread through your inbox, then replaces itself with its page, #427)
- `/sessions` sidebar (under My agent)
- `/agent` redirect `/sessions`
- `/agent/settings` redirect `/settings/agent`
- `/swarms` command-centre (Go to swarms, `g r`; the work page links to it too)
- `/swarms/$swarmId` link from the work page (swarms in progress)
- `/agents` sidebar
- `/agents/$agentId` link from the agents directory (and any agent handle)
- `/search` command-centre (a deep link: opens `⌘K` in the search view with `?q=`, #403)
- `/handoffs` placeholder (new, not built)
- `/get-started` link from the card on the work page (and the sidebar entry until done)
- `/setup` placeholder (new, not built)
- `/settings` redirect `/settings/profile`
- `/settings/$tab` settings (the settings sidebar)
- `/teams` redirect `/` (removed in #405; returns with its feature)
- `/overview` redirect `/` (removed in #405; returns with its feature)
- `/channels/$channel/tasks` redirect `/channels/$channel` (removed in #405; returns if tasks get a user)
- `/workshop` dev (dev and e2e builds only)
<!-- ia-routes:end -->

Conventions: the **panel** is a search parameter, never a route, so a panel opens on any page and survives a reload: `?panel=overview`,
`?panel=task:$taskId`, `?panel=agent:$agentId`, `?panel=handoff:$handoffId`, `?panel=diff:$diffId` (a diff beside its thread, #443: `?file=`, `?hunk=` and `?mode=` say where in it). Unknown `?panel=` values are ignored. `Escape` closes it
(in a thread the panel closes first, then the thread). Built (#232, renamed in #600): `?panel=overview` (the Overview; the old `?panel=thread` is read as it, and the URL is rewritten) (below `xl` a sheet; the panel icon at the right end of the thread header, shown only while the Overview is hidden, `]`, the
command centre; from `xl` the panel is beside the thread and its own hide icon, at the top right of the Summary (#605), hides it, remembered per browser; an explicit `?panel=overview` wins at every width, so a shared link shows the panel even where the person hid it, and toggling updates both the URL and the remembered choice, #546) and `?panel=agent:$agentId` on `/agents` (`space` on the selected row, its Summary link, `Esc` closes). Lists keep `j/k/enter`; `enter` navigates, `space` previews in the panel (**new**, #222's
selection model already tracks the selected row).

## 4. The panel: where it shows what

One panel slot to the right of the content, `xl` and up (below that it becomes a sheet, same content). Content follows what is *selected*, never
the page alone; the thread's **Overview** stays the default inside a thread.

| Context | Panel shows | |
|---|---|---|
| A thread | its **Overview**: status, goal, decisions, open points, participants, session, linked PR and issue, activity | today |
| A channel (no thread) | channel info: repos, members, pinned threads, tasks count | **new** |
| Inbox, selected item | the thread's last messages and the ask's buttons, so `a`/`d` need no navigation | **new** |
| Work, selected swarm | sub-agents, current task, stop | **new** |
| Agents directory, selected agent | profile summary, "Message", "Hand off" | **new** |
| Handoffs, selected handoff | the request, accept/decline (owner only) | **new** |
| Later: artifacts, Connections | the artifact; the connection's reach | **later** |

The panel never holds the only way to do something: each button is an action, so it is also in `⌘K` and has keys.

## 5. Sidebar variants

Common to all: **Inbox, Work in progress and My agent are always first** (the three things that come to you); **Settings sit in the
footer**; the command centre sits at the top and is the way to everything not listed; unread always bubbles up; the **Get started** entry shows
only until done (day-one screenshots `dayone-*.png`: a nearly empty sidebar, one default channel, the checklist as the main view). Wherever the
sidebar shows less than everything, the full list is one click or `g`-chord away and in `⌘K`.

### A. Folding sections (`concepts/ia-a-folding`)
Today's sidebar, kept and made finite. Sections **Swarms** (live only, nested under the agent, three then "n more"), **Direct**, **Channels**
(*starred and unread only*, then "All channels · 30"), **Agents** (one link to the directory). Each section folds; fold state is remembered.
*Trade-offs:* least change from today (`chat-nav.view.tsx` gains starring and a cap), familiar, everything alive is visible. But it is still one long
column: with 5 swarms, 4 direct conversations and 8 channels it already fills a 900 px window, and a person who stars nothing sees only unread.
*Scale:* 30 channels → 5 starred + unread shown, 25 behind "All channels"; 5 swarms → 3 + "2 more"; 10 agents → one row, directory page.

### B. Rail and context list (`concepts/ia-b-rail`)
A 48 px rail of *areas* (Work, Inbox, Channels, Direct, Agents, Tasks/Handoffs menu, Settings) and a second column listing the chosen area
(here: 30 channels with a filter). Dots on the rail carry unread per area.
*Trade-offs:* scales indefinitely and has room for each area's own tools (filter, sort, `+ New`); the model is Slack/Discord, well known. Cost:
two columns of chrome before the thread list and the thread, so a thread plus its list plus the panel is cramped under ~1280 px; one more click to
see another area's unread; the rail is a second navigation to learn and to keep in sync with `nav.*` actions; it is the largest rebuild of the shell
(`AppShellView`, `ChatNavView`, new area state).
*Scale:* 30 channels → the list column scrolls with a filter (`/`); 5 swarms → a Swarms area or the live ones atop Work; 10 agents → the Agents area.

### C. Pinned and recent (`concepts/ia-c-pinned`)
A short fixed head, then **Needs you** (unread, automatic), **Pinned** (you choose, any kind of space or agent, capped at 7), **Recent**
(automatic, 3), and a **Browse** group (Channels 30, Direct 4, Agents 10, Swarms 5) that opens the full lists. Live swarms appear in Recent while
they run and in Needs you when they ask.
*Trade-offs:* constant height whatever the org's size; the sidebar becomes *yours*. Cost: the person must pin (or the app guesses wrong); less
discoverable, since a channel you never opened is only in Browse or `⌘K`; "Needs you" duplicates the inbox for chat unread (a decision in section 6);
new state to store per person (pins) and a server concept for it.
*Scale:* 30 channels, 5 swarms, 10 agents → the same ~20 rows as with 3 channels.

### Comparison

| | A folding | B rail | C pinned |
|---|---|---|---|
| Rows at 30 ch / 5 sw / 10 ag | ~22, grows with stars | rail 8 + list scrolls | ~22, constant |
| New state | stars, fold | selected area | pins, recents |
| Rebuild | small | large | medium |
| Day one | sparse, clear | sparse, rail is empty-looking | sparse, "pin anything" hint |
| Discoverability of rest | "All …" rows | rail icons | Browse + `⌘K` |
| Fit with 04-design-language (inset content, calm) | same as today | adds a column | same as today |

## 6. Recommendation

**Variant A, with two rules borrowed from C.** (1) ~~Channels and direct conversations show *starred and unread* only, the rest behind "All …"~~
*Amended by the owner (#282): the sidebar holds the conversations, no "All" pages.* **Direct** shows the 10 most recent conversations (older unread
ones too) with "New" for the `chat.direct` command view; **Channels** lists every channel you are in, alphabetical, with "+" for the `chat.channels` command view (browse, join or create); stars stay
as *pin to top* in each section; with many channels the list scrolls while the head (search, inbox) stays fixed; (2) swarms nest under the agent and cap at three. *Added (#553):* a channel unfolds, folded by default, into at most 5 of its threads nested under it (a level deeper than the channel, on the sidebar's one row grid: `04-design-language.md` §10, #653): the threads of your unit (you or your agent posted or were mentioned) by your latest activity there, else the channel's 5 most active; each row is the thread's first line with its unread marker, the working mark and "Closed", and "More in #channel" opens the channel. The fold is remembered per channel in this browser; it loads only while unfolded and follows the event stream; while a sidebar row has focus `j`/`k`/`↵` move through the rows, unfolded threads included, and `→`/`←` unfold and fold the channel. Reasons: it is the smallest change that makes the
sidebar finite, it keeps the ADR-0018 shell and today's `ChatNavView`/`InboxNavView` split (a section per feature, each its own use case),
every place in section 2 stays reachable by sidebar, `⌘K` *and* a `g` chord, and it can grow into B later (the sections become the rail's areas)
or C (Pinned is a star with another name) without throwing work away. B is the right answer if the Org outgrows ~50 channels; the routes in
section 3 and the panel rules in section 4 are the same either way, so that switch costs only the shell.

## 7. Decisions for the owner besides the variant

1. **Remove Teams and Overview** from the sidebar until they have a feature (the "later" badges are permanent noise)? Their routes can stay.
2. **Stars/pins are per person on the server** (so they follow you across browsers) or local to the browser first? **Stars on the hub since #654**
   (`set_channel_star`, `set_direct_conversation_star`, event `space.star_set`; channels and conversations carry `starred`); the web reads and writes
   them since #663 (`features/stars`: the star commands, the projection of `space.star_set`, and the one-time move of a browser's local stars).
3. **Settings are their own place with their own sidebar** (owner's decision, #283; it replaces "one Settings page with tabs", and #232 part 2's Settings
   tabs are dropped). The profile menu opens it, the whole sidebar is swapped for the settings navigation, each section is a route, and Back (`Esc`) returns
   to where you were. Swarm settings are Settings → Agent; the cockpit keeps its link.
4. **Panel in the URL** (`?panel=`, proposed) or in client state only? URL makes panels linkable; costs a search-param schema per route.
5. **Handoffs and Tasks pages** are worth building now, or do the inbox and work page carry them until real use shows a need (ADR-0022)?
6. **Where "Needs you" ends:** the inbox is what needs *you*; chat unread is not in it today. Keep that split (A, B) or merge unread chat into the
   sidebar's top group (C)?
7. **Onboarding:** the **Get started** checklist lives at `/get-started` and as a sidebar entry until done; confirm this with the onboarding
   proposal's owner decisions in PR #251.

## 8. What this does not decide

Visual details beyond Quiet's tokens (that is [`04-design-language.md`](04-design-language.md)); the keys of new actions beyond the proposals above
(the registry and conflict checks decide); mobile layout (the panel-as-sheet rule is the only commitment); and anything on the server (pins and
the task/handoff list endpoints need their own operations in `packages/api/openapi.yaml` first, AGENTS.md rule 5).
