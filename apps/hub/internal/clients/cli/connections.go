package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Connections (ADR-0037, #423, #425): an admin connects the org to GitHub with a GitHub App and to Linear with an API key. Owner-only like the other admin
// changes (confirmed on a terminal). The App's private key and webhook secret come from a file or from stdin, never from
// argv or the environment, where they would end up in shell history and process listings.

func newAdminConnectionsCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "connections",
		Short: "Connect the org to GitHub or Linear, and look at or revoke a connection (admins)",
		Long: `The org's connections to outside systems (ADR-0037). With none, the hub fetches nothing and answers no webhook.
There is one connection per service; setting up GitHub needs a GitHub App with read-only permissions, Linear a read-only API key and a
webhook (deploy/README.md says which), and a hub with a master key (HUB_MASTER_KEY, hub-server init generates it).`,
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
				_, err = fmt.Fprintln(stdout, "No connections: the hub fetches nothing from outside. Set one up with hub admin connections create github|linear.")
				return err
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "ID\tKIND\tSTATUS\tAPP / WORKSPACE\tINSTALLATION / TEAMS\tSET UP\tWEBHOOK")
			for _, c := range rows {
				what, detail := fmt.Sprint(c.AppId), fmt.Sprint(c.InstallationId)
				if c.Workspace != nil {
					what, detail = *c.Workspace, strings.Join(derefList(c.Teams), ",")
				}
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", c.Id, c.Kind, c.Status, what, detail, when(&c.CreatedAt), webhookShort(c, time.Now()))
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
		apiKeyFile                        string
	)
	create := &cobra.Command{
		Use:   "create <github|linear> …",
		Short: "Connect the org to GitHub (its GitHub App) or to Linear (a read-only API key)",
		Long: `Connect the org to Linear: hub admin connections create linear --api-key-file <file|-> --webhook-secret-file <file|->. The key is a
read-only API key of the workspace (best one of a service account), the secret the signing secret of the Linear webhook that points at
<hub>/v1/webhooks/linear. The hub checks the key with Linear, which says the workspace and the teams it reads (the teams whose issues the
hub links), and encrypts both secrets with its master key.

Connect the org to GitHub through a GitHub App: its id, the id of its installation on the org, the App's private key (the
.pem file GitHub generated) and the webhook secret you set in the App. The hub checks them with GitHub, encrypts the key and the
secret with its master key and never shows them again.

The key and the secret are read from files, or from standard input with "-" (for one of them: after the confirmation, paste it and
end with Ctrl-D). They are never arguments or environment variables.`,
		Example: "  hub admin connections create github --app-id 123456 --installation-id 7890123 \\\n    --private-key-file acme-hub.private-key.pem --webhook-secret-file webhook-secret.txt\n  hub admin connections create linear --api-key-file linear-api-key.txt --webhook-secret-file linear-webhook-secret.txt",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "linear" {
				return createLinear(cmd, opts, stdin, stdout, stderr, apiKeyFile, webhookSecretFile, key)
			}
			if args[0] != "github" {
				return &exitError{code: ExitUsage, msg: fmt.Sprintf("no connector %q", args[0]), hint: "Connectors: github, linear."}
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
				Kind: "github", AppId: &appID, InstallationId: &installationID, PrivateKey: &privateKey, WebhookSecret: strings.TrimSpace(webhookSecret),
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
	create.Flags().StringVar(&apiKeyFile, "api-key-file", "", `Linear: file with the read-only API key, or "-" for standard input`)
	create.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return create
}

func createLinear(cmd *cobra.Command, opts *options, stdin io.Reader, stdout, stderr io.Writer, apiKeyFile, webhookSecretFile, idemKey string) error {
	switch {
	case apiKeyFile == "" || webhookSecretFile == "":
		return &exitError{code: ExitUsage, msg: "--api-key-file and --webhook-secret-file are required", hint: `Name a file for each, or "-" for one of them to read it from standard input.`}
	case apiKeyFile == "-" && webhookSecretFile == "-":
		return &exitError{code: ExitUsage, msg: `only one of the two can be read from standard input ("-")`, hint: "Put the other in a file."}
	}
	s, err := newSession(opts)
	if err != nil {
		return err
	}
	if err := confirmOwnerAction(opts, stdin, stderr, "hub admin connections create", "Connect "+s.server+" to Linear (read-only)?"); err != nil {
		return err
	}
	apiKey, err := readSecret(stdin, apiKeyFile)
	if err != nil {
		return err
	}
	webhookSecret, err := readSecret(stdin, webhookSecretFile)
	if err != nil {
		return err
	}
	apiKey = strings.TrimSpace(apiKey)
	r, err := s.api.CreateConnectionWithResponse(cmd.Context(), &client.CreateConnectionParams{IdempotencyKey: newKey(idemKey)}, client.CreateConnectionRequest{
		Kind: "linear", ApiKey: &apiKey, WebhookSecret: strings.TrimSpace(webhookSecret),
	})
	if err = checkBody(s.server, r, err); err != nil {
		return err
	}
	return printConnection(stdout, opts.json, *r.JSON201, "connected "+s.server+" to Linear")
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
	var err error
	if c.Workspace != nil {
		_, err = fmt.Fprintf(w, "%s  %s  %s  workspace %s  teams %s  set up %s\n", c.Id, c.Kind, c.Status, *c.Workspace, strings.Join(derefList(c.Teams), ","), when(&c.CreatedAt))
	} else {
		_, err = fmt.Fprintf(w, "%s  %s  %s  app %d  installation %d  set up %s\n", c.Id, c.Kind, c.Status, c.AppId, c.InstallationId, when(&c.CreatedAt))
	}
	if err != nil || c.Status != "active" {
		return err
	}
	_, err = fmt.Fprintf(w, "webhook: %s\n", webhookLong(c, time.Now()))
	return err
}

// Connection health (#651): whether the service's webhook reaches the hub, in the four states the web's Connections card shows.
const (
	webhookLive    = "live"
	webhookNoneYet = "none_yet"
	webhookQuiet   = "quiet"
	webhookRefused = "refused"
)

// liveFor is how recent the last verified delivery has to be for a connection to have live events.
const liveFor = 24 * time.Hour

// refusedAfter is how old the last verified delivery has to be before a refusal that came after it turns the line to
// "refused" (#691). The webhook URL is public, so anyone can post a delivery with a wrong signature: while verified ones
// keep arriving, a refusal is a note on "live events", not the state. The web's Connections card uses the same rule.
const refusedAfter = time.Hour

// webhookState is the state of a connection's webhook at now: refused when a refusal came after the last verified
// delivery and that one is an hour old or more (or there never was one), none yet when nothing ever arrived, live with a
// delivery in the last 24 hours, quiet (no live events since …) otherwise.
func webhookState(c client.Connection, now time.Time) string {
	switch {
	case c.LastRejectedAt != nil && (c.LastDeliveryAt == nil ||
		(c.LastRejectedAt.After(*c.LastDeliveryAt) && now.Sub(*c.LastDeliveryAt) >= refusedAfter)):
		return webhookRefused
	case c.LastDeliveryAt == nil:
		return webhookNoneYet
	case now.Sub(*c.LastDeliveryAt) < liveFor:
		return webhookLive
	default:
		return webhookQuiet
	}
}

// strayRefusal is whether a live line carries a note of a refusal: one in the last 24 hours that isn't the state.
func strayRefusal(c client.Connection, now time.Time) bool {
	return c.LastRejectedAt != nil && now.Sub(*c.LastRejectedAt) < liveFor && webhookState(c, now) == webhookLive
}

// webhookShort is the list's column: "-" for a revoked connection.
func webhookShort(c client.Connection, now time.Time) string {
	if c.Status != "active" {
		return "-"
	}
	switch webhookState(c, now) {
	case webhookRefused:
		return "refused: " + refusedBecause(c)
	case webhookNoneYet:
		return "no live events yet"
	case webhookLive:
		if strayRefusal(c, now) {
			return "live events (one refused " + c.LastRejectedAt.Local().Format("2006-01-02") + ")"
		}
		return "live events"
	default:
		return "no live events since " + c.LastDeliveryAt.Local().Format("2006-01-02")
	}
}

// webhookLong is get's line: the state and what to do about it.
func webhookLong(c client.Connection, now time.Time) string {
	service, where := "GitHub", "the GitHub App's settings"
	if c.Kind == "linear" {
		service, where = "Linear", "the Linear webhook's settings"
	}
	switch webhookState(c, now) {
	case webhookRefused:
		line := fmt.Sprintf("deliveries refused: %s (last %s)", refusedBecause(c), when(c.LastRejectedAt))
		switch deref(c.LastRejectedReason) {
		case "invalid_signature":
			return line + ". The webhook secret in " + where + " must be the one the hub holds: set it there again, or revoke and create the connection with the right one."
		case "stale_delivery":
			return line + ". Check the hub's clock (NTP): it must be within a minute of " + service + "'s."
		}
		return line + "."
	case webhookNoneYet:
		return "no live events yet. " + service + " sends one when something changes; check the webhook URL and secret in " + where + "."
	case webhookLive:
		line := "live events (last " + when(c.LastDeliveryAt) + ")."
		if strayRefusal(c, now) {
			line += " " + strayNote(c) + " Verified deliveries still arrive: the webhook URL is public, so anyone can send to it."
		}
		return line
	default:
		return "no live events since " + when(c.LastDeliveryAt) + ". The hub fetches every few minutes instead; check the webhook URL and secret in " + where + "."
	}
}

// strayNote says which delivery was refused, and when.
func strayNote(c client.Connection) string {
	on := c.LastRejectedAt.Local().Format("2006-01-02")
	switch deref(c.LastRejectedReason) {
	case "invalid_signature":
		return "A delivery with a wrong signature was refused on " + on + "."
	case "stale_delivery":
		return "A delivery stamped more than a minute off the hub's clock was refused on " + on + "."
	default:
		return "A delivery was refused on " + on + " (" + refusedBecause(c) + ")."
	}
}

func refusedBecause(c client.Connection) string {
	switch r := deref(c.LastRejectedReason); r {
	case "invalid_signature":
		return "wrong signature"
	case "stale_delivery":
		return "time off by more than a minute"
	case "":
		return "unknown reason"
	default:
		return r
	}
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

func derefList(l *[]string) []string {
	if l == nil {
		return nil
	}
	return *l
}
