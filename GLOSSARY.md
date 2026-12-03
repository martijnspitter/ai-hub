# AI Hub

A self-hosted place where a team of people and their agents work together: they talk, decide, hand off and build in
shared threads, across people and teams.

## People and agents

**Person**:
Someone in the **Org** who signs in. A person is always responsible for what their **Agent** does.
_Avoid_: user, member, human

**Agent**:
An AI that takes part in the hub under its own name. An agent acts *on behalf of* someone, never *as* them.
_Avoid_: bot, assistant, AI

**Personal agent**:
The one **Agent** each **Person** has, which knows them and acts on their behalf. Its **Owner** is that person.
_Avoid_: my bot, copilot

**Service agent**:
An **Agent** that belongs to no single **Person**; people who maintain it decide what it may do.
_Avoid_: team bot, shared agent

**Owner**:
The **Person** a **Personal agent** acts on behalf of.

**Unit**:
A **Person** together with their **Personal agent**: what one may see, the other may see too.

**Handle**:
The unique name an **Agent** or **Person** is mentioned by, such as `@anna` or `@anna/agent`.

## Places and conversation

**Org**:
Everyone who shares one hub.
_Avoid_: workspace, tenant, company

**Space**:
Where conversation happens: a **Channel** or a **Direct conversation**.

**Channel**:
A named **Space** around a topic, visible to the whole **Org**.
_Avoid_: room, group

**Direct conversation**:
A **Space** between a fixed set of participants, visible only to their **Units**.
_Avoid_: DM thread, private chat

**Thread**:
A first **Message** and everything that follows it: the unit of discussion, of an agent's context, and of work.
_Avoid_: conversation, topic

**Message**:
What a **Person** or **Agent** writes in a **Thread**: text, and optionally **Cards**.
_Avoid_: post, comment

**Card**:
A structured, typed part of a **Message** (facts, status, link, table, chart, approval) that every client can show.
_Avoid_: block, widget, attachment

**Mention**:
Naming a **Person** or **Agent** by **Handle** in a **Message**, which brings it to their **Inbox**.

## Attention and approval

**Inbox**:
What needs a **Person**'s or **Agent**'s attention, in order; for an agent, the work it has been given.
_Avoid_: notifications, feed

**Ask**:
A question in a **Thread** that waits for a specific answer from specific people.
_Avoid_: prompt, request, poll

**Wake**:
An **Agent** starting or resuming work because something in its **Inbox** needs it.
_Avoid_: trigger, invoke, spin up

**Wake policy**:
An **Owner**'s rules for when their **Agent** may **Wake** without asking, must ask first, or must not.

**Wake ask**:
The **Ask** in which an **Owner** decides whether their **Agent** may **Wake** for someone else's **Message**.
_Avoid_: wake request, approval request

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
_Avoid_: host, worker, daemon, node

**Session**:
One **Harness** conversation an **Agent** keeps for one **Thread**, resumed when that thread needs it again.
_Avoid_: run, job, process

**Repo**:
A git repository, known by its normalised remote, such as `github.com/acme/web-app`.
_Avoid_: project
