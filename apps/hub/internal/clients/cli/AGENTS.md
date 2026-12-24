# internal/clients/cli — the `hub` command

- **No `net/http` here** (depguard). Talk to the hub only through the generated client (`internal/shared/client`);
  hand-written helpers live in `internal/shared/client/session.go` (credentials, Hub-* headers, status constants) and
  `internal/shared/client/events.go` (`FollowEvents`: reads the SSE event stream).
- Every command supports `--json`. Human output goes to stdout, errors as `error: …` + `hint: …` to stderr.
- **Exit codes are a contract** (`exitcode.go`): only add, never renumber. API problems map to them in `client.go`
  (`exitCodeFor`); the hub skill documents them for agents.
- Writes send a fresh Idempotency-Key per invocation (`--idempotency-key` to retry).
- Message text: args, or stdin with `-` / when piped (agents use heredocs). Cards: `--card <type>=@file.json` or
  `=-` (then the text must be in args). Output prints a card's `text` from the hub; `hub watch` reads event payloads,
  which hold only card data, so it renders them with `internal/shared/cards` (the one text renderer).
- **Text from the hub is sanitized** (`internal/shared/termsafe`, #116): `runWith` wraps stdout and stderr, so control
  characters and bidi controls in what a command prints show visibly (`<U+001B>`, `<U+202E>`). `--json` stdout is
  data and passes unchanged.
- **An agent's ask carries its context** (#609, `asks_file.go`): `hub ask create --from-file` reads one Markdown file (front
  matter, then `## Context`, `## Option: <label>`, `## Recommendation`, `## No code`; `hub ask template` prints it, a test parses it).
  The CLI doesn't enforce what an agent must hand over: the server does (422 `ask_context_incomplete`, its hint is shown).
  Keep the template complete, or agents copy an incomplete one.
- **No server code** (ADR-0031): `hub` must not link `internal/server` (depguard + `make lint-boundaries`). `serve`,
  `healthcheck` and `init` live in `internal/server/command` (`hub-server`); exit codes are in `internal/shared/exitcode`.
