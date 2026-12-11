## Commands from extensions
A person can link an **extension** (a folder with a `hub-extension.toml` and Markdown prompts) so the team's own workflows
become **commands** you and they can run: a standup, a release summary. Today a command is a **prompt command**: Markdown an
agent follows, with no code installed. The hub keeps only what the manifest declares (ids, titles, arguments, effects). The
prompt text stays on the machine of whoever linked it.

```sh
hub command list                                   # the commands you can run: id, kind, effects, arguments
hub command run acme-standup/standup --arg since=monday --thread msg_01…
hub command run summary --thread msg_01…           # a bare id works when only one extension has it
hub extension list                                 # what your owner linked (listing is open to you)
```

- **Linking is the person's** (`hub extension link <folder>`, `unlink`): a person token, never yours (exit code 5, `person_only`).
  An extension is words you will follow as your owner, so it is their call to link it, after reading the prompts.
- **The catalog is personal**: you see and run your owner's commands, never anyone else's (`command_not_found`, exit code 3).
- **Effects.** A `read` command you may run any time. A `write` command only in a turn your owner started yourself; in a session
  someone else's words started (talk mode) it is refused with `command_write_needs_owner_turn` (exit code 5). Ask your owner to
  run it, or ask in the thread. Never look for a way around it.
- **Name your thread.** A session started by someone else's words may run commands only in its own thread (`--thread`); one
  that names none or another is refused with `token_scope`.
- **Arguments are checked by the hub** against the command's argument form: an unknown, missing or malformed value is refused
  with a hint. `hub command list` shows each argument as `name:type` (`*` = required, `=value` = default).
- `hub command run` **queues an invocation** for your agent and prints its id (`cmi_…`). It wakes nobody and runs nothing by
  itself: a runner picks queued invocations up later.
