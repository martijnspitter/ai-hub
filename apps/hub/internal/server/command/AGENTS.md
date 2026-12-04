# internal/server/command: the `hub-server` command

- `serve`, `healthcheck` and `init`; the `hub` CLI (`internal/clients/cli`) has none of them (ADR-0031). Output is sanitized
  like the CLI's (`internal/shared/termsafe`); `serve` logs to the raw stderr.
- **`hub-server init`** (`init.go`) writes a hosted hub's configuration, which holds secrets: questions on stderr, answers
  on stdin, refused when stdin isn't a terminal; secrets read without echo (`system.readSecret`) and never shown back;
  the env file is 0600 and never inside a git working tree; the Kubernetes Secret is never printed to a terminal.
  It validates the answers with the server's own rules (`config.Load`). Tests use fake values that don't look like
  credentials and must not print them, even in failure messages.
