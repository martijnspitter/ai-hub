package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newLoginCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var (
		email, name, tokenName string
		withGoogle, noBrowser  bool
	)
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in to a hub and store an API token for this machine",
		Long: `Sign in to a hub and store an API token for this machine.

The token acts as you (a person token). It goes into the OS keychain (macOS Keychain, or the Secret Service on
Linux with secret-tool installed); without one, or with HUB_CONFIG_DIR set, into credentials.json (readable only by
you). Your agent never uses it: give it an agent token instead (hub agent token, ADR-0027).

Signing in with Google (whenever the hub doesn't offer dev login, or with --google): hub login shows a code and a URL (and opens
the URL in your browser unless --no-browser). Approve the sign-in there, signed in to Google, and this machine gets
a token. Google's client secrets stay on the hub.

With --server <url>, the hub becomes this machine's default (config.json in the config dir): later commands, hub daemon
included, need no --server. The order is --server, then HUB_SERVER, then that saved hub, then http://127.0.0.1:8080.

Dev login (hubs in dev mode that offer it: no Google configured, or HUB_DEV_LOGIN=true): the email (default: git config user.email) is all it takes.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			server := serverURL(opts.sys.env, opts.server)
			// Sign in anonymously: an old token for this hub may be expired or revoked, and the hub rejects bad tokens.
			versions, err := opts.sys.versions()
			if err != nil {
				return err
			}
			anon, err := client.NewClientWithResponses(server+"/v1",
				client.WithClientVersion(versions.clientVersion(), warnWhenOlder(versions, stderr)))
			if err != nil {
				return &exitError{code: ExitUsage, msg: err.Error()}
			}
			info, err := anon.GetServerInfoWithResponse(cmd.Context())
			if err = checkBody(server, info, err); err != nil {
				return err
			}
			// Before signing in: a token is no use to a CLI the hub refuses.
			if !versions.compatibleWith(info.JSON200.ApiVersion) {
				return errIncompatible(versions, info.JSON200)
			}
			if tokenName == "" {
				host, _ := os.Hostname()
				tokenName = "hub CLI on " + host
			}
			// Dev login only when the hub offers it (dev mode without Google, or HUB_DEV_LOGIN=true) and
			// --google isn't set; otherwise Google's device flow.
			providers, err := anon.ListLoginProvidersWithResponse(cmd.Context())
			if err = checkBody(server, providers, err); err != nil {
				return err
			}
			devOffered := false
			for _, p := range providers.JSON200.Data {
				if p.Id == "dev" {
					devOffered = true
				}
			}
			var tok *client.TokenResponse
			if devOffered && !withGoogle {
				tok, err = devLogin(cmd.Context(), anon, server, email, name, tokenName)
			} else {
				// With --json, stdout is for the result: the instructions go to stderr.
				prompt := stdout
				if opts.json {
					prompt = stderr
				}
				tok, err = deviceLogin(cmd.Context(), opts.sys, anon, server, tokenName, !noBrowser, prompt)
			}
			if err != nil {
				return err
			}
			if err := keepLogin(cmd.Context(), opts, server, tok, stderr); err != nil {
				return err
			}
			if opts.json {
				return json.NewEncoder(stdout).Encode(tok.Me)
			}
			return printSignedIn(opts, stdin, stdout, stderr, server, tok)
		},
	}
	cmd.Flags().BoolVar(&withGoogle, "google", false, "sign in with Google even if the hub is in dev mode")
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "don't open the sign-in page in a browser (Google sign-in)")
	cmd.Flags().StringVar(&email, "email", "", "dev login: email to sign in with (default: git config user.email)")
	cmd.Flags().StringVar(&name, "name", "", "dev login: display name for a new account (default: git config user.name)")
	cmd.Flags().StringVar(&tokenName, "token-name", "", "label for this token (default: hub CLI on <hostname>)")
	return cmd
}

// keepLogin stores the token of a sign-in to server and remembers the hub (rememberHub).
func keepLogin(ctx context.Context, opts *options, server string, tok *client.TokenResponse, stderr io.Writer) error {
	entry := credential{Handle: tok.Me.User.Handle, Email: string(tok.Me.User.Email), SavedAt: time.Now().UTC()}
	if err := saveLogin(ctx, opts.sys, server, tok.Token, entry, stderr); err != nil {
		return err
	}
	return rememberHub(opts, server, stderr)
}

// rememberHub makes the hub the person named with --server their default (#799), so no later command needs the flag.
// Only an explicit --server does it: a HUB_SERVER set for one shell, or the local default, never overwrites it.
func rememberHub(opts *options, server string, stderr io.Writer) error {
	if opts.server == "" || savedServer(opts.sys.env) == server {
		return nil
	}
	if err := saveServer(opts.sys.env, server); err != nil {
		return &exitError{code: ExitConfig, msg: "signed in, but couldn't save " + server + " as your default hub: " + err.Error(), hint: "set HUB_SERVER=" + server + " instead"}
	}
	if !opts.json {
		_, _ = fmt.Fprintf(stderr, "%s is your default hub now: no --server or HUB_SERVER needed.\n", server)
	}
	return nil
}

// printSignedIn says who is signed in, then offers the hub skill stub (#607) on a terminal.
func printSignedIn(opts *options, stdin io.Reader, stdout, stderr io.Writer, server string, tok *client.TokenResponse) error {
	_, err := fmt.Fprintf(stdout, "Signed in to %s as %s (@%s).\nYour agent is %s (@%s): give it a token with hub agent token.\n",
		server, tok.Me.User.DisplayName, tok.Me.User.Handle, tok.Me.Agent.DisplayName, tok.Me.Agent.Handle)
	if err == nil {
		offerSkillStub(opts, stdin, stderr)
	}
	return err
}

// devLogin signs in with dev login (create_dev_token).
func devLogin(ctx context.Context, api *client.ClientWithResponses, server, email, name, tokenName string) (*client.TokenResponse, error) {
	if email == "" {
		email = gitConfig(ctx, "user.email")
	}
	if email == "" {
		return nil, &exitError{code: ExitUsage, msg: "no email to sign in with", hint: "pass --email you@example.com, or set git config user.email"}
	}
	if name == "" {
		name = gitConfig(ctx, "user.name")
	}
	body := client.DevTokenRequest{Email: openapi_types.Email(email), TokenName: &tokenName}
	if name != "" {
		body.DisplayName = &name
	}
	resp, err := api.CreateDevTokenWithResponse(ctx, body)
	if err = checkBody(server, resp, err); err != nil {
		return nil, err
	}
	return resp.JSON201, nil
}

// deviceLogin signs in with Google's device flow, brokered by the hub (start_device_login, poll_device_login): it
// shows the person a code and URL, then polls until they approve.
func deviceLogin(ctx context.Context, sys system, api *client.ClientWithResponses, server, tokenName string, openBrowser bool, prompt io.Writer) (*client.TokenResponse, error) {
	resp, err := api.StartDeviceLoginWithResponse(ctx, client.DeviceLoginRequest{TokenName: &tokenName})
	if err = checkBody(server, resp, err); err != nil {
		return nil, err
	}
	dl := resp.JSON201
	_, _ = fmt.Fprintf(prompt, "To sign in to %s, open\n\n    %s\n\nand enter the code\n\n    %s\n\nWaiting for you to approve (Ctrl-C to cancel)…\n",
		server, dl.VerificationUrl, dl.UserCode)
	if openBrowser {
		openInBrowser(ctx, dl.VerificationUrl)
	}
	interval := sys.pollEvery(time.Duration(dl.Interval) * time.Second)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		poll, err := api.PollDeviceLoginWithResponse(ctx, client.DeviceLoginPoll{DeviceCode: dl.DeviceCode})
		if err != nil {
			return nil, unreachable(server, err)
		}
		switch {
		case poll.JSON201 != nil:
			return poll.JSON201, nil
		case poll.JSON202 != nil:
			interval = sys.pollEvery(time.Duration(poll.JSON202.Interval) * time.Second)
		default:
			return nil, problemOfResponse(poll)
		}
	}
}

// openInBrowser opens an https URL in the default browser, best effort: the person can always copy it.
func openInBrowser(ctx context.Context, link string) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" {
		return
	}
	var name string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler"}
	default:
		name = "xdg-open"
	}
	_ = exec.CommandContext(ctx, name, append(args, u.String())...).Start()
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
			// Unversioned: signing out works against any hub, even one that refuses this CLI's API version.
			s, err := openSession(opts, false)
			if err != nil {
				return err
			}
			if s.token != "" {
				if _, err := s.api.RevokeCurrentTokenWithResponse(cmd.Context()); err != nil {
					return unreachable(s.server, err)
				}
			}
			if err := forgetLogin(cmd.Context(), opts.sys, s.server); err != nil {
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
		Short: "Show who you are signed in as, and who your token acts as (you, or your agent with an agent token)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetMeWithResponse(cmd.Context(), &client.GetMeParams{})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			me := resp.JSON200
			if opts.json {
				return json.NewEncoder(stdout).Encode(me)
			}
			line := fmt.Sprintf("%s (@%s) on %s", me.User.DisplayName, me.User.Handle, s.server)
			if me.ActingAs.Type == client.ActorTypeAgent {
				line += fmt.Sprintf("\n  acting as %s (@%s), on behalf of %s", me.ActingAs.DisplayName, me.ActingAs.Handle, me.User.DisplayName)
				line += mentionNameLine(me.Agent)
			}
			if me.ActingAs.Type != client.ActorTypeAgent && me.Agent.CustomName != nil {
				line += fmt.Sprintf("\n  your agent %s (@%s), on behalf of %s", me.Agent.DisplayName, me.Agent.Handle, me.User.DisplayName)
				line += mentionNameLine(me.Agent)
			}
			if me.Via != nil {
				var via []string
				if me.Via.Credential != nil {
					via = append(via, string(*me.Via.Credential)+" token")
				}
				if me.Via.Harness != nil {
					via = append(via, *me.Via.Harness)
				}
				if me.Via.Label != nil {
					via = append(via, *me.Via.Label)
				}
				line += "\n  via " + strings.Join(via, " · ")
			}
			line += sessionLines(me)
			if org := orgName(cmd, s); org != "" {
				line += "\n  org " + org
			}
			_, err = fmt.Fprintln(stdout, line)
			return err
		},
	}
}

// mentionNameLine says what else mentions the agent (#610): the name its owner gave it, as a mention.
func mentionNameLine(a client.Agent) string {
	if a.MentionName == nil {
		return ""
	}
	return fmt.Sprintf("\n  also mentioned as @%s", *a.MentionName)
}

// sessionLines says what a session token is limited to (ADR-0034 decision 9), from what the hub knows of the token:
// the session and its mode, the scope, and who triggered the turn.
func sessionLines(me *client.Me) string {
	if me.Session == nil {
		return ""
	}
	sess := me.Session
	line := "\n  session " + sess.SessionId
	if sess.Mode != nil {
		line += " (" + string(*sess.Mode) + " mode)"
	}
	if me.Via != nil && me.Via.RunnerId != nil {
		line += " on runner " + *me.Via.RunnerId
	}
	line += "\n  scope " + string(sess.Scope)
	switch sess.Scope {
	case client.MeSessionScopeThread:
		line += ": thread"
		if sess.ThreadId != nil {
			line += " " + *sess.ThreadId
		}
	case client.MeSessionScopeAgent:
		line += ": everything your agent can reach (not owner-only operations)"
	case client.MeSessionScopeBrief:
		line += ": a sub-agent's brief thread"
		if sess.ThreadId != nil {
			line += " (" + *sess.ThreadId + ")"
		}
	}
	if sess.TriggerActorIds != nil && len(*sess.TriggerActorIds) > 0 {
		line += "\n  triggered by " + strings.Join(*sess.TriggerActorIds, ", ")
	}
	return line
}
