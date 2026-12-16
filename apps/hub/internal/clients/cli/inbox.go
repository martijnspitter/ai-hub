package cli

import (
	"context"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// waitPoll is the longest single long-poll `hub wait` makes; it repeats them until its timeout.
const waitPoll = 30 * time.Second

func newInboxCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		all   bool
		limit int
		after string
		key   string
	)
	cmd := &cobra.Command{
		Use:   "inbox",
		Short: "List your inbox: asks, mentions, direct messages and replies that need you (newest first)",
		Long: `List your inbox, newest first: asks that wait for your answer, messages that mention you, messages in your
direct conversations and replies in threads you have posted in. Without --all only open items (pending, delivered, acked) are shown.
"You" is whoever your token acts as: with an agent token (HUB_TOKEN, hub agent token) it is your agent's inbox.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListInboxParams{Limit: &limit}
			if after != "" {
				params.After = &after
			}
			if all {
				states := []client.InboxItemState{
					client.InboxItemStatePending, client.InboxItemStateDelivered, client.InboxItemStateAcked,
					client.InboxItemStateDone, client.InboxItemStateDismissed,
				}
				params.State = &states
			}
			resp, err := s.api.ListInboxWithResponse(cmd.Context(), params)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderInbox(stdout, resp.JSON200.Data, resp.JSON200.NextCursor, all)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "include done and dismissed items")
	cmd.Flags().IntVar(&limit, "limit", 50, "how many items")
	cmd.Flags().StringVar(&after, "after", "", "cursor from a previous page")

	ack := &cobra.Command{
		Use:   "ack <item-id>",
		Short: "Acknowledge an inbox item: you've taken it, so it is never handed out again",
		Long: `Acknowledge an inbox item: you've taken it. An item you got from the inbox long-poll (next_inbox_item, e.g.
through the daemon) is delivered under a 5-minute lease; unless it is acked (or done, or dismissed) by
then, it is handed out again.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.AckInboxItemWithResponse(cmd.Context(), args[0], &client.AckInboxItemParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printInboxItemState(stdout, opts, *resp.JSON200)
		},
	}
	done := &cobra.Command{
		Use:   "done <item-id>",
		Short: "Mark an inbox item done (it leaves your open inbox)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.CompleteInboxItemWithResponse(cmd.Context(), args[0], &client.CompleteInboxItemParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printInboxItemState(stdout, opts, *resp.JSON200)
		},
	}
	dismiss := &cobra.Command{
		Use:   "dismiss <item-id>",
		Short: "Dismiss an inbox item (set it aside without acting on it)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.DismissInboxItemWithResponse(cmd.Context(), args[0], &client.DismissInboxItemParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			return printInboxItemState(stdout, opts, *resp.JSON200)
		},
	}
	for _, c := range []*cobra.Command{ack, done, dismiss} {
		c.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	}
	cmd.AddCommand(ack, done, dismiss)
	return cmd
}

func printInboxItemState(w io.Writer, opts *options, it client.InboxItem) error {
	if opts.json {
		return encode(w, it)
	}
	_, err := fmt.Fprintf(w, "%s is %s\n", it.Id, it.State)
	return err
}

func renderInbox(w io.Writer, items []client.InboxItem, next *string, all bool) error {
	if len(items) == 0 {
		msg := "Inbox zero: nothing needs you."
		if all {
			msg = "Your inbox is empty."
		}
		_, err := fmt.Fprintln(w, msg)
		return err
	}
	for i, it := range items {
		if i > 0 {
			_, _ = fmt.Fprintln(w)
		}
		if sch := it.ScheduledMessage; it.Kind == client.InboxItemKindScheduledMessageFailed && sch != nil {
			renderScheduledFailed(w, it, *sch)
			continue
		}
		_, _ = fmt.Fprintf(w, "%s · %s · %s · %s\n  %s in thread %s: %s\n", it.Id, it.Kind, it.State, when(&it.CreatedAt),
			it.Message.Author.DisplayName+" (@"+it.Message.Author.Handle+")", it.ThreadId, preview(shownBody(it.Message), 100))
		if a := it.Ask; a != nil {
			answers := "<answer>"
			if len(a.Options) > 0 {
				answers = strings.Join(answerWords(a.Options), "|")
			}
			_, _ = fmt.Fprintf(w, "  %s ask %s, %s: hub ask answer %s %s\n", a.Kind, a.Id, askStatus(*a), a.Id, answers)
		}
	}
	return footer(w, next, "hub inbox --after %s", "hub read <thread-id> to see a thread · hub inbox done <item-id> once handled")
}

