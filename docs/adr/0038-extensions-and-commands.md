# ADR-0038: Extensions and commands: a manifest in a git repo, code on runners, the `hub` CLI as the API

- **Status:** Accepted (owner, Dec 9 2026; #428)
- **Date:** 2026-12-09
- **Design ids:** —
- **Relates to:** ADR-0002, ADR-0006, ADR-0007, ADR-0009, ADR-0012, ADR-0017, ADR-0026, ADR-0027, ADR-0029, ADR-0030, ADR-0033, ADR-0034, [ADR-0037](0037-connectors-and-connections.md) (connectors, Accepted); #403 (the command centre's drill-down)
- **Amends:** [ADR-0034](0034-session-tokens.md) (a token for one command run, decision 4) and [ADR-0030](0030-runners-keys-tokens-presence-inventory.md) (the runner's inventory lists installed extensions, decision 8); see "Amendments to other ADRs"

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
   it is typed.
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
