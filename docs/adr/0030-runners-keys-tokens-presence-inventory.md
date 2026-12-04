# ADR-0030: Runners: Ed25519 keys, hour-long agent tokens, presence from heartbeats, inventory as remotes

- **Status:** Accepted
- **Date:** 2026-12-03
- **Design ids:** D24, D31
- **Refines:** ADR-0006 (runners and sessions), which says only that a runner connects "with its own keypair"

## Context
A runner (`hub daemon`) runs its owner's agent unattended on a machine that may sleep, move or be lost. It needs
credentials that last as long as it runs, but a long-lived agent token on disk is exactly what a lost laptop leaks.
The hub also needs to know which runners are up (agent presence, routing a thread to the machine that holds its
session) and what they can run, without learning anything about the machine's file system. This was built in #11 and
#139 (#137, #145, #146); it is security-relevant enough to record here.

## Decision
1. **Registration with an Ed25519 key.** `hub daemon login` makes an Ed25519 keypair on the machine and registers
   only the public key for the owner's personal agent (`register_runner`, owner-only: an agent token gets 403
   `person_only`, ADR-0027). The private key never leaves the machine; the CLI keeps it in its config directory
   (`runners.json`, mode 0600), one entry per hub. A runner belongs to one owner's personal agent; shared runners for
   service agents (ADR-0006) aren't built.
2. **Signed assertions for hour-long agent tokens.** The runner trades a signed assertion for an agent token
   (`create_runner_token`, public: the assertion is the credential, in the style of OAuth's `private_key_jwt`,
   RFC 7523). The assertion is a compact JWT signed with the runner's key (`alg` EdDSA, `kid` = `iss` = `sub` = the
   runner id) whose `aud` is the hub's `instance_id`, valid for at most 5 minutes (30 seconds of clock skew), with a
   `jti` the hub accepts once. The token is valid for **1 hour** and acts only as the runner's agent, never as the
   owner (ADR-0027); the daemon gets a new one 20 minutes before it expires. Every refusal (bad signature, wrong
   audience, expired, replayed, revoked runner, deactivated owner) is the same 401 `invalid_runner_assertion`, so a
   caller learns nothing about which check failed.
3. **Revocation is immediate.** The owner revokes a runner (`hub runners revoke`, `revoke_runner`); deactivating its
   owner or revoking all their credentials (admin, #97) revokes it too. The hub checks the runner on every request, so
   its tokens stop working at once and it can't get new ones. Registering the machine again makes a new runner.
4. **Presence from heartbeats.** The runner reports its presence every 30 seconds (`report_runner_status`, only
   with a token from `create_runner_token`): `working` while a turn runs, `idle` otherwise, `offline` when it stops.
   A connected runner none of whose tokens was used for **90 seconds** is marked offline by a sweep. Only changes are
   events (`runner.presence_changed`), so a heartbeat that changes nothing stores nothing. An agent's presence is
   derived from its runners: `working` if one is, else `idle` if one is connected, else `offline`.
5. **Inventory as normalised remotes.** With its status the runner reports what it can run: its harnesses (short
   lowercase names, at most 20) and its repos as normalised git remotes (`github.com/acme/web-app`, at most 200),
   never local paths, URL schemes, user info or a `.git` suffix (ADR-0013); anything else is 422 `invalid_repo`.
   Changes are recorded as `runner.inventory_reported`. With a runner's token, the repo a session records
   (`start_thread_session`) and the `Hub-Repo` a client sends must be one of the runner's reported repos (#145).
6. **A plain agent token still works.** A daemon started with `HUB_TOKEN`/`HUB_TOKEN_FILE` runs on that agent token
   without reporting as a runner: no presence, no inventory, and its requests aren't routed between runners.

## Consequences
- A lost machine leaks at most a token that expires within the hour, plus a key the owner can revoke at once.
- The hub keeps the ids of used assertions until they expire, and a runner's expired tokens for 24 hours (each
  runner's most recently used token stays: it says when the runner was last seen, #146).
- Presence is of runners, not of people: the hub still doesn't know whether the owner is present (ADR-0008, away
  cover).
- Every session a runner starts uses the runner's token (ADR-0006, amended): `via` names the runner, not the session.
  Per-session tokens scoped to the thread and preferring a runner whose inventory has a new thread's repo are #149.
- A repo the inventory reports that the hub hasn't seen is recorded once as `repo.discovered` (org scope: the remote
  and the agent whose runner reported it, never the runner) and projected into `repos` (ADR-0013, #149). The
  identity module owns it, next to the runners that report it.
