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
  data and passes unchanged; `hub-server serve` logs to the raw stderr.
- Tests run commands through `Run(args, stdin, stdout, stderr)` against a real server (`startHub(t)`).
- **`hub-server init`** (`init.go`) writes a hosted hub's configuration, which holds secrets: questions on stderr, answers
  on stdin, refused when stdin isn't a terminal; secrets read without echo (`system.readSecret`) and never shown back;
  the env file is 0600 and never inside a git working tree; the Kubernetes Secret is never printed to a terminal.
  It validates the answers with the server's own rules (`config.Load`). Tests use fake values that don't look like
  credentials and must not print them, even in failure messages.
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
- **Owner-only commands** (`hub agent token`, `hub tokens revoke`, the people changes under `hub admin`, `hub ask answer`,
  `hub agent policy set`) confirm on a terminal (`confirmOwnerAction`):
  prompt on stderr, answer from stdin, refused when stdin isn't a TTY (agents' tool shells aren't). Never add a
  `--yes` flag: agents would pass it. Tests use `runAtTerminal`.