// renderScheduledFailed prints the item that says a scheduled message was not posted (#309): why, where it was going, what it said,
// and how to get rid of it. The item is not about a message, so it has no author line.
func renderScheduledFailed(w io.Writer, it client.InboxItem, sch client.ScheduledMessage) {
	_, _ = fmt.Fprintf(w, "%s · %s · %s · %s\n  your scheduled message %s was not posted (%s): %s\n", it.Id, it.Kind, it.State, when(&it.CreatedAt),
		sch.Id, failureCode(sch), failureText(sch))
	where := "a new thread in " + it.ChannelId
	if sch.Kind == client.ScheduledMessageKindReply {
		where = "thread " + it.ThreadId
	}
	if body := preview(sch.Body, 100); body != "" {
		_, _ = fmt.Fprintf(w, "  meant for %s: %s\n  hub scheduled cancel %s once you have copied it\n", where, body, sch.Id)
		return
	}
	_, _ = fmt.Fprintf(w, "  meant for %s (cancelled)\n", where)
}

func failureCode(sch client.ScheduledMessage) string {
	if sch.Failure == nil {
		return "unknown"
	}
	return sch.Failure.Code
}

func failureText(sch client.ScheduledMessage) string {
	if sch.Failure == nil {
		return "no reason recorded"
	}
	return sch.Failure.Message
}

