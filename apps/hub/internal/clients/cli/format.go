package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func renderChannels(w io.Writer, channels []client.Channel) error {
	if len(channels) == 0 {
		_, err := fmt.Fprintln(w, "No channels yet. Create one: hub channels create dev --topic \"…\"")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "CHANNEL\tMEMBERS\tLAST ACTIVITY\tTOPIC")
	for _, c := range channels {
		mark := " "
		if c.IsMember {
			mark = "*"
		}
		name := "#" + c.Name
		if c.Notify != nil && *c.Notify != client.ChannelNotifyNormal {
			name += " (" + string(*c.Notify) + ")"
		}
		_, _ = fmt.Fprintf(tw, "%s %s\t%d\t%s\t%s\n", mark, name, c.MemberCount, when(c.LastActivityAt), c.Topic)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "(* = you are a member)")
	return err
}

func renderThreads(w io.Writer, ch client.Channel, threads []client.Thread, next *string, archived bool) error {
	header := "#" + ch.Name
	if ch.Topic != "" {
		header += " — " + ch.Topic
	}
	return renderThreadList(w, header, ch.Name, "hub post "+ch.Name+" \"…\"", threads, next, archived)
}

func renderDirectThreads(w io.Writer, c client.DirectConversation, threads []client.Thread, next *string, archived bool) error {
	header := "Direct conversation " + c.Id + " with " + actors(c.Participants)
	return renderThreadList(w, header, c.Id, "hub dm "+handles(c.Participants)+" \"…\"", threads, next, archived)
}

func renderThreadList(w io.Writer, header, ref, start string, threads []client.Thread, next *string, archived bool) error {
	_, _ = fmt.Fprintln(w, header)
	if archived {
		_, _ = fmt.Fprintln(w, "Archived threads (closed for a while; a new message reopens one)")
	}
	if len(threads) == 0 {
		if archived {
			_, err := fmt.Fprintln(w, "No archived threads.")
			return err
		}
		_, err := fmt.Fprintf(w, "No threads yet. Start one: %s\n", start)
		return err
	}
	for _, t := range threads {
		mark := ""
		if t.State != client.ThreadStateOpen {
			mark = " · " + string(t.State)
		}
		_, _ = fmt.Fprintf(w, "\n%s%s · %s · %s · %s\n  %s\n",
			t.Id, mark, byline(t.Root), replies(t.ReplyCount), when(&t.LastActivityAt), preview(shownBody(t.Root), 100))
	}
	more := "hub read " + ref + " --after %s"
	if archived {
		more += " --archived"
	}
	return footer(w, next, more, "hub read <thread-id> to see a whole thread")
}

func renderConversations(w io.Writer, convs []client.DirectConversation, next *string) error {
	if len(convs) == 0 {
		_, err := fmt.Fprintln(w, "No direct conversations yet. Start one: hub dm <handle> \"…\"")
		return err
	}
	for _, c := range convs {
		_, _ = fmt.Fprintf(w, "%s · %s · %s\n", c.Id, actors(c.Participants), when(c.LastActivityAt))
	}
	return footer(w, next, "hub conversations --after %s", "hub read <conversation-id> to see its threads")
}

// actors is "Anna's agent (@anna/agent), Bob (@bob)".
func actors(as []client.Actor) string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = fmt.Sprintf("%s (@%s)", a.DisplayName, a.Handle)
	}
	return strings.Join(out, ", ")
}

// handles is "@anna/agent @bob".
func handles(as []client.Actor) string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = "@" + a.Handle
	}
	return strings.Join(out, " ")
}

// renderThread prints a thread. A sub-agent's brief thread starts with its whole brief, signed by the lead: a title
// line and a hint show it folded, long shows all of it (#219).
func renderThread(w io.Writer, server string, t client.Thread, msgs []client.Message, next *string, long bool, gap threadGap) error {
	where := "#" + t.ChannelName
	if t.Kind == client.ThreadKindDirect && t.Participants != nil {
		where = "Direct conversation with " + actors(*t.Participants)
	}
	_, _ = fmt.Fprintf(w, "%s · thread %s · %s\n", where, t.Id, replies(t.ReplyCount))
	switch {
	case t.State != client.ThreadStateOpen:
		_, _ = fmt.Fprintf(w, "%s: hub reopen %s, or reply, to open it again\n", threadState(t), t.Id)
	case t.NothingOpen:
		_, _ = fmt.Fprintf(w, "Nothing open here: hub close %s\n", t.Id)
	}
	if gap.onlyNew && len(msgs) == 0 {
		_, _ = fmt.Fprintln(w, "\nNothing new since you last replied here or acknowledged a message in it.")
	}
	for i, m := range msgs {
		if gap.skipped != nil && gap.after != nil && *gap.skipped > 0 && i == gap.at(msgs, t) {
			_, _ = fmt.Fprintf(w, "\n… %s skipped: hub read %s --after %s\n", skippedReplies(*gap.skipped), t.Id, *gap.after)
		}
		_, _ = fmt.Fprintf(w, "\n%s · %s\n", byline(m), postedAt(m))
		if brief := t.Kind == client.ThreadKindSwarm && m.Id == t.Id && m.DeletedAt == nil && !long; brief {
			_, _ = fmt.Fprintln(w, "  "+briefText(m.Body, false))
			if strings.Contains(strings.TrimSpace(m.Body), "\n") {
				_, _ = fmt.Fprintln(w, "  (the brief, folded: hub read "+t.Id+" --long shows it in full)")
			}
			continue
		}
		writeAnchor(w, m)
		for _, line := range strings.Split(shownBody(m), "\n") {
			_, _ = fmt.Fprintln(w, "  "+line)
		}
		writeCards(w, m.Cards)
		writeDesignLinks(w, server, m.Cards)
		writeReactions(w, m)
	}
	return footer(w, next, "hub read "+t.Id+" --after %s", "hub reply "+t.Id+" \"…\" to reply")
}

