# internal/daemon

`hub daemon`: your agent's runner on your machine ([ADR-0006](../../docs/adr/0006-runners-and-sessions.md), #14).
It turns the agent's inbox items into **headless harness turns**, one session per thread, and manages session
lifecycle only: the hub stores and coordinates, the harness does the work.

## Set it up
The daemon acts as **your agent**, with an agent token, never with your own sign-in ([ADR-0027](../../docs/adr/0027-agents-never-act-as-their-owner.md)):

```sh
hub agent token --name daemon --out ~/.config/ai-hub/daemon-token     # owner-only, confirms at the terminal
cd ~/src/acme/web-app                                                  # the checkout sessions read (talk mode)
HUB_TOKEN_FILE=~/.config/ai-hub/daemon-token hub daemon --harness claude-code   # or --harness pi
```

`hub` must be on the harness's `PATH` (`make install`). pi also needs the pi hub bridge (`install.sh --pi-bridge`,
or `--pi-bridge ./integrations/pi-hub-bridge` from a checkout): pi sessions talk to the hub only through its tools. Woken sessions get the token through `HUB_TOKEN_FILE`
(never in argv or the prompt; with `HUB_TOKEN` the daemon writes a private copy and removes it on exit), plus
`HUB_SERVER`, `HUB_HARNESS` and `HUB_SESSION_LABEL=thread msg_…`, so their replies say which harness answered, and
`HUB_TRIGGER` for the loop guard (below).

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
the `hub_*` tools of the pi hub bridge (`integrations/pi-hub-bridge`), which act as the agent with the token in
`HUB_TOKEN_FILE`, send `HUB_TRIGGER` as `Hub-Trigger`, and frame and sanitize what they return like the bridge's
deliveries. The daemon loads the bridge with `-e` from `--pi-bridge` (default `~/.local/share/ai-hub/pi-hub-bridge`,
or `$XDG_DATA_HOME/ai-hub/pi-hub-bridge`: where `install.sh --pi-bridge` puts it; from a checkout pass
`--pi-bridge ./integrations/pi-hub-bridge`). Before it starts, it checks that the bridge's `package.json` lists every
tool of the recipe (`aiHub.tools`); a missing bridge or one from before #127 means `hub daemon --harness pi` refuses
to start with that hint, instead of falling back to bash. `--no-mcp` keeps MCP tools out (`--tools` would keep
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
  machine) could take a thread whose session it doesn't have. Choosing between runners is #11.

## Tests
`daemon_test.go` drives the loop against a real hub with `testdata/fakeharness`, a small Go program that stands in for
pi and Claude Code (it records how it was run and replies in the thread): no model is called in tests or CI.
