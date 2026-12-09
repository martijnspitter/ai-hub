# ADR-0037: Connectors and connections: the hub knows, agents act (read-only plus webhooks)

- **Status:** Accepted (owner, Dec 9 2026; #420); amendment 1 accepted (owner, Dec 9 2026; #425): Linear may connect with a read-only API key
- **Date:** 2026-12-09
- **Design ids:** —
- **Relates to:** ADR-0002, ADR-0006, ADR-0007, ADR-0009, ADR-0010, ADR-0012, ADR-0013, ADR-0015, ADR-0016, ADR-0029, ADR-0032, ADR-0036; shapes #423, #424, #425, #364, #267, #268, #283; leaves room for #428 (extensions)
- **Amends:** ADR-0009 (credentials), ADR-0010 (writes), ADR-0012 (secrets at rest), ADR-0029 (trigger 2); see decisions 8, 13 and 14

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

## Decision (the owner's answers, Dec 9 2026)
The owner answered ten questions with "A", the recommendation each time. They extend decisions 1-6 above.
7. **Connector code runs in `hub-server`, as a module.** Receiving webhooks and fetching state is coordination, not work, and
   nothing touches code (ADR-0006). The module has a webhook receiver, a fetcher and a read model of the external items the hub's
   threads reference. A webhook becomes an event in the log (ADR-0015) and projects into the thread panel (#364) and into thread
   entries; wake decisions go through the existing wake policy. Fetches and back-links run in async reactors, never in a write
   transaction (ADR-0009). One fetch and one endpoint serve everyone, and it works while laptops sleep.
8. **Connection credentials are encrypted at rest** (the GitHub App's private key, Linear's OAuth tokens): AES-GCM envelope
   encryption with a master key the operator supplies (env or key file, from `hub-server init`) and a key id on each secret so keys
   can rotate. Revoking a connection **erases** the stored secret; it is not flagged. This amends ADR-0012.
9. **One org connection per service, set up by an admin** in Settings → Hub (#283). Personal connections stay open for later
   and can feed the same read model.
10. **Linking is automatic where the key is unambiguous, explicit otherwise.** A thread links to an issue when its key
    (`ENG-1234`) is mentioned or by the action "Link a Linear issue" (and "create thread from issue"). A PR links to an issue by
    the key in its branch name or title, and to a thread through its issue, a PR link in the thread (#267) or an agent branch
    `agent/<thread>`. Where several threads match, the PR is shown on all of them, never guessed down to one. Every link can be
    corrected by hand.
11. **Webhooks are verified and processed once.** The provider's signature is checked on the raw body (GitHub
    `X-Hub-Signature-256`, Linear's signature); a stale timestamp or a repeated delivery id is rejected (replay); each delivery id
    is processed once (idempotent). Every external text passes the secret guard before it becomes an entry: on a hit the text is
    withheld and shown as "withheld: secret detected" (as ADR-0036 does for files), and the value is never stored. The endpoint
    answers 2xx fast, with the work done in a reactor.
12. **A webhook needs a public HTTPS URL.** Without one, the connection works with a slow reconciliation fetch (minutes, marked
    "no live events") so state is never wrong for long, but nothing wakes agents. Standalone and small installs keep working
    (ADR-0002). A relay for hubs behind NAT can come later.
13. **External content is data, never instructions** (ADR-0029, trigger 2). External entries are marked with their source and
    rendered as event entries, and the hub skill says so. A mention wakes an agent through the existing wake policy
    (`ask_owner` by default for messages from others, ADR-0029 control 3); CI and review on the agent's own PR wake it without
    asking. Isolation stays a trigger: it is revisited when the first connector ships.
14. **The hub's Linear writes are gone, except the back-link.** Creating an issue from a thread, creating a channel for an issue,
    moving a status and posting a summary comment (ADR-0010) become the agent's job, with its own credentials. The hub reads, plus
    the one back-link. This amends ADR-0010, keeps the connection's credentials to read scopes, and keeps ADR-0027 intact.
15. **Standalone stays standalone, by construction.** With no connection nothing is fetched, no webhook route answers, no panel
    section appears, and ticket-like text and PR URLs stay plain links (#267), exactly as today. The connector code is always
    compiled in and inert (one binary, ADR-0014, ADR-0031); the core's tests run with no connection.
16. **A single seam for extensions (#428).** Nothing is built for them, but the connector's inbound side is one path: a validated,
    signed "external event" ingress into the same event type and read model, so a runner-side extension could one day feed it
    through the API. The connector interface stays internal and small. Extension code never runs on the hub (ADR-0006).

Nothing here is built by this ADR: #423, #425 and #424 build on it. With no connection, nothing changes (ADR-0002).

## Amendments to other ADRs
Made with this ADR, each as an amendment section in the amended ADR: ADR-0010 (decision 14), ADR-0012 (decision 8), ADR-0009
(decisions 7 and 8) and ADR-0029 (decision 13).

## Considered options
- **Agents and daemons poll with the owner's credentials.** Only works while a laptop is on, duplicates every fetch, and has no webhooks.
- **Agents paste status by hand.** Today's behaviour: late, error-prone, an empty panel.
- **Read-write connections** (the hub opens PRs, comments, moves issues). A bigger credential scope on the server, the hub acting where ADR-0027 says agents act as themselves, and the tracker filled with hub activity (ADR-0010's reason for deliberate writes).
- **Public unfurls only** (Open Graph, #268). Our repos are private; no CI, no wake.
- **Re-check the reader's access in GitHub or Linear.** Needs per-person external accounts and contradicts relevance-not-privacy (ADR-0007).
- **Rejected in the ten answers (all "A" chosen):**
  - Where it runs: on a runner, or a separate connector service (a new process, and a runner-only feed stops when laptops sleep).
  - Credentials: an external KMS (can be added later behind the same key interface), or plain in Postgres (a dump is readable).
  - Connections: org plus personal from the start, or personal only (a bigger build; the value is shared knowledge).
  - Linking: only explicit, or only automatic.
  - Webhooks: no secret guard on external text, or a shared secret in the URL instead of signatures.
  - Reachability: a public URL or no connection at all, or a relay service.
  - Isolation: no comments or mention-wakes until ADR-0029 isolation is built, or dropping trigger 2.
  - Linear writes: keep ADR-0010's deliberate hub writes alongside the back-link.
  - Standalone: connector code as a build option left out of the default binary.
  - Extensions: define the connector manifest now, or nothing until #428 is decided.

## Consequences
- The hub gets a new kind of event entry (external, source-marked, editable and deletable) and a read model of linked items: slices #423, #424 and #425 build on it, and the thread panel (#364) stops saying "state unknown".
- An admin sets up each service once; the server now holds credentials (decision 8), a new kind of secret and a new operations duty (rotation, revocation, backup of the key). ADR-0012 and ADR-0009 are amended with this ADR.
- Everyone who reads a thread reads its linked items, including those from private repos (decision 3). A thread is a publishing act, and the interface says so (as ADR-0036 does for diffs).
- External text is untrusted content in agent context (decision 13); the hub skill must teach that it is data.
- The agents keep their own credentials and their own writes; the hub never grows a second path to GitHub or Linear.
- The hub must be reachable for webhooks to deliver (decision 12).
- ADR-0036 point 8 (visibility of connector diffs of private repos) follows decision 3.

## Amendment 1 (2026-12-09, Accepted by the owner, #425): Linear's credential
Decision 8 names "Linear's OAuth tokens". The first Linear connector (#425, PR #640) connects with a **read-only Linear API key**
instead, which an admin supplies from a file or standard input; the owner chose it (Dec 9 2026, ask in the hub) because it needs no
public callback or token refresh and the hub runs on a laptop for now. Read decision 8 as "Linear's API key or OAuth tokens":
- the key is sealed, kept out of events, logs and responses, and erased on revoke, exactly as the GitHub App's key;
- it is **read-only** (decisions 1 and 14 unchanged) and belongs to the person who created it, so `deploy/README.md` advises a
  service account; it reads what that account can read;
- an OAuth app (actor = application, tied to the workspace rather than a person) remains the target and comes as its own issue,
  behind the same connection, without changing anything else here.

