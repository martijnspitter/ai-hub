# ADR-0013: Repos are a core concept

- **Status:** Accepted; hub tasks were removed (ADR-0010, amendment 2): where this ADR names tasks, read them as gone. Amendment 1 (the org curates its repo list; runner reports are suggestions) Accepted by the owner on 2026-12-09 (#603); Amendment 2 (a runner's folder preference for a repo may be stored on the hub, readable by its owner and that runner only) Accepted (owner, 2026-12-09, #603)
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
- Local paths are never sent to the hub (ADR-0002), with the one exception of amendment 2: the folder an owner chooses for a runner.

## Amendment 1 (2026-12-09, Accepted): the org curates its repo list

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
- **Where a repo lives on a machine stays per runner**, never org-wide: see amendment 2.
- Repos the hub recorded before this amendment are suggestions, not on the list: an admin adds the ones the org wants.

## Amendment 2 (2026-12-09, Accepted (owner, 2026-12-09, #603)): where a runner works in a repo (a placement)

**Owner's decision (#603, option A).** Where the Consequences say "Local paths are never sent to the hub", read this: a runner's
**folder for a repo** may be stored on the hub, **the one exception** (ADR-0002 amendment 1, ADR-0030 amendment 2).

- **Per runner, per repo on the org's list, a placement:** `automatic` (the default: the folders the daemon was started with, as
  before) or `folder` with a path on the runner's machine (absolute, or `~/…`). The owner sets it (`set_runner_repo_placement`,
  person-only, ADR-0027; `hub runner repos set`); events `runner.repo_placement_set` and `runner.repo_placement_checked`.
- **Who sees the path:** the runner's owner (person token) and that runner's daemon (runner token), through
  `list_runner_repo_placements`. The events carry scope `owner:<id>`, so the stream shows them to the owner's person token only.
  Never in an inventory (`runner.inventory_reported` stays remotes only), never in another person's view, never in a log, never to
  an agent token.
- **Redacted, not kept:** clearing it (`automatic`) or replacing it redacts the old folder from the read model and from the event's
  payload (ADR-0015 redaction, `redact_events`); revoking the runner (by its owner, or because an admin deactivated them or revoked
  all their credentials) redacts all of its folders and deletes its placements.
- **The daemon validates and reports:** it checks the folder exists, is a git repo and has a remote that is the org repo, and
  reports `ok`, `not_found`, `not_a_repo` or `different_remote`, never the path. A folder named to the daemon by its own
  environment (`HUB_DAEMON_HOMES`, `--home`) beats the hub's preference for that run, reported as `set_by_environment`.
- **The daemon follows changes live** with its status poll (the stream can't carry them to a runner token, by design), without
  a restart.
- Managed clones and the inventory's "can serve / has" are a later slice of #603; this amendment does not change them.

