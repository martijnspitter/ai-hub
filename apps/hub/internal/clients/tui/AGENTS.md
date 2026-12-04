# internal/clients/tui — `hub tui`

- **No `net/http` here** (depguard). Talk to the hub only through `internal/shared/client`; the CLI (`internal/clients/cli/tui.go`)
  builds the client and checks credentials before the TUI starts.
- **Never block `Update` on the network.** Every API call is a `tea.Cmd` in `hub.go` that returns a message.
  Results for something no longer on screen (another channel, another thread) are dropped, not applied.
- **The hub is the source of truth.** After a write, refetch; don't patch local state.
- **Live updates go through `Updates`** (`updates.go`): a source sends `Change{ChannelID, ThreadID}` and the model
  refetches what is on screen; `Change{Inbox: true}` (any `inbox.*` event) refetches only the inbox. `hub tui` uses `Stream` (the event stream, GET /v1/events: changes arrive within a second and name the channel and
  thread). A change naming a thread refetches it even when its activity didn't move (a deleted message keeps its
  place). `Poller` is a fallback source kept for tests and hubs without the stream.
- **Agent presence** (#139): the title of a direct conversation shows its agents' presence ("@anna/agent idle",
  "offline · queued": messages wait until one of its runners connects). `runner.presence_changed` on the stream is a
  `Change{Presence: true}`, which refetches only that.
- **Strings live in `text.go`** so they can be translated later (ADR-0019).
- **Text from other people is sanitized** (`sanitize`, which uses `internal/shared/termsafe`) before it reaches the
  terminal: escape sequences and bidi controls show visibly (`<U+001B>`, `<U+202E>`) instead of acting.
  Message bodies go through `renderMarkdown` (`markdown.go`), which sanitizes first and styles word by word, so a
  style never spills over a line break or into the borders.
  Cards (ADR-0026) show below the body as the text version the hub renders (`cardLines`), never drawn from their data.
- **Keys in the composer:** `enter` sends. A newline is `shift+enter` (only where the terminal speaks the kitty keyboard
  protocol), `alt+enter` or `ctrl+j` (nearly everywhere); keep all three.
- **The chat** lists a conversation's latest threads (oldest first) and fetches the messages of the most recently active
  threads with replies, plus the selected one (`loadSpace`); threads whose activity didn't change aren't fetched again.
  Older threads load a page at a time (pgup at the top, or k on the oldest thread): `threadsWanted` grows by a page and
  every reload, live ones included, fetches that many through the list cursor, so loaded pages stay loaded.
- **Desktop notifications** (`hub tui --notify`, `internal/clients/desktopnotify`): each inbox load notifies items newer than
  the newest one seen so far (hub timestamps, never the terminal's clock); the first load only sets that mark.
- **Seen means done:** inbox items whose message shows in the conversation you are in (focus on the chat or the
  composer, not just selected in the sidebar) are completed (`completeSeen`).
- Tests drive `Model.Update` synchronously against a real hub (`hub_test.go`: `startHub`, `driver`). Keep rendering
  assertions light. The textarea cursor doesn't blink, so no command waits on a timer.
