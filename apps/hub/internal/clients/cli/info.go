package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newInfoCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Show information about a hub server, and whether this CLI can talk to it",
		Long: `Show information about a hub server, and whether this CLI can talk to it.

Every other command sends the API version this CLI speaks; a hub that isn't compatible refuses it with exit code 12.
hub info always answers, so you can see which version to install.`,
		Args: cobra.NoArgs,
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
			v, err := opts.sys.versions()
			if err != nil {
				return err
			}
			verdict := "compatible"
			switch {
			case !v.compatibleWith(info.ApiVersion):
				verdict = "incompatible: " + installHint(info.Version)
			case v.olderThan(client.HubVersions{APIVersion: info.ApiVersion, Version: info.Version}) != "":
				verdict = "older than the hub: " + installHint(info.Version)
			}
			org := ""
			if name := orgName(cmd, s); name != "" {
				org = "  org " + name + "\n"
			}
			_, err = fmt.Fprintf(stdout, "hub %s at %s\n%s  api %s · %s · instance %s\n  this CLI: hub %s · api %s (%s)\n",
				info.Version, s.server, org, info.ApiVersion, mode, info.InstanceId, v.version, v.apiVersion, verdict)
			return err
		},
	}
}
