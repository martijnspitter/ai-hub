package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Anchored messages and "ask my agent about this" (#444, docs/design/diff-view.md §6). A message may carry an anchor, the place in a
// diff it is about, and the quote the hub derived from the stored diff. Whether the anchor is true is the artifacts module's to say
// (it holds the diffs); what a message does with it is here.

// ErrScheduleCannotAnchor is returned for a scheduled message that carries an anchor.
var ErrScheduleCannotAnchor = kernel.Invalid("schedule_cannot_anchor", "a scheduled message can't carry an anchor",
	"Comment on the diff now (without send_at), or schedule a message without the anchor.")

// Errors of ask_agent_about.
var (
	ErrCommentEmpty = kernel.Invalid("comment_empty", "a comment needs text: with to null nobody is asked, and the line alone says nothing",
		"Write what you want to say, or leave `to` out to ask your own agent to explain it.")
	ErrAskNoAgent = kernel.Invalid("ask_needs_recipient", "only a person has an agent of their own to ask by default",
		"Name who to ask with `to` (a handle such as anna/agent), or pass `to: null` for a plain comment.")
	ErrAskUnknownRecipient = kernel.Invalid("unknown_recipient", "nobody has this handle",
		"Use a handle from `hub whoami` or the directory (anna, anna/agent), or leave `to` out to ask your own agent.")
	ErrAskBadSubject = kernel.Invalid("invalid_subject", "the subject names neither a message nor a place in a diff",
		"Use {kind: message, message_id} or {kind: diff, diff_id, path, side, line | hunk}.")
)

// DefaultPrompt is what the message says when the question is left empty.
const DefaultPrompt = "Please explain this."

// MaxExcerpt is how much of a quoted message the question carries.
const MaxExcerpt = 300

// WithAnchor puts the anchor and its quote on the message messageID that events post. The quote is the hub's: it comes from the
// stored diff, never from the client.
func WithAnchor(events []kernel.Event, messageID string, a diffanchor.Anchor, q diffanchor.Quote) ([]kernel.Event, error) {
	out := append([]kernel.Event(nil), events...)
	for i, e := range out {
		posted, ok := e.(MessagePosted)
		if !ok || posted.MessageID != messageID {
			continue
		}
		posted.Anchor, posted.Quote = &a, &q
		out[i] = posted
		return out, nil
	}
	return nil, ErrThreadNotFound
}

// Asked is what ask_agent_about says before it is a message.
type Asked struct {
	// Handle is who is mentioned: the asker's own agent, or whoever `to` names. Empty for a plain comment (to null).
	Handle string
	// Question is what the asker wrote; empty means DefaultPrompt (not for a plain comment).
	Question string
	// About is the message the question is about, for a subject of kind message: its author's name, its id and its text.
	About *Quoted
}

// Quoted is a message a question quotes.
type Quoted struct {
	Author, ID, Text string
}

// AskBody is the text of the message that asks: the mention, the question (or the default prompt), then a blockquote of the message
// it is about, if any. A plain comment has no mention and needs a question. Nothing here wakes anyone: the mention does, through the
// thread's own policy.
func AskBody(in Asked) (string, error) {
	question := strings.TrimSpace(in.Question)
	if in.Handle == "" && question == "" {
		return "", ErrCommentEmpty
	}
	if question == "" {
		question = DefaultPrompt
	}
	var b strings.Builder
	if in.Handle != "" {
		b.WriteString("@" + strings.TrimPrefix(in.Handle, "@") + " ")
	}
	b.WriteString(question)
	if in.About != nil {
		b.WriteString("\n\n" + quoteBlock(*in.About))
	}
	return b.String(), nil
}

// quoteBlock is a message as a Markdown blockquote: who said it and where, then the first MaxExcerpt characters of what it said.
func quoteBlock(q Quoted) string {
	text := strings.TrimSpace(q.Text)
	cut := false
	if utf8.RuneCountInString(text) > MaxExcerpt {
		text, cut = string([]rune(text)[:MaxExcerpt]), true
	}
	// A mention in a quoted message is the quoted author's, never the asker's: it must not wake anyone.
	text = strings.ReplaceAll(text, "@", "@\u200b")
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if cut {
		lines[len(lines)-1] += "…"
	}
	out := []string{fmt.Sprintf("> **%s** · %s", q.Author, q.ID)}
	for _, l := range lines {
		out = append(out, strings.TrimRight("> "+l, " "))
	}
	return strings.Join(out, "\n")
}
