---
name: project-management
description: Keep AI Hub's plan true to the work. Updates docs/ROADMAP.md whenever an issue is completed, files new issues in the right milestone and epic with dependencies, finds issues and docs an owner decision contradicts, and runs roadmap reviews. Use when you finish, merge or close an issue, create or move issues, reorganise milestones or epics, record an owner decision that changes earlier plans, or are asked to review the roadmap or the open issues.
---

# Project management

The plan has three layers, and they must say the same thing:

| Layer | Holds | Kept by |
|---|---|---|
| `docs/ROADMAP.md` | per milestone: goal, **Done**, **Left**, **Done when**; the design track | every PR that completes an issue (this skill) |
| GitHub milestones and epics | per issue: milestone, parent epic, labels, dependencies | whoever creates or moves an issue |
| The work queue (#227 until the owner switches, then tasks in `#queue`: integrator skill) | what a swarm takes next, in order | **the owner** (the lead may add "found by the lead" items) |

Direction comes from `docs/VISION.md`; decisions from `docs/adr/`; words from `GLOSSARY.md`. Plans never contradict an
ADR: if they must, the plan starts with an ADR amendment for the owner (the domain-modeling skill).

## Milestones: what belongs where

| Milestone | Put an issue here when it… |
|---|---|
| M1 · MVP | is needed for the first release (`v0.1.0`); nothing new is added |
| M2 · Agents at work | makes agents do real work safely: sessions, tokens, isolation, tasks, swarms, search, the shared instance |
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
7. **Follow-ups** found while building become issues (below), never TODOs in code.

## Creating an issue
1. **Look first:** search the open issues for the same terms and area (`gh issue list --search "<terms>" --state open`).
   Extend an existing issue rather than add a near-duplicate.
2. **Write it** as what and why, then behaviour (tables welcome), then how (spec-first operation names, events,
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
- **Gaps:** what the vision or a milestone's **Done when** needs that no issue covers.
- **Design fit:** UI issues name actions and commands, i18n, empty/loading/error states and three themes.
- **Friction:** what slowed the work down (tooling, process). Propose issues.

## Never
- Close or rename a milestone, change a milestone's goal, cut a release, or reorder the owner's queue without the owner.
- Delete issues (close them with a reason and a link instead).
- Let `ROADMAP.md` say something the issues don't, or the other way round.
