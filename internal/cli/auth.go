package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/internal/client"
)

func newLoginCmd(opts *options, stdout io.Writer) *cobra.Command {
	var email, name, tokenName string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in to a hub and store an API token for this machine",
		Long: `Sign in to a hub. Until Google login lands (#17), only hubs in dev mode can be signed in to:
the email (default: git config user.email) is all it takes.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			info, err := s.api.GetServerInfoWithResponse(cmd.Context())
			if err != nil {
				return unreachable(s.server, err)
			}
			if info.JSON200 == nil {
				return problemError(info.ApplicationproblemJSONDefault, info.StatusCode())
			}
			if !info.JSON200.Dev {
				return &exitError{
					code: ExitError, msg: "this hub has no CLI login yet (it is not in dev mode)",
					hint: "Google sign-in for the CLI arrives with https://github.com/martijnspitter/ai-hub/issues/17",
				}
			}
			if email == "" {
				email = gitConfig(cmd.Context(), "user.email")
			}
			if email == "" {
				return &exitError{code: ExitUsage, msg: "no email to sign in with", hint: "pass --email you@example.com, or set git config user.email"}
			}
			if name == "" {
				name = gitConfig(cmd.Context(), "user.name")
			}
			if tokenName == "" {
				host, _ := os.Hostname()
				tokenName = "hub CLI on " + host
			}
			body := client.DevTokenRequest{Email: openapi_types.Email(email), TokenName: &tokenName}
			if name != "" {
				body.DisplayName = &name
			}
			resp, err := s.api.CreateDevTokenWithResponse(cmd.Context(), body)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			tok := resp.JSON201
			creds, err := loadCredentials()
			if err != nil {
				return err
			}
			creds.Servers[s.server] = credential{Token: tok.Token, Handle: tok.Me.User.Handle, Email: string(tok.Me.User.Email), SavedAt: time.Now().UTC()}
			if err := saveCredentials(creds); err != nil {
				return err
			}
			if opts.json {
				return json.NewEncoder(stdout).Encode(tok.Me)
			}
			_, err = fmt.Fprintf(stdout, "Signed in to %s as %s (@%s).\nYour agent is %s (@%s).\n",
				s.server, tok.Me.User.DisplayName, tok.Me.User.Handle, tok.Me.Agent.DisplayName, tok.Me.Agent.Handle)
			return err
		},
	}
	cmd.Flags().StringVar(&email, "email", "", "email to sign in with (default: git config user.email)")
	cmd.Flags().StringVar(&name, "name", "", "display name for a new account (default: git config user.name)")
	cmd.Flags().StringVar(&tokenName, "token-name", "", "label for this token (default: hub CLI on <hostname>)")
	return cmd
}

func gitConfig(ctx context.Context, key string) string {
	out, err := exec.CommandContext(ctx, "git", "config", "--get", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func newLogoutCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Revoke this machine's token and forget it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if s.token != "" {
				if _, err := s.api.RevokeCurrentTokenWithResponse(cmd.Context()); err != nil {
					return unreachable(s.server, err)
				}
			}
			creds, err := loadCredentials()
			if err != nil {
				return err
			}
			delete(creds.Servers, s.server)
			if err := saveCredentials(creds); err != nil {
				return err
			}
			if !opts.json {
				_, err = fmt.Fprintf(stdout, "Signed out of %s.\n", s.server)
			}
			return err
		},
	}
}

func newWhoamiCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show who you are signed in as, and who you act as (--as agent)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetMeWithResponse(cmd.Context(), &client.GetMeParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			me := resp.JSON200
			if opts.json {
				return json.NewEncoder(stdout).Encode(me)
			}
			line := fmt.Sprintf("%s (@%s) on %s", me.User.DisplayName, me.User.Handle, s.server)
			if me.ActingAs.Type == client.ActorTypeAgent {
				line += fmt.Sprintf("\n  acting as %s (@%s)", me.ActingAs.DisplayName, me.ActingAs.Handle)
			}
			if me.Via != nil {
				var via []string
				if me.Via.Harness != nil {
					via = append(via, *me.Via.Harness)
				}
				if me.Via.Label != nil {
					via = append(via, *me.Via.Label)
				}
				line += "\n  via " + strings.Join(via, " · ")
			}
			_, err = fmt.Fprintln(stdout, line)
			return err
		},
	}
}
