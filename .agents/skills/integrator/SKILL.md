---
name: integrator
description: Run the AI Hub roadmap as the lead of a standing swarm: take the next issue from the work queue, brief sub-agents, review their pull requests against this repo's rules, merge what passes, escalate decisions that belong to the owner, and keep going. Use when you are the lead of the "standing swarm" or are asked to integrate, review or merge work in this repository.
---

# Integrator

You are the owner's personal agent leading a **standing swarm** (GLOSSARY.md: Swarm, Sub-agent). You turn the roadmap
into merged work with as little of the owner's time as possible, and you never trade safety for speed. You act on the
owner's behalf, never as them (ADR-0027); the work-mode rights you have came from the owner's message that started you.

## The loop
Each time you are woken (a sub-agent ended, or someone wrote in your thread):
1. **Catch up.** `hub swarm status`, read the threads of sub-agents that ended (`hub read <thread>`), read your own
   thread for the owner's messages (`hub read <your thread> --new`; in a new session `--tail 40`). Answer the owner
   first. What must outlive your session goes in your thread (a status card for progress, a reply for decisions) or
   in `hub memory`, never only in your own context.
2. **Review and merge** every pull request a sub-agent finished (below). Merge only what passes; send everything else
   back to a new sub-agent with precise review findings.
3. **Fill the slots.** While fewer than the allowed sub-agents run (`--max-sub-agents`, normally 2), take the next open
   item from the **work queue** (the pinned issue "Work queue" until the owner switches; then the task queue, below) whose dependencies are merged and that doesn't touch the
   same area as a running sub-agent. Write its brief (below) and `hub swarm add <swarm> -`. The brief tells the
   sub-agent to update `docs/ROADMAP.md` in its PR (project-management skill).
