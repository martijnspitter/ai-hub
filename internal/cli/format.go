package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/internal/client"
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
		_, _ = fmt.Fprintf(tw, "%s #%s\t%d\t%s\t%s\n", mark, c.Name, c.MemberCount, when(c.LastActivityAt), c.Topic)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "(* = you are a member)")
	return err
}

func renderThreads(w io.Writer, ch client.Channel, threads []client.Thread, next *string) error {
	header := "#" + ch.Name
	if ch.Topic != "" {
		header += " — " + ch.Topic
	}
	_, _ = fmt.Fprintln(w, header)
	if len(threads) == 0 {
		_, err := fmt.Fprintf(w, "No threads yet. Start one: hub post %s \"…\"\n", ch.Name)
		return err
	}
	for _, t := range threads {
		_, _ = fmt.Fprintf(w, "\n%s · %s · %s · %s\n  %s\n",
			t.Id, byline(t.Root), replies(t.ReplyCount), when(&t.LastActivityAt), preview(t.Root.Body, 100))
	}
	return footer(w, next, "hub read "+ch.Name+" --after %s", "hub read <thread-id> to see a whole thread")
}

func renderThread(w io.Writer, t client.Thread, msgs []client.Message, next *string) error {
	_, _ = fmt.Fprintf(w, "#%s · thread %s · %s\n", t.ChannelName, t.Id, replies(t.ReplyCount))
	for _, m := range msgs {
		_, _ = fmt.Fprintf(w, "\n%s · %s\n", byline(m), when(&m.CreatedAt))
		for _, line := range strings.Split(m.Body, "\n") {
			_, _ = fmt.Fprintln(w, "  "+line)
		}
	}
	return footer(w, next, "hub read "+t.Id+" --after %s", "hub reply "+t.Id+" \"…\" to reply")
}

func footer(w io.Writer, next *string, more, tip string) error {
	if next != nil {
		_, err := fmt.Fprintf(w, "\nMore: "+more+"\n", *next)
		return err
	}
	_, err := fmt.Fprintf(w, "\n(%s)\n", tip)
	return err
}

// byline is "Anna's agent (@anna/agent) · claude-code · #13 agent CLI".
func byline(m client.Message) string {
	parts := []string{fmt.Sprintf("%s (@%s)", m.Author.DisplayName, m.Author.Handle)}
	if m.Via != nil {
		if m.Via.Harness != nil && *m.Via.Harness != "" {
			parts = append(parts, *m.Via.Harness)
		}
		if m.Via.Label != nil && *m.Via.Label != "" {
			parts = append(parts, *m.Via.Label)
		}
	}
	return strings.Join(parts, " · ")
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
	for _, line := range strings.Split(body, "\n") {
		if _, err := fmt.Fprintln(w, "  "+line); err != nil {
			return err
		}
	}
	return nil
}
