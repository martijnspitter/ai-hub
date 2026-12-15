package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Send later (#309): --at and --in on hub post, reply and dm, and hub scheduled to look after what waits.

// scheduleFlags are --at and --in, the two ways to say when. Neither: the message goes now.
type scheduleFlags struct{ at, in string }

func (f *scheduleFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.at, "at", "", "send it later, at a time in your time zone: 15:02 (today, or tomorrow when it has passed), \"2026-12-16 09:00\", \"Mon 09:00\", or RFC 3339")
	cmd.Flags().StringVar(&f.in, "in", "", "send it later, after a delay: 90m, 2h, 1d (not with --at)")
}

// resolve is when the message is to be sent, or nil when neither flag was passed. A flag passed empty is refused,
// not read as "now": a message meant for later must never go out at once.
func (f scheduleFlags) resolve(cmd *cobra.Command, now time.Time) (*sendTime, error) {
	atSet, inSet := cmd.Flags().Changed("at"), cmd.Flags().Changed("in")
	switch {
	case atSet && inSet:
		return nil, &exitError{code: ExitUsage, msg: "--at and --in don't go together", hint: "pass one: --at 15:02, or --in 2h"}
	case atSet:
		t, err := parseAt(f.at, now)
		return &t, err
	case inSet:
		d, err := parseIn(f.in)
		return &sendTime{at: now.Add(d)}, err
	}
	return nil, nil
}

// sendAt is the request's send_at: nil sends now.
func (t *sendTime) sendAt() *time.Time {
	if t == nil {
		return nil
	}
	utc := t.at.UTC()
	return &utc
}

// printScheduled says what was scheduled (or changed): "Scheduled sch_… for Tue 16 Dec 15:02 (in 2 h) in #dev".
// where is empty when the caller doesn't know it; note says how an --at was read.
func printScheduled(w io.Writer, opts *options, verb string, sm client.ScheduledMessage, where, note string) error {
	if opts.json {
		return encode(w, sm)
	}
	now := time.Now()
	line := fmt.Sprintf("%s %s for %s (%s)", verb, sm.Id, sendWhen(sm.SendAt, now), inDelay(sm.SendAt, now))
	if where != "" {
		line += " " + where
	}
	if note != "" {
		line += " · " + note
	}
	_, err := fmt.Fprintf(w, "%s\n  hub scheduled lists what waits; hub scheduled cancel %s takes it back\n", line, sm.Id)
	return err
}

// spaceRef is how a channel argument reads in "in #dev": a space id stays as it is.
func spaceRef(ref string) string {
	if strings.HasPrefix(ref, "spc_") {
		return ref
	}
	return "#" + strings.TrimPrefix(ref, "#")
}

func newScheduledCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scheduled",
		Short: "List the messages you scheduled (and cancel, send or edit them)",
		Long: `List your scheduled messages: the ones waiting for their time and the ones the hub could not post (with the reason).
Only you see them. Schedule one with --at or --in on hub post, hub reply or hub dm.

  hub scheduled
  hub scheduled cancel sch_…
  hub scheduled send sch_…
  hub scheduled edit sch_… --in 3h
  hub scheduled edit sch_… - <<'EOF'
  the new text
  EOF`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			all, err := listScheduled(cmd.Context(), s)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, all)
			}
			return renderScheduled(stdout, all, spaceNames(cmd.Context(), s, all), time.Now())
		},
	}
	cmd.AddCommand(newScheduledCancelCmd(opts, stdout), newScheduledSendCmd(opts, stdout), newScheduledEditCmd(opts, stdin, stdout))
	return cmd
}

func listScheduled(ctx context.Context, s *session) ([]client.ScheduledMessage, error) {
	return listAll(func(after *string) ([]client.ScheduledMessage, *string, error) {
		resp, err := s.api.ListScheduledMessagesWithResponse(ctx, &client.ListScheduledMessagesParams{After: after, Limit: intp(100)})
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, nil, err
		}
		return resp.JSON200.Data, resp.JSON200.NextCursor, nil
	})
}

// spaceNames names the spaces the scheduled messages go to: a channel as "#dev", a direct conversation as "Bob (@bob)".
// Best effort: a lookup that fails leaves the id.
func spaceNames(ctx context.Context, s *session, items []client.ScheduledMessage) map[string]string {
	names := map[string]string{}
	if len(items) == 0 {
		return names
	}
	channels, err := listAll(func(after *string) ([]client.Channel, *string, error) {
		resp, err := s.api.ListChannelsWithResponse(ctx, &client.ListChannelsParams{After: after, Limit: intp(200)})
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, nil, err
		}
		return resp.JSON200.Data, resp.JSON200.NextCursor, nil
	})
	if err == nil {
		for _, c := range channels {
			names[c.Id] = "#" + c.Name
		}
	}
	missing := false
	for _, it := range items {
		missing = missing || names[it.ChannelId] == ""
	}
	if !missing {
		return names
	}
	convs, err := listAll(func(after *string) ([]client.DirectConversation, *string, error) {
		resp, err := s.api.ListDirectConversationsWithResponse(ctx, &client.ListDirectConversationsParams{After: after, Limit: intp(100)})
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, nil, err
		}
		return resp.JSON200.Data, resp.JSON200.NextCursor, nil
	})
	if err == nil {
		for _, c := range convs {
			names[c.Id] = "conversation with " + actors(c.Participants)
		}
	}
	return names
}

