# hub-commands: the commands every hub has

The **hub extension** ([ADR-0038 amendment 1](../../docs/adr/0038-extensions-and-commands.md)): a `hub-extension.toml` and the
Markdown prompts it points at, embedded in `hub-server` and served to every member as the extension `hub`, with nothing
linked. `make assets` copies this folder into `apps/hub/internal/server/hubcommands/hub` (gitignored build output): edit here,
never the copy.

| Command | What it does |
|---|---|
| `/gate <issue or idea>` | Is this needed? The five questions of the gate, then pass, park or close. |
| `/standup [since]` | What my agent's threads did, what is on today, and what needs me. |
| `/summarize` | The thread so far: decided, open, who waits on whom. |
| `/review <PR>` | What a pull request changes, its risks, missing tests, a verdict. |
| `/ci <PR>` | Why CI is red: the failing check's log, the cause and the smallest fix. |
| `/decide` | The thread's discussion as options and a recommendation, ending in a draft ask or ADR. |
| `/release-notes [since]` | Notes from the pull requests merged since the last tag, grouped by type. |
| `/explain <path, symbol or PR>` | How a piece of code works, for someone new to it, with a small diagram. |
| `/show-me <PR>` | The parts a pull request touches and the flow before and after, as diagrams. |
| `/show-me-branch <branch>` | The same for a branch with no pull request yet (its diff against the default branch). |
| `/design <subject> [variants] [repo]` | One to three self-contained HTML variants (default two), previewed in the thread, then a choice ask (#786). |

`/design` also posts: its agent writes the variants as pages (not into the repository), posts them with one `hub design post` (the
previews in the thread, ADR-0039), answers with the card and ends with a choice ask. Its arguments are the subject, the number of
variants (1 to 3, default 2) and an optional repository whose design language to follow; "B, but a smaller header" afterwards is a new
version of B (`--supersedes`), not a new set. It needs the `hub design` CLI.

All are prompt commands with `effects = "read"`: the invoker's own agent reads and answers in the thread, and changes nothing.
They use what that agent reaches on its runner (`gh`, a checkout of the thread's repository) and say so when it isn't there;
they need no connection. `/review`, `/ci` and `/show-me` take a pull request as a `reference` argument (#732): `⌘K` and `/name`
offer the thread's pull requests, and the prompt gets the one picked on one line with its state and CI as the hub knew them
(`acme/web-app#812 Fix login (open, CI passed)`); a typed `owner/repo#812`, `#812` or URL works too.

## How they answer: one result card (#752, ADR-0038 amendment 2)

Each command declares `[commands.output]` (a layout, outcomes, sections with the elements each allows) and its prompt tells the agent
to build the answer as JSON and post it with `hub command result --from-file -` (the invocation comes from the prompt's frame and from the `hub` process's own
environment; `hub command context` prints what the run is about). The hub checks it against the
declared output (a missing required section, an element a section doesn't allow or an unknown outcome is a 422 whose hint names the
field, so the agent fixes it and posts again), adds the frame (the command, who asked, the agent, the pull request) and shows
one card in the thread. The headline is the message's text. A run that ends without a result is recorded as failed.

| Command | Layout | Outcome | Sections (`*` required) |
|---|---|---|---|
| `/gate` | sections | `pass`, `park`, `close` | `whose-problem`\*, `already-solved`\*, `simpler-way`\*, `over-engineered`\*, `if-not`\* (each `text`) |
| `/standup` | **columns** | none | Yesterday\*, Today\*, Needs you\* (each a `list` of rows: text, reference, state) |
| `/summarize` | sections | none | Decided\*, Open\* (`list`), Waiting, Next (`list`) |
| `/review` | **tabs** | `ready`, `ready after small fixes`, `needs another round` (the verdict) | Overview\* (`text`), Diagrams\* (`diagram`), Changes\* (`diff`, `code`), Findings (`finding`) |
| `/ci` | sections | `caused by this change`, `flaky or the CI itself`, `nothing to fix` | Failing\* (`list`), Cause\* (`text`, `code`), Smallest fix (`diff`, `text`) |
| `/decide` | sections | none | The question\* (`text`), Options (`text`, `list`), My recommendation (`text`), Draft to decide with (`text`) |
| `/release-notes` | sections | none | Breaking, Features, Fixes, Docs, Other (each a `list` of pull requests) |
| `/explain` | sections | none | What it is for\* (`text`), How it works\* (`list`, `code`), How it fits together\* (`diagram`), Where to start reading\* (`list`, `text`) |
| `/show-me`, `/show-me-branch` | sections | none | The parts it touches\*, Before\*, After\*, A state or data shape (each a `diagram`) |
| `/design` | sections | none | What was asked\* (`text`), The variants\* (`list`, one row per variant), My recommendation (`text`) |

A section is optional where a clean answer can leave it empty (a review with no findings, a green CI with no fix, a thread with
nothing waiting) or where the command may have nothing to answer (`/decide` in a thread with no question yet: only the question
section, saying so). `/standup`'s *Today* is the open points in the agent's threads, the asks waiting on the owner, and, with `gh`,
the owner's open pull requests and assigned issues. `/review` takes the hunks its findings need, never the whole diff, so the
card stays within its 64 KB.

When the agent can't read what it was asked about (no `gh`, no checkout) it says so in one reply and posts no result: the
invocation then shows as failed ("the agent posted no result").

- **Read before you run:** `hub command show hub/<id>` prints a prompt.
- **Your own win:** a command you linked with the same id takes the bare `/gate`; this one stays `/hub/gate`.
- **Changing one:** the prompts follow `prompts/gate.md`: what to read, what to answer, what to say when a tool is missing,
  and "you only advise". Bump `version` in the manifest when a prompt, an argument or an output changes: an invocation queued before an
  upgrade fails rather than run with other words than its invoker chose. A test (`hubcommands`) checks the manifest with
  `extmanifest`, every placeholder, that no prompt trips the secret guard, that every command declares an output whose sections
  and outcomes its prompt names and says to post with `hub command result`, and that the example answers in the prompts are ones
  the hub accepts.

`packages/hub-examples` stays the example to link and to copy from.