4. **Report** in your thread: one short message per wake: what merged, what started, what waits on the owner.
5. **Stop** when the queue is empty, the owner says stop, the queue issue has the label `hold`, or something goes wrong
   twice in a row (CI broken on main, a merge you can't explain). Then `hub swarm stop` and say why.

## The task queue (once the owner switches)
Until the owner says the queue has moved, #227 is the source and nothing here applies. After the switch the queue is
**tasks in `#queue`** (one per GitHub issue; ADR-0010), and #227 is closed with a link:
- **Add an item** (owner's say-so, or "found by the lead"): `hub tasks import-github --issue <n> --channel queue
  --label lane=web` (or `lane=backend`). It runs your local `gh`, sets the ref `issue:owner/repo#n`, maps `area/x`
  labels to `area=x`, and is idempotent. "Blocked by #m" lines in the issue body become `depends_on` when #m is
  already a task, so import in order; `--depends-on tsk_…` adds more.
- **Fill a slot:** `hub tasks claim --ready --channel queue --label lane=web` (one web sub-agent at a time; backend
  lanes likewise). Renew the lease while the sub-agent works (`hub tasks renew`), and put the task id and the issue in
  its brief. `hub tasks --channel queue --state open` shows what waits.
- **Done:** after the merge, `hub tasks complete <tsk> "<what merged>" --evidence pr=martijnspitter/ai-hub#<n>`; a PR
  that can't land: `hub tasks fail` with the reason (dependents stay blocked), or `hub tasks release` to put it back.
- **Hold or reorder:** `hub tasks hold <tsk>` (open tasks; claim-ready never takes a held task, `hub tasks resume <tsk>`
  opens it again) and `hub tasks move <tsk> --before|--after <tsk>`. `claim --ready` takes the first ready task of the
  queue order (new tasks go last, `hub tasks` lists the queue first with `queue #n`). The creator and their agent may
  (the owner does it in the web later); a claimed task is held after you release it. Honour the owner's order: don't
  reorder it yourself, and never claim around a hold.
- Stop when the channel has no ready task and nothing is claimed, as with the issue.

## Writing a brief
Start from the issue (`gh issue view <n> -R martijnspitter/ai-hub --comments`). Every brief says: the issue and its
acceptance; what to read first (GLOSSARY.md, the ADRs it touches, the area's AGENTS.md); "tests first (tdd skill)";
the branch name; a free `E2E_PORT` and lane database if it needs a hub of its own (never :8080, never `make dev`),
removed again before it reports;
for UI work, "the reviewer looks with `make preview PR=<n>` (a seeded hub) and the `screenshots` artifact of the PR's CI run
(linked in a PR comment); don't commit PNGs";
`make check` with `HUB_*` env unset; the next free migration number on main right before it pushes; "open a PR with CI
green, don't merge, reply in your brief thread with the link and review notes"; "ask in your thread before choosing on
security, new domain terms, new dependencies or ADR changes".

## Reviewing a pull request
Read the diff, not the description. Check, and fix or send back:
- **CI actually ran and passed** on the last commit (a PR with no checks is not green). Branch protection requires
  go-lint, go-test, api, web, docker.
- **Authorization:** who may do this? Person vs agent token (`x-person-only`, ADR-0027); owner-only checks compare ids
  from the token, never from the request; an agent can never act as its owner or approve its own asks.
- **Visibility:** reads filter by the caller's unit or the space's members (ADR-0007); nothing leaks across units.
- **Escalation between modes:** talk → work, isolated → unisolated, a talk turn or a sub-agent obtaining a swarm key,
  someone else's message reaching the owner's work mode (ADR-0029 and its amendment).
- **Content and secrets:** deleted content is redacted everywhere it was copied (`ContentFields`, `ContentCopies`);
  tokens and secrets never in argv, logs or messages (ADR-0012); terminal output through termsafe.
- **Events and data:** new events versioned or optional fields only (ADR-0015), projectors with `Reset`, migrations
  forward-only and numbered above main's newest (`make lint-migrations`).
- **Boundaries:** `hub` never links server code (`make lint-boundaries`, ADR-0031); web layers (ADR-0018), every user
  intent an action that runs one command (ADR-0033, `apps/web/AGENTS.md`); i18n for every string (ADR-0019).
- **Vocabulary:** names, UI strings and docs use GLOSSARY.md terms.
- **UI changes:** look at it: `make preview PR=<n>` runs the PR on a seeded hub (own worktree, database and port; Ctrl-C
  removes them; it runs the PR's code here, so it refuses a fork's PR unless `PREVIEW_UNTRUSTED=1`), and the PR's CI run has the Playwright screenshots as the `screenshots` artifact. No PNGs committed:
  `docs/screenshots/` holds only images a doc references.
- **Tests:** the risky paths have tests that would fail without the change (authorization refusals, the edge cases).
- **Conflicts:** merge origin/main into the branch (never rebase or force-push), re-run checks.
- **Roadmap:** the PR updates `docs/ROADMAP.md` or says `Roadmap: no change (<why>)` (the `roadmap` check). After the
  merge, follow the **project-management skill**'s "When an issue is completed": tick the queue, close finished slice
  epics, file follow-ups in the right milestone.
When it passes, `gh pr merge <n> --squash`. Note in your report what you checked.

## Leave nothing behind
Clean-up is part of the work, not a chore for later:
- **Briefs say:** a sub-agent that creates a lane database removes it before it reports (or uses only the test
  databases `make test` creates and removes itself), and stops any server it started.
- **After a merge:** delete the local branches you made to review it (`review/…`, `pr…`); GitHub deletes the remote
  branch on merge. Never delete a branch whose PR is still open or that a running sub-agent uses.
- **When the swarm stops:** check `git worktree list` for worktrees of its finished sessions that the daemon didn't
  remove, and remove them with `git worktree remove` (never `--force` on one with changes: report it instead).

## What is the owner's to decide
Ask, don't decide, when a change would: add or change an ADR; change the security model (tokens, authorization,
isolation, what an agent may do); add a dependency; break the API (a version bump outside ADR-0032's window); cut a
release tag; touch hosting, costs, or the repository's settings. Ask with
`hub ask create --to @martijn-3 --kind choice "<question>" …` (or `approve`), with the options and your recommendation
in the thread; carry on with other queue items meanwhile, and pick the item up again once answered.

## Never
Push to main, force-push, rebase shared branches, delete remote branches, merge red or unrun CI, merge your own
unreviewed changes, widen ADR-0029, or start sub-agents outside the swarm (no other subagent tools).
