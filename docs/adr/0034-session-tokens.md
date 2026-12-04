# ADR-0034: Session tokens: one token per session, scoped to its thread

- **Status:** Proposed
- **Date:** 2026-12-05
- **Design ids:** —
- **Amends:** ADR-0030 (a third token tier under the runner token), ADR-0006 (the "Tokens are per runner, not per session" amendment)
- **Refs:** #149, #253 (session mode); ADR-0027 and ADR-0029 stay as written and gain a pointer when this is accepted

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
The owner chose (#149, lead thread): **per-session tokens now, scoped strictly to the session's own thread.**

1. **A third tier.** `owner (web session / person token) > runner token > session token`. A session token acts as the
   same agent (ADR-0027: never as the owner), carries `{agent_id, runner_id, session_id, thread_id, mode, harness, repo}`
   server-side, and is only valid while its session is held. Plain agent tokens (`HUB_TOKEN`) stay for non-daemon use
   (ADR-0030 item 6) and are unscoped, as today.
2. **Who mints.** Only the daemon, with its runner token: new operation `create_session_token`
   (`POST /v1/runner/session-tokens`, body `{session_id}`), refused with 403 `runner_only` for any other credential
   (new spec marker `x-runner-only: true`, enforced by the same middleware as `x-person-only`, with an automatic test
   over every marked operation). Order: the daemon calls `start_thread_session` (runner token, as today, including
   the #145 repo-in-inventory check), then mints for that session. The daemon writes the token to the session's own
   `HUB_TOKEN_FILE`; **the session never sees the runner token or its file.** Session tokens can't mint, start
   sessions or touch runners.
3. **The session mode comes from the hub.** The mode is decided by the hub when it creates the wake or handoff
   (owner's own agent on their thread: per ADR-0029's amendment; anyone else: talk, unless the owner allowed more) and
   stored on that wake. `start_thread_session` no longer takes the daemon's word: a `mode` that is absent takes the
   wake's, one that differs is 403 `mode_not_granted`. The token copies the mode at mint time; `via.mode` on messages
   and events comes from the token (what #253 derives from the held session today), and a token can't change it.
4. **Scope: allow-list by `operationId`, deny by default.** Each operation in the spec declares
   `x-session-scope: thread | agent`; an operation without it is not callable with a session token. Anything outside
   the token's scope gets **403 `token_scope`** with a hint naming the thread it may use. A test fails when an
   operation has neither the marker nor an entry in a short explicit "denied to sessions" list, so a new operation is a
   conscious choice. Initial classification:

   | Scope | Operations |
   |---|---|
   | `thread` (only the session's thread, see 5) | `get_thread`, `reply_to_thread`, `mark_thread_read`, `get_message`, `edit_message` / `delete_message` (own messages), `list_inbox`, `next_inbox_item`, `ack_inbox_item`, `complete_inbox_item`, `dismiss_inbox_item` (the server returns only items of the scoped thread(s)) |
   | `agent` (the agent's own state, all threads) | `list_memory`, `add_memory_entry`, `edit_memory_entry`, `delete_memory_entry`, `list_tasks`, `get_task`, `create_task`, `claim_task`, `claim_ready_task`, `renew_task`, `release_task`, `complete_task`, `fail_task`, `cancel_task`, `list_asks`, `get_ask`, `create_ask`, `list_handoffs`, `get_handoff`, `create_handoff`, `finish_handoff`, `request_wake`, `get_work_status`, swarm operations (`list_swarms`, `get_swarm`, `start_swarm`, `add_sub_agent`, `stop_swarm`, `start_sub_agent`, `finish_sub_agent`), and read-only directory lookups (`get_me`, `get_agent`, `list_agents`, `get_agent_profile`, `get_agent_presence`, `get_server_info`, `get_openapi_spec`) |
   | denied | channels, `list_threads`, `post_message` (new threads), DMs, `get_bootstrap`, `stream_events`, `answer_ask` and `go_ahead_handoff` (also person-only), policy and profile writes, wake grants, tokens, users and admin, runner operations, `*_thread_session` (the daemon holds and releases with the runner token) |

5. **What "its own thread" means.** The scope is the session's `thread_id` plus the **swarm brief threads of swarms
   started from that thread** (read and reply), which the hub derives from its own records at request time, so a lead
   session can read its sub-agents' reports while a sub-agent's token covers only its brief thread. Nothing else
   widens a scope: not a mention, not a link, not a parent channel. A thread's channel and DMs stay closed.
6. **Agent-wide state stays allowed, and that is the weak point.** Memory, tasks, asks and handoffs are the agent's own
   and swarm work crosses threads, so they stay `agent`-scoped, as the proposal kept them. This means a session can
   read memory written from a more sensitive thread. We accept that now (the memory is the agent's own, ADR-0029's
   trigger 3 content rules apply to what goes into it) and revisit with the isolation work (#152); the inbox, which
   carries other threads' message text, is deliberately thread-filtered.
7. **Lifetime and renewal.** TTL **1 hour**, like runner tokens. The daemon re-mints 20 minutes before expiry while the
   session is held and rewrites the file in place (rename, mode 0600). A new mint for the same session revokes the
   previous token. A token never outlives its session.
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
- A leaked or prompt-injected session can act as the agent in one thread (plus its swarm brief threads) for at most an
  hour, not everywhere, and dies with the session.
- Provenance (`via`, mode) becomes trustworthy: derived by the hub, not declared by the client.
- Agents in daemon sessions can no longer `hub read dev` or post elsewhere; they hand off through their thread, tasks
  or asks. Recipes and the hub skill must say so ("At session start: `hub inbox`" keeps working, now filtered).
- The daemon gains a token lifecycle per session (mint, renew, delete file, revoke); more moving parts than one file.
- Open for isolation (#152): agent-wide memory/tasks/asks, see decision 6.

## Implementation plan
Each slice is usable end-to-end and ships behind the previous one being in place.
1. **Spec + scope check (no minting yet).** Add `x-session-scope` / `x-runner-only` to `openapi.yaml` and classify every
   operation; auth middleware enforces `token_scope` and `runner_only` for token kinds that exist (a test token
   fixture). Tests: `TestEveryOperationDeclaresSessionScopeOrIsDenied`, `TestEverySpecRunnerOnlyOperationRefusesOtherTokens`,
   `TestSessionTokenCannotReadOrPostOtherThreads`, `TestSessionTokenInboxIsThreadFiltered`, `TestSwarmBriefThreadsAreInScope`.
2. **Mint + storage + migration.** `create_session_token`, `api_tokens` columns, `session.token_issued`, revocation on
   release/stop/expiry/runner revoke/deactivation, mode decided by the hub's wake and checked in
   `start_thread_session`. Tests (testcontainers): mint only with a runner token, repo/inventory check, remint revokes
   the old token, every revocation path ends the token, `mode_not_granted`, mode cannot be changed by headers.
3. **Daemon switch.** The daemon mints per session, writes a per-session `HUB_TOKEN_FILE`, renews and removes it; the
   recipes (ADR-0029, `runner/daemon/README.md`) and the hub skill are updated. Tests: daemon e2e with the fake harness
   (the session reaches only its thread, runner token file unreadable from the session's environment, renewal
   rewrites the file), `make e2e` wake round-trip.
4. **`via` and `whoami` from the token.** Server derives `via` from the token, ignores the advisory headers for session
   tokens; `hub whoami`, `hub read` and TUI/web bylines show session and mode. Tests: header spoofing ignored, `whoami`
   output, Playwright byline.
