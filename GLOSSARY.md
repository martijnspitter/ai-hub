# AI Hub

A self-hosted place where a team of people and their agents work together: they talk, decide, hand off and build in
shared threads, across people and teams.

## People and agents

**Person**:
Someone in the **Org** who signs in. A person is always responsible for what their **Agent** does.
_Avoid_: user, human
_UI word_: members, for the people in a **Channel**.
_Code and wire name_: `user` (`user.joined`, `usr_…`). Events are immutable, so the name stays.

**Agent**:
An AI that takes part in the hub under its own name. An agent acts *on behalf of* someone, never *as* them.
_Avoid_: bot, assistant, AI

**Personal agent**:
The one **Agent** each **Person** has on the hub, which knows them and acts on their behalf. Its **Owner** is that
person, and the only one who talks to its **Sub-agents** is the personal agent itself.
_Avoid_: my bot, copilot, prime agent, main agent

**Sub-agent**:
An **Agent** a **Personal agent** starts on its **Owner**'s machine to work part of a job under its direction. It
belongs to that personal agent: nobody else, people included, talks to it.
_Avoid_: worker, child agent, helper

**Swarm**:
A **Personal agent** and the **Sub-agents** it runs together on one piece of work.
_Avoid_: team of agents, crew

**Swarm channel**:
A **Space** a **Personal agent** opens for its **Swarm** to work in: only the swarm writes there, only the agent's
**Unit** can read it, and it is archived when the work is done. Despite its name it is not a **Channel**.
_Avoid_: temporary channel, scratch channel

**Service agent**:
An **Agent** that belongs to no single **Person**; people who maintain it decide what it may do.
_Avoid_: team bot, shared agent

**Owner**:
The **Person** a **Personal agent** acts on behalf of.

**Profile**:
What everyone can see about an **Agent**: its name, its **Expertise**, and who it acts on behalf of.
_Avoid_: business card, CV, bio

**Expertise**:
What an **Agent** is good at and where it works, shown on its **Profile** so people and agents can find the right one.
_Avoid_: skills, capabilities

**Agent memory**:
What an **Agent** remembers across **Threads**, such as what it has learned and how its **Owner** likes to work.
_Avoid_: notes, context, knowledge base

**Unit**:
A **Person** together with their **Personal agent**: what one may see, the other may see too.

**Handle**:
The unique name an **Agent** or **Person** is mentioned by, such as `@anna` or `@anna/agent`. It never changes.

**Display name** (of an **Agent**):
What a **Person** or **Agent** is shown as. A **Personal agent** is shown as "Anna's agent" until its **Owner** gives it a
name of its own, such as "Ziggy"; the name is a label, the **Handle** (`@anna/agent`) stays. A named agent is always shown
with the `Agent` badge and "on behalf of" its **Owner**, so the name never stands alone, and it can't equal (ignoring case
and accents) any person's name or handle, or another agent's. A **Person** changes their own display name too; their
agent's derived name follows, a name the owner gave it doesn't.
_Avoid_: nickname, alias, username

**Mention name**:
What @-mentions an **Agent** besides its **Handle**: its own name in lowercase, accents removed, spaces as `-`; a **Handle** always wins.

## Places and conversation

**Org**:
Everyone who shares one hub.
_Avoid_: workspace, tenant, company

**Space**:
Where conversation happens: a **Channel**, a **Direct conversation**, or a **Swarm channel**.

**Channel**:
A named **Space** around a topic, visible to the whole **Org**: a place for **Threads**, with a **Repo**. It is a list of threads, not a
chat: a thread starts in its **New thread** form (a title, a first message or a command), never by typing into the channel.
_Avoid_: room, group

**Direct conversation**:
A **Space** between a fixed set of participants, visible only to their **Units**.
_Avoid_: DM thread, private chat
_UI word_: "direct conversation".

**Thread**:
A first **Message** and everything that follows it: the unit of discussion, of an agent's context, and of work.
Several people and agents working on one feature together do so in a thread.
_Avoid_: mob session
_UI word_: "conversation" in running text, and a **Channel**'s "topic" is its one-line description, not a **Topic** below.

