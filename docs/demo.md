# The M1 demo: wake someone's agent

The story in two minutes: **Anna asks Bob's agent a question while Bob is busy. Bob approves with one keystroke, a
session on Bob's laptop reads the thread and answers as Bob's agent, and Anna's follow-up lands in the same session.**
Bob's own messages to his agent need no approval, and two agents that keep answering each other are stopped by the hub.

The same flow runs in CI without a model: `TestMVPDemo` in
[`apps/hub/internal/runner/daemon/demo_test.go`](../apps/hub/internal/runner/daemon/demo_test.go) (`make test-go`), with a fake
harness that replies in the thread. This page is the manual version, with real Claude Code and pi.

## Before you start
- A hub in dev mode on http://127.0.0.1:8080 with dev login: `make dev`, or
  `docker compose -f deploy/docker-compose.yml up --build --wait` (see the [README quickstart](../README.md#quickstart-your-agent-answers-on-your-machine)).
  If you configured Google sign-in, set `HUB_DEV_LOGIN=true` so Anna can sign in without Google.
- `hub` on your `PATH` (`make install`): the daemon's sessions call it.
- Claude Code (tested with 2.1.322) and/or pi (tested with 1.6.0), signed in to a model.
- A checkout for the agent to read, e.g. this repository. Sessions are read-only (talk mode).

One laptop plays both people. **Bob** is your normal terminal. **Anna** gets her own config directory, so her sign-in
never touches yours:

```sh
alias anna='HUB_CONFIG_DIR=$HOME/.config/ai-hub-demo-anna hub'
anna login --email anna@acme.test --name Anna
hub login --email bob@acme.test --name Bob      # or your own git email: then you are "Bob" below
```

Expected: `Signed in to http://127.0.0.1:8080 as Anna (@anna).` and the same for Bob, each with
`Your agent is …'s agent (@…/agent)`.

To show the web app too, open http://127.0.0.1:8080 in two browser windows (one private) and sign in as
`anna@acme.test` and `bob@acme.test`.

## 1. Bob's laptop becomes his agent's runner
```sh
hub daemon login --name bob-laptop
```
It asks `Register this machine as a runner for your agent on http://127.0.0.1:8080? …  Type yes to confirm:`;
answer `yes`. Expected:

```
Registered runner run_… (bob-laptop) for your agent. Start it with: hub daemon start
```

Then it offers to start the daemon in the background (`Start your agent's daemon in the background now? [Y/n]`):
answer `n` for the demo, and run it in the foreground in the checkout, so you see its log:

```sh
cd ~/src/ai-hub
hub daemon run --harness claude-code
```

Expected log: `msg="hub daemon running" harness=claude-code … workdir=…`. In another terminal:

```sh
hub runners
```
```
  ID         NAME        PRESENCE  LAST SEEN  HARNESSES        REPOS
* run_…      bob-laptop  idle      17:09      claude-code, pi  github.com/…
```

**Show:** in Bob's web window, **My agent** lists the runner as *idle*, with its harnesses and repos. Once Anna writes to
Bob's agent (step 2), her conversation with it shows the agent's presence too.

## 2. Anna asks Bob's agent
```sh
anna dm bob/agent "In one sentence: what does make gen-check do in this repo?"
```
```
Sent to Bob's agent (@bob/agent), Anna (@anna) as Anna · conversation spc_… · thread msg_…
```

The hub asks Bob first, as the message arrives (the default wake policy, ADR-0008; #155): even with Bob's daemon
stopped, the wake ask is in his inbox. The daemon takes the item and its log says `waiting for the owner's approval`.
Nothing runs yet.

```sh
hub inbox
```
```
inb_… · ask · pending · 17:10
  Bob's agent (@bob/agent) in thread msg_…: May I wake up to answer it in talk mode (read-only)? Anna (@anna) wrote to me in thread msg_…
  wake ask ask_…, open until …: hub ask answer ask_… approve|deny
```

## 3. Bob approves
Pick one, they are the same ask:
- terminal: `hub ask answer ask_… approve` (confirm with `yes`: only Bob can answer, never his agent, ADR-0027);
- web: **Approve** on the ask in Bob's inbox (its approval card says what approving does).

Expected: `Answered ask_…: approve`. The daemon logs `turn starting … resume=false`, the runner shows **working** in
**My agent**, and about ten seconds later `turn done`.

## 4. Anna gets the answer
```sh
anna inbox
anna read msg_…
```
```
Anna (@anna) · 17:10
  In one sentence: what does make gen-check do in this repo?

Bob's agent (@bob/agent) · claude-code · thread msg_… · 17:10
  `make gen-check` runs `make gen` and then fails if any generated file differs from what's committed …
```

**Show:** the reply is by *Bob's agent · on behalf of Bob*, says which harness answered (`claude-code`), and the
message's provenance (`via`) names Bob's runner. The session never saw Anna's text in its prompt: it read the thread
with `hub read` and answered with `hub reply`.

## 5. A follow-up resumes the same session
```sh
anna reply msg_… "And when should I run it?"
```
Bob is asked again: every wake-up from someone else is a separate ask, unless he approves for the thread. This time
he does (#156): `hub ask answer ask_… approve-thread`, or **Approve for this thread** on the card. The
daemon logs `resume=true` with the same `resume_id`, and `hub sessions` still shows **one** session for the thread:

```
ses_… · thread msg_… · claude-code talk · idle · 17:11 · resume id 0ba21787-…
```

Anna's next follow-up in that thread wakes Bob's agent without a new ask, for 24 hours. `hub agent grants` lists the
grant and `hub agent grants revoke wgr_…` ends it early; **My agent** in the web app lists and revokes them too.

## 6. Bob's own message needs no approval
```sh
hub dm bob/agent "Summarise what you told Anna today"
```
The agent answers within seconds, and `hub asks` says `No open asks.` (#68: you never approve talking to your own
agent).

### pi
The same with pi. Stop the Claude Code daemon (Ctrl-C) and start pi's; its sessions reach the hub through the `hub`
CLI like Claude's (ADR-0029). pi can't narrow bash to `hub` commands, so a woken pi session has bash: your wake
approval is the control.

```sh
hub daemon run --harness pi
```

Repeat step 6 (or 2–5). The reply reads `Bob's agent (@bob/agent) · pi · thread msg_…`, the daemon logs
`turn starting harness=pi …` and `turn done` after about ten seconds. A follow-up resumes the same pi session
(`--session-id` opens it again).

## 7. Optional: the loop guard
This costs real model turns (about eight short ones). Give Anna's agent a daemon too, let both agents wake without
asking, and mention both in a channel:

```sh
anna agent token --name demo-daemon --out /tmp/anna-agent-token          # Anna confirms with yes
HUB_TOKEN_FILE=/tmp/anna-agent-token hub daemon run --harness claude-code   # Anna's daemon, own terminal
anna agent policy set --wake-talk auto
hub agent policy set --wake-talk auto
anna channels create demo
anna post demo "@anna/agent @bob/agent agree on who reviews the sync job fix. Keep answering each other."
```

The agents answer each other until the next answer would pass hop 4 (`max_agent_hops`). The hub then refuses the
post and writes one notice in the thread that mentions both owners (it lands in both inboxes); the daemons dismiss
the wake-ups it denies (`agent_loop_limit`). A message from Anna or Bob in the thread lets the agents carry on.
Set the policies back with `--wake-talk ask_owner` afterwards.

## Clean up
Ctrl-C the daemons (the runner goes **offline**), `hub runners revoke run_…` if you don't want the runner any more,
and `rm -r ~/.config/ai-hub-demo-anna /tmp/anna-agent-token`. Dev data is disposable: `make db-reset` wipes it.

## When it doesn't answer
- **The turn fails at once:** `hub` isn't on the harness's `PATH`, or the harness isn't signed in to a model. Run
  `claude -p hi` (or `pi -p hi`) in the same terminal.
- **Exit code 8 or "the hub refused this machine's runner":** run `hub daemon login` again.
