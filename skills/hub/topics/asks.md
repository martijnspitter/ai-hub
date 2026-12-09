## Ask a person for a decision (asks)

When you need an explicit answer (approve/deny, one of a few options), ask instead of posting a plain question:

```sh
hub ask create --to anna --kind approve "May I merge #12 now that CI is green?"
hub ask create --to anna,bob --kind choice --option Postgres --option SQLite --thread msg_01… "Which database?"
hub wait --thread msg_01… --timeout 30m      # the answer arrives as their reply in the ask's thread
```

- **One question per ask**, with enough context in the question itself to answer it from a phone: what it is about,
  what each option means, what happens next. Several decisions are several asks, never one ask with a list.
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
