# ADR-0038: Extensions and commands: a manifest in a git repo, code on runners, the `hub` CLI as the API

- **Status:** Proposed (the owner chooses; ten questions are open, see "Open questions for the owner", issue #428)
- **Date:** 2026-12-08
- **Design ids:** —
- **Relates to:** ADR-0002, ADR-0006, ADR-0007, ADR-0009, ADR-0012, ADR-0017, ADR-0026, ADR-0027, ADR-0029, ADR-0030, ADR-0033, ADR-0034; ADR-0037 (connectors, Proposed in PR #598); #403 (the command centre's drill-down)
- **Would amend:** ADR-0034 (a third kind of token scope, for one command run; question 4) and ADR-0030 (the runner's inventory also lists installed extensions; question 8)

## Context
Teams have workflows of their own (deploy, incident, standup, on-call, reports) and nowhere to plug them into the hub. We have
the same problem ourselves: the release notes (`deploy/changelog.sh`), the clean-up script, swarm briefs and the "is this
needed?" gate live outside the hub as scripts and habits. Nobody else finds them, agents can't call them consistently, and their
results don't land in threads. Agent skills help one agent, but they are not visible or runnable for people in `⌘K`, not shared per
team, and not triggerable by events.

M3's "done when" says it directly: "a team has added its own command without changing the hub" (`docs/ROADMAP.md`). The glossary has
the terms (**Extension**, **Command**, **Connector**) and the roadmap the direction: a manifest plus commands in any language, the
`hub` CLI is the extension API, the hub server never runs extension code. This ADR turns that direction into a decision, and fits
it to the connectors ADR (ADR-0037, Proposed in PR #598; this ADR is written against its recommendations).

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

## Decision (proposed; the choices that are the owner's are the questions below)
1. **An extension is a git repo with a manifest**, `hub-extension.toml`: `id`, `name`, `version`, `min_hub_version`, platforms, and
   its **commands**. Later it may also declare link handlers, event hooks, schedules, card schemas and connectors (questions 1, 9
   and 10). The manifest is parsed by the `hub` binary on the runner and its **declared catalog** (ids, names, argument forms,
   effects) is reported to the hub, so the hub can offer commands in `⌘K` without ever reading or running the code.
2. **Two kinds of command** (question 2):
   - a **script command** runs an argv (no shell) on a runner, in any language;
   - a **prompt command** is a Markdown prompt that **an agent executes**. No code is installed to run it: the invoker's own agent
     runs it in an owner-trigger turn when the invoker is that agent's owner; when someone else's words started the agent, it runs
     in talk mode (ADR-0029, ADR-0034).
3. **Code never runs on the hub** (ADR-0006). Phase 1 runs it on the **developer's own runner** (`hub daemon` on their machine).
   Phase 2, only when a real team command needs it, runs it on a **service runner** for a service agent (question 3).
4. **The API is the `hub` CLI.** There is no SDK. A run gets `HUB_COMMAND_CONTEXT_JSON` (thread, message, selection, invoker,
   arguments) and **a token scoped to that one run**: the invocation's thread, plus what the manifest declares (question 4).
5. **A command starts** from `⌘K` as a drill-down with an argument form (#403), by `/name` in the composer, and by agents with
   `hub command run <id> --arg …` and `hub command list` (question 5). Every way is an action and a command (ADR-0033). The
   glossary avoids "slash command" for the noun; `/name` is only how it is typed.
6. **The UI is data, never third-party code in the web app** (question 6). A command's output is a message, a card, or a list for a
   drill-down.
7. **Trust and scope** (question 7): an extension is code that runs as the user, reviewed before install; `effects = read | write`
   is declared per command and shown; secrets stay on the runner or come through a connection (ADR-0037), never in the hub
   (ADR-0012); who may run a command is declared in the manifest, and for now anyone may (ADR-0017).
8. **Discovery** is `hub extension install owner/repo [--ref]`, `hub extension list`, and a list in Settings → Hub; no marketplace
   (question 8).
9. **With no extension installed, nothing changes** (ADR-0002). Extensions are an optional layer on top of runners.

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

### How a connector in an extension and webhooks fit ADR-0037
ADR-0037 recommends that connector code runs in `hub-server` (its Q1, A), as a module with a webhook receiver, and says an
extension's connector conflicts with that (its Q10). This ADR does not move the line, and proposes:
- **The hub ships its connectors; an extension does not run connector code on the hub** (ADR-0006).
- **A connector in an extension is a runner-side program that feeds the hub** through the same single, validated "external event"
  ingress ADR-0037 recommends keeping (its Q10, A), with a run token, so the event enters the same event type and read model as a
  built-in connector's. Whether that is allowed and when is question 9.
- **A webhook that reaches a runner:** the hub receives the webhook (it needs a public URL, ADR-0037 Q6), verifies it, and stores it
  as an event. An **event hook** declared by an extension is delivered to the runner like a wake: a queued item the daemon picks up
  by polling, so a laptop never has to accept an inbound connection. Question 10.

## Open questions for the owner
Each has options, one recommendation, and why. A one-word answer ("A", "yes") is enough.

1. **What is an extension, and what does v1 let it bring?**
   - A. A git repo with `hub-extension.toml` (`id`, `name`, `version`, `min_hub_version`, platforms) that brings **commands** only in v1; the manifest reserves the other contributions and rejects keys it doesn't know yet.
   - B. The full manifest now: commands, link handlers, event hooks, schedules, card schemas and connectors.
   - C. No manifest: a folder of scripts and prompts found by convention.
   - **Recommend A.** Commands are the whole of M3's "done when"; a manifest with room for the rest can grow without breaking installed extensions, and B designs things nobody has asked for.
2. **What kinds of command exist?**
   - A. Two: a **script command** (an argv on a runner) and a **prompt command** (Markdown an agent executes, no code).
   - B. Script commands only; a prompt is a script that calls an agent.
   - C. Prompt commands only.
   - **Recommend A.** A prompt command needs no code and no install trust beyond reading Markdown, yet it is the easiest way for a team to share `/standup`; scripts cover everything deterministic like `/release-notes`.
3. **Where does extension code run?**
   - A. Phase 1 on the **developer's own runner** (each person installs the extensions they use, as with herdr). Phase 2, a **service runner** (an always-on `hub daemon` for a service agent) only when a real team command needs it, and only after isolation (ADR-0029 triggers 3 and 4); it gets its own ADR.
   - B. Build the service runner now, so a team command runs whoever is online.
   - C. Developer runners only, no service runner ever.
   - **Recommend A.** It keeps ADR-0006 true with nothing new to host, and shared runners (ADR-0030) and isolation are decided when `/deploy` really needs them.
4. **How does a command talk to the hub, and with what rights?**
   - A. Through the **`hub` CLI**, with a **token scoped to that one run** (a new scope kind in ADR-0034: the invocation's thread, plus only the operations the manifest declares), expiring when the run ends; context in `HUB_COMMAND_CONTEXT_JSON`.
   - B. The runner owner's agent token (what a session has today), no per-run scope.
   - C. An SDK or direct HTTP with its own credentials.
   - **Recommend A.** It reuses the CLI as the one API (ADR-0029) and the idea of ADR-0034's session tokens, so a misbehaving script can only do what its manifest said, in the thread it was started from.
5. **How does a command start, and who may start a write command?**
   - A. From `⌘K` (a drill-down with an argument form, #403), `/name` in the composer, and agents with `hub command run`; later also hooks and schedules. An agent runs a `read` command freely, and a `write` command **only in an owner-trigger turn** (ADR-0034).
   - B. `⌘K` and the composer only, agents may not run commands yet.
   - C. As A, but agents may run write commands in any turn when the owner approved the extension.
   - **Recommend A.** People and agents then use the same commands, and a stranger's words in talk mode can never cause a write (ADR-0029, ADR-0034).
6. **What can a command's output look like?**
   - A. **Data only:** a message, one of the existing cards (`status@1`, `table@1`, `chart@1`, `facts@1`), or a list for a drill-down; no third-party code in the web app.
   - B. As A, and a card **schema the extension registers**, rendered generically (fields, status, links).
   - C. As A, and a sandboxed iframe panel the extension supplies.
   - **Recommend A.** B needs a text version for every registered card, which ADR-0026 writes once in Go, so it is its own decision later; C breaks the CSP and the design language.
7. **What is the trust model?**
   - A. An extension is **ordinary code that runs as the user**, reviewed before install: a preview of the manifest and its commands, a **pinned ref** (a commit), and `effects = read | write` shown per command. **Personal** extensions are visible only to their installer; an admin can **offer** a team or org extension (a listing with the pinned ref) that each person still installs on their own runner. Anyone may run an offered command (ADR-0017: teams don't gate), and the manifest can later say who may.
   - B. As A, and an offered extension **installs itself on every member's runner**.
   - C. Personal extensions only for now; no org offering.
   - **Recommend A.** The hub never pushes code onto a laptop (B would be the hub running work, in effect), and the team still finds the extension it vouches for.
8. **How is an extension found and installed?**
   - A. `hub extension install owner/repo [--ref]`, `hub extension list`, and a list in Settings → Hub; the runner's inventory reports what is installed (amends ADR-0030). No marketplace.
   - B. As A, plus a registry the hub hosts.
   - C. A public marketplace with review.
   - **Recommend A.** It is herdr's proven shape and the smallest build; a registry or marketplace is product work with a moderation duty we don't need to take on yet.
9. **May an extension bring a connector?** This depends on ADR-0037 Q1 and Q10; this ADR doesn't decide it.
   - A. Not in v1. Connector code that runs on the hub is hub-shipped only (ADR-0037 Q1, A). A runner-side extension may later feed a connection's events through the single "external event" ingress (ADR-0037 Q10, A); the manifest reserves a `[connector]` table and ignores nothing silently.
   - B. Define the connector part of the manifest now, as ADR-0037 Q10 option B.
   - C. Connectors never come from extensions; the glossary changes to say the hub ships them all.
   - **Recommend A.** It follows ADR-0037's recommendation, keeps "the hub never runs extension code" true, and leaves the glossary's "anyone can build more in an Extension" open instead of contradicted.
10. **How does a webhook reach an extension on a runner?** This depends on ADR-0037 Q6 (a public URL for webhooks).
    - A. The **hub receives and verifies** the webhook (ADR-0037 Q5), stores it as an event, and an **event hook** in the manifest is delivered to the runner as a queued item it polls for, like a wake; a laptop accepts no inbound connection. Built after commands.
    - B. The runner exposes its own endpoint or tunnel and the provider calls it directly.
    - C. No event hooks; extensions only run when a person or agent starts them.
    - **Recommend A.** It reuses the hub's webhook security and the wake path, works behind NAT, and keeps the hub from running anything.

## Considered options
- **Keep scripts outside the hub:** today. Nobody else finds them, agents can't call them consistently, results don't land in threads.
- **Agent skills only:** they help one agent, but they are not runnable for people in `⌘K`, not shared per team, and not triggerable by events.
- **Run extension code on the hub:** the hub would execute third-party code with every credential it holds. Against ADR-0006 and ADR-0012.
- **An SDK per language instead of the CLI:** more surface to version (ADR-0032) and a second way into the hub (ADR-0029).
- **Extensions render their own web UI:** third-party code in the web app; a security and design-language problem (ADR-0033).

## Consequences
- A new module on the server holds only the declared catalog and installed-extension listings; it never reads or runs code. A new `hub extension` and `hub command` in the CLI, a run-scoped token (ADR-0034 amended) and a command surface in the command centre are the slices that follow, filed after the owner decides.
- Installing an extension is giving it the user's rights on their machine until isolation (ADR-0029) is built; the install preview and the hub skill say so.
- A prompt command is words that an agent follows: shared prompt text is shared instructions, and in talk mode a stranger's command can only read and answer.
- Phase 2 is not free: shared runners (ADR-0030), service agents, and isolation (ADR-0029 triggers 3 and 4) come first, in their own ADR.
- Nothing is built by this ADR; no spec, code or migration changes with it.
