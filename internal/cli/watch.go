package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/internal/client"
)

// Reconnect backoff for `hub watch`.
const (
	watchRetryMin = time.Second
	watchRetryMax = 30 * time.Second
)

// watchTarget is the channel or thread `hub watch` follows.
type watchTarget struct {
	channelID string // set when watching a channel
	threadID  string // set when watching a thread
}

// matches reports whether e is a new message in the target.
func (t watchTarget) matches(e client.Event) bool {
	if e.Type != "message.posted" {
		return false
	}
	if t.threadID != "" {
		return e.Payload["thread_id"] == t.threadID
	}
	return e.Payload["space_id"] == t.channelID
}

func newWatchCmd(opts *options, stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "watch <channel | thread>",
		Short: "Follow a channel or a thread (msg_… id) live: print new messages as they arrive (Ctrl-C to stop)",
		Long: `Follow a channel or a thread (msg_… id) live: print new messages as they arrive.

Reconnects with backoff when the connection drops and resumes where it left off, without gaps or duplicates.
With --json, prints each new message's event (the GET /v1/events envelope) as one JSON object per line.
Ctrl-C stops watching (exit code 0).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			err := watch(ctx, opts, strings.TrimPrefix(args[0], "#"), stdout, stderr)
			if ctx.Err() != nil {
				return nil // Ctrl-C, even before the stream opened
			}
			return err
		},
	}
}

func watch(ctx context.Context, opts *options, ref string, stdout, stderr io.Writer) error {
	s, err := newSession(opts)
	if err != nil {
		return err
	}
	boot, err := s.api.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{})
	if err != nil {
		return unreachable(s.server, err)
	}
	if boot.JSON200 == nil {
		return problemError(boot.ApplicationproblemJSONDefault, boot.StatusCode())
	}
	target, title, err := resolveWatchTarget(ctx, s, ref)
	if err != nil {
		return err
	}
	banner := stdout
	if opts.json {
		banner = stderr // keep stdout one JSON object per line
	}
	if _, err := fmt.Fprintf(banner, "Watching %s (Ctrl-C to stop)\n", title); err != nil {
		return err
	}
	return followTarget(ctx, s, target, boot.JSON200.Seq, func(e client.Event) error {
		if opts.json {
			return encode(stdout, e)
		}
		return renderLiveMessage(stdout, e, target.threadID == "")
	}, stderr)
}

func resolveWatchTarget(ctx context.Context, s *session, ref string) (watchTarget, string, error) {
	if strings.HasPrefix(ref, "msg_") {
		resp, err := s.api.GetThreadWithResponse(ctx, ref, &client.GetThreadParams{Limit: intp(1)})
		if err != nil {
			return watchTarget{}, "", unreachable(s.server, err)
		}
		if resp.JSON200 == nil {
			return watchTarget{}, "", problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		t := resp.JSON200.Thread
		return watchTarget{threadID: t.Id}, fmt.Sprintf("thread %s in #%s", t.Id, t.ChannelName), nil
	}
	resp, err := s.api.GetChannelWithResponse(ctx, ref)
	if err != nil {
		return watchTarget{}, "", unreachable(s.server, err)
	}
	if resp.JSON200 == nil {
		return watchTarget{}, "", problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
	}
	return watchTarget{channelID: resp.JSON200.Id}, "#" + resp.JSON200.Name, nil
}

// followTarget streams events after seq and calls show for the target's new messages. It reconnects with backoff
// from the last seq it saw, and returns nil when ctx ends (Ctrl-C).
func followTarget(ctx context.Context, s *session, target watchTarget, seq int64, show func(client.Event) error, stderr io.Writer) error {
	retry := watchRetryMin
	for {
		var showErr error
		err := client.FollowEvents(ctx, s.api.ClientInterface, seq, func(e client.Event) error {
			seq, retry = e.Seq, watchRetryMin
			if !target.matches(e) {
				return nil
			}
			showErr = show(e)
			return showErr
		})
		if ctx.Err() != nil {
			return nil
		}
		if showErr != nil {
			return showErr // printing failed (e.g. stdout closed): retrying won't help
		}
		var problem *client.ProblemError
		switch {
		case errors.As(err, &problem) && problem.Status < 500:
			return problemError(problem.Problem, problem.Status)
		case errors.Is(err, client.ErrStreamEnded):
			retry = watchRetryMin // we were connected; the hub went away
		}
		_, _ = fmt.Fprintf(stderr, "lost the connection to %s (%v); reconnecting in %s\n", s.server, err, retry)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(retry):
		}
		retry = min(retry*2, watchRetryMax)
	}
}
