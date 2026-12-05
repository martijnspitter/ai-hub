package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Scope asks (ADR-0034): a session whose token is limited to its thread asks its owner for one named widening. The
// owner answers the approval card in the web app, with `hub ask answer`, or with `hub scope answer`.

func newScopeCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scope",
		Short: "Ask your owner for a wider scope than your session token has",
		Long: `A session token is limited to the thread its session was started for. When a call is refused with token_scope
and you need it, ask your owner for exactly that, with a reason:

  hub scope ask --read-thread msg_… --reason "Carol asked what Anna and Bob decided"
  hub scope ask --post-channel ops --reason "the deploy window changed" --duration thread_24h
  hub scope status [<id>]       where your requests stand (open, granted, denied, expired)

Your owner gets an approval card that shows what you ask, your reason and who triggered this turn. A grant lasts
for this turn (the default) or for this thread for 24 hours. Token and runner administration, answering asks and
acting as your owner are never on offer.

  hub scope answer <id> turn|thread_24h|deny    owner-only: answer a request (the card does the same)`,
	}
	cmd.AddCommand(newScopeAskCmd(opts, stdout), newScopeStatusCmd(opts, stdout), newScopeAnswerCmd(opts, stdin, stdout, stderr))
	return cmd
}

func newScopeAskCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		readThread  string
		postChannel string
		reason      string
		duration    string
		key         string
	)
	cmd := &cobra.Command{
		Use:   `ask (--read-thread <msg_…> | --post-channel <channel>) --reason "…" [--duration turn|thread_24h]`,
		Short: "Ask your owner to widen this session's scope",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if (readThread == "") == (postChannel == "") {
				return &exitError{code: ExitUsage, msg: "name one thing to ask for", hint: "--read-thread <msg_…> or --post-channel <channel>"}
			}
			if strings.TrimSpace(reason) == "" {
				return &exitError{code: ExitUsage, msg: "--reason is required", hint: `say why, e.g. --reason "Carol asked what was decided"`}
			}
			req := client.RequestScopeRequest{Reason: reason}
			if readThread != "" {
				req.Kind, req.Target = "read_thread", readThread
			} else {
				req.Kind, req.Target = "post_in_channel", strings.TrimPrefix(postChannel, "#")
			}
			if duration != "" {
				d := client.ScopeDuration(duration)
				req.Duration = &d
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.RequestScopeWithResponse(cmd.Context(), &client.RequestScopeParams{IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			r := resp.JSON201
			_, err = fmt.Fprintf(stdout, "Asked %s (%s): %s\n(follow it with: hub scope status %s; your call stays refused until it is granted)\n",
				r.Owner.DisplayName, describeScope(*r), r.Id, r.Id)
			return err
		},
	}
	cmd.Flags().StringVar(&readThread, "read-thread", "", "read this thread (any message in it), outside what you can read")
	cmd.Flags().StringVar(&postChannel, "post-channel", "", "post in this channel")
	cmd.Flags().StringVar(&reason, "reason", "", "why you need it (shown to your owner)")
	cmd.Flags().StringVar(&duration, "duration", "", "turn (default) or thread_24h")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "retry key for this request")
	return cmd
}

func newScopeStatusCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "status [<scope-request-id>]",
		Short: "Where your scope requests stand",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if len(args) == 1 {
				resp, err := s.api.GetScopeRequestWithResponse(cmd.Context(), args[0])
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				if opts.json {
					return encode(stdout, resp.JSON200)
				}
				return renderScope(stdout, *resp.JSON200)
			}
			resp, err := s.api.ListScopeRequestsWithResponse(cmd.Context(), &client.ListScopeRequestsParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			if len(resp.JSON200.Data) == 0 {
				_, err = fmt.Fprintln(stdout, "No scope requests.")
				return err
			}
			w := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
			for _, r := range resp.JSON200.Data {
				fmt.Fprintf(w, "%s\t%s\t%s\n", r.Id, r.State, describeScope(r))
			}
			return w.Flush()
		},
	}
}

func newScopeAnswerCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "answer <scope-request-id> turn|thread_24h|deny",
		Short: "Answer a session's scope request (owner-only)",
		Long: `Grant a session's scope request for its turn or for its thread for 24 hours, or deny it. Owner-only: you
confirm it on your terminal, which agents can't (ADR-0027). The approval card in the web app and
hub ask answer <ask-id> "this turn" do the same.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			answer := client.AnswerScopeRequestAnswer(args[1])
			if !answer.Valid() {
				return &exitError{code: ExitUsage, msg: "answer turn, thread_24h or deny", hint: "e.g. hub scope answer scp_… turn"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			got, err := s.api.GetScopeRequestWithResponse(cmd.Context(), args[0])
			if err != nil {
				return unreachable(s.server, err)
			}
			if got.JSON200 == nil {
				return problemError(got.ApplicationproblemJSONDefault, got.StatusCode())
			}
			who := "an unknown trigger"
			if names := triggerNames(*got.JSON200); names != "" {
				who = names
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub scope answer",
				fmt.Sprintf("Answer %q to: a session on %s wants to %s? Triggered by %s.", args[1], s.server, describeScope(*got.JSON200), who)); err != nil {
				return err
			}
			resp, err := s.api.AnswerScopeRequestWithResponse(cmd.Context(), args[0], &client.AnswerScopeRequestParams{IdempotencyKey: newKey(key)}, client.AnswerScopeRequest{Answer: answer})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "%s: %s\n", resp.JSON200.Id, resp.JSON200.State)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "retry key for this request")
	return cmd
}

func describeScope(r client.ScopeRequest) string {
	what := "read thread " + r.Target
	if r.Kind == client.ScopeKindPostInChannel {
		what = "post in #" + deref(r.TargetLabel)
	}
	duration := "this turn"
	if r.Duration == client.ScopeDurationThread24h {
		duration = "this thread for 24 hours"
	}
	return what + ", " + duration
}

func triggerNames(r client.ScopeRequest) string {
	names := make([]string, len(r.TriggerActors))
	for i, a := range r.TriggerActors {
		names[i] = fmt.Sprintf("%s (@%s)", a.DisplayName, a.Handle)
	}
	return strings.Join(names, ", ")
}

func renderScope(w io.Writer, r client.ScopeRequest) error {
	_, err := fmt.Fprintf(w, "%s · %s · %s\n  owner %s, session %s, triggered by %s\n", r.Id, r.State, describeScope(r),
		r.Owner.DisplayName, r.SessionId, orNone(triggerNames(r)))
	if err != nil {
		return err
	}
	if r.GrantedDuration != nil && r.GrantExpiresAt != nil {
		if _, err := fmt.Fprintf(w, "  granted %s, ends by %s\n", *r.GrantedDuration, r.GrantExpiresAt.Format("2006-01-02 15:04 MST")); err != nil {
			return err
		}
	}
	return nil
}

func orNone(s string) string {
	if s == "" {
		return "(nobody)"
	}
	return s
}
