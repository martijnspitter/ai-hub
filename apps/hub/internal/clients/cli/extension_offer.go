package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// The hub's extensions (ADR-0038 amendment 1, point 3; #738): an admin offers a folder of prompt commands to everyone on the hub
// (unlike `link`, the prompts go to the hub: every member's agent follows them), withdraws it, and turns any of the hub's commands
// off and on again, the default set's included. Each is the admin's own act: confirmed on a terminal (confirmOwnerAction), so an
// agent can't do it for them; the hub refuses agents and members anyway.

// offerRequest is what `hub extension offer` sends: the manifest's catalog and the text of each prompt.
func offerRequest(m extmanifest.Manifest, prompts map[string]string) client.OfferExtensionRequest {
	req := client.OfferExtensionRequest{Id: m.ID, Name: m.Name, Version: m.Version, Commands: make([]client.OfferedCommand, len(m.Commands))}
	if m.MinHubVersion != "" {
		req.MinHubVersion = &m.MinHubVersion
	}
	for i, c := range m.Commands {
		args := clientArgs(c.Args)
		req.Commands[i] = client.OfferedCommand{
			Id: c.ID, Kind: client.OfferedCommandKind(c.Kind), Title: c.Title, Description: c.Description,
			Effects: client.OfferedCommandEffects(c.Effects), Args: &args, Prompt: prompts[c.ID], Output: clientOutput(c.Output),
		}
	}
	return req
}

// readOffer reads a folder's manifest and the text of every prompt it declares.
func readOffer(dir string) (extmanifest.Manifest, map[string]string, error) {
	fsys := os.DirFS(dir)
	m, err := extmanifest.Load(fsys)
	if err != nil {
		return m, nil, err
	}
	prompts := map[string]string{}
	for _, c := range m.Commands {
		text, err := extmanifest.ReadPrompt(fsys, c.ID)
		if err != nil {
			return m, nil, err
		}
		prompts[c.ID] = text
	}
	return m, prompts, nil
}

func newExtensionOfferCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "offer <folder>",
		Short: "Offer a folder of prompt commands to everyone on the hub (admins)",
		Long: `Reads <folder>/hub-extension.toml and its prompt files and sends both to the hub, which offers the commands to every
member: they show up in everyone's hub command list, next to the hub's default set, and run like them (the invoker's own agent
follows the prompt). Unlike hub extension link, the prompts leave this machine: the hub holds them, and anyone can read them
(hub command show).

Prompt commands only, effects = "read" only, at most 64 KiB per prompt; nothing in a prompt may look like a secret. Offering
the same id again replaces it, with a version newer than any offered under that id before. Admins only, confirmed on a terminal:
these are words every member's agent may follow.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			m, prompts, err := readOffer(dir)
			if err != nil {
				return &exitError{code: ExitUsage, msg: err.Error(), hint: "fix hub-extension.toml or the prompt files, then offer the folder again"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub extension offer",
				fmt.Sprintf("Offer %s %s (%d command(s)) to everyone on %s? Every member's agent may follow its prompts.", m.ID, m.Version, len(m.Commands), s.server)); err != nil {
				return err
			}
			resp, err := s.api.OfferExtensionWithResponse(cmd.Context(), &client.OfferExtensionParams{IdempotencyKey: newKey(key)}, offerRequest(m, prompts))
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			ext := resp.JSON201
			_, _ = fmt.Fprintf(stdout, "Offered %s %s (%s) to everyone: %d command(s)\n", ext.Id, ext.Version, ext.Name, len(ext.Commands))
			for _, c := range ext.Commands {
				_, _ = fmt.Fprintf(stdout, "  %s/%s  %s, effects: %s, %s\n", ext.Id, c.Id, c.Kind, c.Effects, onOff(c.Enabled))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newExtensionWithdrawCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "withdraw <id>",
		Short: "Take an extension you offered off the hub (admins)",
		Long: `Takes an offered extension off the hub: its commands leave everyone's list, and an invocation still queued ends when its