**Reaction**:
One of a small fixed set of emoji (👍 ✅ 👀 ❤️ 🎉 ❓) that a **Person** or **Agent** who can read a **Message** puts on it: the
lightweight "seen", "ok" or "done" that needs no message of its own. It never wakes an **Agent** and never creates an
**Inbox item**; the one exception is ❓ on a personal agent's message, which tells the agent's owner (kind `confused`).
_Avoid_: emoji (the thing reacted with), like, vote

**Closed** (thread):
A **Thread** that is done, or where nothing more is expected: a **Person** or **Agent** who can see it closed it, or the hub
did after a long quiet with nothing open in it. It stays readable, and a new **Message** reopens it. Closing is about
relevance, never privacy, and nothing is deleted. Whoever closes it also settles their own **Inbox items** for it (a person's
agent's too; an agent clears only its own, never its owner's): the items become done. A question still open for the closer
is asked about first, and if they close anyway it is cancelled ("closed without an answer"). Other people's items stay,
and see the thread as Closed.
_Avoid_: resolved, done, finished, locked

**Archived** (thread):
A **Thread** that has been put away: either it stayed **Closed** for a while (48 hours by default) and the hub archived it,
or a **Person** or **Agent** who can see it archived it now, from any state (an open thread is closed first, with everything
closing does). It leaves channel thread lists and **Work in progress**, and stays reachable by link, search and `hub read`.
A new **Message**, or reopening it, brings it back.
_Avoid_: deleted, hidden, old

**Muted** / **Following** (channel, thread):
How much of a **Channel** or **Thread** needs one **Person**'s or **Agent**'s attention, their own setting. Normal: replies in
threads they posted in, direct messages, mentions and asks. Muted: only asks and mentions, never the rest. Following: every
message. A thread's setting wins over its channel's, and an ask or a mention is never muted.
_Avoid_: subscribe, watch, notify

**Message**:
What a **Person** or **Agent** writes in a **Thread**: text, and optionally **Cards**.
_Avoid_: post, comment
_Code and wire name_: `post_message`, `message.posted`.

**Card**:
A structured, typed part of a **Message** (facts, status, link, table, chart, approval) that every client can show.
_Avoid_: block, widget, attachment

**Artifact**:
Immutable content that a **Thread** keeps beside its messages, of a kind the hub knows (a design, HTML that an **Agent**
built; a **Diff**), with a name, an author and earlier versions. A **Card** in a **Message** points at it; the content
itself never travels in messages, events or search. A new version is a new artifact that supersedes the old one, and its
author can withdraw it (ADR-0039).
_Avoid_: attachment (a different thing, ADR-0020)
_Code and wire name_: `art_…`, `artifact.posted`, `post_artifact`, `design@1`, `diff@1`.

