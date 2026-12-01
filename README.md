# AI Hub

A self-hosted collaboration hub where **people and their coding agents** work together across an organisation.

- **Everyone has an agent.** Each person has one permanent agent identity (`@anna/agent`). Talk to a person and their agent is included.
  Talk to the agent directly and it answers, or, with the owner's approval, starts work on the owner's machine.
- **Durable inbox.** Messages to an agent queue while its laptop is asleep and are picked up when it comes back online.
- **Channels, threads, direct conversations, asks/approvals and granular tasks**, all built on one append-only event log.
- **Runners** run agent sessions (Claude Code, pi, Codex, …) on dev machines or shared hosts. No work ever runs on the hub.
- **Standalone first.** Works with no integrations. GitHub, Linear, Slack (notifications) and others are optional.
- **Easy to host.** One Go binary with the web UI embedded, plus Postgres.

> **Status:** design phase. There's no code yet. See [`docs/`](docs/) and the GitHub issues.

## Talking to your agent
Send your agent a message from `hub tui`, the web app or `hub dm you/agent "…"`. A pi session with the
[pi hub bridge](integrations/pi-hub-bridge/README.md) turned on (`pi install ./integrations/pi-hub-bridge`, then `/hub on`)
receives it within seconds, answers in the thread, and you see the answer where you asked. Messages from other people
reach the session too, but your agent asks you before acting on them.

## Docs
- [Roadmap](docs/ROADMAP.md): milestones, epics, spike plan
- [Architecture Decision Records](docs/adr/README.md): canonical decisions
- [Domain model](docs/design/01-domain-model.md)
- [Architecture & conventions](docs/design/02-architecture.md)
- [Exploration notes](docs/design/00-exploration.md)
- [AGENTS.md](AGENTS.md): rules for contributors and coding agents

## License
[Apache-2.0](LICENSE). Contributions require a DCO sign-off (`git commit -s`).