// writeReactions prints who reacted with what under a message: "  👍 2 (Anna, Bob) · 👀 1 (Bob's agent)" (#300).
func writeReactions(w io.Writer, m client.Message) {
	if m.Reactions == nil || len(*m.Reactions) == 0 {
		return
	}
	parts := make([]string, len(*m.Reactions))
	for i, r := range *m.Reactions {
		names := make([]string, len(r.Actors))
		for j, a := range r.Actors {
			names[j] = a.DisplayName
		}
		parts[i] = fmt.Sprintf("%s %d (%s)", r.Emoji, r.Count, strings.Join(names, ", "))
	}
	_, _ = fmt.Fprintln(w, "  "+strings.Join(parts, " · "))
}

// threadGap says what a tail or since read left out: how many replies, and the cursor that reads them.
type threadGap struct {
	skipped *int
	after   *string
	onlyNew bool
}

// at is where the gap is told: after the root when the read shows it, otherwise before the first reply.
func (g threadGap) at(msgs []client.Message, t client.Thread) int {
	if len(msgs) > 0 && msgs[0].Id == t.Id {
		return 1
	}
	return 0
}

func skippedReplies(n int) string {
	if n == 1 {
		return "1 earlier reply"
	}
	return fmt.Sprintf("%d earlier replies", n)
}

func footer(w io.Writer, next *string, more, tip string) error {
	if next != nil {
		_, err := fmt.Fprintf(w, "\nMore: "+more+"\n", *next)
		return err
	}
	_, err := fmt.Fprintf(w, "\n(%s)\n", tip)
	return err
}

// shownBody is a message's body, or for a deleted message its tombstone: "(message deleted by Bob (@bob) 10:07)".
func shownBody(m client.Message) string {
	if m.DeletedAt == nil {
		if a := m.Answers; a != nil && m.EditedAt == nil {
			return answerLine(*a) + noteLines(a.Note)
		}
		return m.Body
	}
	by := "?"
	if m.DeletedBy != nil {
		by = fmt.Sprintf("%s (@%s)", m.DeletedBy.DisplayName, m.DeletedBy.Handle)
	}
	return fmt.Sprintf("(message deleted by %s %s)", by, when(m.DeletedAt))
}

// answerLine shows a message that answers an ask (#341) as one line that names the question:
// `↳ answer to "Which database for the cache?" (ask_…): B · Postgres`,
// or `↳ answer to (deleted) (ask_…): …` once the question message is deleted. The question is one line, cut at 80 characters.
func answerLine(a client.MessageAnswers) string {
	q := "(deleted)" // the question's message was deleted: its copy is gone, the answer stays
	if a.Question != "" {
		q = fmt.Sprintf("\"%s\"", preview(a.Question, 80))
	}
	return fmt.Sprintf("↳ answer to %s (%s): %s", q, a.AskId, a.AnswerLabel)
}

// noteLines is the note an answer came with (#406), under its answer line: "" without one, else a line break and the
// note's lines, indented so they hang under the answer.
func noteLines(note *string) string {
	if note == nil || strings.TrimSpace(*note) == "" {
		return ""
	}
	return "\n  " + strings.ReplaceAll(strings.TrimSpace(*note), "\n", "\n  ")
}

