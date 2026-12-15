# ADR-0038: Extensions and commands: a manifest in a git repo, code on runners, the `hub` CLI as the API

- **Status:** Accepted (owner, Dec 9 2026; #428); Amendment 1 Accepted (owner, Dec 14 2026; #733; slice 1 #737): default commands for everyone, and prompt extensions the hub holds; Amendment 2 Accepted (owner, Dec 14 2026; #752): a command's answer is one result card, a frame plus sections
- **Date:** 2026-12-09
- **Design ids:** —
- **Relates to:** ADR-0002, ADR-0006, ADR-0007, ADR-0009, ADR-0012, ADR-0017, ADR-0026, ADR-0027, ADR-0029, ADR-0030, ADR-0033, ADR-0034, [ADR-0037](0037-connectors-and-connections.md) (connectors, Accepted); #403 (the command centre's drill-down)
- **Amends:** [ADR-0034](0034-session-tokens.md) (a token for one command run, decision 4) and [ADR-0030](0030-runners-keys-tokens-presence-inventory.md) (the runner's inventory lists installed extensions, decision 8); see "Amendments to other ADRs". Amendment 2 amends [ADR-0026](0026-rich-messages-markdown-visualizations-and-typed-cards.md) (a card made of elements)

## Context
Teams have workflows of their own (deploy, incident, standup, on-call, reports) and nowhere to plug them into the hub. We have
the same problem ourselves: the release notes (`deploy/changelog.sh`), the clean-up script, swarm briefs and the "is this
needed?" gate live outside the hub as scripts and habits. Nobody else finds them, agents can't call them consistently, and their
results don't land in threads. Agent skills help one agent, but they are not visible or runnable for people in `⌘K`, not shared per
team, and not triggerable by events.

M3's "done when" says it directly: "a team has added its own command without changing the hub" (`docs/ROADMAP.md`). The glossary has
the terms (**Extension**, **Command**, **Connector**) and the roadmap the direction: a manifest plus commands in any language, the
`hub` CLI is the extension API, the hub server never runs extension code. This ADR turns that direction into a decision, and fits
it to the connectors ADR ([ADR-0037](0037-connectors-and-connections.md), Accepted).

Reference, herdr's plugin system (herdr.dev docs): a git repo with a manifest (`herdr-plugin.toml`) and commands in any language
(argv, no shell); installed from `owner/repo` with a preview and a pinned `--ref`; the whole CLI is the plugin API, no SDK; what a
plugin brings is declared up front; context comes through an environment variable; "a plugin is ordinary code that runs as your
user", with no sandbox, reviewed before install; discovery is a GitHub topic, unvetted.

What the hub already says, and this ADR must not break:
- The hub never runs work (ADR-0006); runners do. Harnesses reach the hub only through the `hub` CLI (ADR-0029).
- Secrets never enter the hub through the API (ADR-0012); every write passes the secret guard.
- A session's token is scoped by who triggered the turn: the owner's turn gets the agent scope, someone else's words get a thread
  scope in talk mode (ADR-0034). Work mode for anyone but the owner, external content in threads, and a team beyond people who know
  each other are isolation triggers (ADR-0029, triggers 1 to 4).
- Teams never gate access (ADR-0017); shared runners for service agents are not built (ADR-0030).
- Every user intent is an action, and every action is in the command centre (ADR-0033); a **Command** from an extension appears
  there as an action (`GLOSSARY.md`).

## Decision (decided by the owner, Dec 9 2026)
The owner answered the ten open questions of the proposal with "A", the recommendation each time.
1. **An extension is a git repo with a manifest**, `hub-extension.toml`: `id`, `name`, `version`, `min_hub_version`, platforms, and
   its **commands**. In v1 it brings **commands only**. The manifest reserves the other contributions (link handlers, event hooks,
   schedules, a `[connector]` table) and **rejects keys it doesn't know yet**, so it can grow without breaking installed
   extensions. The `hub` binary on the runner parses the manifest and reports its **declared catalog** (ids, names, argument forms,
   effects) to the hub, so the hub can offer commands in `⌘K` without ever reading or running the code.
2. **Two kinds of command:**
   - a **script command** runs an argv (no shell) on a runner, in any language;
   - a **prompt command** is a Markdown prompt that **an agent executes**. No code is installed to run it: the invoker's own agent
     runs it in an owner-trigger turn when the invoker is that agent's owner; when someone else's words started the agent, it runs
     in talk mode (ADR-0029, ADR-0034).
3. **Code never runs on the hub** (ADR-0006). Phase 1 runs it on **the developer's own runner** (`hub daemon` on their machine;
   each person installs the extensions they use). Phase 2, a **service runner** (an always-on `hub daemon` for a service agent),
   comes only when a real team command needs it and only after isolation (ADR-0029 triggers 3 and 4) and shared runners
   (ADR-0030) are decided; it gets its own ADR. Nothing is built for it now.
4. **The API is the `hub` CLI,** with no SDK. A run gets `HUB_COMMAND_CONTEXT_JSON` (thread, message, selection, invoker,
   arguments) and **a token scoped to that one run**: the invocation's thread plus only the operations the manifest declares,
   expiring when the run ends. This is a new kind of token scope in ADR-0034 (its amendment 2).
5. **A command starts** from `⌘K` as a drill-down with an argument form (#403), by `/name` in the composer, and by agents with
   `hub command run <id> --arg …` and `hub command list`; later also by hooks and schedules. Every way is an action and a command
   (ADR-0033). **An agent runs a `read` command freely, and a `write` command only in an owner-trigger turn** (ADR-0034), so a
   stranger's words in talk mode can never cause a write. The glossary avoids "slash command" for the noun; `/name` is only how
   it is typed. *Note (#769, no new decision):* a command runs in a thread, and the ways above say which one. From a channel, which
   has no composer and no thread open, a run starts its own: `run_command` with `space` (the channel) posts the thread's root by
   the invoker (a person's, or the agent's when it runs it: ADR-0027) with the rules of `post_message`, and records the invocation
   in it, in one command; `hub command run --channel` (`--repo` starts the thread in another repo, as `post_message`'s `repo`). A run names a thread or a channel, never neither: the hub refuses it at
   once (422) rather than queue what no thread can run.
6. **A command's output is data only:** a message, one of the existing cards (`status@1`, `table@1`, `chart@1`, `facts@1`), or a
   list for a drill-down. No third-party code in the web app, no sandboxed panel, and **no card schema an extension registers**:
   that needs a text version for every card, which ADR-0026 writes once in Go, so it would be its own decision later.
7. **Trust and scope.** An extension is **ordinary code that runs as the user**, reviewed before install: a preview of the
   manifest and its commands, a **pinned ref** (a commit), and `effects = read | write` shown per command. **Personal**
   extensions are visible only to their installer. An admin can **offer** a team or org extension (a listing with the pinned ref)
   that each person still installs on their own runner; **the hub never pushes code onto a machine**. Anyone may run an offered
   command (ADR-0017: teams don't gate), and the manifest can later say who may. Secrets stay on the runner or come through a
   connection (ADR-0037), never in the hub (ADR-0012).
8. **Discovery** is `hub extension install owner/repo [--ref]`, `hub extension list`, and a list in Settings → Hub. The runner's
   inventory reports what is installed (amends ADR-0030). There is no registry the hub hosts and no marketplace.
9. **An extension brings no connector in v1.** Connector code that runs on the hub is hub-shipped only
   ([ADR-0037](0037-connectors-and-connections.md) decision 7). A runner-side extension may later feed a connection's events
   through the single validated "external event" ingress that ADR-0037 decision 16 keeps (with a run token, into the same event
   type and read model as a built-in connector's); the manifest reserves a `[connector]` table until then. The glossary's "anyone
   can build more in an Extension" stays open, not contradicted. Extension code never runs on the hub.
10. **A webhook reaches an extension through the hub.** The hub receives and verifies the webhook (it needs the public URL of
    ADR-0037 decision 12; checks as in decision 11), stores it as an event, and an **event hook** declared in the manifest is
    delivered to the runner as a queued item the daemon picks up by polling, like a wake. A laptop accepts no inbound connection.
    Built after commands. ADR-0037 decision 16 covers the other direction (a runner feeding the hub) and needs no change.
11. **With no extension installed, nothing changes** (ADR-0002). Extensions are an optional layer on top of runners.

### Three commands, to make it concrete
- **`/release-notes v0.2.0`** (ours, a script command, `effects = read`): runs `deploy/changelog.sh` in the checkout on the
  invoker's runner and posts a `facts@1` or Markdown message in the thread with the notes. It needs no secrets and no approval.
  The first real extension; it proves phase 1 end to end.
- **`/standup`** (a prompt command, no code): a Markdown file in the extension, "read what my agent's threads did since yesterday
  and write three lines for Anna's channel". Anna's agent runs it in her own turn; the result is a message. If Bob's message
  wakes Anna's agent and asks for it, it runs in talk mode and so can only read and answer.
- **`/deploy <service> <env>`** (a script command, `effects = write`): `acme/web-app` to staging runs on the invoker's runner with
  their own credentials (phase 1) and updates one live `status@1` card. Production posts an approval card (an ask, ADR-0034) first.
  The version that must run whoever is online, with credentials that shouldn't sit on laptops, is the phase 2 service runner.

## Amendments to other ADRs
Made with this ADR, each as an amendment section in the amended ADR: ADR-0034 (decision 4: a command-run token) and ADR-0030
(decision 8: the inventory lists extensions). ADR-0037 needs none: its decision 16 already keeps the external-event seam, and
event hooks (decision 10) run the other way, from the hub to a runner.

## Considered options
- **Keep scripts outside the hub:** today. Nobody else finds them, agents can't call them consistently, results don't land in threads.
- **Agent skills only:** they help one agent, but they are not runnable for people in `⌘K`, not shared per team, and not triggerable by events.
- **Run extension code on the hub:** the hub would execute third-party code with every credential it holds. Against ADR-0006 and ADR-0012.
- **An SDK per language instead of the CLI:** more surface to version (ADR-0032) and a second way into the hub (ADR-0029).
- **Extensions render their own web UI:** third-party code in the web app; a security and design-language problem (ADR-0033).
- **Rejected in the ten answers (all "A" chosen):**
  - Manifest: the full manifest now (link handlers, event hooks, schedules, card schemas, connectors), designing what nobody asked for; or no manifest, a folder found by convention.
  - Kinds of command: script commands only (a prompt is a script that calls an agent), or prompt commands only.
  - Where code runs: build the service runner now, or developer runners only, ever.
  - Token: the runner owner's agent token with no per-run scope, or an SDK or direct HTTP with its own credentials.
  - Who starts: `⌘K` and the composer only, no agents; or agents running write commands in any turn once the owner approved the extension.
  - Output: a registered card schema rendered generically, or a sandboxed iframe panel (breaks the CSP and the design language).
  - Trust: an offered extension that installs itself on every member's runner (the hub running work, in effect), or personal extensions only.
  - Discovery: a registry the hub hosts, or a public marketplace with review (a moderation duty we don't need).
  - Connectors: define the connector part of the manifest now, or never let an extension bring one.
  - Webhooks: the runner exposes its own endpoint or tunnel, or no event hooks at all.

## Consequences
- A new module on the server holds only the declared catalog and installed-extension listings; it never reads or runs code. A new `hub extension` and `hub command` in the CLI, a run-scoped token (ADR-0034 amended) and a command surface in the command centre are the slices that follow.
- Installing an extension is giving it the user's rights on their machine until isolation (ADR-0029) is built; the install preview and the hub skill say so.
- A prompt command is words that an agent follows: shared prompt text is shared instructions, and in talk mode a stranger's command can only read and answer.
- Phase 2 is not free: shared runners (ADR-0030), service agents, and isolation (ADR-0029 triggers 3 and 4) come first, in their own ADR.
- Nothing is built by this ADR; no spec, code or migration changes with it.

## Amendment 1 (2026-12-14, Accepted (owner, 2026-12-14, #733)): default commands for everyone, and prompt extensions the hub holds

**Owner's decision (Dec 14 2026, round 12 of #227, ask_01m9t24z0nfrkvhg1n8nv24xfm: "B, org defaults on the hub").** In the
owner's words: *"We should have a whole list of commands by default and users should be able to link their own. As part of
starting a hub we should have a default list of extensions that everyone has access to."* Under decision 7 every extension is
personal, a fresh hub offers **no command at all**, and each person links the example extension on their own machine.

**Why the hub may hold prompts but not code.** Decision 7's real rule is that **the hub never pushes code onto a machine**. A
prompt command is not code: it is Markdown that the invoker's own agent follows, in a turn bound by the same rules as any message
(decision 2: an owner-trigger turn for the agent's owner, talk mode otherwise; decision 5: a `write` command only in an
owner-trigger turn). So the hub may hold a prompt's text, and offer it, without running or installing anything. Script commands
stay where decision 7 puts them.

**What changes:**
1. **Prompt extensions on the hub.** Besides personal extensions, a hub holds **hub extensions**: extensions with **prompt commands
   only**, whose manifest and prompt texts the hub stores. The hub validates them with the same rules as the CLI (`extmanifest`),
   with a size cap per prompt, and every prompt text passes the secret guard (ADR-0012). A manifest with a script command is
   refused (422): code is still installed by each person (decision 7, slice 5 of #429).
2. **The default set ships with the hub.** `hub-server` carries one hub extension, id **`hub`**, embedded like the web app and the
   hub skill (ADR-0028). Every hub has it, a fresh one from its first start and an existing one from its next upgrade, with no step
   of its own. It changes only with a release, and all members of one hub see the same list. Its commands (all prompt commands,
   `effects = read`; the agent reads and answers in the thread):

   | Command | What it does |
   |---|---|
   | `/gate <issue or text>` | Is this needed? The five questions of the gate, then pass, park or close. It stands on its own and reads a repo's project-management skill only when the repo has one. |
   | `/standup [since]` | Write my standup: three lines on what my agent's threads did. |
   | `/summarize` | The thread so far: what was decided, what is open, who waits on whom. |
   | `/review <PR>` | Review a pull request: what it changes, its risks, missing tests, a verdict. |
   | `/ci <PR>` | Why is CI red? Read the failing check's log, name the cause and the smallest fix. |
   | `/decide` | Turn the thread's discussion into options, pros and cons and a recommendation, ending in a draft ask or ADR. |
   | `/release-notes [since]` | Notes from the pull requests merged since the last tag, grouped by type. |
   | `/explain <path, symbol or PR>` | How a piece of code works, for someone new to it, with a small diagram. |
   | `/show-me <PR or diff>` | A visual explanation of a change: the parts it touches and the flow before and after, as diagrams in the thread with a short note each. (`/explain` is code as it is; `/show-me` is what a change does.) |

   `/review`, `/ci` and `/show-me` take a typed `#812` (`/show-me` also a branch) until the argument for a thread's pull request or issue lands (#732), and then use it.
   `/review`, `/ci`, `/show-me` and `/release-notes` use whatever the invoker's agent can reach on its runner (`gh`, the checkout); without it,
   the agent says so. They need no connection (ADR-0002). `/release-notes` becomes a script command later (decision 2, slice 3).
3. **An admin adds and turns off.** An admin **offers** a prompt extension to the whole org (`hub extension offer <folder>`: the
   CLI reads the folder and sends the manifest and prompts), offers a newer version the same way, and **withdraws** one. An admin
   can **turn off** any hub command, the defaults included, and turn it on again. Settings → Hub lists the hub's commands with
   these switches for admins. Each of these is an event, so who changed what is in the log. This is decision 7's "offer" for
   prompts; offering a code extension stays a listing with a pinned ref that each person installs.
4. **Everyone sees them, and your own win.** Every member's command list (`list_commands`, `⌘K`, `/`) holds the hub's commands that
   are on, next to their own linked ones; teams don't gate (ADR-0017). Anyone can read a hub command's prompt before running it
   (`hub command show`, and in `⌘K`), since it is instructions their agent will follow. When a person's own command has the same
   command id as a hub one, **their own takes the bare `/name`**, and the hub's stays reachable as `/hub/gate` (or
   `/<extension>/<id>`), as two extensions sharing an id already are.
5. **Running one is unchanged.** A hub command runs exactly like a linked one: an invocation for the invoker's own agent, taken
   by the daemon on its runner, one turn in the thread (decisions 2, 3 and 5). The only difference: the daemon **fetches the
   prompt text from the hub** for the invocation it took (only its own agent's), in the version the invocation recorded, instead of
   reading a local file. The hub still runs nothing. (A run from a channel starts its thread first: see the note at decision 5.)

**What it amends:**
- **Decision 7:** "Personal extensions are visible only to their installer" stays; hub extensions (prompt commands only) are a
  third scope, visible to the whole org. The hub still never pushes code onto a machine.
- **Decision 8:** discovery adds the hub's own list (point 3) in Settings → Hub.
- **Decision 11:** a hub now has commands with no extension installed: the default set. An admin who turns them all off gets
  decision 11's "nothing changes".
- **The module's rule "the hub never reads a prompt's text"** (#430) holds for personal extensions only.

**Considered and rejected (the other answers of the ask):**
- **Defaults built into the `hub` CLI** (like `hub skill`): the smallest change, but the list changes only with a CLI release,
  teammates on different versions see different lists, and an org can't add its own commands.
- **Keep it personal, make linking one step** (`hub daemon start` links the example extension): no team-wide list; not what the
  owner asked for.
- **Install the defaults once with `hub-server init`** (the ask's wording) as org data: an upgraded hub would need its own step,
  and new defaults would never reach a hub. Embedding gives every hub the current set, and turning off covers what an org doesn't want.

**Consequences:**
- The extensions module stores prompt text for hub extensions (in their events) and serves it to daemons; new operations for
  offering, withdrawing, turning off and fetching a prompt (spec first, ADR-0016), and the admin's list in Settings → Hub.
- A prompt an admin offers is instructions every member's agent may follow in its owner's turn. Offering is admin-only, every
  change is in the log, and the prompt is readable before it runs; the turn rules are what bound it.
- The glossary (**Extension**, **Command invocation**), the hub skill's commands topic, the `list_commands` and `register_extension`
  descriptions and ADR-0030 amendment 1's "never the prompt text" (personal extensions) change with the slice that builds this.
- Two slices, in order: (1) the default set from `hub-server` and the daemon fetching prompts, so everyone has the list; (2) the
  admin's offer, withdraw and turn-off. #732 (the pull request argument) is independent of both.
- Nothing is built by this amendment; no spec, code or migration changes with it.

## Amendment 2 (2026-12-14, Accepted (owner, 2026-12-14, #752)): a command's answer is one result card, a frame plus sections

**Owner's decision (Dec 14 2026, ask_01m9tmf5ydebzt3354qdmq0mvb: "C · One result card: a frame plus blocks").** In the owner's
words: *"The output from commands … look horrible. They need a UI component with at least a couple of required fields. It
should be clear which command is answered / ran."* For `/standup` he wants yesterday and today, and for `/review` *"diagrams,
code snippets and diffs at the very least"*. Under decision 6 a command answers with a message or one of the existing cards. In
practice that is a Markdown reply that nothing ties to its invocation: the thread shows *"Anna's agent ran /review · done"*
under the messages and the answer somewhere above it. The prompt alone decides the shape, and the hub can't require anything.

**Words.** The glossary avoids "block" for a **Card**, so the ask's "blocks" are called **sections** (declared per command) and
**elements** (what a section holds) here.

**What changes:**
1. **One hub card for a command's answer: `command_result@1`** (a **Command result**). It has two parts:
   - **The frame, filled by the hub:** the extension and command (with the version that ran), the invocation (`cmi_…`), who asked,
     which agent answered, the arguments, the pull requests or issues they name as reference tags (#729, #732), the state, and the
     time. The agent can't set or fake them.
   - **What the agent fills:** a **headline** (one line, required); an **outcome**, which is required when the command declares
     outcomes and must be one of them (a review's verdict, the gate's pass, park or close); and its **sections**.
2. **A fixed catalog of elements that the hub owns.** Each has a schema in the spec and a text version in Go (ADR-0026). Version 1:

   | Element | Holds |
   |---|---|
   | `text` | Markdown, as a message body (Mermaid and Vega-Lite fences render as in decision 1 of ADR-0026) |
   | `list` | rows: a line of text, optionally a reference (PR, issue, thread) and its state |
   | `diagram` | a Mermaid or Vega-Lite source and a caption |
   | `code` | a path, a first line number, a language and the lines |
   | `diff` | a path and one or more hunks in unified form: **an excerpt** (the hunks the answer is about), not the whole diff |
   | `finding` | a severity (`high`, `medium`, `low`), a path and line, a title, a note, optionally a `code` excerpt |
   | `facts` | label and value pairs, as `facts@1` |

   An extension picks from this catalog; it never registers a schema, so decision 6's rule stays. A new element is a spec change
   to the hub, like a new card type.
3. **The manifest declares the answer's shape** in `[commands.output]`: a **layout** (`sections` stacked, `columns` side by side,
   `tabs`), optional **outcomes**, and its **sections**, each with an id, a title, the element kinds it allows, and whether it is
   **required** (at least one element). The hub **refuses** a result that misses a required section, uses an element a section
   doesn't allow, or names an outcome the command doesn't declare (422, a hint naming the field), so the agent fixes it and posts
   again. A command without `[commands.output]` answers as before (decision 6). Examples:

   ```toml
   [commands.output]                       # /standup
   layout = "columns"
   [[commands.output.sections]]
   id = "yesterday"
   title = "Yesterday"
   elements = ["list"]
   required = true
   # "today" and "needs-you" the same way
   ```

   ```toml
   [commands.output]                       # /review
   layout = "tabs"
   outcomes = ["ready", "ready after small fixes", "needs another round"]
   # sections: overview [text] required, diagrams [diagram] required, changes [diff, code] required, findings [finding]
   ```
4. **The answer belongs to its invocation.** The agent (or a script command) posts it with **`hub command result <cmi_…>
   --from-file result.json`**: a new operation, spec first (ADR-0016), allowed to the invocation's own agent with its run token.
   The hub checks it against the manifest version the invocation recorded, runs the secret guard over every string, and posts it
   as a message **by that agent** in the invocation's thread: body = the headline, card = `command_result@1`. The invocation
   records its result (an event). There is one result per invocation. While the run lasts, the agent may replace the result in
   place (ADR-0026 decision 3, `If-Match`), so a long review can fill its sections one by one.
5. **The invocation's states show on the card.** In the web, an invocation without a result is shown as the card's frame with
   its sections still empty (queued, running), where the grey line is today. When the result is posted, that message is the card.
   A failed invocation shows its reason and **Run again**. A run that ends **done without a result**, when the command declares
   `[commands.output]`, is recorded as **failed** ("the agent posted no result"), so "required" holds. **Run again** records a new
   invocation with the same arguments, and the older card is marked *superseded*.
6. **Size.** A `command_result@1` card may hold up to **64 KB** of data (other cards keep 10,000 bytes), with at most **12
   sections** and **40 elements**, and a `diff` or `code` element at most **200 lines**. Wake-ups, the inbox and search use the
   frame's text (command, subject, headline, outcome). `hub read` and `--json` give the whole card.
7. **The hub's own commands answer with it.** The `hub` extension (amendment 1) declares `[commands.output]` for its commands and
   its prompts call `hub command result`, starting with `/standup` (*Yesterday*, *Today*, *Needs you*; today comes from open points
   in the agent's threads, asks waiting on the owner, and open pull requests and issues assigned to them) and `/review` (the
   outcome, then *Overview*, *Diagrams*, *Changes*, *Findings*, with each finding shown on its line in the diff).
   `HUB_COMMAND_CONTEXT_JSON` and `hub command show` carry the declared output, so an agent knows the shape before it writes.

**What it amends:**
- **Decision 6:** a command's output may also be a `command_result@1` card built from the hub's elements. "No card schema an
  extension registers" holds.
- **ADR-0026:** a card may be made of elements from a hub catalog, and one hub-only card type gets a larger size limit. See
  ADR-0026 amendment 1.
- **ADR-0036 (Proposed):** a `diff` element is a quoted excerpt, like a ` ```diff ` fence, and not the diff artifact. When
  ADR-0036 lands, a `diff` element may also point at a stored diff and an anchor instead of carrying its hunks.

**Considered and rejected (the other answers of the ask):**
- **A · Better prompts only**, plus `hub reply --invocation`: the smallest change, but the answer still reads as a long message.
  The hub can't require a verdict or a diff, and there are no columns, tabs or findings on their diff lines.
- **B · One card type per command** (`review@1`, `standup@1`): the closest fit per command, but every new command costs spec, Go
  and web code, and a team's offered commands can never get one (decision 6).
- **Also rejected:**
  - **The agent fills the frame:** it could name the wrong command or subject. The hub already knows them.
  - **The hub posts an empty placeholder message when a command runs:** that would be a message in the agent's name before the
    agent said anything (ADR-0027), and an empty message for every failure. The web shows the frame from the invocation instead.
  - **A free set of elements per command, with no required sections:** the owner asked for required fields.

**Consequences:**
- New in the spec: `CommandResultCardV1` (`x-card`, hub-only like `approval@1`), the element schemas, the result operation, and
  the invocation's result (ADR-0016; `info.version` bump, ADR-0032). New in `extmanifest`: `[commands.output]`. New in Go: the
  checks and text versions of the elements, and `hub command result`. The web gets the card, one view per element kind and per
  layout, and the invocation's frame in place of the grey line.
- The glossary gains **Command result** (and **Element** under it), and the hub skill's commands topic teaches
  `hub command result`. Both change with the slice that builds this.
- The hub extension's version is bumped with its new prompts (amendment 1, point 2), so invocations queued before an upgrade still
  run their old words.
- Slices, in order: (1) workshop specimens of the card for `/standup` and `/review` in light, dark and high contrast, picked by
  the owner (as in #729); (2) server and CLI: the card, the elements, `[commands.output]` and the operation; (3) the web card;
  (4) the hub's prompts.
- Nothing is built by this amendment; no spec, code or migration changes with it.
