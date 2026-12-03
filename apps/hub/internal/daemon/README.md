# internal/daemon

`hub daemon`: your agent's runner on your machine ([ADR-0006](../../../../docs/adr/0006-runners-and-sessions.md), #14).
It turns the agent's inbox items into **headless harness turns**, one session per thread, and manages session
lifecycle only: the hub stores and coordinates, the harness does the work.

## Set it up
The daemon acts as **your agent**, never with your own sign-in ([ADR-0027](../../../../docs/adr/0027-agents-never-act-as-their-owner.md)).
Register the machine as a **runner** once (#11), then start it:

```sh
hub daemon login                    # owner-only, confirms at the terminal; makes this machine's runner key
cd ~/src/acme/web-app               # the checkout sessions read (talk mode)
hub daemon --harness claude-code    # or --harness pi
```

The simple path still works: with `HUB_TOKEN` or `HUB_TOKEN_FILE` set, the daemon runs on that agent token instead
and doesn't report as a runner:

```sh
hub agent token --name daemon --out ~/.config/ai-hub/daemon-token
HUB_TOKEN_FILE=~/.config/ai-hub/daemon-token hub daemon --harness claude-code
```

`hub` must be on the harness's `PATH` (`make install`). pi sessions talk to the hub only through the tools of the pi
hub bridge, which `hub` carries: `hub daemon --harness pi` needs no flag. Woken sessions get the token through `HUB_TOKEN_FILE`
(never in argv or the prompt; with `HUB_TOKEN` or a runner key the daemon writes a private copy and removes it on
exit), plus `HUB_SERVER`, `HUB_HARNESS`, `HUB_SESSION_LABEL=thread msg_…` and `HUB_REPO` (the workdir's repo), so
their replies say which harness answered and in which repo (`via.repo`, "Anna's agent · claude-code · acme/web-app"),
and `HUB_TRIGGER` for the loop guard (below).

## Runners (#11)
- **Registration:** `hub daemon login` makes an Ed25519 keypair. The private key stays in the config dir
  (`runners.json`, `0600`, per hub server) and never leaves the machine; the public key is registered for your agent
  (`register_runner`, owner-only). Logging in again replaces the machine's runner and revokes the old one.
- **Tokens:** the daemon signs a short assertion (a compact JWT, `alg` EdDSA, `aud` = the hub's `instance_id`, a
  one-time `jti`, valid a minute; `internal/runnerauth`) and trades it for an agent token valid an hour
  (`create_runner_token`), renewed 20 minutes before it expires. Each new token is written to the sessions' token
  file. The tokens act only as your agent, and every event they write records the runner (`via.runner_id`).
- **Presence:** every 30 seconds and whenever turns start or end, the daemon reports `working` (a turn runs) or
  `idle`, and `offline` when it stops (`report_runner_status`), with its inventory: the harnesses on `PATH` and the
  workdir's git remotes, normalised (`github.com/acme/web-app`, `NormalizeRemote`); local paths never leave the
  machine. A runner the hub hasn't heard from for 90 seconds is marked offline. The agent's presence (working,
  idle, offline) is the best of its runners' (`get_agent_presence`, `runner.presence_changed` on the stream).
- **Repos (#139):** the daemon's sessions work in `--workdir`'s repo: its `origin` remote, normalised (else its first
  remote; none outside a git checkout). The daemon records it on the sessions it starts (`start_thread_session`
  `repo`, shown in `hub sessions` and the web cockpit) and gives it to woken sessions as `HUB_REPO`, which the hub CLI
  and the pi bridge send as `Hub-Repo`. With a runner's token the hub accepts only repos that runner reported; the
  daemon reports its inventory before it takes its first item.
- **Several runners (#139):** an agent may run a daemon on several machines. A thread belongs to the runner that
  started its open session while that runner is connected: `next_inbox_item` skips the thread's items for the other
  runners, so follow-ups reach the machine that has the harness session and resume it. Once that runner is offline
  (it stopped, or the hub hasn't heard from it for 90 seconds) or revoked, whichever runner polls first takes the
  thread and starts a new session there (a runner never resumes another runner's session: it isn't on its disk).
  New threads go to whichever runner polls first. Daemons that run on a plain agent token aren't routed.
- **Clean-up (#139):** the hub forgets a runner's tokens a day after they expire (keeping each runner's most
  recently used one, for `last_seen_at`) and assertion ids once they expire.
- **Revoking:** `hub runners` lists your agent's runners; `hub runners revoke <id>` (owner-only) stops one: its
  tokens fail on their next request and it gets no new ones, so the daemon exits. Deactivating a person or an
  admin's `hub admin revoke <person> --all` revokes their runners too.

## What it does
For each item in the agent's inbox (`next_inbox_item`, a long-poll):
1. **Policy:** `request_wake` in talk mode. `auto` → go on; `ask_owner` → wait on the wake ask (`get_ask?wait=`) until
   you answer it (`hub ask answer`, the TUI or the web app); `deny` → the item is dismissed (the hub has told its
   author). The daemon never answers asks. While one waits, other threads keep flowing.
2. **Session:** the thread's session on the hub (`list_thread_sessions`). It resumes the open one when it runs on the
   same harness and has been idle less than `--fresh-for` (12h); otherwise it starts a new one, which ends the old one
   (`hub sessions restart <thread>` does that on demand). It **holds** the session while the turn runs (a lease of 2
   minutes, renewed), so one process runs a session at a time; a session another process holds is never resumed: the
   thread is busy and its items wait.
3. **Turn:** the recipe's command, in `--workdir`, with a prompt that **points at the thread** ("there's new activity in
   hub thread msg_…; read it with `hub read`; only what you post with `hub` reaches people"), never the message text.
   Exit code 0 is success; the session's own final output reaches nobody.
4. **Settle:** the items are marked done; the session is released `idle`.

**One turn at a time per thread**, `--max-parallel` threads at once (default 2). A message that arrives during a turn
waits and joins the thread's session in the next turn, which covers everything queued so far.

## Recipes (tested versions)
| Harness | Start | Resume | Talk mode |
|---|---|---|---|
| pi 1.6.0 | `pi -p --session-id <uuid> -e <bridge> --no-mcp --tools read,grep,find,ls,hub_read,hub_reply,hub_post,hub_dm,hub_inbox -- <prompt>` | the same (`--session-id` opens or creates) | read-only tools + the bridge's `hub_*` tools; no bash, no MCP tools |
| Claude Code 2.1.322 | `claude -p <prompt> --session-id <uuid> --permission-mode dontAsk --tools Read,Grep,Glob,Bash --allowedTools "Read,Grep,Glob,Bash(hub *)"` | `--resume <uuid>` instead of `--session-id` | Read, Grep, Glob and `Bash(hub *)`; everything else denied |

pi can't allow `bash` for one command only, so a pi talk session gets **no bash** (#127): it reaches the hub through
the `hub_*` tools of the pi hub bridge (`packages/pi-hub-bridge`), which act as the agent with the token in
`HUB_TOKEN_FILE`, send `HUB_TRIGGER` as `Hub-Trigger`, and frame and sanitize what they return like the bridge's
deliveries. The hub embeds the bridge of its own version (`internal/pibridge`, #142): the daemon extracts it to
`$XDG_DATA_HOME/ai-hub/pi-hub-bridge/<content hash>` (default `~/.local/share/…`; written to a 0700 temporary directory
and renamed into place, reused while the bridge is unchanged, old ones pruned) and loads it with `-e`; the startup
log shows it as `pi_bridge`. `--pi-bridge <dir>` loads another one, e.g. `./packages/pi-hub-bridge` when working on the
bridge. Before it starts, it checks that the bridge's `package.json` lists every tool of the recipe (`aiHub.tools`);
a bridge without them (one from before #127) means `hub daemon --harness pi` refuses to start, instead of falling back
to bash. `--no-mcp` keeps MCP tools out (`--tools` would keep
them). The tools are registered inactive, so interactive pi sessions with the bridge installed don't get them unless
enabled. Woken sessions never get `HUB_BRIDGE`, so the bridge's inbox poller stays off in them.

Work mode (a session that may change code, in its own worktree) isn't built yet: the daemon always asks for and runs
talk mode.

## Loop guard (#95)
Woken sessions get `HUB_TRIGGER` (the message they were woken for); `hub` sends it as `Hub-Trigger` with what they
post, so each agent message carries a `hop`: one more than the agent messages that end the thread before it, and
than its trigger; a person's message is 0. Past the agent's `max_agent_hops` (default 4) or its per-thread budget
(`agent_thread_budget`, default 20 agent messages an hour without a person's message) the hub refuses the post with
429 and tells the owners once in the thread. `request_wake` denies a wake-up whose answer would already be past
these limits (reasons `agent_loop_limit`, `agent_budget_exceeded`), so the daemon dismisses that item instead of
running a turn. A person's message lets the agents carry on. Agent tokens' writes are also rate limited (60 a
minute by default, `HUB_AGENT_RATE_LIMIT` on the hub, in memory: one hub replica); the daemon's own calls count too.

## Live sessions win
A live session that long-polls the inbox (the pi hub bridge) must get its items, not the daemon. The daemon only takes
items at least `--min-age` old (default 15s, `next_inbox_item?min_age=`): a live bridge polls without it and gets new
items at once; when none is running, the daemon takes them after `--min-age`. Pass `--min-age 0` when you never run
a live session. With `/hub on`, the bridge takes only its own threads (#83): it holds their thread sessions and polls
with `next_inbox_item?holder=`, and the daemon leaves those threads alone (step 2); every other thread is the
daemon's. (`/hub on --all` takes every thread into the live session.)

## Delivery, restarts and failures
- Items are delivered under a 5-minute lease (#61). The daemon settles an item only after its turn: if it stops or
  crashes first, the item comes back once its lease expires, and the restarted daemon resumes the thread's session
  from the hub. A redelivery of an item it already works on (a long wait for an approval or a long turn) starts
  nothing new: runs are keyed by item id. A turn that finished but whose item wasn't marked done (a crash in between)
  runs once more after a restart; the prompt says to act only on what's new since the agent last replied.
- A failed turn (exit code ≠ 0) leaves its items to come back after their lease; after 3 failed turns for an item the
  daemon gives up on it and acks it (it stays in the agent's open inbox). A new session whose first turn failed is
  ended, since the harness may never have created it.
- A thread busy elsewhere: its items come back after their lease and are tried again.

## Limits
- One turn per wake-up: long work belongs in tasks (later), not in a woken session.
- "Context too large" isn't detected: restart the thread's session with `hub sessions restart <thread>`.
- Repo selection: sessions run in `--workdir`; messages don't carry repo refs yet.
- Run one daemon per agent: a harness keeps its sessions on the machine that ran them, so a second daemon (another
  machine) could take a thread whose session it doesn't have. Runners are registered and visible (#11), but the
  hub doesn't route a thread to the runner that has its session yet.

## Tests
`daemon_test.go` drives the loop against a real hub with `testdata/fakeharness`, a small Go program that stands in for
pi and Claude Code (it records how it was run and replies in the thread): no model is called in tests or CI.
