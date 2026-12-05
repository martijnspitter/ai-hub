package tui

import "github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"

// User-facing strings of the TUI, kept in one place so they can be translated later (ADR-0019).
const (
	textTitle               = "AI Hub"
	textActingAs            = "acting as %s"
	textConversations       = "Conversations"
	textDirectHeading       = "Direct"
	textChannelsHeading     = "Channels"
	textChat                = "Chat"
	textAgentPresence       = "@%s %s" // an agent in the open conversation and its presence: "@anna/agent idle"
	textLoading             = "Loading…"
	textNoChannels          = "No channels yet. Create one: hub channels create dev"
	textNothingOpen         = "Select a conversation or channel."
	textNoMessages          = "No messages yet. Say hello below."
	textNoReplies           = "no replies"
	textOneReply            = "1 reply"
	textReplies             = "%d replies"
	textSelectToShow        = " · select to show"
	textOlderThreads        = "↑ older threads: pgup at the top, or k on the oldest thread, loads them"
	textLoadingOlder        = "Loading older threads…"
	textMessageTo           = "Message %s"
	textReplyTo             = "Reply in thread: "
	textNewConversation     = "New conversation"
	textComposePlaceholder  = "Write a message… (@ to mention)"
	textComposeHint         = "enter send · shift+enter, alt+enter or ctrl+j new line · @ mention · esc leave"
	textComposeIdle         = "enter or tab to write · c new conversation · ? help"
	textHandlesPlaceholder  = "@anna @bob/agent"
	textHandlesHint         = "who to talk to: handles, tab completes · enter open · esc cancel"
	textAgentOf             = "agent of "
	textSending             = "Sending…"
	textStarting            = "Starting the conversation…"
	textEmptyMessage        = "Nothing to send: type a message first"
	textNoHandles           = "Name someone to talk to, e.g. @anna or @anna/agent"
	textSelectConversation  = "Select a conversation or channel first"
	textUnreachable         = "cannot reach hub: %v"
	textUnexpected          = "unexpected response status %d"
	textUpdatesPaused       = "updates paused: %w"
	textStatusHelp          = "? help · q quit"
	textHelpTitle           = "Keys"
	textHint                = "hint: "
	textInbox               = "Inbox (%d)"
	textInboxCount          = "inbox %d (i)"
	textInboxEmpty          = "Inbox zero: nothing needs you. Press i or esc to go back."
	textMarkedDone          = "Marked done"
	textNotifyFailed        = "desktop notification failed: %w"
	textAskKeys             = "answer: %s · y confirms"
	textAskTextOnly         = "answer it with: hub ask answer %s <text>"
	textConfirmAnswer       = "Answer %q to %s's ask? y confirms, any other key cancels"
	textConfirmIrreversible = "Answer %q to %s's ask? It can't be undone. y confirms, any other key cancels"
	textAnswerCancelled     = "Not answered"
	textAnswered            = "Answered %q"
	textMessageDeleted      = "message deleted by %s · %s"
	textEdited              = "edited %s"
)

// fenceLabels head fenced blocks the web app draws instead of showing as code.
var fenceLabels = map[string]string{
	"mermaid":   "diagram (open in web)",
	"vega-lite": "chart (open in web)",
}

// kindLabels say why an inbox item is there.
var kindLabels = map[client.InboxItemKind]string{
	client.InboxItemKindMention:  "mention",
	client.InboxItemKindDM:       "direct message",
	client.InboxItemKindReply:    "reply",
	client.InboxItemKindAsk:      "ask",
	client.InboxItemKindConfused: "confused",
}

// answerKeys are the keys that answer an ask in the inbox (choices take 1–8, by position).
var answerKeys = map[string]string{"a": "approve", "t": "approve_talk", "w": "approve_thread", "x": "deny"}

// answerKeyLabels say what the answer keys do, in order.
var answerKeyLabels = [][2]string{{"a", "approve"}, {"t", "approve as talk-only"}, {"w", "approve for this thread"}, {"x", "deny"}}

// helpLines is the key help shown with `?`.
var helpLines = [][2]string{
	{"Conversations", ""},
	{"j / ↓, k / ↑", "select a conversation or channel (it opens)"},
	{"enter / tab", "write in it"},
	{"c", "new conversation: type handles, enter opens it"},
	{"i", "inbox: what needs you (enter jumps there, d marks done)"},
	{"a / t / w / x, 1–8", "in the inbox, answer the selected ask: approve, approve as talk-only, approve for this thread, deny, or a choice; y confirms"},
	{"Chat", ""},
	{"k / ↑, j / ↓", "select the thread to reply in (past the newest: a new message; past the oldest: load older)"},
	{"enter / r", "write (a reply when a thread is selected)"},
	{"a / t / w / x, 1–4", "answer the approval card for you in the selected thread; y confirms"},
	{"pgup / pgdown", "scroll (pgup at the top loads older threads)"},
	{"esc", "unselect the thread, then back to the conversations"},
	{"Writing", ""},
	{"enter", "send"},
	{"shift+enter", "new line (alt+enter or ctrl+j where shift+enter doesn't reach the TUI)"},
	{"@", "mention: tab or enter completes, ↑ / ↓ choose"},
	{"esc", "stop writing (the text stays)"},
	{"", ""},
	{"?", "toggle this help"},
	{"q / ctrl+c", "quit"},
}

// presenceTexts say how an agent's presence reads (#139): offline means messages wait until one of its runners
// connects.
var presenceTexts = map[client.RunnerPresence]string{
	client.RunnerPresenceWorking: "working",
	client.RunnerPresenceIdle:    "idle",
	client.RunnerPresenceOffline: "offline · queued",
}
