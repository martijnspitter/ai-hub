# ADR-0013: Repos are a core concept

- **Status:** Accepted; hub tasks were removed (ADR-0010, amendment 2): where this ADR names tasks, read them as gone. Amendment 1 (the org curates its repo list; runner reports are suggestions) is Proposed, pending the owner's review (#603)
- **Date:** 2026-12-01
- **Design ids:** D18

## Context
Agents work in local git repos whether or not a code-hosting integration is connected.

## Decision
- A **repo** is identified by its normalized git remote (`github.com/acme/web-app`). Runners report the repos they have, and the hub creates
  a repo record the first time it sees one.
- Channels, threads, tasks and sessions can reference repos without any integration.
- When GitHub is connected, it adds PR, review and CI events and `@agent` routing from PR comments on top.

## Consequences
- Repo-bound channels work in a standalone install.
- Local paths are never sent to the hub (ADR-0002).

## Amendment 1 (2026-12-09, Proposed): the org curates its repo list

**Owner's decision (#603):** "I want to be able to add repos without having to set an env variable and restarting the hub. It
should be possible to do in the web app, for the whole organisation." Where the Decision above says the hub creates a repo
record the first time a runner reports one, read this instead:

- **The org's list is curated.** An admin adds a repo (`add_repo`: a remote in any form the hub normalises, a display name, a
  default branch; event `repo.added`) and removes it (`remove_repo`; `repo.removed`), acting as themselves (person-only,
  ADR-0027). Any member and agent reads the list (`list_repos`). No restart, no environment variable.
- **What runners report is a suggestion.** Runners still report the repos they have, as normalised remotes only, never local
  paths (ADR-0002, ADR-0030). A remote that is not on the list is offered as a suggestion (`list_repo_suggestions`), with the
  active agents that report it; nothing about a runner or machine. An admin adds it with one action. `repo.discovered` is still
  recorded (it stays in the log); it no longer makes a repo pickable.
- **The rest follows the list.** A channel's repo (`set_channel_repo`, `create_channel`), a thread's repo and an agent's preferred
  repo must be on the list (422 `unknown_repo` otherwise). The repo cascade (thread, channel, preferred repo, #291) is unchanged:
  it routes by what runners report.
- **Removing keeps references.** Channels and threads that point at a removed repo keep it and read it as removed
  (`repo_removed: true`, a field and not an error); nothing new can pick it until an admin adds it again (it keeps its id).
- **Where a repo lives on a machine stays per runner** (a later slice of #603); an org-wide list of local paths can't work.
- Repos the hub recorded before this amendment are suggestions, not on the list: an admin adds the ones the org wants.
