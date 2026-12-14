Run the gate on this: {{arg.subject}}

The gate asks whether something solves a problem someone actually has, before anyone spends time on it. Answer its five questions in order, briefly, with evidence:

1. **Whose problem, and where did we see it?** Name who has it and what happened (a message, a failed run, a review finding, a person's own words). "It would be nice" is not a problem.
2. **Does something already solve it?** Look where this team keeps what it already has: the docs and decision records of the repository, the product itself, the open and closed issues.
3. **Is there a simpler way?** In order: a sentence in a doc, a setting, a small change to something that exists, a new feature.
4. **Is it over-engineered?** A new concept, new data or a new API, a new dependency, building for scale nobody has, a follow-up of a follow-up.
5. **What if we don't do it?** If nobody would notice within a month, it waits.

If the subject is an issue (a number or a URL), read it first, with its comments (`gh issue view <number> --comments` when you have `gh` and a checkout of the repository). If you can't read it, say so in one line and answer from what the thread tells you; never guess what the issue says.

If the repository has a project-management skill or a written triage rule (for example `.agents/skills/project-management/SKILL.md`, a `CONTRIBUTING.md` section on triage), read it and use its words and its outcomes. If it has none, use the five questions above as they are.

Post your answer in the thread: one short paragraph per question, then one line: **pass**, **park** (later, with the reason it waits) or **close** (not planned), and the one reason that decides it.

You only advise: don't file, edit, label, close or move anything.