func scheduledWhere(sm client.ScheduledMessage, names map[string]string) string {
	space := names[sm.ChannelId]
	if space == "" {
		space = sm.ChannelId
	}
	if sm.Kind == client.ScheduledMessageKindReply {
		return "reply in " + space + " · thread " + sm.ThreadId
	}
	return "new thread in " + space
}

func renderScheduled(w io.Writer, items []client.ScheduledMessage, names map[string]string, now time.Time) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(w, "Nothing scheduled. Schedule a message: hub post dev --at 15:02 \"…\", or hub reply msg_… --in 2h \"…\"")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "ID\tWHEN\tWHERE\tSTATE\tTEXT")
	for _, it := range items {
		at := sendWhen(it.SendAt, now)
		if it.State == client.ScheduledMessageStatePending {
			at += " (" + inDelay(it.SendAt, now) + ")"
		}
		text := "-"
		if strings.TrimSpace(it.Body) != "" {
			text = preview(it.Body, 50)
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", it.Id, at, scheduledWhere(it, names), it.State, text)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	for _, it := range items {
		if it.Failure != nil {
			_, _ = fmt.Fprintf(w, "\n%s was not posted: %s (%s). Its text is kept (hub scheduled --json has all of it) until hub scheduled cancel %s drops it.\n",
				it.Id, it.Failure.Message, it.Failure.Code, it.Id)
		}
	}
	_, err := fmt.Fprintln(w, "\n(hub scheduled cancel|send|edit sch_…)")
	return err
}

func newScheduledCancelCmd(opts *options, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "cancel <sch_…>",
		Short:   "Cancel a scheduled message: it is never posted, and its text is removed",
		Example: "  hub scheduled cancel sch_01jd7k6n9fexbr5q2w8y3zt4hq",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.CancelScheduledMessageWithResponse(cmd.Context(), args[0])
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			sm := resp.JSON200
			_, err = fmt.Fprintf(stdout, "Cancelled %s (it was for %s)\n", sm.Id, sendWhen(sm.SendAt, time.Now()))
			return err
		},
	}
	return cmd
}

func newScheduledSendCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:     "send <sch_…>",
		Short:   "Send a scheduled message now, as you",
		Example: "  hub scheduled send sch_01jd7k6n9fexbr5q2w8y3zt4hq",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.SendScheduledMessageNowWithResponse(cmd.Context(), args[0],
				&client.SendScheduledMessageNowParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			_, err = fmt.Fprintf(stdout, "Sent %s now as %s · thread %s\n", args[0], resp.JSON201.Author.DisplayName, resp.JSON201.ThreadId)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newScheduledEditCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key   string
		sched scheduleFlags
	)
	cmd := &cobra.Command{
		Use:   "edit <sch_…> [text... | -] [--at time | --in delay]",
		Short: "Change the text or the time of a scheduled message",
		Long: `Change a scheduled message: the new text (from the arguments, or from stdin with -) and/or a new time (--at or --in).
What you leave out stays. The text is checked for secrets like any post. Only a message that waits can be changed.`,
		Example: `  hub scheduled edit sch_… --at "Mon 09:00"
  hub scheduled edit sch_… - <<'EOF'
  The new text
  EOF`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			later, err := sched.resolve(cmd, time.Now())
			if err != nil {
				return err
			}
			req := client.EditScheduledMessageRequest{SendAt: later.sendAt()}
			if len(args) > 1 {
				body, err := messageText(args[1:], stdin)
				if err != nil {
					return err
				}
				req.Body = &body
			}
			if req.Body == nil && req.SendAt == nil {
				return &exitError{code: ExitUsage, msg: "nothing to change", hint: "pass the new text (or - for stdin), --at or --in (see hub scheduled edit --help)"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			current, err := findScheduled(cmd.Context(), s, args[0])
			if err != nil {
				return err
			}
			resp, err := s.api.EditScheduledMessageWithResponse(cmd.Context(), args[0],
				&client.EditScheduledMessageParams{IfMatch: strconv.Quote(strconv.Itoa(current.Version)), IdempotencyKey: newKey(key)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			note := ""
			if later != nil {
				note = later.note
			}
			return printScheduled(stdout, opts, "Changed", *resp.JSON200, "", note)
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	sched.add(cmd)
	return cmd
}

// findScheduled reads the scheduled message's current version: the hub has no read of one, only the list.
func findScheduled(ctx context.Context, s *session, id string) (*client.ScheduledMessage, error) {
	all, err := listScheduled(ctx, s)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].Id == id {
			return &all[i], nil
		}
	}
	return nil, &exitError{code: ExitNotFound, msg: "no scheduled message " + id + " of yours is waiting or failed", hint: "hub scheduled lists them; one that was sent or cancelled is gone from the list"}
}

// noteOf is how an --at was read ("tomorrow, because 15:02 has passed today"), empty for no time or a plain one.
func (t *sendTime) noteOf() string {
	if t == nil {
		return ""
	}
	return t.note
}

// sendLaterHelp is the part of the help of the commands that write a message.
const sendLaterHelp = `Send later: --at or --in makes the hub post the message at that time, as you (never as someone else). It answers with
a scheduled message (sch_… id) instead of posting; hub scheduled lists, edits, sends or cancels what waits. --at takes
a time of day (15:02: today, or tomorrow when it has passed), "2026-12-16 09:00", "Mon 09:00", "tomorrow 09:00" or an
RFC 3339 time, in your time zone; --in takes 90m, 2h, 1d. At least a minute ahead, at most 30 days, at most 50
waiting. The secret check runs now. A scheduled reply can't answer a question (an ask).`
