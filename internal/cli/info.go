package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/internal/client"
)

const defaultServer = "http://127.0.0.1:8080"

// serverURL resolves the hub base URL: --server flag, then HUB_SERVER, then the local default.
func serverURL(flag string) string {
	if flag != "" {
		return strings.TrimRight(flag, "/")
	}
	if v, ok := os.LookupEnv("HUB_SERVER"); ok && v != "" {
		return strings.TrimRight(v, "/")
	}
	return defaultServer
}

func newAPIClient(server string) (*client.ClientWithResponses, error) {
	return client.NewClientWithResponses(server + "/v1")
}

// problemError turns an API problem into a CLI error that prints its hint.
func problemError(p *client.Problem, status int) error {
	if p == nil {
		return &exitError{code: ExitError, msg: fmt.Sprintf("unexpected response status %d", status)}
	}
	msg := p.Title + " (" + p.Code + ")"
	if p.Detail != nil {
		msg += ": " + *p.Detail
	}
	hint := ""
	if p.Hint != nil {
		hint = *p.Hint
	}
	return &exitError{code: ExitError, msg: msg, hint: hint}
}

func newInfoCmd(opts *options, stdout io.Writer) *cobra.Command {
	var server string
	cmd := &cobra.Command{
		Use:   "info",
		Short: "Show information about a hub server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			base := serverURL(server)
			c, err := newAPIClient(base)
			if err != nil {
				return &exitError{code: ExitUsage, msg: err.Error()}
			}
			resp, err := c.GetServerInfoWithResponse(cmd.Context())
			if err != nil {
				return &exitError{
					code: ExitError, msg: "cannot reach hub at " + base + ": " + err.Error(),
					hint: "start one with `make dev`, or pass --server / set HUB_SERVER",
				}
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
				info.Version, base, info.ApiVersion, mode, info.InstanceId)
			return err
		},
	}
	cmd.Flags().StringVar(&server, "server", "", "hub base URL (default $HUB_SERVER or "+defaultServer+")")
	return cmd
}
