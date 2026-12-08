package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Agent tokens and token management (ADR-0027): an agent acts only as itself, with a token its owner issued. These
// are owner-only: the hub refuses agent tokens for them, and the CLI asks the person at the terminal to confirm.

func newAgentCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Your personal agent: issue it a token, set its profile and wake policy, revoke its thread grants",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(newAgentTokenCmd(opts, stdin, stdout, stderr), newAgentPolicyCmd(opts, stdin, stdout, stderr),
		newAgentGrantsCmd(opts, stdin, stdout, stderr), newAgentProfileCmd(opts, stdin, stdout, stderr))
	return cmd
}

func newAgentTokenCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var name, out string
	cmd := &cobra.Command{
		Use:   "token [--name text] [--out file]",
		Short: "Issue a token for your agent: it acts as your agent, never as you (owner-only)",
		Long: `Issue a token for your agent: it acts as your agent (@you/agent), on your behalf, never as you (ADR-0027).

Give it to your agent's harness as HUB_TOKEN, or save it once to a file only you can read and point
HUB_TOKEN_FILE at it (the hub CLI reads both):

    hub agent token --name pi --out ~/.config/ai-hub/agent-token
    HUB_TOKEN_FILE=~/.config/ai-hub/agent-token pi

Without --out, only the token goes to stdout, so HUB_TOKEN=$(hub agent token) works. Issuing tokens is
owner-only: you confirm it on your terminal, which agents can't. List and revoke tokens with hub tokens.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub agent token",
				"Issue a token for your agent on "+s.server+"? It acts as your agent, never as you."); err != nil {
				return err
			}
			if name == "" {
				host, _ := os.Hostname()
				name = "agent token on " + host
			}
			resp, err := s.api.CreateAgentTokenWithResponse(cmd.Context(), client.CreateAgentTokenRequest{Name: &name})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			issued := resp.JSON201
			about := fmt.Sprintf("an agent token for %s (@%s), id %s, expires %s. Revoke it with: hub tokens revoke %s",
				issued.Agent.DisplayName, issued.Agent.Handle, issued.Id, issued.ExpiresAt.Local().Format("2006-01-02"), issued.Id)
			if out != "" {
				if err := writeSecretFile(out, issued.Token+"\n"); err != nil {
					return &exitError{code: ExitError, msg: "write " + out + ": " + err.Error()}
				}
				if opts.json {
					issued.Token = ""
					return encode(stdout, issued)
				}
				_, err := fmt.Fprintf(stdout, "Saved %s\nUse it with HUB_TOKEN_FILE=%s\n", about, out)
				return err
			}
			if opts.json {
				return encode(stdout, issued)
			}
			_, _ = fmt.Fprintln(stderr, "Issued "+about)
			_, err = fmt.Fprintln(stdout, issued.Token)
			return err
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "where the token is used (default: agent token on <hostname>)")
	cmd.Flags().StringVar(&out, "out", "", "write the token to this file (readable only by you) instead of stdout")
	return cmd
}

// writeSecretFile writes content to path readable by the current user only, replacing what was there.
func writeSecretFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func newTokensCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tokens",
		Short: "List your tokens: sign-ins and the agent tokens you issued (owner-only)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			all, err := listAll(func(after *string) ([]client.ApiToken, *string, error) {
				resp, err := s.api.ListTokensWithResponse(cmd.Context(), &client.ListTokensParams{After: after, Limit: intp(200)})
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, all)
			}
			return renderTokens(stdout, all)
		},
	}
	revoke := &cobra.Command{
		Use:   "revoke <token-id>",
		Short: "Revoke one of your tokens; it stops working at once (owner-only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub tokens revoke", "Revoke token "+args[0]+" on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.RevokeTokenWithResponse(cmd.Context(), args[0])
			if err = checkStatus(s.server, resp, err, client.StatusNoContent); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, map[string]string{"revoked": args[0]})
			}
			_, err = fmt.Fprintf(stdout, "Revoked %s.\n", args[0])
			return err
		},
	}
	cmd.AddCommand(revoke)
	return cmd
}

func renderTokens(w io.Writer, tokens []client.ApiToken) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "  ID\tKIND\tNAME\tLAST USED\tEXPIRES")
	for _, t := range tokens {
		mark := " "
		if t.Current {
			mark = "*"
		}
		_, _ = fmt.Fprintf(tw, "%s %s\t%s\t%s\t%s\t%s\n", mark, t.Id, t.Kind, t.Name, when(t.LastUsedAt), t.ExpiresAt.Local().Format("2006-01-02"))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "(* = this one; revoke a token with hub tokens revoke <id>)")
	return err
}

// confirmOwnerAction asks the person at the terminal to confirm an owner-only action (ADR-0027 §5). The question goes
// to stderr, so stdout stays for the result. An agent's tool shell is not a terminal: there the action is refused.
func confirmOwnerAction(opts *options, stdin io.Reader, prompt io.Writer, command, question string) error {
	if !opts.sys.interactive(stdin) {
		return &exitError{
			code: ExitForbidden, msg: command + " is owner-only: confirm it on a terminal",
			hint: "run it yourself in a terminal. Agents act only as themselves and can't do this (ADR-0027): ask your owner",
		}
	}
	_, _ = fmt.Fprintf(prompt, "%s\nType yes to confirm: ", question)
	answer, err := readLine(stdin)
	if err != nil {
		return err
	}
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "yes" && a != "y" {
		return &exitError{code: ExitError, msg: "cancelled: nothing changed"}
	}
	return nil
}

// readLine reads one line a byte at a time, so nothing after it is taken from r: a command may read more of stdin
// after the confirmation (hub ask answer --note -).
func readLine(r io.Reader) (string, error) {
	var line []byte
	one := make([]byte, 1)
	for {
		n, err := r.Read(one)
		if n == 1 {
			if one[0] == '\n' {
				return string(line), nil
			}
			line = append(line, one[0])
		}
		if err == io.EOF {
			return string(line), nil
		}
		if err != nil {
			return "", err
		}
	}
}

// stdinIsTerminal reports whether r is a terminal. A character device is not enough: /dev/null is one too.
func stdinIsTerminal(r io.Reader) bool {
	f, ok := r.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(f.Fd())
}
