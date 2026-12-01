# internal/cli — the `hub` command

- **No `net/http` here** (depguard). Talk to the hub only through the generated client (`internal/client`);
  hand-written helpers live in `internal/client/session.go` (credentials, Hub-* headers, status constants) and
  `internal/client/events.go` (`FollowEvents`: reads the SSE event stream).
- Every command supports `--json`. Human output goes to stdout, errors as `error: …` + `hint: …` to stderr.
- **Exit codes are a contract** (`exitcode.go`): only add, never renumber. API problems map to them in `client.go`
  (`exitCodeFor`); the hub skill documents them for agents.
- Writes send a fresh Idempotency-Key per invocation (`--idempotency-key` to retry).
- Message text: args, or stdin with `-` / when piped (agents use heredocs).
- Tests run commands through `Run(args, stdin, stdout, stderr)` against a real server (`startHub(t)`).
