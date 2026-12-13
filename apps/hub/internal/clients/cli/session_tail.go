package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/transcript"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub session tail (#400): the transcript of a headless turn, read from the harness's own files on the machine that
// ran it. The hub answers only which session, which harness and which runner (data it already has); the transcript
// never goes to the hub or the web (ADR-0007, ADR-0012).

const tailPoll = 300 * time.Millisecond

func newSessionCmd(opts *options, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Look into one of your agent's sessions (tail)",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newSessionTailCmd(opts, stdout))
	return cmd
}

func newSessionTailCmd(opts *options, stdout io.Writer) *cobra.Command {
	var follow, full bool
	cmd := &cobra.Command{
		Use:   "tail <session> [--follow] [--full] [--json]",
		Short: "Show what a headless session did, read from the harness's own transcript on this machine",
		Long: `Show the transcript of one of your agent's sessions (ses_…, see hub sessions) like the terminal: the prompt, the
agent's messages, each tool call as one line (Bash: make check, Edit: session.go), its result truncated, and the turn
boundaries. --full truncates nothing. --follow keeps reading as the transcript grows (Ctrl-C stops). --json prints the
harness's raw events, one per line.

In a terminal that supports the Program Status Protocol (OSC 7501), such as Rex, --follow shows the session's state on
the tab: working while a turn runs, blocked (with "usage limit until 14:30" or "waiting for an answer") while it waits,
done when the turn ends, error when it failed. Other terminals ignore it. Only a state and a short reason are written,
and only when standard output is a terminal; HUB_NO_PROGRAM_STATUS=1 turns it off.

Run it on the machine that ran the session: the transcript is the harness's own file (Claude Code's projects folder,
pi's sessions folder, or where a sandboxed session wrote it). Nothing is sent to the hub; the hub only tells which
harness, session id and runner. Only your agent's owner, or the agent itself, may read it.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return tailSession(cmd.Context(), opts, stdout, args[0], follow, full)
		},
	}
	cmd.Flags().BoolVar(&follow, "follow", false, "keep reading as the transcript grows")
	cmd.Flags().BoolVar(&full, "full", false, "don't truncate prompts, commands and results")
	return cmd
}

// tailSession is hub session tail: find the session's transcript on this machine and render it, following it when asked.
func tailSession(ctx context.Context, opts *options, stdout io.Writer, id string, follow, full bool) error {
	s, err := newSession(opts)
	if err != nil {
		return err
	}
	sess, err := findThreadSession(ctx, s, id)
	if err != nil {
		return err
	}
	if err := checkRunner(ctx, opts.sys.env, s, sess); err != nil {
		return err
	}
	path, tried, err := transcript.Find(sess.Harness, sess.ResumeId, transcript.DefaultRoots())
	if err != nil {
		return &exitError{code: ExitNotFound, msg: err.Error()}
	}
	if path == "" {
		return &exitError{
			code: ExitNotFound,
			msg:  "no transcript of session " + sess.Id + " (" + sess.Harness + " session " + sess.ResumeId + ") on this machine; tried:\n  " + strings.Join(tried, "\n  "),
			hint: "run the command on the machine that ran the session (hub sessions shows its runner), and check the session has started a turn",
		}
	}
	r := transcript.NewRenderer(stdout, transcript.Options{Full: full})
	turnStarted, stopStatus := func(int) {}, func() {}
	if follow {
		turnStarted, stopStatus = followStatus(ctx, opts.progress(), s, sess)
	}
	defer stopStatus()
	turns, startedAt := 0, time.Now() // the transcript is read from its start: only a prompt that arrives now starts a turn
	return transcript.Lines(ctx, path, follow, tailPoll, func(line []byte) error {
		if opts.json {
			_, err := fmt.Fprintf(stdout, "%s\n", line)
			return err
		}
		for _, it := range transcript.Parse(sess.Harness, line) {
			if it.Kind == transcript.Prompt {
				turns++
				if it.Time.After(startedAt) {
					turnStarted(turns)
				}
			}
			if err := r.Render(it); err != nil {
				return err
			}
		}
		return nil
	})
}

// findThreadSession looks the session up among the sessions the caller may see: the agent's own, for the agent and for
// its owner (list_thread_sessions). The hub shows nobody else's, so an id that isn't there is refused alike, whether it
// exists or not: asking must not tell who has which sessions.
func findThreadSession(ctx context.Context, s *session, id string) (client.ThreadSession, error) {
	states := []client.ThreadSessionState{
		client.ThreadSessionStateStarting, client.ThreadSessionStateWorking, client.ThreadSessionStateWaiting,
		client.ThreadSessionStateIdle, client.ThreadSessionStateEnded,
	}
	var after *string
	for {
		resp, err := s.api.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{State: &states, After: after, Limit: intp(100)})
		if err = checkBody(s.server, resp, err); err != nil {
			return client.ThreadSession{}, err
		}
		for _, ts := range resp.JSON200.Data {
			if ts.Id == id {
				return ts, nil
			}
		}
		if after = resp.JSON200.NextCursor; after == nil {
			break
		}
	}
	return client.ThreadSession{}, &exitError{
		code: ExitForbidden, msg: id + " isn't a session of your agent",
		hint: "only your agent's owner, or the agent itself, may read its sessions; hub sessions --all lists them",
	}
}

// checkRunner refuses a session another runner ran: its harness files are on that machine.
func checkRunner(ctx context.Context, getenv func(string) string, s *session, sess client.ThreadSession) error {
	if sess.RunnerId == nil {
		return nil // started with a plain agent token: no runner to compare; look here
	}
	if key, ok, _ := runnerKeyFor(getenv, s.server); ok && key.RunnerID == *sess.RunnerId {
		return nil
	}
	name := *sess.RunnerId
	if resp, err := s.api.ListRunnersWithResponse(ctx, &client.ListRunnersParams{Limit: intp(200)}); err == nil && resp.JSON200 != nil {
		for _, r := range resp.JSON200.Data {
			if r.Id == *sess.RunnerId {
				name = r.Name + " (" + r.Id + ")"
			}
		}
	}
	return &exitError{
		code: ExitNotFound, msg: "this session ran on " + name + "; run the command there",
		hint: "the transcript stays on the machine that ran the session (hub runners lists your agent's runners)",
	}
}
