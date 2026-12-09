package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Connections (ADR-0037, #423): an admin connects the org to GitHub with a GitHub App. Owner-only like the other admin
// changes (confirmed on a terminal). The App's private key and webhook secret come from a file or from stdin, never from
// argv or the environment, where they would end up in shell history and process listings.

func newAdminConnectionsCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "connections",
		Short: "Connect the org to GitHub, and look at or revoke the connection (admins)",
		Long: `The org's connections to outside systems (ADR-0037). With none, the hub fetches nothing and answers no webhook.
There is one connection per service; setting up GitHub needs a GitHub App with read-only permissions (deploy/README.md says which)
and a hub with a master key (HUB_MASTER_KEY, hub-server init generates it).`,
	}
	cmd.AddCommand(newConnectionsListCmd(opts, stdout), newConnectionsGetCmd(opts, stdout),
		newConnectionsCreateCmd(opts, stdin, stdout, stderr), newConnectionsRevokeCmd(opts, stdin, stdout, stderr))
	return cmd
}

func newConnectionsListCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List the connections (never their secrets)",
		Example: "  hub admin connections list\n  hub admin connections list --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			rows, err := listAll(func(after *string) ([]client.Connection, *string, error) {
				resp, err := s.api.ListConnectionsWithResponse(cmd.Context(), &client.ListConnectionsParams{After: after, Limit: intp(100)})
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			if opts.json {
				if rows == nil {
					rows = []client.Connection{}
				}
				return encode(stdout, rows)
			}
			if len(rows) == 0 {
				_, err = fmt.Fprintln(stdout, "No connections: the hub fetches nothing from outside. Set one up with hub admin connections create github.")
				return err
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "ID\tKIND\tSTATUS\tAPP\tINSTALLATION\tSET UP")
			for _, c := range rows {
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%d\t%s\n", c.Id, c.Kind, c.Status, c.AppId, c.InstallationId, when(&c.CreatedAt))
			}
			return tw.Flush()
		},
	}
}

func newConnectionsGetCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show a connection (never its secrets)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			r, err := s.api.GetConnectionWithResponse(cmd.Context(), args[0])
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			return printConnection(stdout, opts.json, *r.JSON200, "")
		},
	}
}

func newConnectionsCreateCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var (
		key                               string
		appID, installationID             int64
		privateKeyFile, webhookSecretFile string
	)
	create := &cobra.Command{
		Use:   "create github --app-id <id> --installation-id <id> --private-key-file <file|-> --webhook-secret-file <file|->",
		Short: "Connect the org to GitHub through its GitHub App",
		Long: `Connect the org to GitHub through a GitHub App: its id, the id of its installation on the org, the App's private key (the
.pem file GitHub generated) and the webhook secret you set in the App. The hub checks them with GitHub, encrypts the key and the
secret with its master key and never shows them again.

The key and the secret are read from files, or from standard input with "-" (for one of them: after the confirmation, paste it and
end with Ctrl-D). They are never arguments or environment variables.`,
		Example: "  hub admin connections create github --app-id 123456 --installation-id 7890123 \\\n    --private-key-file acme-hub.private-key.pem --webhook-secret-file webhook-secret.txt",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] != "github" {
				return &exitError{code: ExitUsage, msg: fmt.Sprintf("no connector %q", args[0]), hint: "Connectors: github."}
			}
			switch {
			case appID <= 0 || installationID <= 0:
				return &exitError{code: ExitUsage, msg: "--app-id and --installation-id are required", hint: "Both are numbers: the App's settings page shows the App id, the installation's URL the installation id."}
			case privateKeyFile == "" || webhookSecretFile == "":
				return &exitError{code: ExitUsage, msg: "--private-key-file and --webhook-secret-file are required", hint: `Name a file for each, or "-" for one of them to read it from standard input.`}
			case privateKeyFile == "-" && webhookSecretFile == "-":
				return &exitError{code: ExitUsage, msg: `only one of the two can be read from standard input ("-")`, hint: "Put the other in a file."}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub admin connections create", "Connect "+s.server+" to GitHub (App "+fmt.Sprint(appID)+")?"); err != nil {
				return err
			}
			privateKey, err := readSecret(stdin, privateKeyFile)
			if err != nil {
				return err
			}
			webhookSecret, err := readSecret(stdin, webhookSecretFile)
			if err != nil {
				return err
			}
			r, err := s.api.CreateConnectionWithResponse(cmd.Context(), &client.CreateConnectionParams{IdempotencyKey: newKey(key)}, client.CreateConnectionRequest{
				Kind: "github", AppId: appID, InstallationId: installationID, PrivateKey: privateKey, WebhookSecret: strings.TrimSpace(webhookSecret),
			})
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			return printConnection(stdout, opts.json, *r.JSON201, "connected "+s.server+" to GitHub")
		},
	}
	create.Flags().Int64Var(&appID, "app-id", 0, "the GitHub App's id")
	create.Flags().Int64Var(&installationID, "installation-id", 0, "the id of the App's installation on the org")
	create.Flags().StringVar(&privateKeyFile, "private-key-file", "", `file with the App's private key (PEM), or "-" for standard input`)
	create.Flags().StringVar(&webhookSecretFile, "webhook-secret-file", "", `file with the webhook secret, or "-" for standard input`)
	create.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return create
}

func newConnectionsRevokeCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var key string
	revoke := &cobra.Command{
		Use:   "revoke <id>",
		Short: "Revoke a connection and erase its stored secrets",
		Long: `End a connection: the hub erases the private key and the webhook secret it stored, answers 404 to the service's webhooks and
fetches nothing. Revoke the App's private key on GitHub as well if it may have leaked.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub admin connections revoke", "Revoke connection "+args[0]+" on "+s.server+" and erase its secrets?"); err != nil {
				return err
			}
			r, err := s.api.RevokeConnectionWithResponse(cmd.Context(), args[0], &client.RevokeConnectionParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			return printConnection(stdout, opts.json, *r.JSON200, "revoked")
		},
	}
	revoke.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return revoke
}

func printConnection(w io.Writer, asJSON bool, c client.Connection, verb string) error {
	if asJSON {
		return encode(w, c)
	}
	if verb != "" {
		if _, err := fmt.Fprintf(w, "%s %s\n", verb, c.Id); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "%s  %s  %s  app %d  installation %d  set up %s\n", c.Id, c.Kind, c.Status, c.AppId, c.InstallationId, when(&c.CreatedAt))
	return err
}

// readSecret reads a secret from a file, or from stdin for "-". The content is never echoed or put in an error.
func readSecret(stdin io.Reader, source string) (string, error) {
	var raw []byte
	var err error
	if source == "-" {
		raw, err = io.ReadAll(io.LimitReader(stdin, 32<<10))
	} else {
		raw, err = os.ReadFile(source)
	}
	if err != nil {
		return "", &exitError{code: ExitUsage, msg: "could not read " + source, hint: "Check the path and that you may read the file."}
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return "", &exitError{code: ExitUsage, msg: source + " is empty"}
	}
	return string(raw), nil
}
