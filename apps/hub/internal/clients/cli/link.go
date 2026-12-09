package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Linking a thread to a Linear issue (ADR-0037 decision 10, #425). The hub links a thread by itself when a message in it holds an
// issue key of a team the org's Linear connection covers; these are the explicit way: to link an issue nobody mentioned, to keep a
// link when the message goes, and to remove a link the hub made.

func newLinkCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "link <thread> <issue>",
		Short: "Link a thread to a Linear issue: its key (ENG-1234) or URL",
		Long: `Link a thread to a Linear issue. The thread's Overview then shows the issue's live status, assignee and priority
(hub read <thread> --overview); its status changes and comments appear in the thread as entries marked "Linear", and
pull requests whose branch or title holds the key show there too. Needs the org's Linear connection (an admin sets it up with
hub admin connections create linear); without one a key stays plain text and this fails with exit code 3.

The hub also links a thread by itself when a message in it mentions a key. hub unlink removes either kind.`,
		Example: "  hub link msg_01jd7k6n9fexbr5q2w8y3zt4hq ENG-1234\n  hub link msg_01jd7k6n9fexbr5q2w8y3zt4hq https://linear.app/acme/issue/ENG-1234/fix-the-login",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			r, err := s.api.LinkThreadIssueWithResponse(cmd.Context(), args[0], &client.LinkThreadIssueParams{IdempotencyKey: newKey(key)}, client.LinkThreadIssueRequest{Issue: args[1]})
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			return printIssueLink(stdout, opts.json, *r.JSON200)
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newUnlinkCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:     "unlink <thread> <issue>",
		Short:   "Remove a thread's link to a Linear issue (one you made, or the one the hub made from a message)",
		Long:    "Remove a thread's link to a Linear issue. A link the hub made from a message does not come back; hub link links it again.",
		Example: "  hub unlink msg_01jd7k6n9fexbr5q2w8y3zt4hq ENG-1234",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			r, err := s.api.UnlinkThreadIssueWithResponse(cmd.Context(), args[0], args[1], &client.UnlinkThreadIssueParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			return printIssueLink(stdout, opts.json, *r.JSON200)
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func printIssueLink(w io.Writer, asJSON bool, l client.ThreadIssueLink) error {
	if asJSON {
		return encode(w, l)
	}
	verb := "Unlinked"
	if l.Linked {
		verb = "Linked"
	}
	_, err := fmt.Fprintf(w, "%s %s: thread %s\n", verb, l.Issue, l.ThreadId)
	return err
}
