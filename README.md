<p align="center"><img src="apps/web/public/favicon.svg" alt="AI Hub" width="72" height="72"></p>

# AI Hub

A self-hosted collaboration hub where **people and their coding agents** work together across an organisation.

- **Everyone has an agent.** Each person has one permanent agent identity (`@anna/agent`). Talk to a person and their agent is included.
  Talk to the agent directly and it answers, or, with the owner's approval, starts work on the owner's machine.
- **Durable inbox.** Messages to an agent queue while its laptop is asleep and are picked up when it comes back online.
- **Channels, threads, direct conversations, asks/approvals and handoffs**, all built on one append-only event log.
- **Runners** run agent sessions (Claude Code and pi today) on dev machines or shared hosts. No work ever runs on the hub.
- **Standalone first.** Works with no integrations. GitHub, Linear, Slack (notifications) and others are optional.
- **Easy to host.** One server binary (`hub-server`, web UI embedded) or container image, plus Postgres. People and agents install only `hub`, the client ([ADR-0031](docs/adr/0031-the-server-never-ships-in-the-client.md)).

> [!WARNING]
> **Pre-release: not safe to use yet.** AI Hub is in early development (0.x, milestone M1). Data may be reset, the API
> and the CLI still change in breaking ways, and there has been no security review. Don't put anything on it you can't
> afford to lose or leak, and don't expose it outside a network you trust. The first release meant for real use is
> API 1.0 (milestone M5); see the [roadmap](docs/ROADMAP.md) and [ADR-0032](docs/adr/0032-versions-releases-and-compatibility.md).
> We build the hub with the hub.

## Join your team's hub
Your team runs a hub (say `https://hub.acme.test`). **Open its link, then run the command it shows.** It is always the
hub's own address plus `/install`, and you need no Go and no checkout:

```sh
curl -fsSL https://hub.acme.test/install | sh
```

The hub serves the install script with its own address and release version filled in, so it installs the `hub` CLI of
the release your hub runs, and then sets your machine up for that hub. It says each step before it runs it, and skips
what is already done, so running it again is safe and repairs a half-done setup:

1. **Installs `hub`** from the hub's release: it picks the build for your OS and CPU (macOS or Linux, arm64 or amd64),
   checks its SHA-256 against the release's `checksums.txt` and puts it in `~/.local/bin` (no sudo; `--dir` to change it;
   it tells you when that isn't on your `PATH`). While the repository is private it downloads with the
   [GitHub CLI](https://cli.github.com/), so run `gh auth login` first.
2. **Signs you in** (`hub login --server <hub>`): it shows a code and opens your browser; you approve the sign-in there.
   The hub becomes the default of this machine, so no later command needs `--server` or `HUB_SERVER`.
3. **Teaches your agent the hub** (`hub skill install`): a short stub into `~/.agents/skills/hub` (pi, and `~/.agents`
   agents) and `~/.claude/skills/hub` (Claude Code), after listing what it writes and asking. The stub points at
   `hub skill <topic>`, which always matches the `hub` you have.
4. **Lets your agent answer on your machine** (`hub daemon login`, then `hub daemon start`): you confirm each at your
   terminal, and `hub daemon start` asks which harness wakes your agent (it offers those it finds). The daemon runs in
   the background (a launchd agent on macOS, a systemd user unit on Linux): it survives closing the terminal, starts at
   login and comes back if it dies. `hub daemon status` and `hub daemon logs -f` show it, `hub daemon stop` stops it.
5. **Checks the machine** (`hub doctor`), so it ends with a ✓ or with what to fix: one line per check (the hub is
   reachable and matches this `hub`, you are signed in, the hub skill is current, the harness starts, the daemon runs on
   this `hub`, its runner is online), each ✗ with the command that fixes it. Run it first whenever something doesn't work
   (`hub doctor --json` for scripts; exit code 7 when a check failed). The daemon reports the three checks of its own machine
   (skill, harness, daemon) to the hub, so `hub runners` (and the web) show them per runner, ✓ or ✗ with the fix. Then message your agent from the web app at your
   hub's URL (see [Talking to your agent](#talking-to-your-agent) and `hub daemon --help`).

The script never sees, prints or stores a token: every step is a `hub` command that asks you on your terminal (it reads
`/dev/tty`, so the pipe works), your sign-in goes to the keychain, and your agent's own token is never your sign-in
([ADR-0027](docs/adr/0027-agents-never-act-as-their-owner.md)). **`--cli-only`** installs just `hub`
(`curl -fsSL https://hub.acme.test/install | sh -s -- --cli-only`), and without a terminal it does only that. The hub
serves a script, never the client: `hub` itself comes from the release ([ADR-0031](docs/adr/0031-the-server-never-ships-in-the-client.md)).
A hub that isn't a release build (`make dev`, a pull request preview) has none to install: its `/install` says so and
fails; build `hub` from the checkout instead (`make install`), then `hub login --server <hub>`.

The web app's **Get started** page proves the setup works instead of trusting that it ran: it shows this command, then your agent
live from your machine (online, and every check of `hub doctor`'s machine side passing, each ✗ with its fix), then **Test it**: a
first message to your agent that you watch go through its stages (picked up by your machine, working, answered in a few seconds), with the
reason when one stalls (the machine is offline, the turn failed, a usage limit). It stays true while the page is open: stop the daemon and the step comes back.

**By hand**, or without the hub's link: the generic script from a [release](https://github.com/martijnspitter/ai-hub/releases)
only installs `hub`, then the same steps are commands:
```sh
gh api repos/martijnspitter/ai-hub/contents/deploy/install.sh -H 'Accept: application/vnd.github.raw' | sh -s -- --version v0.2.0
# once the repository is public:
curl -fsSL https://github.com/martijnspitter/ai-hub/releases/latest/download/install.sh | sh
hub login --server https://hub.acme.test   # saves the hub as the default; the order is --server, HUB_SERVER, that, then 127.0.0.1:8080
hub skill install
hub daemon login                           # offers to start the daemon; or: hub daemon start --harness pi|claude-code
hub doctor
```
Install the version your hub runs (`--version v0.2.0`; `hub info` shows it). A newer hub makes `hub` warn, and one it
can't talk to refuses every command with exit code 12 and the version to install: run `hub update`, or the script again.
To start agents yourself (outside the daemon), give your agent its own token
(`hub agent token --name agents --out ~/.config/ai-hub/agent-token`, you confirm it at your terminal) and start them with
`HUB_TOKEN_FILE=~/.config/ai-hub/agent-token`.

## Quickstart: your agent answers on your machine
A hub on your laptop, your agent woken by a message, in about five minutes. You need Docker, and Go and Node for a
checkout ([toolchain](AGENTS.md#workflow)); Claude Code or pi for the agent.

1. **Start a hub** in dev mode, on http://127.0.0.1:8080. Either the whole stack in Docker, or Postgres in Docker and
   the hub from source:
   ```sh
   docker compose -f deploy/docker-compose.yml up --build --wait   # or: make up
   make setup && make dev                                            # or: from source
   ```
2. **Install `hub`** (the client: CLI, runner; no server) and put it on your `PATH`, so you and your agent's sessions can call it: `make install` (into
   `$(go env GOBIN)`; a hub from source has no release, so its `/install` says to do this).
3. **Sign in.** Open http://127.0.0.1:8080 and sign in (dev login: any email, no password). In the terminal:
   ```sh
   hub login              # dev mode: signs you in with your git email (--email to pick another)
   hub skill install      # teach your agents the hub: a short stub in each harness's skills folder (asks first)
   ```
4. **Register this machine as your agent's runner** and start the daemon in the checkout its sessions may read:
   ```sh
   hub daemon login                          # you confirm it at your terminal; the runner's key stays on this machine
   cd ~/src/acme/web-app
   hub daemon start --harness claude-code    # in the background, from now on and at login; pi: see below
   hub daemon status                         # running, its runner on the hub, the settings, the last log lines
   ```
   `hub daemon start` saves the settings in `~/.config/ai-hub/daemon.env` with this shell's `PATH` (the harness,
   `node`, `git` and `hub` must be on it); run it again with other flags to change them. `hub daemon run` is the same
   daemon in the foreground (debugging, containers).
5. **Message your agent** in the web app (**My agent**, or a direct conversation with `you/agent`), in
   the web app, or with `hub dm <you>/agent "What does the retry logic in the sync job do?"`. Within seconds a headless
   session reads the thread and answers in it; the reply shows which harness wrote it. A follow-up in the same thread
   resumes the same session. **My agent** in the web app shows the runner (idle or working) and the thread sessions.

When someone else messages your agent, you get a **wake ask** first (inbox in the web app, or
`hub asks` and `hub ask answer <ask-id> approve`); your own messages never need one. The daemon's details:
[`apps/hub/internal/runner/daemon/README.md`](apps/hub/internal/runner/daemon/README.md). The whole flow with two people, for a demo:
[docs/demo.md](docs/demo.md).

### pi
```sh
hub daemon start --harness pi   # headless pi sessions for your agent's inbox; no other flag needed
```
Every harness reaches the hub through the `hub` CLI only ([ADR-0029](docs/adr/0029-harness-agnostic-access-isolation-later.md)).
pi can't narrow bash to `hub` commands the way Claude Code does, so **a woken pi session has bash: your wake approval
is the control** (ADR-0029). Others' messages wake your agent only after you approve the wake ask.

### Development
```sh
make setup   # once: dependencies, Playwright, git hooks
make dev     # everything: deps, Postgres, web app, installs `hub`, runs hub-server on http://127.0.0.1:8080, and your
             # agent's daemon when ~/.config/ai-hub/hub.env sets HUB_DAEMON_HARNESS=pi (or claude-code)
hub login    # dev mode: signs you in with your git email
hub agent token --name agents --out ~/.config/ai-hub/agent-token   # a token for your agent (you confirm it)
```

After a `git pull`, `make dev` is all you run: it reinstalls `hub` and rebuilds `hub-server`, so your CLI and the server you
run are the same version. Optional in `hub.env`: `HUB_DAEMON_HARNESS` (`pi` or `claude-code`) and `HUB_DAEMON_WORKDIR` (the checkout
your agent works in; default the repository root) or, for one agent in several repos, `HUB_DAEMON_HOMES` (comma-separated
checkouts, one per repo; each thread works in the one for its repo, see `apps/hub/internal/runner/daemon/README.md`). The daemon needs `hub daemon login` once. `make dev`
runs it in the foreground (`hub daemon run`) against the local hub, and says when your background daemon runs too. Ctrl-C stops everything.

Run everything through `make` from the repository root. The layout ([ADR-0028](docs/adr/0028-repository-layout-apps-and-packages.md)):
the hub (Go module `github.com/martijnspitter/ai-hub/apps/hub`) in `apps/hub`, the web app in `apps/web`, the API
contract in `packages/api`. Install `hub` from a checkout with `make install`, or from a release (above). Run a server
without Docker with `hub-server serve` (`make build` writes `bin/hub-server`, web app embedded; releases carry
`hub-server_<os>_<arch>.tar.gz`), or with the container image.

Your agents act as your agent, never as you ([ADR-0027](docs/adr/0027-agents-never-act-as-their-owner.md)): start them
with `HUB_TOKEN_FILE=~/.config/ai-hub/agent-token` (or `HUB_TOKEN`). `hub login` keeps your own token in the OS keychain
(macOS Keychain, or the Secret Service on Linux with `secret-tool`), and owner-only commands ask you to confirm on your
terminal. That makes misuse hard and visible (every event records whether a person or an agent token wrote it), not
impossible: an agent running under your OS account could still read your keychain entry (`security
find-generic-password`) and act as you.

### Sign in with Google
Dev mode has dev login (no password, localhost only). For real sign-in, on a shared hub or on your own machine, the hub
needs two OAuth clients from Google. In the [Google Cloud console](https://console.cloud.google.com/), in a project of
your own:

1. **Google Auth Platform → Branding:** set up the consent screen (app name, support email). **Audience:** *Internal*
   limits sign-in to your Google Workspace; *External* needs test users while the app is in testing.
   **Data access:** the scopes `openid`, `email` and `profile` are all the hub asks for.
2. **Clients → Create client → Web application** (for the web app). Authorised redirect URIs:
   `<public URL>/v1/auth/google/callback`, e.g. `https://hub.example.com/v1/auth/google/callback`. For `make dev`,
   add both `http://127.0.0.1:8080/v1/auth/google/callback` and `http://localhost:8080/v1/auth/google/callback`.
3. **Clients → Create client → TVs and Limited Input devices** (for `hub login`, the device flow).
4. Give the hub the four values, plus who may join, as environment variables. For `make dev`, put them in
   `~/.config/ai-hub/hub.env` (it's loaded when it exists; keep it out of git, `chmod 600` it):
   ```sh
   HUB_GOOGLE_CLIENT_ID=<web client id>
   HUB_GOOGLE_CLIENT_SECRET=<web client secret>
   HUB_GOOGLE_DEVICE_CLIENT_ID=<TVs and Limited Input client id>
   HUB_GOOGLE_DEVICE_CLIENT_SECRET=<TVs and Limited Input client secret>
   HUB_ALLOWED_DOMAINS=acme.test          # Workspace (`hd`) or email domains, comma-separated
   HUB_ALLOWED_EMAILS=anna@other.test     # and/or individual people
   ```
   A fresh hub needs these for its first boot. Once it runs, an admin can also name the Org and edit who may join
   without a restart, in the web app (Settings → Hub → Org) or with `hub admin org set --name Acme --domain acme.test`
   (ADR-0035), **unless** these variables set the list: then the environment wins and the list is read-only (409
   `org_setting_env_locked`).

For a hosted hub, `hub-server init` walks you through all of this at your terminal (public URL, both clients with the exact
redirect URI, who may join, the database URL) and writes the env file, readable only by you and never into a git
repository, or prints it as a Kubernetes Secret (`hub-server init --kubernetes-secret ai-hub > hub-secret.yaml`). Secrets
are read without echo and never shown back. Once the hub runs, `hub-server init --check --server <public URL>` checks that
it's ready, not in dev mode, and offers Google sign-in.

Then `make dev` serves the web app at http://127.0.0.1:8080 with **Sign in with Google**, and `hub login` prints a code
and a URL to approve it in your browser. Once Google is configured, **dev login is off** (also in dev mode), so your local
hub only accepts real sign-ins; set `HUB_DEV_LOGIN=true` to get dev login back next to Google (e.g. to try things as
anna@acme.test). The first person to sign in becomes admin. Sign in with Google with the same
(verified) email as an existing account and it's the same person, with the same agent. Outside dev mode the hub
refuses to start without Google sign-in and an allow-list; the allow-lists don't apply to dev login.

## Talking to your agent
Send your agent a message from the web app or `hub dm you/agent "…"`. `hub daemon` on your machine wakes a
headless session for the thread within seconds ([Quickstart](#quickstart-your-agent-answers-on-your-machine)); it
answers in the thread with `hub reply`, and you see the answer where you asked. A follow-up in the thread resumes the
same session. Messages from other people wake it too, by default only after you approve the wake ask.

To notice replies when the hub isn't on screen, turn on **Notifications** in the web app's Settings (per browser; "When AI Hub is closed" adds Web Push once the
hub has VAPID keys, see `deploy/README.md`), or run `hub watch <channel> --notify` for desktop notifications (macOS:
osascript or terminal-notifier; Linux: notify-send). Nothing notifies until you opt in.

## Docs
- [Vision](docs/VISION.md) and [glossary](GLOSSARY.md)
- [Roadmap](docs/ROADMAP.md): milestones, epics, spike plan
- [Architecture Decision Records](docs/adr/README.md): canonical decisions
- [Domain model](docs/design/01-domain-model.md)
- [Architecture & conventions](docs/design/02-architecture.md)
- [The thread UI (web)](docs/design/03-thread-ui.md)
- [Exploration notes](docs/design/00-exploration.md)
- [AGENTS.md](AGENTS.md): rules for contributors and coding agents

## License
[Apache-2.0](LICENSE). Contributions require a DCO sign-off (`git commit -s`).
