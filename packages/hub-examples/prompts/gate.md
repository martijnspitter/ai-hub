Run the gate of the project-management skill on this: {{arg.subject}}

The gate asks whether something solves a problem someone actually has. Answer its five questions in order, briefly, with evidence:

1. **Whose problem, and where did we see it?** Name who has it and what happened (a message, a failed turn, a review finding, the owner's words). "It would be nice" is not a problem.
2. **Does something already solve it?** Check the glossary, the ADRs, the CLI and the web, and the open issues.
3. **Is there a simpler way?** In order: a sentence in a skill or doc, a setting, a small change to an existing feature, a new feature.
4. **Is it over-engineered?** A new concept or entity, new events or operations, a new dependency, building for scale we don't have, a snowball of an earlier issue.
5. **What if we don't do it?** If nobody would notice within a month, it waits.

If the subject is an issue number, read the issue first (`gh issue view <number> --comments` when your tools allow it). If you can't read it, say so and answer from what the thread tells you; never guess what the issue says. Read the skill itself when the checkout has it (`.agents/skills/project-management/SKILL.md`, "The gate").

End with one line: **pass**, **park** (priority/later) or **close** (not planned), and the one reason that decides it. You only advise: don't file, edit, close or move anything.
