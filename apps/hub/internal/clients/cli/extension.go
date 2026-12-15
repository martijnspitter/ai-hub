package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// Extensions (ADR-0038, #430): a folder with a hub-extension.toml and its prompts. `hub extension link <folder>` reads the manifest
// on this machine, remembers the folder (config dir, extensions.json) and tells the hub the declared catalog: ids, titles, argument
// forms and effects. The hub never sees a prompt's text (the request has no field for it) and never runs anything; a person's
// agent reads the prompt from this machine when it runs the command. Linking is the person's (a person token, ADR-0027).

// linkedExtension is what this machine remembers about a linked folder.
type linkedExtension struct {
	Server   string    `json:"server"`
	ID       string    `json:"id"`
	Dir      string    `json:"dir"`
	LinkedAt time.Time `json:"linked_at"`
}

type linkedFile struct {
	Extensions []linkedExtension `json:"extensions"`
}

func linkedPath(sys system) (string, error) {
	dir, err := configDir(sys.env)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "extensions.json"), nil
}

func loadLinked(sys system) (linkedFile, error) {
	var f linkedFile
	path, err := linkedPath(sys)
	if err != nil {
		return f, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return f, fmt.Errorf("read %s: %w", path, err)
	}
	return f, nil
}

func saveLinked(sys system, f linkedFile) error {
	path, err := linkedPath(sys)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func newExtensionCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "extension",
		Short: "Link a folder of prompt commands (an extension) to the hub, list yours, unlink one",
		Long: `An extension is a folder with a hub-extension.toml (id, name, version, and its commands) and the prompts it points at.
Linking it tells the hub what the manifest declares, so the commands show up for you and your agent (hub command list). The
prompt text never leaves this machine, and the hub never runs anything: your agent reads the prompt here when it runs the
command. An extension is words your agent will follow as you: read a prompt before you link it.

  hub extension link ./my-extension     # read the manifest, remember the folder, tell the hub the catalog
  hub extension list                    # what you linked, and where on this machine
  hub extension unlink acme-standup     # forget it here and on the hub

The catalog is personal: nobody else sees or runs your commands. Linking is yours to do (a person token), never your agent's.

An admin also offers a prompt extension to everyone on the hub (its prompts go to the hub, every member has its commands):

  hub extension offer ./team-commands   # admins: offer it, or a newer version of it, to the whole org
  hub extension list --hub              # admins: the hub's extensions and the switch of each command
  hub extension withdraw acme-oncall    # admins: take it off the hub

You may link an extension under an id the hub offers (to try a newer version before offering it): your own wins, for you only,
until you unlink it.`,
	}
	cmd.AddCommand(newExtensionLinkCmd(opts, stdout), newExtensionListCmd(opts, stdout), newExtensionUnlinkCmd(opts, stdout),
		newExtensionOfferCmd(opts, stdin, stdout, stderr), newExtensionWithdrawCmd(opts, stdin, stdout, stderr))
	return cmd
}

func manifestRequest(m extmanifest.Manifest) client.RegisterExtensionRequest {
	req := client.RegisterExtensionRequest{Id: m.ID, Name: m.Name, Version: m.Version, Commands: make([]client.CommandDeclaration, len(m.Commands))}
	if m.MinHubVersion != "" {
		req.MinHubVersion = &m.MinHubVersion
	}
	for i, c := range m.Commands {
		args := clientArgs(c.Args)
		// The prompt's path and text stay here: the declaration has no field for them.
		req.Commands[i] = client.CommandDeclaration{
			Id: c.ID, Kind: client.CommandDeclarationKind(c.Kind), Title: c.Title, Description: c.Description,
			Effects: client.CommandDeclarationEffects(c.Effects), Args: &args, Output: clientOutput(c.Output),
		}
	}
	return req
}

// clientOutput is a command's declared answer as the API takes it ([commands.output]); the two have the same JSON shape.
func clientOutput(o *extmanifest.Output) *client.CommandOutput {
	if o == nil {
		return nil
	}
	var out client.CommandOutput
	if b, err := json.Marshal(o); err != nil || json.Unmarshal(b, &out) != nil {
		return nil
	}
	return &out
}

// clientArgs is the argument form of a command as the API takes it.
func clientArgs(in []extmanifest.Arg) []client.CommandArg {
	args := make([]client.CommandArg, len(in))
	for j, a := range in {
		args[j] = client.CommandArg{Id: a.ID, Title: a.Title, Type: client.CommandArgType(a.Type), Required: a.Required}
		if a.Description != "" {
			args[j].Description = &a.Description
		}
		if a.Default != "" {
			args[j].Default = &a.Default
		}
		if len(a.Options) > 0 {
			args[j].Options = &a.Options
		}
		if len(a.Kinds) > 0 {
			kinds := make([]client.CommandReferenceKind, len(a.Kinds))
			for k, kind := range a.Kinds {
				kinds[k] = client.CommandReferenceKind(kind)
			}
			args[j].Kinds = &kinds
		}
	}
	return args
}

func newExtensionLinkCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "link <folder>",
		Short: "Read an extension's manifest and tell the hub its catalog (the prompts stay on this machine)",
		Long: `Reads <folder>/hub-extension.toml and checks it (unknown keys, link handlers, hooks, schedules and connectors are refused:
they are not in v1), then remembers the folder here and tells the hub the declared catalog. Linking the same id again replaces the
catalog, which is how a changed manifest reaches the hub.

An extension runs as you: its prompts are instructions your agent follows. Read them first. Commands that say effects = "write"
run for an agent only in a turn you started yourself.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			m, err := extmanifest.Load(os.DirFS(dir))
			if err != nil {
				return &exitError{code: ExitUsage, msg: err.Error(), hint: "fix hub-extension.toml, then link the folder again"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.RegisterExtensionWithResponse(cmd.Context(), &client.RegisterExtensionParams{IdempotencyKey: newKey(key)}, manifestRequest(m))
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if err := rememberLinked(opts.sys, linkedExtension{Server: s.server, ID: m.ID, Dir: dir, LinkedAt: time.Now().UTC()}); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			ext := resp.JSON201
			_, _ = fmt.Fprintf(stdout, "Linked %s %s (%s): %d command(s) declared to the hub, the prompts stay in %s\n", ext.Id, ext.Version, ext.Name, len(ext.Commands), dir)
			for _, c := range ext.Commands {
				_, _ = fmt.Fprintf(stdout, "  %s/%s  %s, effects: %s\n", ext.Id, c.Id, c.Kind, c.Effects)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// linkedDirFor says where on this machine the extension linked for this server lives: the daemon reads the prompts of a command
// from there (read at each call, so linking again or unlinking applies at once).
func linkedDirFor(sys system, server string) func(extensionID string) (string, bool) {
	return func(id string) (string, bool) {
		f, err := loadLinked(sys)
		if err != nil {
			return "", false
		}
		for _, e := range f.Extensions {
			if e.Server == server && e.ID == id {
				return e.Dir, true
			}
		}
		return "", false
	}
}

func rememberLinked(sys system, l linkedExtension) error {
	f, err := loadLinked(sys)
	if err != nil {
		return err
	}
	f.Extensions = slices.DeleteFunc(f.Extensions, func(e linkedExtension) bool { return e.Server == l.Server && e.ID == l.ID })
	f.Extensions = append(f.Extensions, l)
	return saveLinked(sys, f)
}

func forgetLinked(sys system, server, id string) error {
	f, err := loadLinked(sys)
	if err != nil {
		return err
	}
	f.Extensions = slices.DeleteFunc(f.Extensions, func(e linkedExtension) bool { return e.Server == server && e.ID == id })
	return saveLinked(sys, f)
}

// extensionRow is one line of `hub extension list`.
type extensionRow struct {
	ID       string `json:"id"`
	Name     string `json:"name,omitempty"`
	Version  string `json:"version,omitempty"`
	Commands int    `json:"commands"`
	Dir      string `json:"dir,omitempty"`
	OnHub    bool   `json:"on_hub"`
}

func newExtensionListCmd(opts *options, stdout io.Writer) *cobra.Command {
	var hub bool
	cmd := &cobra.Command{
		Use:   "list [--hub]",
		Short: "List the extensions you linked, and the folder of each on this machine (--hub: the hub's own, for admins)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if hub {
				return listHubExtensions(cmd, opts, s, stdout)
			}
			resp, err := s.api.ListExtensionsWithResponse(cmd.Context())
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			local, err := loadLinked(opts.sys)
			if err != nil {
				return err
			}
			dirs := map[string]string{}
			for _, e := range local.Extensions {
				if e.Server == s.server {
					dirs[e.ID] = e.Dir
				}
			}
			rows := []extensionRow{}
			for _, e := range resp.JSON200.Data {
				rows = append(rows, extensionRow{ID: e.Id, Name: e.Name, Version: e.Version, Commands: len(e.Commands), Dir: dirs[e.Id], OnHub: true})
				delete(dirs, e.Id)
			}
			for id, dir := range dirs { // remembered here, unknown to the hub (a rebuilt hub, another account)
				rows = append(rows, extensionRow{ID: id, Dir: dir})
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
			if opts.json {
				return encode(stdout, rows)
			}
			if len(rows) == 0 {
				_, err = fmt.Fprintln(stdout, "No extensions linked. Link a folder with a hub-extension.toml: hub extension link <folder>")
				return err
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "ID\tNAME\tVERSION\tCOMMANDS\tFOLDER")
			for _, r := range rows {
				folder := r.Dir
				if folder == "" {
					folder = "(not on this machine)"
				}
				if !r.OnHub {
					folder += "  (the hub doesn't know it: link it again)"
				}
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\n", r.ID, r.Name, r.Version, r.Commands, folder)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVar(&hub, "hub", false, "list the hub's extensions instead, every command with its switch (admins)")
	return cmd
}

func newExtensionUnlinkCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "unlink <id>",
		Short: "Forget an extension here and on the hub (the folder itself is not touched)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := strings.TrimSpace(args[0])
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.UnlinkExtensionWithResponse(cmd.Context(), id, &client.UnlinkExtensionParams{IdempotencyKey: newKey(key)})
			if err = checkStatus(s.server, resp, err, client.StatusNoContent); err != nil {
				return err
			}
			if err := forgetLinked(opts.sys, s.server, id); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, map[string]string{"unlinked": id})
			}
			_, err = fmt.Fprintf(stdout, "Unlinked %s\n", id)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}
