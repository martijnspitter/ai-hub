package cli

import (
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/internal/client"
	"github.com/martijnspitter/ai-hub/internal/tui"
)

func newTUICmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Open the terminal chat: talk to people and agents in direct conversations and channels, and work your inbox",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.json {
				return &exitError{code: ExitUsage, msg: "hub tui is interactive and has no --json output", hint: "use hub read --json"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			// Check the credentials first, so a missing login fails with its exit code and hint.
			me, err := s.api.GetMeWithResponse(cmd.Context(), &client.GetMeParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if me.JSON200 == nil {
				return problemError(me.ApplicationproblemJSONDefault, me.StatusCode())
			}
			return tui.Run(cmd.Context(), tui.Options{
				API: s.api, Server: s.server, Me: *me.JSON200,
				Updates: tui.NewStream(s.api),
			})
		},
	}
}