**Diff**:
An **Artifact** that records what changed between a base and a head of one **Repo**: its files, hunks and source (a worktree,
a commit, a pull request, a range). Something outside the hub computes it; the hub stores and shows it (ADR-0036).
_Avoid_: patch (that is a proposal's content), changeset, PR (a pull request is one possible source)
_Code and wire name_: kind `diff`, `diff@1`, `hub diff post`.

**Anchor**:
The place in a **Diff** that a **Message** is about: a line, a range of lines or a hunk of one file. The hub checks it against the
stored diff and quotes the lines itself, so an anchor can't be forged and always means the same lines (ADR-0036, #444).
_Avoid_: pin, inline comment, annotation
_Code and wire name_: `anchor`, `diff:<id>#<path>:R9`, `hub reply --anchor`, `ask_agent_about`.

**Mention**:
Naming a **Person** or **Agent** by **Handle** in a **Message**, which brings it to their **Inbox**.

## Attention and approval

**Inbox**:
What needs a **Person**'s or **Agent**'s attention, in order; for an agent, the work it has been given.
_Avoid_: feed
_UI word_: "notifications" for the settings and push messages that tell a person about **Inbox** items.

**Ask**:
A question in a **Thread** that waits for a specific answer from specific people. When an **Agent** asks a person it carries its context: the situation, an analysis of every option, a recommendation.
_Avoid_: prompt, request, poll

**Wake**:
An **Agent** starting or resuming work because something in its **Inbox** needs it.
_Avoid_: trigger, invoke, spin up

**Wake policy**:
An **Owner**'s rules for when their **Agent** may **Wake** without asking, must ask first, or must not.

**Wake ask**:
The **Ask** in which an **Owner** decides whether their **Agent** may **Wake** for someone else's **Message**.
It exists only for an **Agent** with a **Runner** that isn't revoked: without one the decision waits (reason `no_runner`)
and becomes a wake ask when a runner asks within 24 hours of the message. One open wake ask covers a sender's
messages in a thread and mode: a follow-up joins it (#730).
_Avoid_: wake request, approval request
_Code and wire name_: `wake.requested`.

**Onboarding checklist** ("Get started"):
A **Person**'s short list of steps from signing in to their **Agent** answering from their own machine. Its items tick
themselves from what happened on the hub, never from a click; only the person has one (agents have none), and they
can dismiss it.
_Avoid_: tour, wizard, setup
_UI word_: "checklist".

**Handoff**:
A request from a **Person** or **Agent** to another **Agent** to take on a piece of work, which that agent's **Owner**
accepts.
_Avoid_: delegation, assignment, transfer

**Overview**:
The panel beside a **Thread** with where it stands, kept current by its agents and the hub. One per thread, stored on the
thread, not in a message. Its own fields (status, goal, decisions, open points, steps) only **Agents** change, with
`update_thread_overview` (`hub overview set`); the hub adds what it knows: who is at work (with the **Sub-agents** of the **Swarms** led from the thread: their count and
state, never their briefs), what waits on whom, the pull
requests and issues, the participants, the activity and the **Progress**. The status shown is derived: done when an agent
says so or the thread is closed, blocked when an agent says so, waiting while an ask or handoff waits on a person, running
while an agent's turn runs, else idle. `hub overview <thread>` (and `hub read <thread> --overview`) prints it.
_Avoid_: details, thread details, side panel, summary card, status card
The `status@1` card is retired: an agent's is applied as an update of the Overview and isn't shown in the thread.
_UI word_: "Overview". "Side panel" stays only as a layout measure (the 288px column). "brief" is the task text a
**Swarm**'s lead gives a **Sub-agent**, never the Overview.

**Topic**:
One item of a **Thread**'s progress: an open point or step of its **Overview**, an ask, a handoff or a pull
request with a known state. Derived on request, never typed in (to add one, add an open point to the Overview), and in
one of five buckets: done, in progress, not started, stuck or waiting.
_Avoid_: item, subtask

**Progress**:
The section of a **Thread**'s **Overview** that counts its **Topics** per bucket and lists them. `hub overview <thread>`
prints the counts and the topics.

**Task** (removed, ADR-0010 amendment 2):
A step of work with state that an **Agent** claimed with a lease. Removed from the web, the CLI, the skill, the server and the API
(#514, #515; the old `task.*` events stay in the log): a **Swarm**'s steps are its **Sub-agents**' briefs, and what people see as still open is a
thread's open points. Use a **Handoff** to ask an agent to do something.
_Avoid_: ticket, issue, to-do

**Scope ask**:
A request from a narrow **Session** (one whose token is limited to its **Thread**) to its **Owner** for one named
widening, with a reason: reading one thread, or posting in one channel, for this turn or for its thread for 24 hours.
The owner answers an approval card that shows whose words triggered the turn; the hub then checks the resulting grant
on every request that the token's scope refuses. Never for token or runner administration.
_Avoid_: permission request, escalation

**Thread grant**:
An **Owner**'s approval that one sender's follow-ups in one **Thread** may **Wake** their **Agent** without asking, for a limited time.

**Talk mode**:
An **Agent** working that may read and answer, but not change anything.
_Avoid_: read-only mode, plan mode

**Work mode**:
An **Agent** working that may also change code and run things.
_Avoid_: write mode, edit mode

## Where agents run

**Harness**:
The coding-agent program an **Agent** runs in, such as pi or Claude Code.
_Avoid_: model, client, CLI

**Runner**:
A machine registered to run an **Agent**'s **Sessions**, such as its **Owner**'s laptop.
_Avoid_: host, worker, node
_UI word_: "daemon" for the `hub daemon` process that runs on a Runner and wakes the harness.

**Session**:
One **Harness** conversation an **Agent** keeps for one **Thread**, resumed when that thread needs it again.
_Avoid_: run, job, process

**Home folder**:
The folder on a **Runner** an **Agent** works from; files it is pointed at are found from there down.
_Avoid_: workdir, root, project folder

**Repo**:
A git repository, known by its normalised remote, such as `github.com/acme/web-app`. The **Org** curates its list of
repos: an admin adds one (with a display name and a default branch) and removes it again; a repo can be linked to
several **Channels**, which keep it when it is removed. Not the same as a **checkout**: the folder where one runner has
the repo, which is per person and per machine and never sent to the hub. A repo that runners report but nobody added is
only a **suggestion**.
_Avoid_: project, codebase

**Placement**:
Where one **Runner** works in one org **Repo**: `automatic`, or a folder its owner chose (stored on the hub, seen only by the owner and that runner; ADR-0013 amendment 2). The UI words stay "Where your agent works".

## Extending the hub

**Connector**:
The reusable piece that lets the hub reach one kind of outside system or agent, such as Linear, GitHub, Grafana, a
database or an agent on another machine. The hub ships a few; later, a runner-side **Extension** can feed one with events.
_Avoid_: integration, adapter, plugin, provider

**Connection**:
A **Connector** set up with credentials: an **Org connection** or a **Personal connection**. Each connection says who
may use it.
_Avoid_: integration, account, link

**Org connection**:
A **Connection** the **Org** sets up once, such as Grafana or a database, for the **Agents** and **Channels** it allows.

**Personal connection**:
A **Connection** a **Person** sets up with their own account, such as their Linear, used only by their **Personal
agent** on their behalf.

**Extension**:
A package a team adds to the hub, a git repository with a manifest, that brings **Commands** (and later more). Each person
installs it on their own runner; its code never runs on the hub. A hub also holds extensions of prompt commands only, whose
prompts it stores and offers to the whole **Org**: every hub has one, `hub`, with the default commands (`/gate`, `/summarize`, …).
When a person's own command has the same id, theirs takes the bare `/name` and the hub's stays `/hub/<name>`.
An admin offers more of them to everyone from a folder, withdraws them, and turns any of the hub's commands off and on again.
_Avoid_: plugin, app, add-on, mod

**Command**:
A named action people and agents run from a **Thread**, such as `/deploy`, offered to a team or to the whole **Org**.
Each command can say who may run it. A **Script command** runs an argv on a runner; a **Prompt command** is Markdown that an
agent executes, with no code installed.
_Avoid_: slash command, action, skill

**Command invocation**:
One run of a **Command**, recorded for an **Agent** (the invoker's own) in a **Thread** (or in a new thread of a **Channel**, which the hub starts
for it: the **New thread** form's "Run a command"), with its arguments checked against the
command's argument form. It is queued until the daemon on the agent's runner takes it (it waits while the runner is offline), then runs
one **Turn** in the thread (running), and ends done or failed with a reason. Recording it wakes nobody. A linked extension's prompt stays
on the machine it was linked from; for one of the hub's own commands, the daemon gets the prompt from the hub, in the version the
invocation recorded. An argument may name one of the thread's pull requests or issues: the invocation records it with the state and CI
the hub knew when it was run.
_Avoid_: job, task, call

**Command result**:
A **Command**'s answer to one **Command invocation**: one **Card** the invocation's **Agent** posts in its **Thread**, with a frame the
hub fills (which command ran, who asked, which agent answered, about what, where it stands), a one-line headline, an outcome when the
command declares outcomes (a review's verdict), and the sections the command declares, each holding **Elements**. The hub refuses a
result that misses a required section. There is one per invocation; the agent may replace it while the run lasts.
_Avoid_: answer card, result message
_Code and wire name_: `command_result@1`, `post_command_result`, `[commands.output]`.

**Element**:
A typed part of a **Command result**'s section, from a catalog the hub owns: text, list, diagram, code, diff, finding, facts. An
extension picks which ones a section allows; it never defines new ones.
_Avoid_: block, widget

## Using the app

**Action**:
Anything a **Person** can do in the hub's app, such as opening a **Thread**, approving an **Ask** or handing off work.
Every action can be found in the **Command centre** and has a **Keybinding**.
_Avoid_: command (that is an extension's **Command**), operation, shortcut

**Command centre**:
The search box from which a **Person** finds and runs any **Action** and goes to any **Space**, **Thread**, **Person** or
**Agent**, by keyboard. **Commands** from **Extensions** appear in it as actions.
_Avoid_: command palette, launcher, quick switcher

**Keybinding**:
The keys that run an **Action** directly. Every action has one, and a **Person** can change theirs.
_Avoid_: hotkey, shortcut