func newWaitCmd(opts *options, stdout, stderr io.Writer) *cobra.Command {
	var (
		mentions bool
		thread   string
		timeout  time.Duration
	)
	cmd := &cobra.Command{
		Use:   "wait [--mentions] [--thread <msg_…>] [--timeout 30m]",
		Short: "Wait until something needs you (e.g. the answer to your question), print it and acknowledge it",
		Long: `Wait until an item arrives in your inbox, print it (the message with its author) and acknowledge it.

Ask, then wait for the answer:
  hub post dev "@anna is the migration safe to run today?"   # prints the thread id
  hub wait --thread msg_… --timeout 30m

Any new message in a thread you have posted in counts, mentioned or not. --mentions waits only for mentions of you,
--thread only for items in that thread (any message id in it). Items that don't match stay in your inbox.
If the hub restarts while you wait, it reconnects with backoff (noted on stderr) and keeps waiting.
Exits 0 with the item, with exit code 11 when nothing arrived within --timeout, or with exit code 10 when the hub
can't be reached at the start or is still unreachable when --timeout ends.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if timeout <= 0 {
				return &exitError{code: ExitUsage, msg: "--timeout must be positive", hint: "e.g. --timeout 30m"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := client.NextInboxItemParams{}
			if mentions {
				params.Kind = new(client.InboxItemKindMention)
			}
			hubAnswered := false
			if thread != "" {
				root, err := threadRoot(cmd.Context(), s, thread)
				if err != nil {
					return err
				}
				params.ThreadId, hubAnswered = &root, true
			}
			it, err := waitForItem(cmd.Context(), opts.sys, s, params, timeout, hubAnswered, stderr)
			if err != nil {
				return err
			}
			ack, err := s.api.AckInboxItemWithResponse(cmd.Context(), it.Id, &client.AckInboxItemParams{IdempotencyKey: newKey("")})
			if err = checkBody(s.server, ack, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, ack.JSON200)
			}
			return renderWaitedItem(stdout, *ack.JSON200)
		},
	}
	cmd.Flags().BoolVar(&mentions, "mentions", false, "only wait for messages that mention you")
	cmd.Flags().StringVar(&thread, "thread", "", "only wait for messages in this thread (any msg_… id in it)")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Minute, "give up after this long (exit code 11)")
	return cmd
}

// threadRoot resolves any message id in a thread to the thread's id (its root message), which items are filed under.
func threadRoot(ctx context.Context, s *session, ref string) (string, error) {
	resp, err := s.api.GetThreadWithResponse(ctx, ref, &client.GetThreadParams{Limit: intp(1)})
	if err = checkBody(s.server, resp, err); err != nil {
		return "", err
	}
	return resp.JSON200.Thread.Id, nil
}

// waitForItem long-polls next_inbox_item, in polls of at most waitPoll, until an item arrives or timeout passes.
// Once the hub has answered (hubAnswered, or a first poll), it rides out a hub restart: a lost connection or a 5xx is
// retried with backoff until the timeout, noted on stderr. If the hub can't be reached at the start, it fails at once.
func waitForItem(ctx context.Context, sys system, s *session, params client.NextInboxItemParams, timeout time.Duration, hubAnswered bool, stderr io.Writer) (client.InboxItem, error) {
	deadline := time.Now().Add(timeout)
	backoff := sys.backoff()
	var lost error // why the last poll failed, while reconnecting
	for {
		left := time.Until(deadline)
		if left <= 0 && lost != nil {
			return client.InboxItem{}, unreachable(s.server, lost)
		}
		if left <= 0 {
			return client.InboxItem{}, &exitError{
				code: ExitTimeout, msg: fmt.Sprintf("nothing arrived within %s", timeout),
				hint: "carry on with what you can do without the answer, and check `hub inbox` later",
			}
		}
		params.Wait = intp(int(math.Ceil(min(left, waitPoll).Seconds())))
		resp, err := s.api.NextInboxItemWithResponse(ctx, &params)
		switch {
		case err != nil && (!hubAnswered || ctx.Err() != nil):
			return client.InboxItem{}, unreachable(s.server, err)
		case err != nil:
			lost = err
		case resp.JSON200 != nil:
			return *resp.JSON200, nil
		case resp.StatusCode() == 204:
			hubAnswered, lost = true, nil
			backoff.Reset()
			continue
		case resp.StatusCode() >= 500 && hubAnswered:
			lost = problemOfResponse(resp)
		default:
			return client.InboxItem{}, problemOfResponse(resp)
		}
		pause := max(min(backoff.Next(), time.Until(deadline)), 0)
		_, _ = fmt.Fprintf(stderr, "lost the connection to %s (%v); retrying in %s\n", s.server, lost, pause.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			return client.InboxItem{}, unreachable(s.server, ctx.Err())
		case <-time.After(pause):
		}
	}
}

var waitedKind = map[client.InboxItemKind]string{
	client.InboxItemKindMention:                "Mention",
	client.InboxItemKindDM:                     "Direct message",
	client.InboxItemKindReply:                  "Reply",
	client.InboxItemKindAsk:                    "Ask",
	client.InboxItemKindConfused:               "Confused about your agent's message",
	client.InboxItemKindScheduledMessageFailed: "Scheduled message not posted",
}

func renderWaitedItem(w io.Writer, it client.InboxItem) error {
	if sch := it.ScheduledMessage; it.Kind == client.InboxItemKindScheduledMessageFailed && sch != nil {
		renderScheduledFailed(w, it, *sch)
		return nil
	}
	m := it.Message
	_, _ = fmt.Fprintf(w, "%s in thread %s (inbox item %s)\n\n%s · %s\n", waitedKind[it.Kind], it.ThreadId, it.Id, byline(m), postedAt(m))
	for _, line := range strings.Split(shownBody(m), "\n") {
		_, _ = fmt.Fprintln(w, "  "+line)
	}
	writeCards(w, m.Cards)
	writeReactions(w, m)
	_, err := fmt.Fprintf(w, "\n(reply with: hub reply %s \"…\" · read the thread: hub read %s)\n", it.ThreadId, it.ThreadId)
	return err
}
