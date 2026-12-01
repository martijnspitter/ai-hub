package tui

import "github.com/martijnspitter/ai-hub/internal/client"

// User-facing strings of the TUI, kept in one place so they can be translated later (ADR-0019).
const (
	textTitle           = "AI Hub"
	textActingAs        = "acting as %s"
	textChannels        = "Channels"
	textThreads         = "Threads"
	textThread          = "Thread"
	textLoading         = "Loading…"
	textNoChannels      = "No channels yet. Create one: hub channels create dev"
	textNoThreads       = "No threads yet. Press n to start one."
	textNoThreadOpen    = "Select a thread and press enter."
	textNoReplies       = "no replies"
	textOneReply        = "1 reply"
	textReplies         = "%d replies"
	textNewThreadIn     = "New thread in #%s"
	textReplyIn         = "Reply in thread %s"
	textComposeHint     = "ctrl+s send · esc cancel · enter new line"
	textSending         = "Sending…"
	textPosted          = "Posted to #%s"
	textReplied         = "Replied in thread"
	textEmptyMessage    = "Nothing to send: type a message first"
	textSelectChannel   = "Select a channel first"
	textOpenThreadFirst = "Open a thread first (enter on a thread)"
	textUnreachable     = "cannot reach hub: %v"
	textUnexpected      = "unexpected response status %d"
	textUpdatesPaused   = "updates paused: %w"
	textStatusHelp      = "? help · q quit"
	textHelpTitle       = "Keys"
	textHint            = "hint: "
	textInbox           = "Inbox (%d)"
	textInboxCount      = "inbox %d (i)"
	textInboxEmpty      = "Inbox zero: nothing needs you. Press i or esc to go back."
	textMarkedDone      = "Marked done"
	textDirect          = "Direct conversation"
)

// kindLabels say why an inbox item is there.
var kindLabels = map[client.InboxItemKind]string{
	client.InboxItemKindMention: "mention",
	client.InboxItemKindDM:      "direct message",
	client.InboxItemKindReply:   "reply",
}

// helpLines is the key help shown with `?`.
var helpLines = [][2]string{
	{"j / ↓, k / ↑", "move down / up"},
	{"tab / shift+tab", "next / previous pane"},
	{"enter", "open the selected channel or thread"},
	{"esc", "back to the previous pane"},
	{"n", "new thread in the selected channel"},
	{"r", "reply in the open thread"},
	{"i", "inbox: what needs you (enter opens the thread)"},
	{"d", "mark the selected inbox item done"},
	{"ctrl+s", "send (while writing)"},
	{"esc", "cancel (while writing)"},
	{"?", "toggle this help"},
	{"q / ctrl+c", "quit"},
}
