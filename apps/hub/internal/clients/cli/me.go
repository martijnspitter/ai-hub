package cli

import (
	"fmt"
	"io"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub me set` (#402): a person changes their own display name. The handle never changes; the agent's derived name
// follows. Owner-only, like the rest of the person's own settings: confirmed on a terminal (ADR-0027).

func newMeCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "me",
		Short: "Change your own profile (owner-only); `hub whoami` shows it",
	}
	var name, key string
	set := &cobra.Command{
		Use:   "set --name \"Anna de Vries\"",
		Short: "Change your display name (owner-only)",
		Long: `Change your display name (1 to 80 characters). Your handle never changes, so mentions and links keep working. Your
agent's name follows ("Anna de Vries' agent"), unless you gave it a name of its own (hub agent profile set --name).
Signing in again doesn't change it back.

  hub me set --name "Anna de Vries"

Owner-only: you confirm it on your terminal, which agents can't (ADR-0027).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("name") {
				return &exitError{code: ExitUsage, msg: "nothing to change", hint: "pass --name"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub me set", "Change your name on "+s.server+"?"); err != nil {
				return err
			}
			me, err := s.api.GetMeWithResponse(cmd.Context(), &client.GetMeParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if me.JSON200 == nil {
				return problemError(me.ApplicationproblemJSONDefault, me.StatusCode())
			}
			if me.JSON200.User.Version == nil {
				return &exitError{code: ExitUsage, msg: "this hub is too old for hub me set", hint: "Update the hub, or change your name in the web app."}
			}
			resp, err := s.api.SetMeWithResponse(cmd.Context(),
				&client.SetMeParams{IfMatch: `"` + strconv.Itoa(*me.JSON200.User.Version) + `"`, IdempotencyKey: newKey(key)},
				client.SetMeRequest{DisplayName: name})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			u, a := resp.JSON200.User, resp.JSON200.Agent
			_, err = fmt.Fprintf(stdout, "%s (@%s)\n  your agent %s (@%s)\n", u.DisplayName, u.Handle, a.DisplayName, a.Handle)
			return err
		},
	}
	set.Flags().StringVar(&name, "name", "", "your display name")
	set.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(set)
	return cmd
}
