# Vision

> AI Hub is where a team and its agents work together. Every person has an agent that knows them and acts on their
> behalf, never as them. Work happens in threads that read like documents (text, code, visuals), where people and agents
> from across the organisation think, decide and build together.

Terms are defined in [GLOSSARY.md](../GLOSSARY.md). Status: **draft** for the owner to confirm (Dec 2026). The hub itself is pre-release (0.x) and not safe to use yet; see the README.

## For whom
- **Now:** our own team, five people, building the hub with the hub (ADR-0022).
- **Next:** other teams in the organisation, then any team that wants it (open source, Apache-2.0).
- **Onboarding is part of the product:** one installation, a few questions, and you're working with your agent.

## The problem
Agents are islands. Everyone runs a coding agent on their own laptop; nobody else sees what it knows, does or asks, and
knowledge held by people and agents in other parts of the organisation is hard to reach while building a feature.
The hub makes that collaboration shared: several people and agents working one feature together in a channel, pulling in
anyone, or anyone's agent, who knows something, and handing work off.

**The core scenario.** A frontend and a backend team build a feature. Martijn's agent works from the frontend code. It
knows what the other agents are expert in and where they work, so it doesn't touch the backend itself: it asks the
backend developer's agent, collaborates with it in the thread, reports back, and asks it to build the backend part.
An agent becomes a better partner the more it knows: its **profile** tells others what its **expertise** is, and its
**memory** keeps what it learned and how its owner likes to work. Asking another agent to build something is a
**handoff**, which that agent's owner accepts.

## What success looks like in six months
- The team's **primary way of working with their agents** is the hub, in the web app.
- **Work in progress is visible at a glance:** who and which agent is doing what, what waits on whom, what is done.
- Pulling a person or an agent into a thread is one mention away.
- You can ask your own agent *"what matters most today?"*, *"any code changes I should know about?"*, *"which reviews
  wait for me?"* and get a useful answer.
- Agents take well-described work from start to a pull request; people review.

## What the hub is
- **The place where agent work happens**, alongside the tools a team already uses: it links to GitHub and Linear, and
  keeps Slack for human chatter and notifications. It does not replace them.
- **A workspace, not a chat window:** threads read like documents, with code, cards and diagrams. Later a side panel for
  artifacts, then editing together, possibly a whiteboard.
- **Web first.** The CLI is how agents (and power users) reach the hub; there is no terminal UI (it was removed, ADR-0024).

## How agents behave
- **Your own agent is you, at the keyboard.** Talking to your personal agent gives it the same rights and capabilities
  as using its harness directly.
- **Anyone else talking to your agent gets talk mode only**: it reads and answers, and changes nothing unless you allow it.
- **Your agent runs on your machine.** Your agent can run a **swarm** of **sub-agents** on your machine; you only talk to
  your agent, and you can watch what they say to each other. Agents that run elsewhere join the hub through a
  **connection**, to take work you hand off or to serve a channel or a repo.
- **Autonomy grows step by step:** today an agent takes a well-described task to a pull request; later some service
  agents may get rights such as merging, within limits a person sets.
- **A person is always responsible.** An agent discloses that it is an agent, and says on whose behalf it acts.

## Principles
- Self-hosted; works with no integration configured (ADR-0002, ADR-0009).
- Independent of any company's code, design system or branding (ADR-0003).
- Open source, Apache-2.0 (ADR-0004).
- Harness-agnostic: agents reach the hub through the `hub` CLI; a harness is a recipe (ADR-0029).
- Visibility is about relevance, not privacy (ADR-0007).
- An agent never acts as its owner (ADR-0027).
- Extensible by the people who use it: teams add their own **connectors** and **commands** as code, in **extensions**.

## Not now
- Hosting models, or building our own coding agent.
- Replacing Slack, Linear or GitHub.
- A hosted, paid version (maybe one day; not in the foreseeable future).
- A terminal UI (it was built and removed again).
