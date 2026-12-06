Golden outputs of limited turns, one per harness and shape. **Redacted, and not captured from real runs**: no real limit
output was found in the local pi and Claude Code session logs, so these follow the documented formats of each harness
(Claude Code's "usage limit reached|<epoch>" and "resets 3pm (zone)" forms, Anthropic's `rate_limit_error` with
`retry-after`, and the "regain access on <time>" message). Replace them with real captures when one turns up.
`now` in the tests is 2026-12-05T10:00:00Z.

The pi goldens are the `--mode json` stream **as the daemon reads it**: pi exits 0 even when the last assistant message
ends with `stopReason: "error"` (only its text mode exits 1), so the limit comes from that message's `errorMessage`,
never from the exit code or from the tool output around it. Claude Code's `result` event with `is_error: true` is the
same for `--output-format json`/`stream-json`.
