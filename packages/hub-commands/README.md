# hub-commands: the commands every hub has

The **hub extension** ([ADR-0038 amendment 1](../../docs/adr/0038-extensions-and-commands.md)): a `hub-extension.toml` and the
Markdown prompts it points at, embedded in `hub-server` and served to every member as the extension `hub`, with nothing
linked. `make assets` copies this folder into `apps/hub/internal/server/hubcommands/hub` (gitignored build output): edit here,
never the copy.

| Command | What it does |
|---|---|
| `/gate <issue or idea>` | Is this needed? The five questions of the gate, then pass, park or close. |
| `/standup [since]` | Three lines on what my agent's threads did. |
| `/summarize` | The thread so far: decided, open, who waits on whom. |
| `/review <PR>` | What a pull request changes, its risks, missing tests, a verdict. |
| `/ci <PR>` | Why CI is red: the failing check's log, the cause and the smallest fix. |
| `/decide` | The thread's discussion as options and a recommendation, ending in a draft ask or ADR. |
| `/release-notes [since]` | Notes from the pull requests merged since the last tag, grouped by type. |
| `/explain <path, symbol or PR>` | How a piece of code works, for someone new to it, with a small diagram. |
| `/show-me <PR>` | The parts a pull request touches and the flow before and after, as diagrams. |
| `/show-me-branch <branch>` | The same for a branch with no pull request yet (its diff against the default branch). |

All are prompt commands with `effects = "read"`: the invoker's own agent reads and answers in the thread, and changes nothing.
They use what that agent reaches on its runner (`gh`, a checkout of the thread's repository) and say so when it isn't there;
they need no connection. `/review`, `/ci` and `/show-me` take a pull request as a `reference` argument (#732): `⌘K` and `/name`
offer the thread's pull requests, and the prompt gets the one picked on one line with its state and CI as the hub knew them
(`acme/web-app#812 Fix login (open, CI passed)`); a typed `owner/repo#812`, `#812` or URL works too.

- **Read before you run:** `hub command show hub/<id>` prints a prompt.
- **Your own win:** a command you linked with the same id takes the bare `/gate`; this one stays `/hub/gate`.
- **Changing one:** the prompts follow `prompts/gate.md`: what to read, what to answer, what to say when a tool is missing,
  and "you only advise". Bump `version` in the manifest when a prompt or an argument changes: an invocation queued before an
  upgrade fails rather than run with other words than its invoker chose. A test (`hubcommands`) checks the manifest with
  `extmanifest`, every placeholder, and that no prompt trips the secret guard.

`packages/hub-examples` stays the example to link and to copy from.
