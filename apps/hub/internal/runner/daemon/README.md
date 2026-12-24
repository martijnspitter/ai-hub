# internal/runner/daemon

`hub daemon`: your agent's runner on your machine ([ADR-0006](../../../../../docs/adr/0006-runners-and-sessions.md), #14).
It turns the agent's inbox items into **headless harness turns**, one session per thread, and manages session
lifecycle only: the hub stores and coordinates, the harness does the work.

## Set it up
The daemon acts as **your agent**, never with your own sign-in ([ADR-0027](../../../../../docs/adr/0027-agents-never-act-as-their-owner.md)).
Register the machine as a **runner** once (#11), then start it:

```sh
hub daemon login                          # owner-only, confirms at the terminal; makes this machine's runner key, offers to start
cd ~/src/acme/web-app                     # the checkout sessions read (talk mode)
hub daemon start --harness claude-code    # or --harness pi: in the background, at login, back when it dies
```

The simple path still works in the foreground: with `HUB_TOKEN` or `HUB_TOKEN_FILE` set, the daemon runs on that
agent token instead and doesn't report as a runner (the background service never does: it runs as the runner):

```sh
hub agent token --name daemon --out ~/.config/ai-hub/daemon-token
HUB_TOKEN_FILE=~/.config/ai-hub/daemon-token hub daemon run --harness claude-code
```

`hub` must be on the harness's `PATH` (`make install`): every harness reaches the hub through the `hub` CLI only
([ADR-0029](../../../../../docs/adr/0029-harness-agnostic-access-isolation-later.md)), so a harness is a recipe of
flags and `hub daemon start --harness pi` needs no other flag.

## In the background (#686)
A daemon in a terminal stops with the terminal, a restart or a crash, and nothing says so. So `hub daemon` runs as a
**per-user service** by default: a launchd agent on macOS, a systemd user unit on Linux (`internal/runner/service`).

| Command | What it does |
|---|---|
| `hub daemon start [flags]` | saves the settings in `daemon.env`, writes the service file, starts it (again with other flags: updates, restarts). **Owner-only** when it installs the service or changes the settings: it asks on a terminal |
| `hub daemon` | on a terminal: `start` with the saved settings (the first time it asks for the harness). **Not on a terminal** (a launchd job, a unit, a script, an agent's shell): the foreground daemon, as before, with a note to say `hub daemon run` |
| `hub daemon status` | the service (running, stopped, not installed) and its pid, a foreground daemon holding the runner, the runner's presence on the hub, the settings, warnings (the harness or `hub` not on this shell's `PATH`), the last failed turn (from the log), the last log lines |
| `hub daemon logs [-f] [-n N]` | the log: `~/Library/Logs/ai-hub/daemon.log`, `$XDG_STATE_HOME/ai-hub/daemon.log` (default `~/.local/state`) |
| `hub daemon stop` / `restart` | stop it (it stays installed and starts at the next login) / restart it |
| `hub daemon uninstall` | stop it and remove the service file (the settings stay). **Owner-only**: it asks on a terminal |
| `hub daemon run [flags]` | the foreground daemon: debugging, `make dev`, containers; what the service runs |

- **The owner's yes** (ADR-0027 §5): the settings decide what every later wake may do (harness, homes, isolation,
  Claude's permission mode, models), like the wake policy. So `hub daemon start` (and a bare `hub daemon` on a
  terminal) shows the hub, the service file and the settings it will save, marking what changes, and goes on only on
  `yes`; when it would neither install the service (or rewrite its file) nor change a setting, it asks nothing. Not on
  a terminal (an agent's tool shell) it is refused (exit 5) with nothing saved or installed: an agent doesn't install
  or reconfigure its own daemon. `hub daemon uninstall` asks too. `stop`, `restart`, `status`, `logs` and `hub update`
  restarting the service stay free. The start offered at the end of `hub daemon login` asks once: its `[Y/n]` is the
  confirmation. A bare `hub daemon` off a terminal is still the foreground daemon (the owner's launchd job): no question.
- **Settings in one place:** `daemon.env` in the config dir (`~/.config/ai-hub/`, `0600`, `KEY=value` lines, not a
  shell file): `HUB_SERVER`, `HUB_DAEMON_HARNESS`, `HUB_DAEMON_HOMES` (or `HUB_DAEMON_DEFAULT_HOME`: the folder `start` ran
  in when no home was named; like the working directory, not a home "named to the run", so the owner's folder for a
  repo still wins, #603), the models, isolation, keep-awake and every other flag (each flag has a `HUB_DAEMON_*`
  variable: `hub daemon run --help`); never the `PATH` or anything else of the shell. A setting comes from the flag, else the
  environment, else `daemon.env`, else its default: for `start` (what it saves) and for `run` (what it runs). The first
  `start` (no `daemon.env` yet) also reads `hub.env` in the config dir (what `make dev` loads) for the daemon's own
  variables, nothing else (the hub's old `HUB_MAX_SUB_AGENTS` is ignored, #770), and says what it saved and
  what came from `hub.env` (#710). Nothing secret: the runner's key stays in `runners.json`, an agent token is never saved.
- **The service runs in your login shell** (#710): the service file starts `$SHELL -l -i -c 'exec <hub> daemon run'` (`/bin/sh`
  when `$SHELL` is unset), so the daemon, and the harness it starts, see the environment a new terminal has: `PATH`,
  `nvm`, provider settings such as `ANTHROPIC_CLI_VERSION`, API keys, proxies. None of it is written to the service file
  or `daemon.env` (ADR-0012: no secrets on disk, and copying variables by name never ends). `exec` leaves one process, the
  daemon, with no shell above it. The daemon sees your shell's environment as a new terminal does: **restart it after
  changing your shell setup** (`hub daemon restart`). A shell setup that prompts or waits for a terminal would block it;
  an interactive shell without a terminal may print a warning to the log. `start` checks the harness against the `PATH`
  of the shell that runs it (the login shell's may differ a little): it refuses without the harness and warns without `hub`.
- **The service file** holds the login shell command, `HUB_CONFIG_DIR` when set, and `HUB_DAEMON_SERVICE=1`; output goes to the log. launchd: `~/Library/LaunchAgents/ai-hub.daemon.plist`, `RunAtLoad`,
  `KeepAlive` on a failed exit with `ThrottleInterval` 30 (`launchctl bootstrap|bootout|kickstart|print gui/<uid>`;
  `stop` is `bootout`, so `KeepAlive` doesn't bring it back). systemd: `~/.config/systemd/user/ai-hub-daemon.service`,
  `Restart=on-failure`, `RestartSec=30`, `WantedBy=default.target` (`systemctl --user enable --now|restart|stop`);
  `start` says when `loginctl enable-linger` is needed for it to run while you're logged out. Every command is an argv,
  never a shell string. Windows: not supported (`start` says so; `run` works).
- **One daemon per runner:** a daemon running as this machine's runner holds a lock in the config dir per hub
  (`daemon-<hash of the server URL>.lock`, `flock`, with its pid and whether the service runs it). `start` refuses
  while a foreground daemon holds it, `run` refuses while the service does, each naming the other. A daemon for another
  hub (`make dev`'s local one) is another runner and runs next to it. A daemon on a plain agent token takes no lock.
- **Hand-written services:** `start` refuses while another launchd agent in `~/Library/LaunchAgents` (or user unit)
  has a job that runs `hub daemon`, and prints the commands that remove it. It asks the service manager per file
  (`launchctl print gui/<uid>/<label>`, `systemctl --user is-active <unit>`), and `hub daemon status` lists the same
  files as warnings (`other_services` in `--json`, each with its `state`):

  | The file's job | `start` says | The remove commands |
  |---|---|---|
  | **running** (loaded in launchd, active in systemd) | "runs hub daemon now" | launchd: `launchctl bootout gui/<uid>/<label>`, `rm <plist>`. systemd: `systemctl --user disable --now <unit>`, `rm <unit file>`, `systemctl --user daemon-reload` |
  | **installed** only | "is installed (not running): it would start a second daemon at your next login" | launchd: `rm <plist>`. systemd: `rm <unit file>`, `systemctl --user daemon-reload` |

  Both refuse: an installed file would start a second daemon at the next login.
- **Upgrades:** `hub update` restarts the service when it runs, so it runs the new binary. A bare `hub daemon` that a
  hand-written job runs keeps running in the foreground after an update (it isn't on a terminal): no restart loop,
  no second service.
- **Tests** never reach launchd or systemd: the managers take the command runner as a seam (their tests record the
  argv), and the CLI's tests use a fake manager; a test `system` has none, so `start` fails there. Woken sessions get the token through `HUB_TOKEN_FILE`
(never in argv or the prompt; with `HUB_TOKEN` the daemon writes a private copy and removes it on exit; a runner gives
each session a token of its own, below), plus `HUB_SERVER`, `HUB_HARNESS`, `HUB_SESSION_LABEL=thread msg_…` and `HUB_REPO` (the home folder's repo), so
their replies say which harness answered and in which repo (`via.repo`, "Anna's agent · claude-code · acme/web-app"),
and `HUB_TRIGGER` for the loop guard (below).

## Runners (#11)
- **Registration:** `hub daemon login` makes an Ed25519 keypair. The private key stays in the config dir
  (`runners.json`, `0600`, per hub server) and never leaves the machine; the public key is registered for your agent
  (`register_runner`, owner-only). Logging in again replaces the machine's runner and revokes the old one.
- **Tokens:** the daemon signs a short assertion (a compact JWT, `alg` EdDSA, `aud` = the hub's `instance_id`, a
  one-time `jti`, valid a minute; `internal/shared/runnerauth`) and trades it for an agent token valid an hour
  (`create_runner_token`), renewed 20 minutes before it expires. The runner token stays in the daemon: it is never
  written to a file, and never reaches a session. The tokens act only as your agent, and every event they write
  records the runner (`via.runner_id`).
- **Session tokens (#275, [ADR-0034](../../../../../docs/adr/0034-session-tokens.md)):** for each turn a runner's daemon
  mints the session's token (`create_session_token`, with the runner token) and points the session's `HUB_TOKEN_FILE` at
  it: a file of its own (`<session id>` in a private directory, `0600`, replaced by rename), never argv, logs or the
  prompt. The request names the session and what its turn is for: the ids of the inbox items it runs for, or, for a
  lead woken by its sub-agents (#195), the swarm (`swarm_id`); a sub-agent's session names neither (its token is
  `brief`). The hub decides the scope from its own records, never from the daemon: the narrowest across the items
  (someone else's words `thread`, the owner's `agent`), with every distinct author as a trigger the token reads
  through; a lead wake is `agent` and only while the swarm is the agent's, working, started from that thread, and a
  sub-agent of it ended since the previous lead-wake mint (a daemon can't replay a wake: a lead wake whose harness
  crashed after the mint waits for the next sub-agent that ends). While the turn runs the token is minted again every
  40 minutes (it lives an hour; the file is rewritten). When the turn ends the daemon revokes it
  (`revoke_session_token`, only for this runner's sessions) and removes the file. A resumed session never gets a wider
  token than it started with: when the next turn warrants one (`409 session_scope_narrower`) the daemon ends the
  session and starts a new one, which catches up. A daemon on a plain agent token has no runner to mint with and
  hands its sessions the agent token file, as before. After upgrading, restart the daemon.
- **Presence:** every 30 seconds and whenever turns start or end, the daemon reports `working` (a turn runs) or
  `idle`, and `offline` when it stops (`report_runner_status`), with its inventory: the harnesses on `PATH` and the
  home folder's git remotes, normalised (`github.com/acme/web-app`, `NormalizeRemote`); local paths never leave the
  machine. A runner the hub hasn't heard from for 90 seconds is marked offline. The agent's presence (working,
  idle, offline) is the best of its runners' (`get_agent_presence`, `runner.presence_changed` on the stream).
- **Several homes (#518):** one agent can work in several repos on one machine. `--home` is repeatable (or
  `HUB_DAEMON_HOMES=/a,/b`, comma-separated; `--repos-dir <dir>` adds the git repos among a folder's direct children);
  one `--home` / `HUB_DAEMON_HOME` works as before. The first home is the default. The inventory reports every home's
  remotes (normalised; no paths), so the hub knows all of them (`repo.discovered`) and `hub runners` lists them.
  **A wake picks its home by the repo cascade** the hub also uses to route threads to runners (#291): the thread's repo,
  else its channel's, else the agent's preferred repo (only if a home has it), else the first home. Work mode runs in
  a worktree of that home's repo (`agent/<thread>`); talk mode in that home's folder. **A resumed session goes back to the
  repo it started in** (the session's `repo`, shown by `hub sessions`), even when the channel's repo changed since. When
  the thread's or channel's repo has no home here, the daemon doesn't guess: it posts "this runner has no checkout of
  `<repo>`" in the thread (once per message; only the normalised remote, never a path), starts no session and marks the
  items done. Sub-agents work in the repo their lead does. Worktree clean-up runs per home, each from its own repo;
  worktree names carry a hash of the home's path, so homes never touch each other's.
- **Where it works in each org repo (#603, [ADR-0013](../../../../../docs/adr/0013-repos-are-a-core-concept.md) amendment 2):**
  the owner may choose a folder per runner and repo on the hub (`hub runner repos set <repo> --folder <path>`; `--automatic`
  goes back). **Automatic** (the default) is everything above: the daemon's own homes. A **folder** is the owner's choice for
  that repo: the one local path the hub keeps (ADR-0002 amendment 1), readable only by the owner and by this runner's daemon
  (`list_runner_repo_placements` with its runner token), never in the inventory or in any log of the daemon.
  - **Following, live:** the daemon reads its placements with its **status poll** (the first before the first turn, then with
    every status report: every 30 seconds and when turns start or end), not from the event stream: a placement's events are
    visible to the owner's person token only, which a runner token is not. A change applies within one interval, without a
    restart, from the next wake on; a session already running keeps its folder. A new session for a repo reads them once
    more before it picks its folder (#699), so a message sees the folder the owner chose before it: never a clone or a
    refusal from the list as the last report had it.
  - **Validating:** the folder must exist, be a git repo (`~` and `~/…` expand to the daemon's home), and have a remote that is
    the org repo. The daemon reports `ok`, `not_found`, `not_a_repo` or `different_remote` (`report_runner_repo_placements`;
    never the path; only changes) and the owner sees it in `hub runner repos`. Only an `ok` folder becomes a home: its remotes
    go into the inventory like any home's; a wake for that repo uses it (a worktree per thread in work mode, as today).
    One that isn't ok is not used: the repo falls back to the daemon's own homes, else the "no checkout" refusal above.
  - **The environment wins:** a repo that a home named to this run (`--home`, `HUB_DAEMON_HOMES`, `--repos-dir`; not the working
    directory the daemon falls back to when it is given none) is a checkout of keeps that home, whatever the hub prefers. The
    daemon reports that placement as `environment`, without a path. The order for a repo is: a home named to this run,
    then the owner's folder, then the working directory.
  - Clearing or replacing the folder, or revoking the runner, redacts it from the hub's log and read model.
  - **Automatic is a managed clone (#603):** a repo on the org's list whose placement is `automatic` and that none of the daemon's
    homes (own, named to this run, or the owner's folder) is a checkout of is cloned at the first wake for it into
    `<user cache>/ai-hub/repos/<host>/<owner>/<name>` and reused after that. The clone is `git clone` run as the person who runs the
    daemon, with their environment (ssh agent and keys, credential helper): **https first, then ssh**; nothing goes through the hub, the
    URL carries no credentials, git may not prompt, nothing of the hub's (`HUB_*`) is in its environment. A clone is never edited: work
    sessions run in a worktree per thread of it (talk mode reads it), and it is **fetched before each turn** and fast-forwarded, so a new
    worktree starts from the remote's current branch (offline: it works with what the clone has). A clone that fails (no access, no
    network, a private repo the person who runs the daemon can't read) never leaves a partial clone, and **never puts git's words in a
    message** (#814): the reason (control characters, URL credentials and local paths removed, short) is in the daemon's log only.
    What happens next depends on the turn:
    - **Work mode** (the owner's own message) is refused: no session starts outside the repo, the items are done, and the thread is told in the
      hub's words ("Your agent's machine can't reach `<owner>/<name>` (it is private, or the git credentials of the person who runs the daemon
      have no access to it)", with what to do: ask for access, `hub runner repos set`, or ask from a channel bound to a repo you can read). The
      next message tries the clone again.
    - **Talk mode and commands** fall back to the thread's **scratch folder** (`scratch.go`; the same when a repo has no checkout at all: a
      folder the owner chose that isn't there). It is `<managed clones' root>/.scratch/<thread id>`, empty, never a checkout and never another
      repo's home (the agent would read the wrong code). One per thread, not one shared: a harness keys its sessions by folder, so a resumed
      session goes back to the folder it started in, and one thread's files never reach another. The session records no repo (`HUB_REPO` is
      unset) and its prompt carries a note: there is no checkout of `<owner>/<name>` on this machine, work without the code and say so if the
      ask needs it. **The clone is not retried per turn**: a session that started in the scratch folder is resumed there without asking; a new
      session (the old one went idle) tries the clone again, so access granted later is picked up. A scan of the clones skips `.scratch`.
  - **Inventory and routing:** besides the repos it **has** (`repos`: every home's remotes, the managed clones included), the runner
    reports the org repos it **can serve** (`can_serve`: those, and every one whose placement is automatic) and the **disk its managed
    clones use** (`managed_clones_bytes`, measured at most every ten minutes). Remotes and a number, never a path. The hub's routing
    (#291) prefers a runner that has the thread's repo, then one that can serve it, then whoever polls first, and a session may name a repo
    the runner will clone. `hub runners` shows the disk, `hub runner repos` which repos are checked out and the total.
  - **Clean-up:** a managed clone whose repo has left the org's list is deleted **seven days** after the daemon first sees it gone
    (`Config.CloneGrace`; a note in the clone says since when, and adding the repo back clears it), and only when no worktree of it is
    left: worktree clean-up (#258) removes the finished, merged ones, and unmerged or unpushed work keeps the clone. It is logged which
    clone and why. Only folders under the clones' own root are ever deleted: a folder the owner chose, a `--home` folder or the working
    directory never is. A delete is atomic (#705): the clone is renamed into `.trash/` under the clones' root (a scan never takes it for a repo), then
    removed; a daemon killed partway leaves a folder in the trash, never a half clone, and the next start finishes removing it in the background. The same start removes what a clone killed partway left in `.partial/`.
- **Repos (#139):** with one home, the daemon's sessions work in `--home`'s repo: its `origin` remote, normalised (else its first
  remote; none outside a git checkout). The daemon records it on the sessions it starts (`start_thread_session`
  `repo`, shown in `hub sessions` and the web cockpit) and gives it to woken sessions as `HUB_REPO`, which the hub CLI
  sends as `Hub-Repo`. With a runner's token the hub accepts only repos that runner reported; the
  daemon reports its inventory before it takes its first item.
- **Several runners (#139):** an agent may run a daemon on several machines. A thread belongs to the runner that
  started its open session while that runner is connected: `next_inbox_item` skips the thread's items for the other
  runners, so follow-ups reach the machine that has the harness session and resume it. Once that runner is offline
  (it stopped, or the hub hasn't heard from it for 90 seconds) or revoked, whichever runner polls first takes the
  thread and starts a new session there (a runner never resumes another runner's session: it isn't on its disk).
  New threads go to whichever runner polls first, unless the thread has a repo (#291): the **cascade** is the thread's
  own `repo` (set on its first message, `hub post --repo`, never changed), else its channel's (`hub channels repo`,
  any member may change it), else the repo your owner prefers for your agent (`hub agent profile set --repo`).
  When that repo is one of another **connected** runner of the same agent and not of the polling runner,
  `next_inbox_item` skips the thread for the polling one. No repo, a repo none of the agent's other runners has, a
  repo both have, or a thread with an open session (that goes to the runner that holds it) is today's choice. Only the
  agent's own runners are looked at: another person's runners and repos never matter. Daemons that run on a plain agent
  token aren't routed.
- **Clean-up (#139):** the hub forgets a runner's tokens a day after they expire (keeping each runner's most
  recently used one, for `last_seen_at`) and assertion ids once they expire.
- **Setup checks (#798):** the daemon checks its machine's setup with the checks of `hub doctor` that need no hub (`setupcheck`: the hub
  skill is current, the harness it runs starts, its service runs this binary): at its start, every 5 minutes (`Config.SetupEvery`) and after a turn
  failed (at most once a minute), and reports them with its status as `setup`: its version and `{id, status, fix}` per check. **No detail**
  (it can hold a path, ADR-0013): the daemon drops it, and cuts ids, version and fix to what the hub takes, so a value can't make a status report
  fail. A change is reported at once; the hub records an event only when they differ. `hub runners` shows them per runner, ✓ or ✗ with the fix.
- **Revoking:** `hub runners` lists your agent's runners; `hub runners revoke <id>` (owner-only) stops one: its
  tokens fail on their next request and it gets no new ones, so the daemon exits. Deactivating a person or an
  admin's `hub admin revoke <person> --all` revokes their runners too.

## What it does
For each item in the agent's inbox (`next_inbox_item`, a long-poll):
1. **Policy:** `request_wake` in talk mode reads the hub's decision. The hub decides as the item arrives (#155), so
   the wake ask is in your inbox even while the daemon is off, and an item you approved meanwhile wakes the agent as
   soon as the daemon takes it. `auto` or approved → go on; `ask_owner` → wait on the wake ask (`get_ask?wait=`) until
   you answer it (`hub ask answer` or the web app); `deny`, denied or expired → the item is dismissed (the
   hub has told its author). The daemon never answers asks. While one waits, other threads keep flowing.
2. **Session:** the thread's session on the hub (`list_thread_sessions`). It resumes the open one when it runs on the
   same harness and has been idle less than `--fresh-for` (12h); otherwise it starts a new one, which ends the old one
   (`hub sessions restart <thread>` does that on demand). It **holds** the session while the turn runs (a lease of 2
   minutes, renewed), so one process runs a session at a time; a session another process holds is never resumed: the
   thread is busy and its items wait.
3. **Turn:** the recipe's command, in `--home`, with a prompt that **points at the thread** ("there's new activity in
   hub thread msg_…; read it with `hub read`"), never the message text, and then **the hub skill's core rules** (#607:
   `Recipe.coreRules`, from `skills/hub/rules.md`, the text the stub and `hub skill` carry too; `core-rules.golden` pins it),
   so a woken agent has them whether or not this machine has the stub. `hub daemon` warns once at start when the hub skill
   stub is missing or stale here (`hub skill install`): woken sessions don't need it, interactive ones do.
   Exit code 0 is success; the session's own final output reaches nobody.
   **Mode (#171):** the daemon asks for talk mode, and for work mode when the message is the owner's own (or the
   agent's): talking to your own agent is using its harness directly (ADR-0029 amendment). Work mode (`Recipe.WorkStart`,
   `WorkResume`): the harness's normal tools and your own setup (pi without `--no-mcp`/`--no-extensions`; Claude Code
   without `--tools`/`--allowedTools`, under `--permission-mode` `acceptEdits`, or `bypassPermissions` when you opt in with
   `--claude-permission-mode` / `HUB_DAEMON_CLAUDE_PERMISSION_MODE`; that option never reaches talk mode or anyone else's
   session). Headless Claude can't prompt: under `acceptEdits`, bash commands follow your own allow rules in
   `~/.claude/settings.json`, so allow the test and build commands it uses, or opt in knowingly. The recipe itself always adds
   `--allowedTools "Bash(hub *)"` to work mode (#819: every wake prompt depends on `hub`, so it never depends on your settings; it adds to your
   rules, it doesn't replace them). `hub doctor` fails the harness check of a recipe whose flags can't run `hub` in some mode (`Recipe.RunsHub`). A work turn that was denied
   commands leaves the session `waiting`, logs them and gives the session a note that lists them (`hub status`, `hub sessions`, the web
   cockpit; the hub redacts secret-looking values and truncates it, #184). A session resumes only in its own mode.
   When `--home` is a git repo, a work session runs in its own worktree (`<user cache dir>/ai-hub/worktrees`, branch
   `agent/<last 8 characters of the thread id>`); talk sessions use `--home`. At start and after work turns, worktrees of
   threads without a live session or running turn are removed when clean and their branch is merged into HEAD or its
   upstream is gone, **whatever the branch is called** (a session may switch to its own), and again when a swarm stops.
   A worktree with uncommitted changes, or whose branch is unmerged with its upstream still there (unpushed work), is kept
   and the daemon logs why.
4. **Settle:** the items are marked done; the session is released `idle`.
5. **Idle sessions end (#286):** at start and every `IdleSweep` (10 min), the daemon ends the sessions **its own runner started** that
   have sat idle past `--fresh-for` (`release_thread_session` with `state: ended`, `reason: idle_timeout`): it would never resume
   them, and the same point is where worktree clean-up treats them as dead. A plain-agent-token daemon ends only sessions no runner
   started; nothing held, working, waiting or within `--fresh-for` is touched. The hub ends what runners that are off or gone leave:
   an idle session not updated for `HUB_SESSION_IDLE_END` (default `168h`, `0` turns it off; swept every 10 minutes by a timer in the
   sessions module, never a working, waiting or held session) ends with the same reason. The thread keeps all its messages; its next
   message starts a new session that catches up. Work in progress folds idle sessions and shows ended ones under "Done lately".

**One turn at a time per thread**, `--max-parallel` threads at once (default 2). A message that arrives during a turn
waits and joins the thread's session in the next turn, which covers everything queued so far. The hub names such
messages in the thread's activity (#367: "your message is next"), and that next turn's prompt starts with "messages
arrived during your previous turn: read them first (`hub read <thread> --new`)".

**Answers to the agent's asks** (#341): the owner's answers arrive as replies that carry their ask (`answers` on the message).
A turn whose items include answers starts its prompt with "answers arrived for your asks ask_…, ask_…: `hub ask show <id>`
shows each question with its answer": **ids only, never the question or answer text** (the prompt-injection boundary), each
ask once. A turn that wakes for an answer waits one second first (`answerGrace`), so answers the owner gives one card after
another share one wake.

## Watching a turn: `hub session tail` (#400)
A turn can run for minutes and its output stays **on the machine that ran it** (ADR-0007, ADR-0012: nothing goes to
the hub or the web). On that machine, `hub session tail ses_… [--follow] [--full] [--json]` reads the harness's own
transcript for the session's `resume_id` and renders it like the terminal: the prompt, the agent's messages, a line per
tool call (`Bash: make check`, `Edit: session.go`), results truncated (`--full`), and turn boundaries; `--json` passes
the raw events. It looks in Claude Code's `projects/*/<id>.jsonl` (`CLAUDE_CONFIG_DIR` or `~/.claude`), pi's
`sessions/*/*_<id>.jsonl` (`PI_CODING_AGENT_DIR` or `~/.pi/agent`) and the sandbox homes of isolated sessions
(`<user cache dir>/ai-hub/sandbox/<harness>`). A session another runner ran is refused (exit 3, with the runner's
name), as is a missing transcript (exit 3, the paths tried); only the session's agent or its owner may read it (exit 5
otherwise). A daemon started with a custom sandbox root isn't searched.

**The tab shows it (#707).** In a terminal that supports the Program Status Protocol (OSC 7501), such as Rex, the tab shows
what the command is doing, and any other terminal ignores it. `hub session tail --follow` reports `working` while the
session's turn runs (a new prompt in the transcript, and the session's state from the hub, polled every 3 s), `blocked`
while it waits ("usage limit until 14:30", "waiting for an answer"), `done` when the turn ends and `error` when it
failed. `hub daemon run` reports `working` with how many turns run ("2 turns"), `blocked` while one waits on a usage
limit or the connection, and `idle` otherwise (`Config.OnActivity`, `Daemon.Activity`). The terminal gets a state and a short
reason the hub already shows, never a message or a transcript. It is written only when stdout is a terminal (not with
`--json`), and `HUB_NO_PROGRAM_STATUS=1` turns it off. Format: `ESC ] 7501 ; state=…:kind=…:app=hub:msg=<base64> ESC \`
(<https://www.superlogical.com/rex/docs/build/program-status>); when the command ends, a running or waiting record is
cleared and a done or error one stays for you to find.

## Watching a session live (#706)
The owner's "Watch live" asks the runner that ran a session to open a terminal view of it. **Rex is never required and
nothing is configured**: the daemon looks for it at its start and with every inventory report (every `StatusEvery` and
when turns start or end), so installing or removing Rex later is picked up without a restart. It finds `rex` on the `PATH`,
or the one inside `Rex.app` (`/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex`, `~/Applications`, and
Rex's own folder under `~/Library/Application Support/com.superlogical.rex`), and asks `rex --autostart=false whoami`: it
answers when Rex's server runs. Nothing else is called while looking, and a Rex that isn't running is never started. What
it found goes in the inventory as `can_open_views: ["rex"]` (empty when none). Without Rex the hub refuses the request
(409 `runner_cannot_open_views`), the web doesn't offer the button, and "Copy terminal command" works as before.

With a viewer the daemon polls its own requests (`list_runner_view_requests`, every `ViewPoll`, 3 s; not at all without a viewer) and
opens each **once** (it remembers the ids it took), then answers (`answer_runner_view_request`: `opened`, `focused` or `failed`,
with a short sentence of its own that the web shows). The hub lists a runner only requests for sessions that runner ran,
made within two minutes, so a daemon that comes back later doesn't open tabs nobody waits for.

**What it runs** (`viewer.go`, the `Viewer` interface, `RexViewer` is the one implementation): as programs with an argv, never a
shell string, one at a time, each with a timeout and its output capped and never logged or sent on:
1. `rex ls --json` for the Rex session "AI Hub"; `rex new 'AI Hub'` only when there is none (created once, reused);
2. `rex run --session=<id> --label=<title> --shell=none -- <hub> session tail <ses_…> --follow`: a tab in that session, labelled
   with the first line of the thread's root message (through `termsafe`, whitespace collapsed, 60 characters). `<hub>` is the
   binary the daemon runs from, `<ses_…>` is checked against the id format first (`kernel.ParseID`: anything else is answered
   `failed` and never reaches `rex`), and every value is one argument in `--option=value` form, so none reads as a flag;
3. when a Rex app is connected (`rex client ls --json`, kind `app`) and allows remote control, `rex --client=<id> do
   session.select session_id=<id>` brings it to the tab (answer `focused`); otherwise the answer says "Opened in Rex: AI Hub".

The tab runs `hub session tail --follow`: it reads the transcript on this machine (it never reaches the hub, ADR-0006) and
**never sends input to the harness**; the daemon never calls `rex send`, `send-key`, `kill` or `new`/`run` with another command. The
tab uses *your* `hub login`, as any terminal of yours does, not the daemon's token. A failing `rex` is logged (the exit
status, never its output) and answered `failed`; it never stops the daemon (`guard` around each request). By hand: Rex
running and `hub daemon` on the same Mac, "Watch live" (or `POST /v1/thread-sessions/<ses>/view` with your login) → a tab in "AI Hub"
within a few seconds; quit Rex → `hub runners --json` shows an empty `can_open_views` after the next report and the request is refused.
Tests: `viewer_internal_test.go` (a fake `rex` script: detection found, not found, `whoami` failing, the argv),
`views_internal_test.go` (a fake viewer and a fake hub: once per request, a failing or panicking viewer, a malformed id),
`views_test.go` (the real hub).

## Usage reporting (#297)
After every turn (a thread's, and a sub-agent's) the daemon reports what it used, while it still holds the session
(`report_thread_session_usage`): the model the harness ran, input, output and cache tokens, and the cost when the harness
says. pi runs with `--mode json`, so its event stream carries the usage of every assistant message; the daemon sums
them as the lines pass (`usageScanner`) and keeps nothing else of the stream. Claude Code's work-mode JSON result
carries the cost and tokens (`talk` mode has no JSON output: no usage). A cost pi doesn't know (zero) is left out, never
sent as zero. **Numbers only** (ADR-0012): the request has no field for text, and the daemon never logs the stream.
`hub usage` reads it back. A failed or stopped turn reports what the harness said before it ended.

## Say what you'll do before you act (#608)
When a person's message asks the agent to do something, it first replies in the thread with what it understood and what it
will do, then acts (a rule in `skills/hub/rules.md`, so in the hub skill's stub too). The daemon's prompts carry that rule
**only for turns a person's message started** (`Prompt`, `WorkPrompt`; an item of an agent, an integration or a connector's
wake, #424, gets `AgentPrompt` / `AgentWorkPrompt`): not a sub-agent's prompt (no person talks to it, ADR-0034 `brief`), not
a lead woken because a sub-agent ended, not a reconnect or continue prompt (#572, #340). `skills.RulesInline()` leaves the
rule out, `skills.PersonRulesInline()` has it; goldens: `testdata/core-rules.golden`, `testdata/core-rules-person.golden`.

**The soft check.** Before such a turn the daemon notes how long the harness's transcript is (the files `hub session tail`
reads); after it, it parses what the turn added with the same parsers (`internal/clients/transcript`, `ActedBeforeSaying`).
If a **side-effecting call** comes before the first `hub reply` into that thread (its root or a message that woke the agent, or any message of it: the output of `hub reply` says which thread it replied in), it
reports `report_thread_session_acted_before_saying` while it still holds the session. Side-effecting: `Edit`, `Write`,
`MultiEdit`; a shell command that isn't on the explicit read-only list (`cat`, `ls`, `grep`, `rg`, `find` without
`-delete`/`-exec`, `git status|log|diff|show|…`, `gh … view|list|checks|diff`, `hub read|inbox|memory|…`; a redirect to a
file is a write); a `hub` write (`post`, `react`, `swarm start`, `handoff`, a reply elsewhere). Reading never counts, and a
tool the list doesn't know doesn't either. **The request carries the fact and the tool's name** (`Edit`, `Bash`), never a
command, a path or the plan (ADR-0012). A transcript that can't be found says nothing; a failed report is logged. Nothing
blocks the turn: if the counts show agents still skip the rule, a hard two-phase turn becomes its own issue. The session
shows `acted_before_saying` (turns) and `acted_before_saying_tool`; `hub sessions` prints it as a quiet note.

## Swarms: sub-agents (#175)
A **swarm** is your agent and the **sub-agents** it runs on your machine ([GLOSSARY](../../../../../GLOSSARY.md)). The agent
starts one with `hub swarm start` and adds sub-agents with `hub swarm add <swarm> "<brief>"`; the hub opens a **swarm
channel** (only the swarm writes there, it is in no channel list, archived when the swarm stops) and posts each brief as a
thread in it. Your daemon looks for requested sub-agents every `SwarmPoll` (5s) and, for each one it takes (`start_sub_agent`:
one process wins), runs the harness like a work session: its own worktree (`agent/<thread>`), the owner's own
permission rules, and its own prompt (`Recipe.SubAgentPrompt`: read the brief and do what it asks, report in the thread, never start sub-agents). A sub-agent is a **session of your agent**, not an actor of its own: its messages say
"Anna's agent › sub-agent 2" (`HUB_SESSION_LABEL`), and nobody can mention, message or wake it, because it has no handle. It
runs until the harness exits (`done`, or `failed` on a non-zero exit); `hub swarm stop` makes the daemon stop the harness
(`stopped`). Cost and tokens are reported when the harness says (Claude Code's JSON output and pi's JSON event stream, `--mode json`).
- **Migrations:** sub-agents working in parallel must not pick the same migration number. Take the next free number on
  `origin/main` right before you push (`git fetch`, `ls apps/hub/migrations`), not when you start; `make lint-migrations` fails otherwise.
- **Screenshots:** a sub-agent can't attach images to a PR. Commit them as `docs/screenshots/<issue>-<what>.png` and reference them in the PR.
- **Swarm key (ADR-0029):** a sub-agent runs with your rights, so only **your own work-mode turn** may start one. The daemon gives
  exactly those turns a random `HUB_SWARM_KEY` (env, never argv or logs; never talk mode, a handoff's work or a sub-agent); `hub swarm
  start` and `add` send it (`Hub-Swarm-Key`), the hub refuses `start_swarm` without one (403 `swarm_needs_owner_work`), keeps only its
  SHA-256 on the swarm and accepts `add_sub_agent` only with that same key. The daemon runs sub-agents **only for swarms whose hash is a
  key it issued, and only if the sub-agent was requested while that turn ran** (a key is good only while its turn runs, a few
  seconds of clock skew allowed: a leaked key is useless afterwards). It remembers each key's hash with when its turn began
  and ended in `<user cache dir>/ai-hub/swarm-keys.json` (0600), so a restart keeps them for still-running swarms (a turn that
  was running when the daemon stopped counts as ended then); entries whose turn ended over 7 days ago and that no running
  swarm uses are dropped. Any other requested sub-agent fails with the reason and its swarm stops. Claude Code's talk mode
  also denies `Bash(hub swarm *)`. **Residual risk (ADR-0029, accepted):** an *unisolated* pi talk session has bash and could
  read a running work turn's environment (`HUB_SWARM_KEY`) while that turn runs; `--isolation` closes it.
- **Waking the lead (#195, #219):** the wake prompt names which sub-agents ended (number, `done`/`failed`/`asked`, brief thread; `asked`
  = it ended on a message that ends with `?`). A wake whose turn fails or finds the session held is retried up to `MaxAttempts`
  times in a row with a doubling pause (`LeadWakeBackoff`, 5s); then the next sub-agent ending wakes the lead again. when a sub-agent this daemon ran ends `done` or `failed`, the daemon starts a **work-mode turn of the
  lead's thread** (queued behind that thread's other turns) with the swarm's own `HUB_SWARM_KEY` again, in a new window (a key holds
  one window per lead turn), so the lead can read its sub-agents' threads and `hub swarm add` more. A sub-agent that needs an answer
  posts its question and ends its turn. The raw key of a swarm is kept only while it works (memory and the 0600 state file) and
  forgotten once the swarm stops, so `hub swarm stop` ends the wake-ups. Daemon-only: no hub event or inbox item. Only swarms
  started by this daemon's owner work-mode turns are tracked; a talk turn, a handoff's work or a sub-agent never causes a wake.
- **Directing an idle swarm (#264):** your own work-mode turn in the lead thread of a swarm at work (you answered the lead there) gets
  that swarm's own `HUB_SWARM_KEY` again, in a new window, so `hub swarm add` works. Talk turns, a handoff's work and sub-agents still
  get none, also in a lead thread. Several swarms in one lead thread: the one whose lead turn ended last (ties: smaller key hash).
- **Models (#191):** you choose them in the web (**My agent → Swarm settings**, owner-only: an agent can't pick its own model): one
  for your agent's own turns, one for its sub-agents. The daemon reads them (`get_swarm_settings`) before every turn and sub-agent.
  Anything left empty falls back to `--model` / `HUB_DAEMON_MODEL` and `--sub-agent-model` / `HUB_DAEMON_SUB_AGENT_MODEL` (the
  harness's `--model`; the daemon is per harness, so these are per harness), and then the harness's default. A model name never
  starts with a dash, so it can't be taken for a flag.
- **Stopping a running turn (#191):** "Stop session" in the web asks the holder to stop (`stop_thread_session`). A running turn
  looks for the request every `StopPoll` (5 s) and in every renewal, stops the harness (SIGTERM, then kill) and releases the
  session `ended`; its inbox items are done, not retried. A sub-agent's session stops the same way (or through its lead).
- **Limits (#770):** the hub sets no cap on sub-agents. **One number decides how many run at once: the owner's setting** in the
  web (**My agent → Swarm settings**, any number from 1, 4 until they choose one). A swarm follows it live (raise it and the lead
  can add more at once; a swarm started with `hub swarm start --max-sub-agents n` keeps that cap of its own), and the daemon's
  `--max-sub-agents` / `HUB_DAEMON_MAX_SUB_AGENTS` **defaults to it**: the daemon reads it as it reads the models
  (`get_swarm_settings`, on every poll with a sub-agent waiting; the last number it saw, else 4, when the hub can't be asked).
  Give the flag or the variable and it wins for this machine: that many run here whatever the owner chose, the rest stay
  requested until there is room (or another of the owner's machines takes them). The hub's old `HUB_MAX_SUB_AGENTS` is
  ignored. Sub-agents' posts count in the loop guard
  (their trigger is their brief) and in the agent's write rate limit.
- Sub-agents are work sessions of your agent: they run with your rights, outside `--isolation` like your own work mode.

## Commands from extensions (#430, ADR-0038)
`hub command run` records an invocation for the invoker's own agent (`command.invoked`, `queued`); nothing wakes it. The daemon takes it
from there: it is **not an inbox item**, it goes through the thread's queue like a lead wake (`commands.go`, `commandPrefix`), so it never runs
next to another turn of that thread, and it takes a slot of `--max-parallel`.
- **Pickup:** every `CommandPoll` (5 s) the daemon lists the `queued` invocations of its own agent (`list_command_invocations`: the hub keys it
  by the caller's agent; a session token can't call it) and takes each (`start_command_invocation`: `running`, one process wins). With no daemon
  running, or the runner offline, an invocation waits `queued` and the thread says so (activity `queued`, `runner_offline`, as for a message, #367).
  The extension's folder comes from what `hub extension link` remembered on this machine (`extensions.json`, `Config.ExtensionDir`, read at each
  call). With **several runners for one agent**, whichever takes it first runs it, and fails it when it hasn't the folder.
- **Render locally:** `extmanifest.ReadPrompt` reads the command's prompt file from the folder (re-parsing the manifest: a plain, non-empty, UTF-8
  file under 64 KiB) and `RenderPrompt` fills `{{arg.<id>}}`, `{{thread}}`, `{{invoker}}` and `{{command}}` in one pass (a value holding a
  placeholder is not filled again; values are put on one line). The turn's prompt is `Recipe.CommandPrompt(CommandFrame)`: who ran which command, where to read
  the thread, **the invocation (`cmi_…`)**, how to report (a command that declares an output: `hub command result`, and `hub reply` only to say why the hub refused
  the card; one without: `hub reply`), the hub skill's core rules, then the rendered instructions. **An agent never reads the environment (#819):** Claude
  Code's talk mode allows `Bash(hub *)` and nothing else, so `echo $HUB_COMMAND_CONTEXT_JSON` is denied; `hub command result` without an id and `hub command
  context` read it in the `hub` process (`daemon.CommandContext` is the shape). `HUB_COMMAND_CONTEXT_JSON` (thread,
  message = the thread's root, invoker, arguments, and `references`: the item of each `reference` argument as the hub resolved it, #732) is in
  the turn's environment, never in argv. A reference argument's `{{arg.<id>}}` is its item on one line (`ReferenceLine`:
  `acme/web-app#812 Fix login (open, CI passed)`), not the typed value. **The prompt text never reaches the hub**:
  `TestAQueuedCommandRunsAsAnOwnerTriggerTurn…` records every request the daemon and its harness make and looks for it.
- **The turn:** one turn in the invocation's thread, **talk mode** always (a command never gets work mode here, whatever its effects), in the
  thread's home by the repo cascade, with `HUB_TRIGGER` = the thread. A runner's daemon mints the session token **from the invocation**
  (`create_session_token` with `command_invocation_id`; the hub checks its own record: the agent's, `running`, in this thread): `agent` scope
  (owner-trigger) when the owner asked, `thread` when the agent asked. A `write` command runs only when its owner asked for it: the daemon
  refuses one an agent asked for, and one whose token isn't `agent`. A daemon on a plain agent token has no per-session token (as for any turn).
- **States:** `queued → running → done | failed` (`command.started`, `command.finished`). `failed` carries one sentence, never a path,
  a prompt's text or the turn's output: the extension isn't linked here, the folder or its manifest is no longer valid, the prompt file is missing,
  the command has no thread (a turn needs a thread's session), no checkout of the thread's repo, a session held by another process (tried
  `MaxAttempts` times), the turn failed, or the daemon stopped. A refusal before the turn also says so **in the thread**, as the agent. A usage
  limit or a lost connection waits like any turn (the invocation stays `running`).
- **A failed turn says what the harness reported** (#847, as a talk turn does, #710): the reason is `the turn failed: <the harness's own error text>`
  (one line, cut short, control sequences removed), or `the turn failed (exit status 3)` when it wrote none, and the thread says the same
  (`I couldn't run /ext/cmd: <reason>.`). A **sign-in failure** (the recipe's `SignIn`: `SignInRecipe`, patterns on the harness's error text)
  says what to do instead: ``pi's sign-in to anthropic failed; run `/login anthropic` in pi`` / ``Claude Code's sign-in failed; run `/login` in Claude Code``.
  The hub's secret guard reads both (ADR-0012): what it refuses is replaced by `the turn failed` (the thread adds a pointer to the daemon's log).
- **Not built:** a token scoped to the one run and the operations the manifest declares (ADR-0038 decision 4), a work-mode turn for a command,
  and a command without a thread.
- **A daemon that stopped mid-run leaves no run `running`** (#848): a daemon that is stopped says `failed` itself (`the daemon stopped before the
  command finished`); one that crashed, was killed or lost its machine can't. So when a daemon starts (`endStoppedCommands`, before it takes
  anything) it lists its agent's `running` invocations, ends each one **this runner** took (`CommandInvocation.runner_id`, recorded by
  `start_command_invocation`) that this process isn't running as `failed` with `the daemon stopped during the run; run it again`, and says so in the
  thread. The result card of a failed run offers **Run again**. A run whose thread's session another process still holds (hold not expired) is left and
  looked at again at the next poll, so a restart that overlaps the old process's last seconds ends nothing alive. The hub lets a runner end only the
  runs it took (`403 invocation_of_another_runner`), so a second machine's runs are never touched; a run taken with a token of no runner belongs to a
  daemon with no runner.
- **A removed runner leaves no run `running` either** (#877): it never comes back, so the hub ends the `running` runs it took as `failed` with
  `the runner that ran this was removed; run it again` (`command.finished`, the result card's frame too), whether its owner removed it
  (`hub runners revoke`, `hub daemon login` again on the machine) or an admin deactivated the owner or revoked all their credentials; runs of
  runners removed before the hub did this are ended when it upgrades. Nothing is posted in the thread as the agent. A queued run waits for another
  runner, and a removed one takes nothing more (`403 runner_removed`). A runner that is only offline keeps its runs.

## Recipes (tested versions)
| Harness | Start | Resume | Talk mode |
|---|---|---|---|
| pi 1.6.0 | `pi -p --mode json --session-id <uuid> --no-mcp --no-extensions --tools read,grep,find,ls,bash -- <prompt>` | the same (`--session-id` opens or creates) | read-only tools + `bash`; no MCP tools, no extensions |
| Claude Code 2.1.322 | `claude -p <prompt> --session-id <uuid> --permission-mode dontAsk --tools Read,Grep,Glob,Bash --allowedTools "Read,Grep,Glob,Bash(hub *)"` | `--resume <uuid>` instead of `--session-id` | Read, Grep, Glob and `Bash(hub *)`; everything else denied |

Both recipes reach the hub through the `hub` CLI only (ADR-0029). pi can't allow `bash` for one command only, so
**a woken pi session has bash: your wake approval is the control** (ADR-0029). That's an accepted risk while the hub
is used by a small team who all know each other; isolation (an OS or VM boundary around the harness) becomes
mandatory before `auto` wake for others' messages, external content in threads, work mode or a wider team.
`--no-mcp` keeps your MCP tools out (`--tools` would keep them) and `--no-extensions` your pi extensions and
packages, so a woken session has only the listed tools.

Work mode (a session that may change code, in its own worktree) isn't built yet: the daemon always asks for and runs
talk mode.

## Loop guard (#95)
Woken sessions get `HUB_TRIGGER` (the message they were woken for); `hub` sends it as `Hub-Trigger` with what they
post, so each agent message carries a `hop`: one more than the agent messages that end the thread before it, and
than its trigger; a person's message is 0. Past the agent's `max_agent_hops` (default 4) or its per-thread budget
(`agent_thread_budget`, default 20 agent messages an hour without a person's message) the hub refuses the post with
429 and tells the owners once in the thread. The hub's wake decision denies a wake-up whose answer would already be past
these limits (reasons `agent_loop_limit`, `agent_budget_exceeded`), so the daemon dismisses that item instead of
running a turn. A person's message lets the agents carry on. Agent tokens' writes are also rate limited (60 a
minute by default, `HUB_AGENT_RATE_LIMIT` on the hub, in memory: one hub replica); the daemon's own calls count too.

## Usage limits (#340)
A model account's usage limit (often a rolling 5-hour window) isn't a failed turn: the daemon waits for it and carries on
by itself.
- **Recognising one:** the harness's own error text is matched against the recipe's `Limit` (`LimitRecipe`: `ErrorText` reads it from the
  output, whatever the exit code: pi's final assistant message with `stopReason: "error"` (pi `--mode json` exits 0), Claude
  Code's `result` event with `is_error: true`, else stderr and plain stdout (talk mode) **only when the turn failed**; never the tool output around it;
  `Patterns` say it is a limit, `Resets` pull out the reset time: an epoch, an RFC 3339 time, Retry-After seconds or a
  clock time like `3pm (Europe/Amsterdam)`). The patterns are data in the recipe (ADR-0029). A turn the owner or the
  daemon stopped is never read as a limit. Golden outputs: `testdata/limit` (documented formats, **not** real captures:
  none were in the local session logs).
- **One gate per harness and model** (they share the quota). One limited turn closes it for all *new* turns; running
  turns finish. It opens at the reset the harness gave, else after 15 min, 30 min, 1 h…, **capped at the end of the
  window** of the pause's first limited turn (`HUB_DAEMON_LIMIT_WINDOW` / `--limit-window`, default 5h); a limit after that
  end starts a window anew.
- **Reopening is a probe:** one turn goes first (a lead's if one waits). If it runs `1m` without the limit, or ends, the
  rest follow, leads, then sub-agents, then other wakes, within `--max-parallel` and the sub-agent slots; if it hits the
  limit again, back to waiting.
- **Not a failure:** the limited turn stays inside its turn: `MaxAttempts` isn't touched, a limited sub-agent stays
  `running` (paused, its lead isn't woken), and a lead wake waits at the gate. After the wait the **same session is
  resumed** with a prompt to carry on ("check `git status` and your thread").
- **Visible:** the session is held `waiting` with the note `paused: usage limit until 15:00 (model=…, resume_after=<RFC 3339>)`.
  The owner gets **one ask per pause** (a `choice`, `wait` or `stop`, that expires at the reset, so it closes itself;
  asks can't be cancelled): within the window it only says so; a reset further away than the window asks whether to wait
  or stop, and answering `stop` stops the swarms at work. Without an answer the daemon waits.
- **Restarts:** a daemon that stops (Ctrl-C) leaves the session waiting with its note; on start the daemon reads the
  waiting sessions of its harness back and keeps the gate closed until `resume_after`, then a probe goes first. A
  sub-agent whose daemon stops ends as before (its note goes with it); a restart keeps waiting for the rest.
- **Not built (the owner decides):** pacing before the limit (`HUB_DAEMON_LIMIT_BUDGET`) and a fallback model.

## A lost connection (#572)
A turn the network cut off isn't a failed turn either, and reuses the usage-limit machinery (the paused note, the hold
renewal, one `execGated` loop): `connection.go`, `gate.go`.
- **Recognised** (`cutOffByConnection`), only for a turn that wasn't stopped by the owner or the daemon: the harness's own
  error text matches the recipe's `Network.Patterns` (`fetch failed`, `ECONNRESET`, `ENOTFOUND`, … read like the limit:
  from the harness's error event, never from tool output); **or** the turn failed and the daemon's wall clock jumped
  against its monotonic clock meanwhile (the machine slept: `Config.ClockCheck` 5s, `ClockJump` 30s; the clocks sit
  behind the `Clock` interface so tests move them); **or** the turn failed and the hub doesn't answer a probe (`get_server_info`, the public `GET /v1/info`, through the generated client: the daemon links no `net/http`). A
  failure with none of these stays a failure. A turn that fails before its harness runs because the hub is unreachable
  (claim, token) is treated the same way (`lostConnection`).
- **Not a failure:** `MaxAttempts` isn't touched, a cut-off sub-agent stays `running` (its lead isn't woken), and a
  lead wake is kept (it waits, it isn't retried and counted).
- **One connection for everyone:** the first cut-off turn starts one prober; it probes the hub after 5 s, 10 s, 30 s,
  then every minute (`Config.ConnBackoff`, `ConnProbe`) until the hub answers. Every turn waits first, whatever its
  model, so nothing starts into a dead network; when the hub is back the waiting turns go **leads first**, then
  sub-agents, then the rest. The model provider isn't probed: the harness's own retry on resume covers it.
- **No tight loop when the hub answers but the model provider doesn't:** each session also waits before it resumes,
  and that wait grows over its **consecutive** cut-offs: 5 s, 10 s, 30 s, then 1 min for each one after (`Config.
  ResumeBackoff`, `ConnSleep`), even when the hub answers at once. It is per session (the loop around one session's
  turn) and resets, to 5 s, only after a turn that wasn't cut off. `MaxAttempts` is untouched. `terminated` is in the
  patterns as undici's own fetch-stream error; they only match the harness's error text, never a tool's output.
- **Resumed** in the same session with "your last turn … was cut off by a lost connection; continue where you left off:
  check `git status` and your thread". A turn cut off before its harness wrote anything may never have created its
  session: it starts again under the same session id instead of resuming.
- **Visible:** the session is held `waiting` with the note `paused: connection lost`. No inbox item or ask: the pause
  usually lasts minutes, and an ask for one that lasts over 30 minutes needs a place to be raised while the hub is
  unreachable (it can't be; it would have to be raised on the way back), so it is not built.
- **Not built:** a harness that hangs on a dead connection after a sleep (never exits) isn't killed; it ends on its own
  timeout, which is then recognised as above.

## Keeping the computer awake (#572)
Off by default. The owner's setting is per runner on the hub (`hub runners keep-awake <runner-id> on|off`, owner-only,
`set_runner_settings`, event `runner.keep_awake_set`; Settings → My agent in the web). The daemon reads it with every
status report (`report_runner_status` answers with the runner), at start and every `StatusEvery` (30 s), so a change
applies live. `hub daemon --keep-awake[=false]` / `HUB_DAEMON_KEEP_AWAKE` overrides it for that run (both ways).
- **While a harness runs** (the idle-sleep assertion is held between a harness's start and exit, so not while a turn
  waits for a usage limit or the connection): macOS `caffeinate -i -w <daemon pid>`, Linux `systemd-inhibit
  --what=idle:sleep` around `tail --pid=<daemon pid> -f /dev/null` (ends with the daemon). Anything else, or a missing
  tool, logs one warning and keeps going. It sits behind the `Inhibitor` interface (`awake.go`; tests use a fake).
- **Visible:** the daemon reports `keeping_awake`; `hub runners` shows `keeping awake` in the AWAKE column (and `on` when
  the setting is on but nothing runs); the runner's API view has `keep_awake` and `keeping_awake`
  (`runner.keeping_awake_changed` on the event stream).
- **Promises no more than the OS gives:** closing a laptop's lid still sleeps a Mac (except on power with an external
  display).

## Delivery, restarts and failures
- Items are delivered under a 5-minute lease (#61). The daemon settles an item only after its turn: if it stops or
  crashes first, the item comes back once its lease expires, and the restarted daemon resumes the thread's session
  from the hub. A redelivery of an item it already works on (a long wait for an approval or a long turn) starts
  nothing new: runs are keyed by item id. A turn that finished but whose item wasn't marked done (a crash in between)
  runs once more after a restart; the prompt says to act only on what's new since the agent last replied.
- A turn that hit a usage limit isn't a failed turn: see Usage limits. Nor is one a lost connection cut off: see A lost connection.
- **A harness error is a failed turn** (#710): the harness ended the turn with an error of its own (pi's final assistant message
  with `stopReason: "error"`, Claude Code's `result` with `is_error: true`; read by the same `ErrorText` as the limits, only
  that structured event, never plain output), whatever it exited with (pi's json mode exits 0). It fails like any turn: the session is
  released as `turn_failed` (#279), the log says `turn failed` at `WARN` with the harness's message (so `hub daemon status`
  shows the last failed turn), and the thread gets a reply from the agent, "My turn failed: <message>" (cut at 500
  characters). The hub's secret guard reads it (ADR-0012); a message it refuses is replaced by a note pointing to the log.
  Goldens: `testdata/error`.
- A failed turn (exit code ≠ 0) leaves its items to come back after their lease; after 3 failed turns for an item the
  daemon gives up on it and acks it (it stays in the agent's open inbox). A new session whose first turn failed is
  ended, since the harness may never have created it.
- The log of a failed turn says the exit status and how many bytes the harness wrote, not what it wrote: that output can
  hold anything, secrets included, and the runner doesn't redact (ADR-0012). `hub daemon --debug` adds the last 2 KiB
  as `output_tail` (control sequences removed); use it only while looking into a failure, and don't share that log.
- A thread busy elsewhere: its items come back after their lease and are tried again.

## Isolation (#152, ADR-0029)
Handoffs (#173): the brief of a handoff is approved by the hub (`request_wake` reason `handoff`); work mode for it is
work for someone else, so the daemon runs it only isolated (`execTurn.forOthers`) and without the owner's Claude permission
opt-in. Without `--isolation` it answers in talk mode, and the hub never lets the owner accept as work unless a connected
runner of the agent reports isolation (#182).

`--isolation none|nono|srt` (`HUB_DAEMON_ISOLATION`, default none) wraps the harness of every turn that isn't the owner's
own work mode (talk turns, and work mode for someone else: the brief of a handoff its owner accepted as work, #173)
in an OS sandbox, built per turn (`sandbox.go`):
- **Files:** nono denies reads and writes by default (see its groups below); srt reads everywhere, so the user's home is denied and the plan's
  paths re-allowed. Readable: the system, the harness and node, `hub`, git, the home folder (talk) and the session's own
  token file (a plain-agent-token daemon: the agent token file). Writable: the harness's own HOME (`<user cache dir>/ai-hub/sandbox/<harness>`, holding its sessions so they resume) and,
  in work mode, the session's worktree. The owner's `~/.ssh`, keychain, `~/.config` and harness config are not reachable.
- **Network:** the harness's model providers, the hub (HUB_SERVER's host, or its loopback port) and `--isolation-allow-domain`.
- **Environment:** built from scratch (`env`), not the daemon's. pi gets a copy of its `auth.json` in its own config dir
  for as long as isolated pi turns run: the copy is reference-counted, made by the first live turn and deleted by the last (#480). A token pi refreshes in it is not written back to the owner's login. Claude Code's login is in the keychain, which a sandbox can't read, so it needs
  its own token (`claude setup-token`, in a 0600 file via `--claude-token-file`/`HUB_DAEMON_CLAUDE_TOKEN_FILE`, or in
  `CLAUDE_CODE_OAUTH_TOKEN`/`ANTHROPIC_API_KEY`); the daemon refuses to start with `--isolation` and claude-code without one.
- **srt and a hub on this machine:** refused at start (exit code for bad configuration). srt can't limit loopback to the
  hub's port: `allowLocalBinding` opens every loopback port (srt 0.0.83), so the sandbox would reach every local service. Use
  `--isolation nono`, or a hub that isn't on this machine (127.0.0.0/8, `::1`, `localhost` and names resolving only to
  loopback count as this machine). srt with a remote hub is unchanged.
- **Fail closed:** a missing sandbox binary at start refuses to start; a wrap that fails at a turn fails the turn.
- The runner reports its isolation (name, version) with its inventory: `hub runners`, the cockpit.
- Install: `brew install nono` (macOS; Linux see nono.sh) or `npm i -g @anthropic-ai/sandbox-runtime`.
- **nono's own groups (#183):** by default nono adds broad groups of its own. On macOS `system_read_macos` reads all of
  `/private` (so `/tmp`, `/var/folders`, `/private/var`) and `/Applications`, and `system_write_macos` writes `/tmp` and
  `/var/folders`. The daemon runs nono with a per-turn profile (`nonoProfile`) that excludes those groups
  (and `user_tools`, `homebrew_macos`) and shares no working directory, so a turn gets exactly the plan's paths and its own
  `TMPDIR` (`<its home>/tmp`). The test reads a canary in the shared temp dir. One side effect: Apple's `/usr/bin/git`
  shim prints "couldn't create cache file" warnings to stderr (it wants `/var/folders/.../T`); git works. nono 0.83.0 needed.
- **nono on Linux (Landlock), tried in Docker (nono 0.83.0, aarch64, kernel 7.2, Landlock V10):** works. Files default-deny
  (`/tmp` and other paths are denied unless in the plan), the domain allowlist through nono's proxy, a direct connection
  to an IP is refused, and `--open-port` opens only that loopback port (another loopback port is refused). Files need
  Landlock (kernel 5.13+); native TCP rules need ABI v4 (kernel 6.7+), older kernels fall back to seccomp for the network
  (nono's `auto` mode). Not tried: those older kernels, and the daemon's whole loop on Linux (CI has no nono).
- **srt and loopback:** srt 0.0.83 has no per-port loopback rule (`allowLocalBinding` opens every port; its proxy can't help because srt sets `NO_PROXY` for loopback), hence the rule above: srt only with a hub that isn't on this machine (owner's decision, #183).
- Other gaps: the model login of pi is a copy, not nono's credential proxy; the hub-side
  guard ("requires a runner that reports isolation") are not built.

## Limits
- One turn per wake-up: long work belongs in a swarm, not in a woken session.
- "Context too large" isn't detected: restart the thread's session with `hub sessions restart <thread>`.
- Repo selection: a thread's repo comes from the cascade above; a repo no home has is refused, not guessed (#518).
- Run one daemon per agent: a harness keeps its sessions on the machine that ran them, so a second daemon (another
  machine) could take a thread whose session it doesn't have. Runners are registered and visible (#11), but the
  hub doesn't route a thread to the runner that has its session yet.

## Tests
`daemon_test.go` drives the loop against a real hub with `testdata/fakeharness`, a small Go program that stands in for
pi and Claude Code (it records how it was run and replies in the thread): no model is called in tests or CI.

Each test owns its hub, database, daemon and folders, so they call `t.Parallel()`, at most four at once (`maxParallel`:
under `-race` more only wait on each other; `-parallel` overrides it). Only a test that sets the environment (`t.Setenv`)
runs alone. No test sleeps to wait (#749): a turn that must still run while the test acts waits for the test to release
it (`hold`, `$FAKE_HARNESS_HOLD`), a clock the test moves stands in for grace periods and resets, and a test injects a
short interval where the daemon's default is seconds (`ResumeBackoff`, `Poll`). A short sleep is left only to show that
nothing happens.