daemon takes it. Offering the id again later needs a newer version. The default set (hub) can't be withdrawn: turn its commands
off instead (hub command off hub/<id>). Admins only, confirmed on a terminal.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := strings.TrimSpace(args[0])
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub extension withdraw",
				"Withdraw "+id+" from everyone on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.WithdrawExtensionWithResponse(cmd.Context(), id, &client.WithdrawExtensionParams{IdempotencyKey: newKey(key)})
			if err = checkStatus(s.server, resp, err, client.StatusNoContent); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, map[string]string{"withdrawn": id})
			}
			_, err = fmt.Fprintf(stdout, "Withdrew %s: its commands are gone for everyone\n", id)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func fetchHubExtensions(cmd *cobra.Command, s *session) ([]client.HubExtension, error) {
	resp, err := s.api.ListHubExtensionsWithResponse(cmd.Context())
	if err = checkBody(s.server, resp, err); err != nil {
		return nil, err
	}
	return resp.JSON200.Data, nil
}

// listHubExtensions prints `hub extension list --hub`: every command of the hub's extensions with its switch.
func listHubExtensions(cmd *cobra.Command, opts *options, s *session, stdout io.Writer) error {
	exts, err := fetchHubExtensions(cmd, s)
	if err != nil {
		return err
	}
	if opts.json {
		return encode(stdout, exts)
	}
	tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "COMMAND\tVERSION\tSTATE\tFROM\tTITLE")
	for _, e := range exts {
		from := "default set"
		if !e.Default {
			from = "offered"
			if e.OfferedAt != nil {
				from += " " + e.OfferedAt.Format("2006-01-02")
			}
		}
		for _, c := range e.Commands {
			_, _ = fmt.Fprintf(tw, "%s/%s\t%s\t%s\t%s\t%s\n", e.Id, c.Id, e.Version, onOff(c.Enabled), from, c.Title)
		}
	}
	return tw.Flush()
}

func onOff(enabled bool) string {
	if enabled {
		return "on"
	}
	return "off"
}

// resolveHubCommand finds "<extension>/<command>" among the hub's extensions, or a bare command id that exactly one of them has.
func resolveHubCommand(exts []client.HubExtension, ref string) (string, string, error) {
	var matches []string
	for _, e := range exts {
		for _, c := range e.Commands {
			if ref == e.Id+"/"+c.Id || (!strings.Contains(ref, "/") && ref == c.Id) {
				matches = append(matches, e.Id+"/"+c.Id)
			}
		}
	}
	switch len(matches) {
	case 1:
		ext, id, _ := strings.Cut(matches[0], "/")
		return ext, id, nil
	case 0:
		return "", "", &exitError{code: ExitNotFound, msg: "the hub has no command " + ref, hint: "list the hub's commands with hub extension list --hub"}
	}
	return "", "", &exitError{code: ExitUsage, msg: ref + " is in more than one of the hub's extensions", hint: "say which: " + strings.Join(matches, ", ")}
}

func newCommandSwitchCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer, enabled bool) *cobra.Command {
	var key string
	verb, short := "off", "Turn one of the hub's commands off for everyone (admins)"
	if enabled {
		verb, short = "on", "Turn one of the hub's commands on again (admins)"
	}
	cmd := &cobra.Command{
		Use:   verb + " <extension>/<command>",
		Short: short,
		Long: `Flips the switch of one of the hub's commands, the default set's (hub/standup) or an offered one's. A command that is off is
in nobody's command list, can't be run, and an invocation still queued ends when its daemon takes it; on again, it is back for
everyone. A bare id works when only one of the hub's extensions has it. Members' linked commands have no switch. Admins only,
confirmed on a terminal.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			exts, err := fetchHubExtensions(cmd, s)
			if err != nil {
				return err
			}
			ext, id, err := resolveHubCommand(exts, strings.TrimSpace(args[0]))
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub command "+verb,
				"Turn "+ext+"/"+id+" "+verb+" for everyone on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.SetCommandEnabledWithResponse(cmd.Context(), ext, id, &client.SetCommandEnabledParams{IdempotencyKey: newKey(key)},
				client.SetCommandEnabledRequest{Enabled: enabled})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "%s/%s is %s for everyone\n", ext, id, verb)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}
