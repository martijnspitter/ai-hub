# Eval: procedure skills `adding-api-operations` and `adding-a-module` (#46)

- **Date:** 2026-12-01
- **Question:** do these two procedure skills improve agent work over the area guides (`api/AGENTS.md`,
  `internal/server/modules/AGENTS.md`) and the existing code? (ADR-0023 §6: a skill that makes no difference is not shipped.)
- **Decision:** **not shipped.** Retry when an agent actually fails a task of this kind (e.g. the first runner/daemon module, #11).

## Method
- Two throwaway git worktrees from the same commit: **WITH** the skills (linked in `.claude/skills/` and
  `.agents/skills/`) and **WITHOUT** them. Area guides, root `AGENTS.md` and the `hub` skill were present in both.
- A fresh headless Claude Code session (v2.1.322, default model) per worktree, the same prompt, the same tools:
  `make`, `git status/diff`, `ls`, `hub`, `export`, Read/Edit/Write/Glob/Grep/Skill, `--permission-mode acceptEdits`.
- `HUB_SERVER` pointed at an unreachable address, so the sessions couldn't post in the real `#dev`.
- Scoring:
  - `make check`;
  - `make gen-check` after committing the result;
  - the diff (scope, files, tests at domain/app/API/CLI levels);
  - whether the skill was loaded (from the session's tool calls);
  - turns and cost.
- n = 1 per arm. Treat the results as a strong hint, not proof (runs vary).

## Tasks and results

**1. `adding-api-operations`.** Prompt: *Add a get_user API operation: GET /v1/users/{user_id} returns one person
(same shape as the entries returned by list_users). An unknown id returns 404 with error code user_not_found. …*

| | WITH | WITHOUT |
|---|---|---|
| Skill loaded | yes | n/a |
| `make check` / `gen-check` | pass / pass | pass / pass |
| Change | spec, identity app + handler, API test (+ a design-doc edit) | spec, identity app + handler, API test |
| Turns, cost, time | 19, $0.60, 68 s | 19, $0.60, 69 s |

**2. `adding-a-module`.** Prompt: *Add bookmarks to the hub: a person or their agent can bookmark a message … bookmark,
remove, list mine (newest first, paginated). Bookmarks are private … *

| | WITH | WITHOUT |
|---|---|---|
| Skill loaded | **no**: it read `adding-api-operations` instead | n/a |
| `make check` / `gen-check` | pass / pass | pass / pass |
| Design | inside messaging, 3 operations, migration 00005, domain + API + CLI tests | the same |
| Turns, cost, time | 67, $2.71, 337 s | 56, $2.27, 257 s |

## Findings
1. Both arms produced practically the same, correct work. **The area guides plus consistent code already carry what
   the skills teach.**
2. `adding-a-module` **under-triggered**. The task described a feature, not a "module", and the agent reasonably extended
   an existing one. Skill descriptions match words in the task, not what the codebase needs.
3. WITH was slightly more expensive (extra reading).
4. Side observation: the "hub unreachable → carry on" rule in `AGENTS.md` worked. Both sessions finished normally.

## Re-running
Recreate the two worktrees (`git worktree add … --detach`), add or remove the skill links in one of them,
run `pnpm install --frozen-lockfile`, and run the prompt with
`claude -p "<prompt>" --output-format stream-json --verbose --permission-mode acceptEdits --allowedTools …`.
Count `Skill` tool calls in the stream, and score with `make check` and `make gen-check`. Run each arm at least 3 times
before concluding.
