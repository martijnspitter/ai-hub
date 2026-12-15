---
name: project-management
description: Keep AI Hub's plan true to the work. Updates docs/ROADMAP.md whenever an issue is completed, files new issues in the right milestone and epic with dependencies, finds issues and docs an owner decision contradicts, and runs roadmap reviews. Use when you start, park, finish, merge or close an issue, create or move issues, reorganise milestones or epics, record an owner decision that changes earlier plans, or are asked to review the roadmap or the open issues.
---

# Project management

The plan has three layers, and they must say the same thing:

| Layer | Holds | Kept by |
|---|---|---|
| `docs/ROADMAP.md` | per milestone: goal, **Done**, **Left**, **Done when**; the design track | every PR that completes an issue (this skill) |
| GitHub milestones and epics | per issue: milestone, parent epic, labels, dependencies | whoever creates or moves an issue |
| The work queue (#227; hub tasks were removed, ADR-0010 amendment 2) | what a swarm takes next, in order | **the owner** (the lead may add "found by the lead" items) |

Direction comes from `docs/VISION.md`; decisions from `docs/adr/`; words from `GLOSSARY.md`. Plans never contradict an
ADR: if they must, the plan starts with an ADR amendment for the owner (the domain-modeling skill).

## The gate: is this needed? (every issue, twice)
Every issue solves a **problem someone actually has**: a **person** using the hub, an **agent** working in it, or **our
process** of building it. Run this gate **when you file an issue** and again **before work starts** (the integrator
runs it before writing a brief). An issue that fails it isn't filed or started. Park it (`priority/later`) or close it
as not planned, and tell the owner.

1. **Whose problem, and where did we see it?** Name who has it and what happened: a message, a failed turn, a review
   finding, the owner's words. "It would be nice", "for completeness" and "to dogfood X" are not problems.
2. **Does something already solve it?** Check the glossary, the ADRs, the CLI and the web, and the open issues. Often
   the answer is an existing feature used differently, or one line in a skill.
3. **Is there a simpler way?** In order: a sentence in a skill or doc → a setting → a small change to an existing
   feature → a new feature. Take the first that solves the problem.
4. **Is it over-engineered?** Be suspicious of:
   - a new concept or entity, new events or operations, or a new dependency;
   - building for scale, teams or integrations we don't have yet;
   - "later" sections that grow the scope;
   - issues that exist only because an earlier issue was built (a snowball);
   - a second way to say something the hub can already say.
5. **What if we don't do it?** If nobody would notice within a month, it waits.

**Write the answers into the issue:** a **Problem** section first (who, what happened, evidence), and one line **Why not
simpler** that names the alternatives you rejected. Before work starts, check that both still hold. Code changes,
features land and earlier decisions move.

**The lesson behind this rule (Dec 2026):** the work queue as hub tasks (#298) was filed "to dogfood tasks", with no
problem anyone had. It was built, grew three follow-up issues (#329, #330, #373), was parked with tasks themselves
(ADR-0010 amendment 1) and then removed (amendment 2, #514, #515), because nobody used them.

## Milestones: what belongs where

| Milestone | Put an issue here when it… |
|---|---|
| M1 · MVP | is needed for the first release (`v0.1.0`); nothing new is added |
| M2 · Agents at work | makes agents do real work safely: sessions, tokens, isolation, swarms, search, the shared instance |
| C1 · Consolidation | reviews, simplifies, guards or documents what exists, without a new feature (epic #433) |
| M3 · Connected | needs or prepares connectors: GitHub, Linear, connections, extensions, the assistant, link previews |
| M4 · Workspace | is about artifacts beside the thread and editing together |
| M5 · Open | serves other teams or the public: self-onboarding at scale, API 1.0, security review, retention |
| D2 · One coherent app | is about the frame: navigation, settings, screens against the patterns catalog, phones, accessibility |
| D3 · Onboarding | helps an org or a person get started |
| D4 · The thread | changes how a thread works or reads: links, topics, briefs, answering, closing, reactions |

Every issue is **assigned to the developer whose agent filed it** (the agent's owner; with the owner's `gh` login,
`--assignee @me`), so someone is always responsible (VISION: a person is always responsible). The `issues` workflow
assigns the author when you forget. Every open issue has **exactly one milestone and one parent epic** (sub-issue of the milestone's epic or of a slice
epic under it), a `type/*` label and one or more `area/*` labels. Ideas that fit no milestone get `priority/later`
and no milestone, never a wrong one.

## An issue's status: what is being worked on
GitHub's **issue status** (a public preview, on in this repo: Backlog, Todo, In progress, In review, Done, Not planned,
Duplicate) is the real state of an issue, not a label or a Project. It shows in every issue list (the `status:` filter,
the *Active* filter), so the owner sees what is being built. `gh issue edit` has no flag for it; set it by name:

```sh
gh api -X PATCH repos/martijnspitter/ai-hub/issues/<n> -f status="In progress"
gh api repos/martijnspitter/ai-hub/issues/<n> --jq .status.name     # check it
```

| When | Status | Who sets it |
|---|---|---|
| filed (assigned to the owner) | Todo (Backlog for `priority/later`) | GitHub |
| work starts: a session or a sub-agent's brief takes it | **In progress** | **the agent, as its first step** (the hub skill's rule); the lead for an issue split over several briefs |
| a PR says `Closes #n` | In review (a draft PR: In progress) | GitHub |
| that PR merges | Done | GitHub |
| a slice PR says only `Refs #n` (a multi-slice issue) | stays In progress until the last slice closes it | — |
| parked or handed back unfinished | back to Todo (Backlog for `priority/later`), and why in the thread | the agent |

If the preview goes away and the field with it, skip the step: nothing else depends on it.

## When an issue is completed (the rule)
In the pull request that completes it (preferred; otherwise a follow-up PR right after the merge):
1. The PR body says `Closes #n`.
2. **`docs/ROADMAP.md`**: in the issue's milestone section, take it off **Left** and add it to **Done** (one short
   phrase with the number, grouped with related items). Update the milestone table's status when the milestone
   starts, is "only X left", or is done. If the issue was only a detail below roadmap level, write
   `Roadmap: no change (<why>)` in the PR body instead. **The `roadmap` CI check fails without one of the two.**
3. **Milestone done?** If its **Done when** is met, say so in the PR and ask the owner (`hub ask create --to <owner>`)
   before closing the milestone and its epic. Releases are always the owner's call.
4. **Slice epics:** close a slice epic when its last child closes, with a one-line summary.
5. **The queue:** tick the item with its PR number (`- [x] #n (PR #m) …`).
6. **Docs that promised it:** status lines in `docs/design/*.md`, the IA doc and the glossary match what was built.
   A PR that changes what a doc describes updates that doc **in the same PR** (table below). `make lint-docs` catches
   a dead link, a renamed operation, a missing `make` target, an ADR missing from the index and an avoided glossary
   term in UI copy; it cannot tell that a sentence went stale, so look for the words you changed:
   `rg -n '<old word>' --glob '*.md'`.

   | You changed… | Update… |
   |---|---|
   | an API operation, event, error code or convention | `packages/api/openapi.yaml` first (`make gen`); `packages/api/AGENTS.md` if a convention moved; the matching topic in `skills/hub/topics/` if agents see it |
   | a `hub` command or flag, an exit code, a CLI env variable | the matching topic in `skills/hub/topics/` (agents' only manual; `skills/hub/rules.md` for a core rule), `apps/hub/internal/clients/cli/AGENTS.md` for invariants, the README if it is a setup step |
   | the daemon, a harness recipe, a `HUB_DAEMON_*` setting | `apps/hub/internal/runner/daemon/README.md`; the README's quickstart if the first run changes |
   | a module, the write path, projectors, reactors, depguard rules | `apps/hub/internal/server/modules/AGENTS.md` or `.../platform/eventstore/AGENTS.md`; `docs/design/01-domain-model.md` if the model moved |
   | the web's layers, i18n, design system, routes or actions | `apps/web/AGENTS.md`, `docs/design/05-information-architecture.md` (every route), `docs/design/04-design-language.md`; `make gen-actions` rewrites `docs/design/actions.md` |
   | a `make` target, a tool, the toolchain or a CI job | the table in `AGENTS.md` (Workflow) and `deploy/README.md` if it touches the image |
   | the config, hosting, backups, push or observability | `deploy/README.md` and the README's sign-in section |
   | a word, a concept or a UI label | `GLOSSARY.md` (domain-modeling skill); UI copy must not use an `_Avoid_` word |
   | a decision (or the code moved away from one) | the ADR: an amendment or a new superseding ADR, its status line, and the index `docs/adr/README.md` |
   | a milestone's scope, an issue completed | `docs/ROADMAP.md` (above) |
   | the repository layout or a hard rule | `AGENTS.md` (a new ADR if the layout moves, ADR-0028) |
7. **Follow-ups** found while building become issues (below), never TODOs in code.

## Creating an issue
0. **Run the gate** (above). If it fails, don't file the issue.
1. **Look first:** search the open issues for the same terms and area (`gh issue list --search "<terms>" --state open`).
   Extend an existing issue rather than add a near-duplicate.
2. **Write it** as the problem (who, what happened, evidence) and why not simpler, then behaviour (tables welcome), then how (spec-first operation names, events,
   commands and actions), then tests and **done when**. Use glossary terms, neutral example names (Anna, Bob,
   `acme/web-app`), no secrets. Owner decisions are explicit steps: "proposal or ADR first, ask the owner".
3. **File it:** assignee (the owner), milestone (table above), labels, parent epic, and dependencies:
   ```sh
   R=martijnspitter/ai-hub
   id() { gh api repos/$R/issues/$1 --jq .id; }
   n=$(gh issue create -R $R --assignee @me --milestone "D4 · The thread" --label type/feature --label area/web \
       --title "…" --body-file body.md | grep -o '[0-9]*$')
   gh api -X POST repos/$R/issues/<epic>/sub_issues -F sub_issue_id=$(id $n)           # parent epic
   gh api -X DELETE repos/$R/issues/<old-epic>/sub_issue -F sub_issue_id=$(id $n)      # when moving
   gh api -X POST repos/$R/issues/$n/dependencies/blocked_by -F issue_id=$(id <blocker>)
   ```
   Pitfalls: `sub_issue_id` and `issue_id` take the issue's **id**, not its number. In scripts, don't reuse a variable
   name for both a number and a milestone title.
4. **Backlog unless the owner says otherwise:** new issues don't go into the queue on your own initiative (the lead's
   "found by the lead" items excepted).

## When the owner changes an earlier decision
1. Record it where it was decided: an ADR amendment, or the design doc's status line.
2. **Find every contradiction:** search open issue bodies and `docs/` for the old decision's words, e.g.:
   `gh issue list -R $R --state open --limit 300 --json number,title,body --jq '.[]|select(.body|test("(?i)<old words>"))|"#\(.number) \(.title)"'`.
3. Comment on each (`**Owner's decision (date):** … supersedes …, see #n`) or edit the body if nobody has started it.
   Mark superseded parts in the queue (`~~…~~ superseded by #n`).
4. Report the list of touched issues to the owner.

## Reviewing the roadmap (on request, and when a milestone ends)
Check, then report in tables. The owner decides; you only fix bookkeeping without asking.
- **Hygiene:** issues without a milestone or epic; issues in the wrong milestone (table above); slice epics open only
  because of moved children; empty or stale epics; done items still in the queue; milestones whose issues are all closed.
- **Roadmap drift:** `ROADMAP.md` against the milestones; done work still under **Left**; new work missing.
- **Contradictions:** issues against ADRs, the IA doc, the design language and each other.
- **The gate:** every open issue still names a real problem and no simpler way; park or close the ones that don't.
- **Gaps:** what the vision or a milestone's **Done when** needs that no issue covers.
- **Design fit:** UI issues name actions and commands, i18n, empty/loading/error states and three themes.
- **Friction:** what slowed the work down (tooling, process). Propose issues.

## Never
- Close or rename a milestone, change a milestone's goal, cut a release, or reorder the owner's queue without the owner.
- Delete issues (close them with a reason and a link instead).
- Let `ROADMAP.md` say something the issues don't, or the other way round.
