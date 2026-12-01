package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func newInfoCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Show information about a hub server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetServerInfoWithResponse(cmd.Context())
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			info := resp.JSON200
			if opts.json {
				return json.NewEncoder(stdout).Encode(info)
			}
			mode := "production"
			if info.Dev {
				mode = "DEV MODE"
			}
			_, err = fmt.Fprintf(stdout, "hub %s at %s\n  api %s · %s · instance %s\n",
				info.Version, s.server, info.ApiVersion, mode, info.InstanceId)
			return err
		},
	}
}
