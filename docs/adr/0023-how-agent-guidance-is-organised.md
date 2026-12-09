# ADR-0023: How agent guidance is organised

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** —

## Context
This repository is written mostly by coding agents (Claude Code, pi, Codex, …). Guidance can live in the root `AGENTS.md`,
in per-directory `AGENTS.md` files, or in skills. Each costs context differently and is loaded differently:

- The root `AGENTS.md` loads every session. Always-loaded rules are followed most reliably: in Vercel's evaluation
  always-on `AGENTS.md` scored 100% against 79% for the same guidance as skills, mainly because agents sometimes didn't
  load the skill. Long files lower adherence (Claude Code's docs target under 200 lines).
- Per-directory `AGENTS.md`/`CLAUDE.md` files cost nothing until relevant. Claude Code loads them when a file in that
  directory is read; pi and Codex load context files only from the working directory and its parents.
- A skill's name and description cost context on every turn (Claude Code ~1% of the window, Codex 2%); its body loads only
  when the agent decides it's relevant. With many skills, descriptions get truncated or dropped and broad descriptions
  steal each other's triggers. Vendors advise: write skills only for repeated procedures ("done it five times, will do it
  ten more"), one job per skill, precise "use when …" descriptions, and measure with/without.

## Decision
1. **Root `AGENTS.md`** (target < 200 lines): hard rules, commands, workflow, a map of the area guides, and how to work
   with the hub. Hard rules never live only in a skill.
2. **Area guides:** an `AGENTS.md` (with a `CLAUDE.md` symlink) in each area with its own invariants and pitfalls —
   currently `api/`, `internal/modules/`, `internal/platform/eventstore/`, `internal/cli/`. They hold rationale and traps,
   not what the code already shows (layout, dependency lists). Update an area guide in the same PR that changes its rules.
3. **Skills are for repeated multi-step procedures**, not for areas or modules. **No skill per module** (no "identity" or
   "messaging" skill). Candidates must have been done several times by hand first; the next ones are
   `adding-api-operations` and `adding-a-module`.
4. **One product skill, `hub`**, for agents *using* the hub. As features land (asks, inbox, tasks) it becomes a short router
   with `reference/<topic>.md` files, instead of separate competing skills.
5. Skills live in `skills/<name>/` and are linked into `.claude/skills/` (Claude Code) and `.agents/skills/` (pi, Codex);
   `hub skill` prints the product skill for any harness. *(Amended in #607: `skills/hub/` is a small stub that `hub skill install` writes into
   each harness's global skills folder, plus a core and one file per topic that `hub skill [topic]` prints from the binary, so it always matches the installed `hub`.)*
6. **Skills are evaluated:** a skill must show a difference in a with/without run on real tasks (as done for `hub` in #13),
   and is deleted when it stops making one.

## Consequences
- Area knowledge stays close to the code it describes and costs context only when relevant.
- Harnesses that don't load nested files (pi, Codex) are pointed to them by the root map.
- New skills need evidence first; a small evaluation harness is a follow-up.