// byline is "Anna's agent (@anna/agent) · claude-code · work mode · acme/web-app · #13 agent CLI · mentions Bob (@bob)".
func byline(m client.Message) string {
	parts := []string{fmt.Sprintf("%s (@%s)", m.Author.DisplayName, m.Author.Handle)}
	if m.Via != nil {
		if m.Via.Harness != nil && *m.Via.Harness != "" {
			parts = append(parts, *m.Via.Harness)
		}
		if m.Via.Mode != nil && *m.Via.Mode != "" {
			parts = append(parts, string(*m.Via.Mode)+" mode") // the hub's own record of the session (#184)
		}
		if m.Via.SessionId != nil && *m.Via.SessionId != "" {
			parts = append(parts, client.ShortID(*m.Via.SessionId)) // the hub's record, from the token (#276)
		}
		if m.Via.Repo != nil && *m.Via.Repo != "" {
			parts = append(parts, client.ShortRepo(*m.Via.Repo))
		}
		if m.Via.Label != nil && *m.Via.Label != "" {
			parts = append(parts, *m.Via.Label)
		}
	}
	if m.Mentions != nil && len(*m.Mentions) > 0 {
		parts = append(parts, "mentions "+actors(*m.Mentions))
	}
	return strings.Join(parts, " · ")
}

// postedAt is when a message was posted, when it was meant to be if the hub posted it late, and when it was last edited:
// "10:05 · scheduled for 10:02 · edited 10:40".
func postedAt(m client.Message) string {
	posted := when(&m.CreatedAt)
	if m.ScheduledFor != nil {
		posted += " · scheduled for " + when(m.ScheduledFor) // the hub posted it late (#309)
	}
	if m.EditedAt == nil || m.DeletedAt != nil {
		return posted
	}
	return posted + " · edited " + when(m.EditedAt)
}

func when(t *time.Time) string {
	if t == nil {
		return "-"
	}
	local := t.Local()
	if time.Since(local) < 20*time.Hour {
		return local.Format("15:04")
	}
	return local.Format("2006-01-02 15:04")
}

func preview(body string, n int) string {
	first, _, more := strings.Cut(strings.TrimSpace(body), "\n")
	if utf8.RuneCountInString(first) > n {
		r := []rune(first)
		return string(r[:n]) + "…"
	}
	if more {
		return first + " …"
	}
	return first
}

func replies(n int) string {
	switch n {
	case 0:
		return "no replies"
	case 1:
		return "1 reply"
	default:
		return fmt.Sprintf("%d replies", n)
	}
}

// renderLiveMessage prints a message.posted event from the stream like a message in `hub read <thread>`.
// In a channel it also says which thread the message starts or continues.
func renderLiveMessage(w io.Writer, e client.Event, inChannel bool) error {
	switch e.Type {
	case "message.edited", "message.deleted":
		return renderLiveChange(w, e, inChannel)
	}
	body, _ := e.Payload["body"].(string)
	header := byline(client.Message{Author: e.Actor, Via: e.Via}) + " · " + when(&e.OccurredAt)
	if inChannel {
		thread, _ := e.Payload["thread_id"].(string)
		if e.Payload["message_id"] == thread {
			header += " · new thread " + thread
		} else {
			header += " · reply in " + thread
		}
	}
	_, _ = fmt.Fprintf(w, "\n%s\n", header)
	writeEventAnchor(w, e.Payload)
	for _, line := range strings.Split(body, "\n") {
		if _, err := fmt.Fprintln(w, "  "+line); err != nil {
			return err
		}
	}
	writeEventCards(w, e.Payload)
	return nil
}

// renderLiveChange prints an edit or a deletion as one line (#129): which message, who did it and when, and for an
// edit the start of the new text. In a channel it says which thread the message is in.
//
//	msg_… edited by Anna (@anna) · 10:40: Done with #87, PR is up
//	msg_… deleted by Bob (@bob) · 10:41
func renderLiveChange(w io.Writer, e client.Event, inChannel bool) error {
	id, _ := e.Payload["message_id"].(string)
	verb := "edited"
	if e.Type == "message.deleted" {
		verb = "deleted"
	}
	line := fmt.Sprintf("%s %s by %s (@%s) · %s", id, verb, e.Actor.DisplayName, e.Actor.Handle, when(&e.OccurredAt))
	if thread, _ := e.Payload["thread_id"].(string); inChannel && thread != "" && thread != id {
		line = fmt.Sprintf("%s (reply in %s) %s by %s (@%s) · %s", id, thread, verb, e.Actor.DisplayName, e.Actor.Handle, when(&e.OccurredAt))
	}
	if body, _ := e.Payload["body"].(string); e.Type == "message.edited" && body != "" {
		line += ": " + preview(body, 80)
	}
	_, err := fmt.Fprintf(w, "\n%s\n", line)
	return err
}

// threadState says what state a thread is in: "open", "closed (inactive) at …" or "archived".
func threadState(t client.Thread) string {
	switch t.State {
	case client.ThreadStateClosed:
		s := "Closed"
		if t.CloseReason != nil && *t.CloseReason == client.Inactive {
			s += " after a long quiet"
		}
		return s + " " + when(t.ClosedAt)
	case client.ThreadStateArchived:
		return "Archived " + when(t.ArchivedAt)
	default:
		return "open"
	}
}
