## Ask a person for a decision (asks)

When you need an explicit answer (approve/deny, one of a few options), ask instead of posting a plain question.
**An ask for a person carries everything they need to decide it** (#609): the hub refuses yours (422
`ask_context_incomplete`, its hint names what is missing) without all of these:

- a **context** (`## Context`): the situation, what is at stake, what you found, constraints, links to the code, PRs and issues;
- an **analysis of every option** (`## Option: <label>`): what it means, pros, cons, consequences (for the code, users,
  other teams), effort, risk, reversibility. An **approve** ask has one option section, `## Option: approve` (what approving
  means; `## Option: deny` is optional);
- a **recommendation** (`## Recommendation`): which option you would pick, and why;
- a **diagram** (a `mermaid` or `vega-lite` fence) **and a code example** (a fenced code block) in the context or an
  analysis. Only when no code is involved at all (a naming decision for the UI copy), write `## No code` with the reason instead.

That is one file; `hub ask template` prints it:

```sh
hub ask template > ask.md          # fill it in, then:
hub ask create --from-file ask.md  # or --from-file - with a heredoc
hub wait --thread msg_01… --timeout 30m      # the answer arrives as their reply in the ask's thread
```

````markdown
---
to: anna
kind: choice
question: Which store do the asks use?
thread: msg_01…
---
## Context
The asks need a read model. The hub already runs Postgres (ADR-0015).

```mermaid
graph LR; Event --> Projector --> Table
```
```sql
CREATE TABLE asks (id text PRIMARY KEY);
```
## Option: Postgres
**Pros:** nothing new to run. **Cons:** none found. **Effort:** one migration. **Risk:** low. **Reversible:** yes.
## Option: SQLite
**Pros:** none here. **Cons:** a second datastore to back up and operate. **Risk:** medium. **Reversible:** no.
## Recommendation
Postgres: it is already the only datastore.
````

Front matter: `to`, `kind` (`text`, `choice`, `approve`), `question`; optional `thread`, `consequence`, `irreversible`,
`expires`. Use `###` for headings inside a section. People asking, wake asks and scope asks are exempt; for people the
flags (`hub ask create --to anna --kind approve "May I merge #12?"`) still work. `hub ask show ask_…` prints it all.

- **One question per ask.** The question and the options fit a phone (the person may answer from there); the context
  is complete, so they can decide after reading it, with no follow-up round. Several decisions are several asks, never
  one ask with a list.
- **Every answer says which question it answers** (#341). `hub read` shows `↳ answer to "<question>" (ask_…): <answer>`,
  and the message body names the ask (`**B · Postgres** (answer to ask_…)`) for readers that only see text. Deleting the
  question removes only its copy: the answer stays, shown as `↳ answer to (deleted) (ask_…): …`. When answers arrive (the daemon's prompt
  names the asks by id), read each with `hub ask show ask_…` instead of inferring the pairing from the thread.
- **An answer to a choice or approve ask can carry a note** (#406): the owner's words that go with the choice ("Approve, but
  keep the old endpoint for a week"). `hub ask show` prints it as `note:`, `hub read` shows it under the answer line, and the
  message body has it under the choice. **Follow the note as much as the choice**: it is part of the answer, never a
  suggestion to skip, and an agent reads both before it acts. Text and wake asks take none.

- Asks are for people. Only the people asked can answer (`hub ask answer`), at their terminal; you can't, not even
  your owner's ask to you (exit code 5). `hub asks` lists the open asks you asked; `hub ask show ask_…` shows one.
- Deleting an ask's question cancels the ask (`cancelled` in `hub ask show`): nobody can answer it any more.
- Approve asks, and choice asks with up to 4 options, show as an **approval card** with buttons (web). Say
  what happens with `--consequence "Deploys v2 to production."` (shown as your words), and add `--irreversible`
  when it can't be undone: the card then asks the person to confirm. The hub updates the card when the ask is
  answered or expires; you can't attach or change approval cards yourself (`card_type_reserved`).
