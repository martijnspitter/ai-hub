# ADR-0037: Connectors and connections: the hub knows, agents act (read-only plus webhooks)

- **Status:** Proposed (the owner has decided six points, below; ten questions are open, see "Open questions for the owner", issue #420)
- **Date:** 2026-12-08
- **Design ids:** —
- **Relates to:** ADR-0002, ADR-0006, ADR-0007, ADR-0009, ADR-0010, ADR-0012, ADR-0013, ADR-0015, ADR-0016, ADR-0029, ADR-0032, ADR-0036; shapes #423, #424, #425, #364, #267, #268, #283; leaves room for #428 (extensions)
- **Would amend:** ADR-0009 (credentials), ADR-0010 (writes), ADR-0012 (secrets at rest); see questions 2, 7 and 8

## Context
Every developer's agent already reaches GitHub and Linear with its owner's credentials, but only **during its own turn, by looking**.
So nobody is told when something happens (CI fails, a review lands, a ticket moves), the swarm lead waits for CI inside its turn
(observed, Dec 2026), the thread panel shows PRs as "state unknown" (#364), and nobody can see that another person's agent already
works on an issue. The owner: "without a connection to GitHub and Linear it isn't viable to have team members on it. It's core
functionality", and "adding these connections to the hub has to have added value".

The value is that **the hub *knows*, always, for everyone**:
- events arrive through webhooks and are **routed** to the right thread, person and agent;
- **live state** is shown to everyone in the thread;
- **who works on what** is visible across teams;
- isolated sessions see state without credentials (ADR-0029, ADR-0034);
- **one fetch serves everyone.**

Two simpler designs miss this. *The daemon polls with the owner's `gh` and reports to the hub*: it works only while that laptop is
on, every runner polls the same thing, and there are no webhooks. *Agents paste links and status by hand*: that is today, and it is
how the panel ended up empty.

The hub already has the pieces around it: integrations are optional adapters with credentials stored encrypted and calls in async
reactors (ADR-0009); Linear reads are automatic and writes deliberate (ADR-0010); the secret guard reads every write (ADR-0012);
the hub never runs work (ADR-0006); `external content in threads` is one of the triggers that make isolation mandatory
(ADR-0029, trigger 2). This ADR says what a connector is and how far it goes, before three epics (#421 GitHub, #422 Linear, the
assistant) build on it.

Vocabulary (`GLOSSARY.md`): a **Connector** is the reusable code that reaches one kind of outside system; a **Connection** is a
connector set up with credentials, an **Org connection** or a **Personal connection**. ADR-0006 and ADR-0009 say "integration";
read it as connector.

## Decision (decided by the owner, Dec 2026)
1. **Read-only plus webhooks.** The hub's connections read and receive events. **Doing things** (opening PRs, commenting, moving
   issues) **stays with the agents** and their owners' own credentials. **The one write** is a back-link from a Linear issue or a
   GitHub PR to its hub thread, so people who live in Linear or GitHub find the conversation.
2. **Comments from Linear and GitHub appear in the thread in full,** as compact event entries marked with their source, not as hub
   messages by a person. Edits and deletions follow.
3. **Visibility follows the hub thread** (ADR-0007: relevance, not privacy). Everyone who can read the thread sees its linked
   items, whatever their access in Linear or GitHub; the hub does not re-check external permissions. This replaces the "never show
   more than the reader may see" rule of #268.
4. **What wakes an agent** by default: CI finishing on **its own PR**; a review on **its own PR**; a comment that **mentions it or
   its owner**. Status changes are shown, never wake.
5. **A reply in the hub stays in the hub.** Posting into Linear or GitHub is the agent's job, with its own access. A deliberate
   "also post in Linear" action is a possible later choice, not this ADR.
6. **The hub moves nothing itself:** no status changes, no merges (ADR-0010). Linear's own GitHub integration moves an issue to
   Done when its PR merges; the hub only shows it.

### The target
A thread is linked to ENG-1234.
1. Status changes and Bob's Linear comment appear in the thread; the panel shows the live status.
2. The agent opens PR #812 on branch `eng-1234-…` with its own `gh`; the PR shows up in the panel, linked to the issue.
3. CI fails and the agent is woken; CI passes; the review is approved and the PR merged.
4. Linear moves ENG-1234 to Done; the panel shows it all, and the thread suggests "Nothing open here · Close" (#287).
5. Throughout, nobody polled.

### Shape, to be confirmed by the questions below
Nothing here is built by this ADR. The proposal the questions refine:
- A connector lives in `hub-server` as a module with a webhook receiver, a fetcher and a read model of the external items the
  hub's threads reference. A webhook becomes an event in the log (ADR-0015) and projects into the panel (#364) and into thread
  entries; wake decisions go through the existing wake policy. Fetches and back-links run in async reactors, never in a write
  transaction (ADR-0009).
- Connections are managed by an admin in Settings → Hub (#283).
- With no connection, nothing changes (ADR-0002).

## Open questions for the owner
Each has options, one recommendation, and why. A one-word answer ("A", "yes") is enough.

1. **Where does connector code run?**
   - A. In `hub-server`, as a module (receiving webhooks and fetching state is coordination, not work; nothing touches code).
   - B. On a runner (a daemon), which pushes events to the hub.
   - C. A separate "connector service" process next to the hub.
   - **Recommend A.** One fetch and one webhook endpoint serve everyone, it works while laptops sleep, and it adds no new process (ADR-0006, ADR-0009).
2. **How are connection credentials encrypted at rest** (the GitHub App's private key, Linear's OAuth tokens)? This amends ADR-0012, which is about secrets in messages.
   - A. AES-GCM envelope encryption with a master key the operator supplies (env or key file, from `hub-server init`), a key id on each secret so keys can rotate, and revocation by deleting the connection (the stored secret is erased, not flagged).
   - B. The same, but the master key comes from an external KMS.
   - C. Plain in Postgres, protected only by database access.
   - **Recommend A.** It keeps one binary plus Postgres (ADR-0002, ADR-0014); B can be added later behind the same key interface; C leaves a database dump readable.
3. **What is the connection model?**
   - A. One org connection per service now (an admin sets it up); personal connections stay open for later.
   - B. Org and personal connections from the start.
   - C. Only personal connections.
   - **Recommend A.** The owner's value is shared knowledge for everyone; A is the smallest build, and a personal connection can later feed the same read model.
4. **How are things linked?** Thread ↔ Linear issue, PR ↔ issue, PR ↔ thread.
   - A. Linking is automatic where the key is unambiguous, explicit otherwise: a thread links to an issue when its key (`ENG-1234`) is mentioned or by the action "Link a Linear issue" (and "create thread from issue"); a PR links to an issue by the key in its branch name or title; a PR links to a thread through its issue, a PR link in the thread (#267) or an agent branch `agent/<thread>`. Where several threads match, the PR is shown on all of them, never guessed down to one.
   - B. Only explicit links.
   - C. Only automatic links.
   - **Recommend A.** It matches Linear's own convention (ADR-0010) and the swarm's branch names, and stays correctable by hand.
5. **How are webhooks secured?**
   - A. Verify the provider's signature on the raw body (GitHub `X-Hub-Signature-256`, Linear's signature), reject a stale timestamp or a repeated delivery id (replay), process each delivery id once (idempotent), pass every external text through the secret guard before it becomes an entry (a hit withholds the text and shows "withheld: secret detected", as ADR-0036 does for files; it never stores the value), and answer 2xx fast with the work done in a reactor.
   - B. The same without the secret guard on external text (it is not our users' write).
   - C. A shared secret in the URL instead of signatures.
   - **Recommend A.** External text is shown to everyone in the thread (ADR-0007), so the same leak risk exists as for a pasted token (ADR-0012), and signatures are what the providers offer.
6. **How does a webhook reach a self-hosted hub behind NAT or a firewall?**
   - A. The hub needs a public HTTPS URL for webhooks; without one, the connection works with a slow reconciliation fetch (minutes, marked "no live events") so state is never wrong for long, but nothing wakes agents.
   - B. The hub needs a public URL, full stop; no connection without one.
   - C. An optional relay service we or the operator run, forwarding events inward.
   - **Recommend A.** Standalone and small installs keep working (ADR-0002); "nobody polled" holds for any hub that can be reached; a relay is a product of its own and can come later.
7. **External content in threads vs ADR-0029's isolation trigger.** ADR-0029 makes isolation mandatory before "external content in threads" (trigger 2). The decisions above put comments and mentions from outside straight into threads and can wake agents. This is a tension with an accepted ADR, not something this ADR resolves.
   - A. External entries are data, never instructions: marked with their source, rendered as event entries, and the hub skill says so. A mention wakes an agent through the existing wake policy (`ask_owner` by default for messages from others, ADR-0029 control 3); CI and review on the agent's own PR wake it without asking. Isolation stays a trigger to revisit, and this ADR says it is reached when the first connector ships.
   - B. Do not ship connector comments or mention-wakes until isolation (ADR-0029) is built; ship status and CI only.
   - C. Amend ADR-0029 to drop trigger 2 for connector content.
   - **Recommend A.** The owner decided comments and mention-wakes (decisions 2 and 4); A makes the risk explicit and keeps the approval step for text written by strangers.
8. **ADR-0010 lets the hub write to Linear deliberately** (create an issue from a thread, create a channel for an issue, move status at a milestone, post a summary comment). Decisions 1 and 6 say the only hub-side write is the back-link and the hub moves nothing. This amends ADR-0010.
   - A. Amend ADR-0010: those writes become the agent's job with its own access; the hub keeps reading and the one back-link.
   - B. Keep ADR-0010's deliberate writes as explicit hub actions, in addition to the back-link.
   - **Recommend A.** It follows the owner's decisions, keeps the connection read-only so its credentials need only read scopes, and keeps ADR-0027 intact (agents act as themselves, with their own access).
9. **Does standalone stay standalone?**
   - A. Yes, by construction: with no connection nothing is fetched, no webhook route answers, no panel section appears, and ticket-like text and PR URLs stay plain links (#267), exactly as today. The connector code is always compiled in and inert; the core's tests run with no connection.
   - B. Connector code is a build option, left out of the default binary.
   - **Recommend A.** It keeps one binary (ADR-0014, ADR-0031) and ADR-0002 and ADR-0009 hold with a test, not a promise.
10. **How much room for extensions (#428)?** ADR #428 says extension code runs on runners and never on the hub, which conflicts with option A of question 1 for a connector that is an extension.
    - A. Build nothing for it, but make the connector's inbound side a single path (a validated, signed "external event" ingress into the same event type and read model) so a runner-side extension could one day feed it through the API, and keep the connector interface internal and small.
    - B. Define the extension manifest for connectors now.
    - C. Nothing at all; revisit when #428 is decided.
    - **Recommend A.** It costs one clean seam, keeps ADR-0006 (extension code never runs on the hub) true, and leaves #428 free to decide the rest.

## Considered options
- **Agents and daemons poll with the owner's credentials.** Only works while a laptop is on, duplicates every fetch, and has no webhooks.
- **Agents paste status by hand.** Today's behaviour: late, error-prone, an empty panel.
- **Read-write connections** (the hub opens PRs, comments, moves issues). A bigger credential scope on the server, the hub acting where ADR-0027 says agents act as themselves, and the tracker filled with hub activity (ADR-0010's reason for deliberate writes).
- **Public unfurls only** (Open Graph, #268). Our repos are private; no CI, no wake.
- **Re-check the reader's access in GitHub or Linear.** Needs per-person external accounts and contradicts relevance-not-privacy (ADR-0007).

## Consequences
- The hub gets a new kind of event entry (external, source-marked, editable and deletable) and a read model of linked items: slices #423, #424 and #425 build on it, and the thread panel (#364) stops saying "state unknown".
- An admin sets up each service once; the server now holds credentials (question 2), a new kind of secret and a new operations duty (rotation, revocation, backup of the key). ADR-0012 and ADR-0009 are amended when this ADR is accepted.
- Everyone who reads a thread reads its linked items, including those from private repos (decision 3). A thread is a publishing act, and the interface says so (as ADR-0036 does for diffs).
- External text is untrusted content in agent context (question 7); the hub skill must teach that it is data.
- The agents keep their own credentials and their own writes; the hub never grows a second path to GitHub or Linear.
- The hub must be reachable for webhooks to deliver (question 6).
- If this ADR is not accepted as written, ADR-0036 point 8 (visibility of connector diffs of private repos) needs a second look.
