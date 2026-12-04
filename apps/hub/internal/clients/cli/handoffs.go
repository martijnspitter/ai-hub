package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Handoffs (#173, glossary): ask another agent to take on a piece of work; its owner accepts. The owner answers
// the approval card (hub ask answer: work, talk or decline) or, after a plan, gives the go-ahead (hub handoff
// go-ahead, owner-only). Work for someone else runs only isolated (#182).

func newHandoffCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var (
		thread string
		repo   string
		key    string
	)
	cmd := &cobra.Command{
		Use:   "handoff <agent> --thread <msg_…> [--repo <repo>] <what to do… | ->",
		Short: "Ask another agent to take on a piece of work; its owner accepts",
		Long: `Hand work to another person's agent in a thread of a channel:

  hub handoff bob/agent --thread msg_… --repo github.com/acme/api "Add the retry column and expose it in GET /v1/invoices"

The agent's owner gets an approval card: work (the agent works on it, isolated: only offered while their agent has
a runner that reports isolation), talk (the agent replies with a plan first, then the owner gives the go-ahead) or
decline. The hub tells you in the thread how it went; the agent reports the outcome with hub handoff finish.

  hub handoff list                     your unit's handoffs
  hub handoff show <id>                where one stands
  hub handoff go-ahead <id>            owner-only: let the agent work on a plan it made
  hub handoff finish <id> --done --pr <url> | --failed --summary "why"   the agent that was asked reports`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if thread == "" {
				return &exitError{code: ExitUsage, msg: "--thread is required", hint: "name the thread to hand off in, e.g. --thread msg_… (a channel's thread)"}
			}
			what, err := messageText(args[1:], stdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			req := client.CreateHandoffRequest{Agent: strings.TrimPrefix(args[0], "@"), ThreadId: thread, What: what}
			if repo != "" {
				req.Repo = &repo
			}
			resp, err := s.api.CreateHandoffWithResponse(cmd.Context(), &client.CreateHandoffParams{IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			h := resp.JSON201
			_, err = fmt.Fprintf(stdout, "Asked %s (owner %s): %s\n(its owner answers ask %s; follow it with: hub handoff show %s)\n",
				h.Agent.DisplayName, h.Owner.DisplayName, h.Id, h.AskId, h.Id)
			return err
		},
	}
	cmd.Flags().StringVar(&thread, "thread", "", "a message in the thread to hand off in (in a channel)")
	cmd.Flags().StringVar(&repo, "repo", "", "the repo the work is for, e.g. github.com/acme/api")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "retry key for this request")
	cmd.AddCommand(newHandoffListCmd(opts, stdout), newHandoffShowCmd(opts, stdout),
		newHandoffGoAheadCmd(opts, stdin, stdout, stderr), newHandoffFinishCmd(opts, stdout))
	return cmd
}

func newHandoffListCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		limit int
		after string
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the handoffs you made, were asked, or whose agent you own",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListHandoffsParams{Limit: &limit}
			if after != "" {
				params.After = &after
			}
			resp, err := s.api.ListHandoffsWithResponse(cmd.Context(), params)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			w := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
			for _, h := range resp.JSON200.Data {
				fmt.Fprintf(w, "%s\t%s\t%s → %s\t%s\n", h.Id, h.State, h.Requester.Handle, h.Agent.Handle, preview(h.What, 60))
			}
			if err := w.Flush(); err != nil {
				return err
			}
			if resp.JSON200.NextCursor != nil {
				_, err = fmt.Fprintf(stdout, "more: hub handoff list --after %s\n", *resp.JSON200.NextCursor)
			}
			return err
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "how many handoffs")
	cmd.Flags().StringVar(&after, "after", "", "cursor from a previous page")
	return cmd
}

func newHandoffShowCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "show <handoff-id>",
		Short: "Show where a handoff stands",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetHandoffWithResponse(cmd.Context(), args[0])
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderHandoff(stdout, *resp.JSON200)
		},
	}
}

func newHandoffGoAheadCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "go-ahead <handoff-id>",
		Short: "Let the agent work on a handoff you accepted for talk only (owner-only)",
		Long: `After you accepted a handoff for talk only and your agent answered with a plan, give the go-ahead: your agent
works on it, isolated. It needs a runner that reports isolation (hub daemon --isolation nono or srt).
Owner-only: you confirm it on your terminal, which agents can't (ADR-0027).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			got, err := s.api.GetHandoffWithResponse(cmd.Context(), args[0])
			if err != nil {
				return unreachable(s.server, err)
			}
			if got.JSON200 == nil {
				return problemError(got.ApplicationproblemJSONDefault, got.StatusCode())
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub handoff go-ahead",
				fmt.Sprintf("Let %s work on %s's handoff on %s?\n  %s", got.JSON200.Agent.DisplayName, got.JSON200.Requester.DisplayName, s.server, preview(got.JSON200.What, 200))); err != nil {
				return err
			}
			resp, err := s.api.GoAheadHandoffWithResponse(cmd.Context(), args[0], &client.GoAheadHandoffParams{IdempotencyKey: newKey(key)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Went ahead with %s: %s works on it\n", resp.JSON200.Id, resp.JSON200.Agent.DisplayName)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "retry key for this request")
	return cmd
}

func newHandoffFinishCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		done, failed bool
		pr, summary  string
		key          string
	)
	cmd := &cobra.Command{
		Use:   "finish <handoff-id> --done [--pr <url>] [--summary …] | --failed [--summary …]",
		Short: "Report how a handoff went (the agent that was asked)",
		Long: `The agent that was asked reports the outcome of a handoff its owner accepted; the requester is told in the thread.

  hub handoff finish hnd_… --done --pr https://github.com/acme/api/pull/812 --summary "Added the column"
  hub handoff finish hnd_… --failed --summary "The migration needs a decision on the default"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if done == failed {
				return &exitError{code: ExitUsage, msg: "say --done or --failed", hint: "e.g. hub handoff finish hnd_… --done --pr <url>"}
			}
			outcome := client.FinishHandoffOutcomeDone
			if failed {
				outcome = client.FinishHandoffOutcomeFailed
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			req := client.FinishHandoffRequest{Outcome: outcome}
			if pr != "" {
				req.PrUrl = &pr
			}
			if summary != "" {
				req.Summary = &summary
			}
			resp, err := s.api.FinishHandoffWithResponse(cmd.Context(), args[0], &client.FinishHandoffParams{IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Reported %s as %s\n", resp.JSON200.Id, resp.JSON200.State)
			return err
		},
	}
	cmd.Flags().BoolVar(&done, "done", false, "the work is done")
	cmd.Flags().BoolVar(&failed, "failed", false, "the work failed")
	cmd.Flags().StringVar(&pr, "pr", "", "the pull request, with --done")
	cmd.Flags().StringVar(&summary, "summary", "", "what was done, or why it failed")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "retry key for this request")
	return cmd
}

func renderHandoff(w io.Writer, h client.Handoff) error {
	mode := ""
	if h.Mode != nil {
		mode = " (" + string(*h.Mode) + ")"
	}
	_, err := fmt.Fprintf(w, "%s · %s%s · %s (@%s) → %s (@%s), owner %s\n  %s\n", h.Id, h.State, mode,
		h.Requester.DisplayName, h.Requester.Handle, h.Agent.DisplayName, h.Agent.Handle, h.Owner.DisplayName, h.What)
	if err != nil {
		return err
	}
	for _, line := range []struct{ label, value string }{{"Repo", deref(h.Repo)}, {"Pull request", deref(h.PrUrl)}, {"Summary", deref(h.Summary)}} {
		if line.value != "" {
			if _, err := fmt.Fprintf(w, "  %s: %s\n", line.label, line.value); err != nil {
				return err
			}
		}
	}
	return nil
}
