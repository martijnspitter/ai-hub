package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newAdminCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin",
		Short: "Run the hub (admins only, with a person token)",
	}
	var key string
	rebuild := &cobra.Command{
		Use:   "rebuild <projection|all>",
		Short: "Rebuild read models by replaying the event log (after a projector changes)",
		Long: `Empty a projection's read models (or every projection's, with all) and replay the whole event log into them,
in one transaction: writes wait until it is done, and reads see the old read models until it commits.
An unknown name fails and lists the projections. Admins only, signed in as themselves: an agent token is refused (ADR-0027).`,
		Example: `  hub admin rebuild all
  hub admin rebuild messaging`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.RebuildProjectionsWithResponse(cmd.Context(), &client.RebuildProjectionsParams{IdempotencyKey: newKey(key)},
				client.RebuildProjectionsRequest{Projection: args[0]})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Rebuilt %s from %d events (up to seq %d)\n",
				strings.Join(resp.JSON200.Projections, ", "), resp.JSON200.Events, resp.JSON200.Seq)
			return err
		},
	}
	rebuild.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(rebuild, newAdminUsersCmd(opts, stdout), newAdminAuditCmd(opts, stdout))
	cmd.AddCommand(newPeopleAdminCmds(opts, stdin, stdout, stderr)...)
	cmd.AddCommand(newAdminReposCmd(opts, stdin, stdout, stderr))
	cmd.AddCommand(newAdminOrgCmd(opts, stdin, stdout, stderr))
	cmd.AddCommand(newAdminConnectionsCmd(opts, stdin, stdout, stderr))
	return cmd
}
