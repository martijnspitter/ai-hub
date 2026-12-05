package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// newAdminAuditCmd is `hub admin audit`: the admin audit log (list_audit_log, #294).
func newAdminAuditCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		typ   string
		limit int
	)
	cmd := &cobra.Command{
		Use:   "audit",
		Short: "Read the admin audit log: who changed roles, tokens, grants and policies (newest first)",
		Long: `Read what changed who can do what on this hub, newest first: role changes, deactivations and revoked tokens,
sign-ins linked to a person, runners registered and revoked, session tokens minted, thread wake grants and agent
policy changes. Each line says when, what, who did it and what it was about.
Admins only, signed in as themselves: an agent token is refused (ADR-0027), so is a session token.`,
		Example: `  hub admin audit
  hub admin audit --type user.role_changed --limit 10
  hub admin audit --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var all []client.Event
			var after *string
			for len(all) < limit {
				params := &client.ListAuditLogParams{After: after, Limit: intp(min(limit-len(all), 200))}
				if typ != "" {
					params.Type = &typ
				}
				resp, err := s.api.ListAuditLogWithResponse(cmd.Context(), params)
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				all = append(all, resp.JSON200.Data...)
				if after = resp.JSON200.NextCursor; after == nil {
					break
				}
			}
			if opts.json {
				return encode(stdout, all)
			}
			if len(all) == 0 {
				_, err := fmt.Fprintln(stdout, "No audit entries.")
				return err
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "WHEN\tTYPE\tBY\tABOUT\tDETAILS")
			for _, e := range all {
				at := e.OccurredAt
				_, _ = fmt.Fprintf(tw, "%s\t%s\t@%s\t%s\t%s\n", when(&at), e.Type, e.Actor.Handle, e.Subject, auditDetails(e.Payload))
			}
			return tw.Flush()
		},
	}
	cmd.Flags().StringVar(&typ, "type", "", "only entries of this event type, e.g. user.role_changed")
	cmd.Flags().IntVar(&limit, "limit", 50, "how many entries to read, newest first")
	return cmd
}

// auditDetails shows a payload's scalar fields as key=value, in key order; lists show their length.
func auditDetails(payload map[string]any) string {
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		switch v := payload[k].(type) {
		case []any:
			parts = append(parts, fmt.Sprintf("%s=%d", k, len(v)))
		case map[string]any:
		default:
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
	}
	return strings.Join(parts, " ")
}
