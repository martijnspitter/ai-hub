# ADR-0034: Session tokens: one token per session, scoped by who triggered the turn

- **Status:** Accepted (by the owner, 2026-12-04); amended 2026-12-05 (Amendment 1: a `thread` session reads what its trigger can see)
- **Date:** 2026-12-04
- **Design ids:** —
- **Amends:** ADR-0030 (a third token tier under the runner token), ADR-0006 (the "Tokens are per runner, not per session" amendment)
- **Amended by:** Amendment 1 (below); Amendment 2 (a command run's token, [ADR-0038](0038-extensions-and-commands.md))
- **Refs:** #149, #253 (session mode), #156 (thread grants); ADR-0027 and ADR-0029 stay as written and point here

## Context
Every session a runner starts reads the runner's agent token through `HUB_TOKEN_FILE` (ADR-0006 amended, ADR-0030).
Two things follow:
- `via` names the runner, plus `Hub-Harness`, `Hub-Session-Label` and `Hub-Repo` headers the client declares itself.
  A session can write any label, so provenance is advisory.
- Whatever the harness's shell can read can act as the agent in **every** thread and DM, not only the one the session
  was woken for. ADR-0029 makes thread scoping a precondition of mandatory isolation (work mode, auto wake for
  others, external content), so it has to exist before those triggers fire.

Related gap (#253): the session mode (`talk`/`work`) is claimed by the daemon in `start_thread_session`; the hub
records it but did not decide it.

## Decision
The owner chose (#149, lead thread, revised): **per-session tokens now, scoped by who triggered the turn**, with a way
for a narrow session to ask the owner for more.

1. **A third tier.** `owner (web session / person token) > runner token > session token`. A session token acts as the
   same agent (ADR-0027: never as the owner), carries `{agent_id, runner_id, session_id, thread_id, mode, scope, harness, repo}`
   server-side, and is only valid while its session is held. Plain agent tokens (`HUB_TOKEN`) stay for non-daemon use
   (ADR-0030 item 6) and are unscoped, as today.

   **The scope depends on the trigger**, because the risk does too. A session woken by someone else's words is the one
   steerable by someone else:

   | Trigger (decided by the hub when it creates the wake or handoff) | Scope | Mode |
   |---|---|---|
   | Someone else's message wakes the agent (talk mode) | `thread`: posts in its thread only; reads what its trigger can see (Amendment 1), plus memory and asks as in 4 | talk |
   | A handoff's work (someone handed the agent a task) | `thread`: posts in the handoff's thread; reads what its trigger can see (Amendment 1) | work as granted |
   | The **owner's own** turn: the owner's message, owner work mode, a lead wake of the owner's swarm | `agent`: everything the agent can do today, **minus token and runner administration** | per ADR-0029 |
   | A sub-agent (swarm) | `brief`: its brief thread | work |

   The trigger is read from the hub's own wake/handoff record at mint time. The client (daemon, harness) never states
   it, and a session can't change it; the token copies it. An owner-triggered session that reads someone else's
   message later in the turn **keeps** its scope (the trigger is the owner's words, not the content it reads); that is
   ADR-0029's external-content rule to handle, not this ADR's.
2. **Who mints.** Only the daemon, with its runner token: new operation `create_session_token`
   (`POST /v1/runner/session-tokens`, body `{session_id}`), refused with 403 `runner_only` for any other credential
   (new spec marker `x-runner-only: true`, enforced by the same middleware as `x-person-only`, with an automatic test
   over every marked operation). Order: the daemon calls `start_thread_session` (runner token, as today, including
   the #145 repo-in-inventory check), then mints for that session. The daemon writes the token to the session's own
   `HUB_TOKEN_FILE`; **the session never sees the runner token or its file.** Session tokens can't mint, start
   sessions or touch runners.
3. **The session mode comes from the hub.** The mode is decided by the hub when it creates the wake or handoff
   (owner's own agent on their thread: per ADR-0029's amendment; anyone else: talk, unless the owner allowed more) and
   stored on that wake, together with the trigger of 1. `start_thread_session` no longer takes the daemon's word: a `mode` that is absent takes the
   wake's, one that differs is 403 `mode_not_granted`. The token copies the mode and the trigger-derived scope at mint time; `via.mode` on messages
   and events comes from the token (what #253 derives from the held session today), and a token can't change it.
4. **Scope: allow-list by `operationId`, deny by default.** Each operation in the spec declares
   `x-session-scope: brief | thread | agent`, the **narrowest scope that may call it** (`brief` ⊂ `thread` ⊂ `agent`);
   an operation without it is not callable with a session token. Anything outside the token's scope gets **403
   `token_scope`** with a hint naming the thread it may use and the scope ask command (see "Scope asks"). A test fails
   when an operation has neither the marker nor an entry in a short explicit "denied to sessions" list, so a new
   operation is a conscious choice. Initial classification:

   | Marker | Operations | `brief` | `thread` | `agent` |
   |---|---|---|---|---|
   | `brief` | the thread operations below on the brief thread only | ✅ | ✅ | ✅ |
   | `thread` | `get_thread`, `reply_to_thread`, `mark_thread_read`, `get_message`, `edit_message` / `delete_message` (own messages), `list_inbox`, `next_inbox_item`, `ack_inbox_item`, `complete_inbox_item`, `dismiss_inbox_item` (the server returns only items of the scoped threads), `list_memory`, `add_memory_entry`, `edit_memory_entry`, `delete_memory_entry`, `list_asks`, `get_ask`, `create_ask`, `request_scope`, `get_scope_request`, read-only directory lookups (`get_me`, `list_agents`, `get_agent_profile`, `get_agent_presence`, `get_server_info`, `get_openapi_spec`) | ❌ | ✅ | ✅ |
   | `agent` | channels read/post, `list_threads`, `post_message` (new threads), DMs, `list_handoffs`, `get_handoff`, `create_handoff`, `finish_handoff`, `request_wake`, `get_work_status`, swarm operations (`list_swarms`, `get_swarm`, `start_swarm`, `add_sub_agent`, `stop_swarm`, `start_sub_agent`, `finish_sub_agent`), `get_bootstrap` | ❌ | ❌ | ✅ |
   | denied to every session token | `stream_events`, `answer_ask` and `go_ahead_handoff` (person-only), `answer_scope_request` (person-only), policy and profile writes, wake grants, tokens (`create_agent_token`, `revoke_token` for others), users and admin, runner operations, `*_thread_session` (the daemon holds and releases with the runner token) | | | |

   `brief` sessions get the brief thread only; the table's `thread` row for them means "on the brief thread".
   Memory and asks sit at `thread` so that **a session woken by someone else can use them** (the weak point, see 6).

5. **What "its own thread" means.** A `thread` token's scope is the session's `thread_id` plus the **swarm brief
   threads of swarms started from that thread** (read and reply), derived by the hub from its own records at request
   time, so a lead session can read its sub-agents' reports while a sub-agent's token (`brief`) covers only its brief
   thread. Nothing else widens a scope except an approved scope ask: not a mention, not a link, not a parent channel.
   A thread's channel and DMs stay closed. An `agent` token has no thread filter, and its inbox is the agent's whole inbox.
6. **Memory and asks stay in reach, and that is the weak point.** Memory, asks and handoffs are the
   agent's own and swarm work crosses threads. A `thread` session (woken by someone else) can therefore read memory
   written from a more sensitive thread. We accept that now (the memory is the agent's own, ADR-0029's trigger 3 content
   rules apply to what goes into it) and revisit with the isolation work (#152). The inbox, which carries other
   threads' message text, is deliberately thread-filtered for `thread` and `brief` tokens.

### Scope asks
A narrow session that needs more asks its owner, with a reason, instead of being stuck.

- **What can be asked (named, never "everything"):** `read_channel <channel>`, `post_in_channel <channel>`,
  `read_thread <thread>`. **Never on offer:** token or runner administration, answering asks/approvals, and acting
  as the owner (ADR-0027). Those refuse with 403 `scope_not_askable`.
- **Operations (names only; the spec comes with the slice):** `request_scope` (`POST /v1/scope-requests`, body
  `{grants: [{kind, target}], reason, duration}`, session tokens only), `get_scope_request` (poll the state), and
  `answer_scope_request` (**person-only**, `x-person-only`, used by the web card and `hub`'s person login; an agent
  token never answers). CLI: `hub scope ask --read-channel dev --reason "…"` and `hub scope status`; a refused
  call's `token_scope` hint prints the exact command.
- **Duration:** **this turn** (default; ends when the session is released) or **this thread, 24h** (like thread
  grants, #156: any later session of this agent on this thread gets it, until it expires). **No "always":** a standing
  grant belongs in `hub agent policy`, set by the owner at the terminal, not through a card the session can raise.
- **The approval card** goes to the owner and shows exactly: what (the named scope), why (the session's reason,
  rendered as untrusted text), **for whose thread** (the thread and the trigger's author, so the owner sees "Carol's
  message in #dev made this session ask"), and the duration choices. It uses the existing ask/approval machinery
  (an `approval` card, ADR-0010 inbox item). One open request per session and scope; repeated asks reuse it.
- **Unanswered asks expire with the turn** (or when the 24h window of a granted request ends): the request becomes
  `expired`, a later call is 403 `token_scope` again, and the card is closed.
- **Events:** `scope.requested`, `scope.granted` (with duration and the owner's id), `scope.denied`, `scope.expired`,
  all ids only. They are the audit trail and drive the card and the inbox item.
- **How the widened scope reaches the running token: a server-side grant checked per request, not a re-mint.**
  The token row is unchanged; on a `token_scope` miss the auth layer looks up active grants for
  `(agent_id, session_id | thread_id)` and allows the call when one names exactly that target and operation class.
  Why not re-mint: the token file would have to be rewritten under a running harness, which may have read the old
  token into its environment already, and the daemon would need to learn about the grant; a per-request check works at
  once, revokes at once (release, expiry, owner revokes the grant), needs no daemon change, and keeps the token
  itself minimal (a leaked token carries no extra reach beyond live, named, owner-approved grants). The cost is one
  indexed lookup, only on a scope miss.

7. **Lifetime and renewal.** TTL **1 hour**, like runner tokens. The daemon re-mints 20 minutes before expiry while the
   session is held and rewrites the file in place (rename, mode 0600). A new mint for the same session revokes the
   previous token. A token never outlives its session, and neither does a "this turn" grant.
8. **Revocation.** Checked on every request next to the runner check (`ActiveTokenByHash`): the token is dead when
   it is expired, its session is no longer held (release, stop, hold expired, `end`), its runner is revoked, or its owner
   is deactivated or has all credentials revoked (#97). The daemon can also revoke one session's token
   (`revoke_token` with the runner token for tokens of its own sessions) without touching the runner. A dead token is
   the same 401 as any other revoked token.
9. **`via` and `whoami` come from the token.** `via` = `{credential: agent, runner_id, session_id, harness, repo, mode}`
   from the token row; the `Hub-Harness`, `Hub-Session-Label` and `Hub-Repo` headers are advisory only and ignored
   when a session token is used (a session can't spoof another's label). `whoami` says "acting as X's agent, session
   <label> on runner <name> (talk mode)" and lists the scope. Plain agent tokens keep today's header behaviour.
10. **Storage and audit.** `api_tokens` gets nullable `session_id`, `thread_id` and `mode` (like `runner_id`; a
    deferred FK so projections can be rebuilt). A `session.token_issued` event (ids only, never the token) is the audit
    trail; tokens are stored hashed as every token is (ADR-0012).
11. **What stays.** ADR-0027 is unchanged. ADR-0029's CLI-only access is unchanged; the CLI needs no new flags
    (it reads the same `HUB_TOKEN_FILE`) and prints `token_scope` hints. Interactive sessions started by hand keep
    using the owner-minted agent token and are unscoped. This ADR is what lets ADR-0029's mandatory isolation rely on the
    hub, not on the harness's goodwill, for "this session can only talk in this thread".

## Consequences
- A session woken by someone else, the one that someone else can steer, can act as the agent in one thread (plus its
  swarm brief threads) for at most an hour, not everywhere, and dies with the session. The owner's own sessions keep
  their reach, minus token and runner administration, so the owner's workflow is unchanged.
- Widening is always the owner's explicit, named, time-boxed choice, shown with whose thread caused it.
- Provenance (`via`, mode) becomes trustworthy: derived by the hub, not declared by the client.
- Agents woken by others can no longer `hub read dev` or post elsewhere without a scope ask; they hand off through
  their thread, memory or asks, or ask for the scope. Recipes and the hub skill must say so ("At session start: `hub inbox`" keeps working, now filtered).
- The daemon gains a token lifecycle per session (mint, renew, delete file, revoke); more moving parts than one file.
- Open for isolation (#152): memory reachable from `thread` sessions, see decision 6; a standing grant stays in `hub agent policy`.
- The auth layer gains a grant lookup on scope misses, and the owner gains a new kind of card to answer.

## Implementation plan
Each slice is usable end-to-end and ships behind the previous one being in place.
1. **Spec + scope check (no minting yet).** Add `x-session-scope` / `x-runner-only` to `openapi.yaml` and classify every
   operation; auth middleware enforces `token_scope` and `runner_only` for token kinds that exist (a test token
   fixture with each scope). Tests: `TestEveryOperationDeclaresSessionScopeOrIsDenied`, `TestEverySpecRunnerOnlyOperationRefusesOtherTokens`,
   `TestThreadTokenCannotReadOrPostOtherThreads`, `TestAgentTokenCannotAdministerTokensOrRunners`, `TestBriefTokenOnlyBriefThread`,
   `TestSessionTokenInboxIsThreadFiltered`, `TestSwarmBriefThreadsAreInScope`.
2. **Mint + storage + migration + trigger.** `create_session_token`, `api_tokens` columns (incl. `scope`), `session.token_issued`,
   the trigger and mode stored on the wake/handoff and the scope derived from them at mint, revocation on
   release/stop/expiry/runner revoke/deactivation, mode checked in `start_thread_session`. Tests (testcontainers): mint
   only with a runner token, repo/inventory check, scope follows the trigger (other's message → thread, owner message →
   agent, lead wake → agent, sub-agent → brief) and a client can't override it, remint revokes the old token, every
   revocation path ends the token, `mode_not_granted`, mode cannot be changed by headers.
3. **Daemon switch.** The daemon mints per session, writes a per-session `HUB_TOKEN_FILE`, renews and removes it; the
   recipes (ADR-0029, `runner/daemon/README.md`) and the hub skill are updated. Tests: daemon e2e with the fake harness
   (a thread session reaches only its thread, runner token file unreadable from the session's environment, renewal
   rewrites the file), `make e2e` wake round-trip.
4. **`via` and `whoami` from the token.** Server derives `via` from the token, ignores the advisory headers for session
   tokens; `hub whoami` (shows scope and trigger), `hub read` and TUI/web bylines show session and mode. Tests: header
   spoofing ignored, `whoami` output, Playwright byline.
5. **Scope asks** (after 1–4). `request_scope`, `get_scope_request`, `answer_scope_request`, the `scope.*` events, the
   `scope_grants` table and per-request grant check, the approval card in the inbox and web, `hub scope ask|status`,
   `token_scope` hints naming the command, expiry with the turn and at 24h. Tests: a refused read becomes allowed
   after approval and again refused after the turn ends, the 24h grant covers a later session on the same thread,
   never-askable scopes are 403 `scope_not_askable`, an agent token can't answer, the card shows the trigger's author,
   an unanswered ask expires, grants die on release and runner revoke, Playwright card.

## Amendment 1 (2026-12-05): a `thread` session reads what its trigger can see

**Owner's decision**, made with search (#288), before slice 1 (#273) is built.

**Context.** As written, a `thread` session reads its thread only, so that a session steered by someone else's words
can't *read wide, then write where the attacker sees it*. But most of "wide" isn't secret. Channels are visible to the
whole organisation (ADR-0007), so the person who triggered the turn can read them anyway. Closing them leaks nothing
less and makes talk-mode agents worse: "what did #dev decide about X?" needs a scope ask. And it would give search (#288)
a different rule from reading.

**Decision.**
1. **Reads: what both the agent and the trigger can see.** A `thread` token may read a thread or space (and search,
   #288) when it is visible to the agent **and** to the turn's trigger (the author of the waking message, or the person
   who handed off): `visible(agent) ∩ visible(trigger)`. With ADR-0007 that is:
   - every channel;
   - the session's own thread;
   - direct conversations **the trigger takes part in**: in practice the one the agent was woken in.

   **Never** the owner's other direct conversations. A trigger from outside the org (remote agents, M3) sees only what
   it can see, so the rule holds without change.
2. **Writes: unchanged.** Posting, replying, editing and reacting stay limited to the session's own thread (plus swarm
   brief threads, decision 5). Writing elsewhere needs a scope ask (`post_in_channel`).
3. **Search follows reading exactly.** `search` is marked `thread` and filters with the same intersection inside the
   query: no results, counts or snippets from outside it. People search their own visibility. Admins get no wider
   search than other people: ADR-0007's "admins can read everything" is about operators, not about the product
   surfacing direct conversations.
4. **What doesn't change:**
   - **The inbox** stays filtered to the session's thread (decision 6: it carries other threads' text).
   - **`brief` tokens** (sub-agents) are unchanged.
   - **`agent` tokens** (the owner's own turns) are unchanged.
5. **Marker table.** Read operations on channels and threads move from `agent` to `thread`, with the intersection
   filter: `get_thread`, `list_threads`, listing and reading channels, `get_message`, and `search`. Their `thread`
   check becomes "visible to agent and trigger", where it was "is the session's thread". Posting (`post_message`,
   `reply_to_thread` elsewhere) stays `agent`.
6. **Scope asks.** `read_channel` becomes unnecessary and is dropped. `read_thread` stays, for a thread outside the
   intersection, e.g. one of the owner's direct conversations, which only the owner can open up. `post_in_channel`
   stays.

**Consequences.**
- **Talk-mode agents can look things up** in public channels and search them without bothering the owner. A steered
  session can still only *write* in the thread its trigger is in, and only paste what the trigger could read anyway.
- **The trigger must be known** per token: the trigger's actor id is stored with the wake or handoff and copied into
  the token (slice 2 already stores the trigger; it now also keeps who).
- **One visibility predicate** with two actors is used by reading, listing and search. A test classifies every read
  operation.
- **Slice 1 tests** become `TestThreadTokenReadsWhatTriggerCanSee`, `TestThreadTokenNeverReadsOwnersOtherDirects`,
  `TestThreadTokenCannotPostOutsideItsThread` and `TestSearchUsesTheSameIntersection`, in place of
  `TestThreadTokenCannotReadOrPostOtherThreads`.

## Slice 5 as built (scope asks, #277)
Where the slice made a choice the text above left open:
- **One scope per request.** `request_scope` takes `{kind, target, reason, duration}` (not a list of grants): "one open
  request per session and scope" and the card's "what" are then one thing. `kind` is `read_thread` (target: any message
  in the thread) or `post_in_channel` (the channel's name or id); anything else is 403 `scope_not_askable`
  (`read_channel`: 422 `scope_not_needed`). The thread must be one the agent **and its owner** can open, so an ask is no
  way to probe for threads or to read what neither may.
- **The card is an ask.** The hub posts a `choice` ask (`this turn`, `24 hours`, `deny`) in the owner's direct
  conversation with their agent, like a handoff's, with the `approval@1` card whose one-line consequence names the
  trigger's authors (`Triggered by Carol (@carol)`) and a question that quotes the reason as untrusted text. It is
  answered with `answer_scope_request` (person-only; `hub scope answer`) or as an ask (`answer_ask`, the card's buttons):
  both are one path. The owner may choose a shorter duration than asked.
- **A turn is a hold.** A thread session is resumable, so the same session id can be held again after the turn ended.
  `thread_sessions.hold_seq` (the seq of the event that took the hold) tells the holds apart: a "this turn" grant and
  its request are bound to the hold they were made in, a request or grant of an earlier hold is over. A grant also ends
  at 24 hours after it was given, whatever it was granted for.
- **The check.** On a `token_scope` miss for `GetThread`/`GetMessage` of a thread, `PostMessage` to a channel and
  `ReplyToThread` in a thread of a channel, the guard asks the hub's `scope_grants` (agent, kind, exactly that
  target, this session's turn or this thread). `Search` takes the threads granted for reading into its own-threads
  filter, so reading and search widen together or not at all. Nothing else is widened (no edit, delete, ask or admin).
- **Expiry.** The state of a request (`open`, `granted`, `denied`, `expired`) is worked out when it is read, so it never
  waits for a sweep; the hub's ask expiry loop then writes `scope.expired` and closes the card. A release ends the
  session's token, and with it what its turn grants allowed. A runner revoke (a lost or compromised machine) ends the
  token and also every live grant of the runner's agent, 24-hour ones too: the policy writes `scope.expired` for each.

**Amendment (2026-12-08):** hub tasks were removed (ADR-0010, amendment 2); where this ADR names tasks above, read them as gone. Memory and asks are the agent's own that stay in reach.

## Amendment 2 (2026-12-09): a token for one command run

**Owner's decision (ADR-0038, #428).** The scope kinds above are `brief ⊂ thread ⊂ agent`, and an operation without `x-session-scope`
is not callable with a session token. A command from an extension ([ADR-0038](0038-extensions-and-commands.md)) runs on a runner
and calls the hub through the `hub` CLI, so it needs a token narrower than any of them, shaped by the manifest and not by who
triggered a turn. So there is a fourth kind, outside the nesting:
- **`command`:** the invocation's thread (as a `thread` token's own thread, with no swarm brief threads) **plus only the operations
  the command's manifest declares**, each of which must also be marked for sessions (`x-session-scope: thread` or narrower). A
  declared operation never widens beyond that, and nothing outside the thread is reachable.
- **Lifetime:** it expires when the run ends, and at the latest after the hour of decision 7. It is bound to the run, not to a
  session hold.
- **Mint:** by the daemon with its runner token, like a session token (decision 2), for a run the hub recorded. The hub reads the
  invoker and the declared operations from its own records of the invocation, never from the client. Whether the run may write at
  all follows ADR-0038 decision 5 (an agent's write command needs an owner-trigger turn).
- **Audit:** a `command.token_issued` event (ids only), like `session.token_issued`.

The spec marker and the mint operation come with the first slice that runs a command; the check "every operation declares a scope
or is denied" stays as decision 4 says.
