# internal/tui — `hub tui`

- **No `net/http` here** (depguard). Talk to the hub only through `internal/client`; the CLI (`internal/cli/tui.go`)
  builds the client and checks credentials before the TUI starts.
- **Never block `Update` on the network.** Every API call is a `tea.Cmd` in `hub.go` that returns a message.
  Results for something no longer on screen (another channel, another thread) are dropped, not applied.
- **The hub is the source of truth.** After a write, refetch; don't patch local state.
- **Live updates go through `Updates`** (`updates.go`): a source sends `Change{ChannelID, ThreadID}` and the model
  refetches what is on screen; `Change{Inbox: true}` (any `inbox.*` event) refetches only the inbox. `hub tui` uses `Stream` (the event stream, GET /v1/events: changes arrive within a second and name the channel and
  thread). `Poller` is a fallback source kept for tests and hubs without the stream.
- **Strings live in `text.go`** so they can be translated later (ADR-0019).
- **Text from other people is sanitized** (`sanitize`) before it reaches the terminal: no escape sequences.
- Tests drive `Model.Update` synchronously against a real hub (`hub_test.go`: `startHub`, `driver`). Keep rendering
  assertions light. The textarea cursor doesn't blink, so no command waits on a timer.