- Tests run commands through `run(t, args…)` (`runWith` with `testSystem(t, …)`) against a real server (`startHub(t)`).
  Every command pays for what it does before it runs, and the tests pay it under `-race`: never parse the whole embedded
  spec (770 KB of YAML; `apispec.InfoVersion` reads only its `info` block). That parse was a third of this package's test
  time (#880).
- **The environment is read through `system.getenv`** (`sys.env(name)`; `osSystem` wires `os.Getenv`, `os.Environ`): never
  call `os.Getenv` in non-test code. Tests set it per test with `setenv(t, "HUB_SERVER", …)` (`testenv_test.go`), never
  `t.Setenv`, which forbids `t.Parallel()`; each test also gets its own `HUB_CONFIG_DIR`. Add `t.Parallel()` to a test
  unless it touches process-global state (`t.Setenv("PATH"|"HOME", …)`, the working directory, a fixed port).
- **The default hub** (`defaultserver.go`, #799): `hub login --server <url>` saves the hub as this machine's default in `config.json` in the
  config dir (a setting, not a secret). `serverURL` is the one place that resolves a hub, for every command and `hub daemon` alike: `--server`,
  then `HUB_SERVER` (the daemon's `daemon.env` fills it in beneath the environment), then the saved hub, then `http://127.0.0.1:8080`. Only an
  explicit `--server` saves (a `HUB_SERVER` set for one shell never overwrites the default); `hub logout` forgets the token, not the hub.
  **`deploy/install.sh`** (served by every hub at `/install`, `internal/server/installscript`) runs these commands as its setup steps and skips
  a step by reading their answers: the exit code of `hub whoami` and the lines `hub skill status` and `hub daemon status` print
  (`Runner <id> on <hub>: <presence>`, `Background daemon: running`). `install_contract_test.go` pins those, and the script's greps with them:
  change a line and the script together.
- **Versions** (`version.go`): `newSession` sends the API version this CLI was built from as `Hub-Client-Version`; an
  incompatible hub refuses with `client_incompatible` (exit code 12), and a CLI older than the hub warns once on
  stderr. `hub info` and `hub login` check `get_server_info` themselves; `hub logout` sends no version, so signing out
  works against any hub. Tests pretend to be other versions with `runAs`.
- **The token decides who the CLI acts as** (ADR-0027): `HUB_TOKEN`, else `HUB_TOKEN_FILE`, else the person token from
  `hub login`. There is no `--as`; a set `HUB_AS` is refused, because an agent following old instructions would act
  as its owner.
- `hub login` keeps the person token in the OS keychain (`tokenstore.go`: macOS `security`, Linux `secret-tool`, token
  on stdin, never in argv), else in `credentials.json` (0600) with a warning. With `HUB_CONFIG_DIR` set it always uses
  the file, and `TestMain` sets it for the whole package: **tests never touch the real keychain**.
- **Owner-only commands** (`hub agent token`, `hub tokens revoke`, the people and repo changes under `hub admin` (`hub admin repos add|remove`; reading is `hub repos`, open to agents), `hub ask answer`,
  `hub agent policy set`, `hub runners keep-awake`, `hub runner repos set`, `hub extension offer|withdraw`, `hub command off|on`, `hub daemon start` when it installs the service or
  changes its settings, `hub daemon uninstall`) confirm on a terminal (`confirmOwnerAction`):
  prompt on stderr, answer from stdin, refused when stdin isn't a TTY (agents' tool shells aren't). Never add a
  `--yes` flag: agents would pass it. Tests use `runAtTerminal`.
- **`hub update` and the new-version notice** (`update.go`, `internal/clients/selfupdate`, ADR-0032): the HTTP lives in
  `selfupdate` (no `net/http` here). Releases come only from GitHub (`martijnspitter/ai-hub`) over HTTPS; the archive's
  SHA-256 must match the same release's `checksums.txt`, and the binary is written next to the running one and renamed.
  Where releases come from is `updateSystem.source`, set by code (tests use an `httptest` server): never a flag or env var.
  The daily check runs in the background and a finished command waits at most `exitWait` for it (strict budget); it
  records the attempt first, so failures aren't retried until tomorrow. The notice is silent with `--json`, when stderr
  isn't a terminal, with `HUB_NO_UPDATE_CHECK=1`, in agent sessions (`HUB_HARNESS`), and on dev builds. Tests leave
  `system.updates` nil unless they test this.
- **`hub session tail`** (`session_tail.go`, `internal/clients/transcript`, #400): reads the harness's own transcript files on
  the runner machine; the hub is asked only for the session, its harness, `resume_id` and runner. Never send transcript text
  to the hub. An id that isn't among the caller's agent's sessions is exit 5 whether or not it exists (no probing).
- **Program status** (#707, `program_status.go`, `internal/clients/termstatus`): `hub session tail --follow` and `hub daemon run` report their
  state to the terminal with OSC 7501 (the Program Status Protocol, revision 0.4; the package cites the definition). It writes to the **raw**
  stdout (`options.status`, via `opts.progress()`; termsafe would show the ESC bytes), only when `system.isTerminal` says it is a terminal,
  never with `--json` or `HUB_NO_PROGRAM_STATUS=1`. Only a state and a short reason the hub already shows (`daemon.PausedReason`: a session's
  note can hold more, so only known reasons pass), never message text. Tests use `sys.isTerminal`.
- **`hub skill`** (`skill.go`, `internal/clients/skills`, #607): the skill is `skills/hub/` (edit there, never the embedded copy; `make assets`):
  `core.md` (what `hub skill` prints: overview, the rules, the generated topic list), `rules.md` (the core rules: one source for the
  stub, `hub skill` and the daemon's prompts, `runner/daemon/core-rules.golden`), `topics/<name>.md` (one per entry of `skills.Topics()`;
  a test checks both ways) and `SKILL.md` (the stub, checked in with the rules written out; a test keeps it equal to `rules.md`).
  **A new core rule goes into `rules.md` and the stub together** (#608's "say what you'll do before you act" goes there), then update the
  golden; a new topic is a file plus an entry in `Topics()`. An unknown topic is exit 2 with the list. Install, status and uninstall
  take their home folder from `HOME` through `sys.env`: tests set a temp one, never the real `~`. The stub carries the version that wrote
  it (a marker line); a hub skill folder with no marker, or that is a link, is never written or removed. `hub login` and `hub daemon login`
  offer the stub on a terminal (best effort, one question), `hub update` runs the new binary's `hub skill install --refresh`
  (`updateSystem.refreshSkill`), and `hub daemon` warns once at start when it is missing or stale.
- **`hub design post` and `hub artifact get|withdraw`** (`design.go`, `artifact.go`, ADR-0039, #786): `design post` reads and checks **every file
  before it sends anything** (1 MiB, UTF-8, name and rationale lengths, one `--name` per file: the hub's limits, named by file), takes
  the thread from `--thread` or `HUB_TRIGGER` (either may be any message in it), posts each file with `post_artifact` and then replies once
  with the `design@1` card (a thread root can't carry it). Each request has its own Idempotency-Key, `<base>-<n>`; when one fails after others
  were posted the error lists their ids and says to run the same command again with `--idempotency-key <base>`, which posts nothing twice.
  **The web route that opens a design (`/designs/<art_id>`) is in `designURL`, one place**; `hub read` prints a link per design under the card
  (`writeDesignLinks`; the card's text version itself comes from the hub). `artifact get` writes the content **byte for byte** when stdout is
  redirected (`options.raw`, `contentOut`) and through termsafe only on a terminal: sanitizing a redirect would corrupt the file the next
  version starts from. The artifact problem codes map to exit codes in `artifactProblems` (`client.go` `exitCodeFor`).
- **`hub diff post`** (`diff.go`, `internal/clients/gitdiff`, ADR-0036, ADR-0039, #443): computes a diff with the **local `git` program only**
  and posts it as an artifact of kind `diff` (`DiffContentV1`), then one reply with the `diff@1` card (`gitdiff.Card`: the same document's
  counts and first 20 files, ≤ 8 KB), with design post's keys (`<base>-1` the artifact, `<base>-0` the reply). `gitdiff` asks git which files
  changed (`git diff` against the merge base, `ls-files --others --exclude-standard` for new ones): **never walk the disk, never read a
  path git ignores**; git runs with pinned settings (no prefix, color, relative or external diff; `GIT_DIR`-style variables dropped).
  The patch is parsed as a stream by the hunk header's counts (a row that looks like `--- a/x` is a row). Collapse rules (`rules.go`):
  `--exclude` > lock > generated (name, a marker in the first rows, `.gitattributes linguist-generated`) > binary > large (over 2,000 rows
  or a row over 2,000 characters, which the hub refuses rather than cuts): counts stay, rows go. **The document is checked against
  the hub's limits before anything is uploaded** (`limits.go`: 2 MiB, 500 files, with the biggest files and an `--exclude` example).
  `--commit` and `--range` refuse (exit 2) when they end at the checked-out commit and tracked files have uncommitted changes (the
  document would silently leave them out); `--worktree` marks its head `dirty` (no sha). `--pr` fetches `origin`'s `pull/<n>/head`;
  `gh` (`system.gh`; nil in tests unless a test fakes it) names the base branch and the title, without it the default branch is used and
  stderr says so. **There is no local secret pre-scan: the guard is the hub's** (ADR-0012); on `secret_detected` the CLI maps the
  problem's `/files/<i>/…` pointer to the path and prints `--exclude '<path>'` (`gitdiff.ExcludeExample`), never a value. A new collapse reason or
  source is a spec change first. Tests build real temporary git repositories (`gitdiff/gitrepo_test.go`) and check the document with the
  server's own `domain.CheckDiff`; `diff_test.go` posts to a real hub and reads the stored document back.
- **`hub diff compare`** (`diff_compare.go`, #849): `compare <earlier art_…> (<later art_…> | v<m>..v<n>)` calls `get_diff_comparison` (the hub asks the source, once per pair) and prints the
  counts and files of the change between the two versions' heads, with the link and `hub artifact get <art_…>` for the rows; `--json` prints the artifact. No local git: the hub's
  hints are the way out (`comparison_needs_commits`, `comparison_not_available` with the `hub diff post --range` to run, `comparison_history_rewritten`). Exit 4 for those, 2 for
  `invalid_comparison`, 10 for `github_unavailable`. The success path is tested against the fake GitHub in `internal/server`; `diff_compare_test.go` has the errors and the output.
- **`hub extension` and `hub command`** (`extension.go`, `command.go`, `internal/shared/extmanifest`, ADR-0038, #430): `link` reads
  `hub-extension.toml` on this machine (`extmanifest.Load`: unknown keys, link handlers, hooks, schedules, connectors and script commands are
  refused) and sends the hub the declared catalog only. **A prompt's text and its path never leave the machine**: the request type has no field
  for them, and `TestLinkingAnExtensionTellsTheHubTheCatalogAndNeverThePrompt` records every request body. The folder is remembered in the
  config dir (`extensions.json`, per server). Linking and unlinking are person-only (the hub refuses agent tokens); `list` and `run` are open to
  agents, `run` only queues an invocation (the hub wakes nobody; the daemon on the agent's runner takes it, `runner/daemon/README.md`, and finds the folder through `linkedDirFor`, which reads `extensions.json` at each call). The manifest's TOML library is used in `extmanifest.Parse` alone. **`hub extension offer <folder>`** (`extension_offer.go`, #738) is the one place a prompt's text leaves the machine, on purpose:
  an admin offers the folder to everyone, so the hub holds its prompts; `withdraw`, `list --hub` and `hub command off|on` go with it. **`hub command result <cmi_…> --from-file`**
  (`command_result.go`, #752) posts a command's answer as JSON (`-` = stdin; checked to be JSON, at most 1 MiB, before it is sent); the
  hub checks its shape and names the field, and `--if-match` replaces it while the run lasts. `hub command show` prints the declared
  `[commands.output]`.
- **`hub doctor`** (`doctor.go`, #798, `internal/runner/setupcheck`): six checks, one line each (✓, ✗ with `fix: <command>`, or – skipped
  when an earlier check makes it moot: an unreachable hub skips sign-in and runner). `--json` is `{ok, checks: [{id, status, detail, fix}]}`
  with the ids and statuses of `setupcheck` (stable: add, never rename); exit 7 (`ExitConfig`) when one failed, 0 otherwise. The checks that
  need no hub (skill current, harness found and starts, daemon service installed + running + on this binary) are in `setupcheck`, which the
  daemon imports to report them in its inventory (`daemon_setup.go`: ids, statuses and fixes only, `hub runners` shows them): they take their seams as arguments (service manager, `system.exec`, PATH, home) and
  never print a token. The three that ask the hub (reachable and compatible, signed in, runner online) are in `doctor.go` and reuse `hub info`'s
  `compatibilityWith`, whoami's `GetMe` and `daemon status`'s `runnerStatus`. A new check is an id in `setupcheck.IDs()`, a label in
  `doctorLabels` and a test for its pass and its fail. Tests start no program: they set `system.exec`.
- **`hub daemon` in the background** (#686, `daemon_service.go`, `daemon_status.go`, `daemon_settings.go`, `daemon_flags.go`,
  `internal/runner/service`): `start` saves `daemon.env` and drives launchd or systemd through `system.services`; **tests never
  reach the real service manager**: `testSystem` has no `services` (so `start` fails there), tests that need one use
  `fakeServices` (`daemon_service_test.go`), and the launchd/systemd managers' own tests record the argv. A bare `hub daemon` is
  `start` only on a terminal (`sys.interactive`); elsewhere it stays the foreground daemon, because hand-written launchd jobs
  run it that way. Every daemon flag has a `HUB_DAEMON_*` variable (`daemonSettings`): add a flag there, or `start` can't save it.
