package cli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Runners (#11, ADR-0006): `hub daemon login` registers this machine for the owner's agent with an Ed25519 key whose
// private half stays in the config dir (runners.json, readable only by you); `hub daemon` then gets short-lived
// agent tokens with it. `hub runners` lists the agent's runners, `hub runners revoke` stops one at once.

// runnerEntry is a runner registered from this machine, per hub server.
type runnerEntry struct {
	RunnerID     string    `json:"runner_id"`
	InstanceID   string    `json:"instance_id"`
	Name         string    `json:"name"`
	PrivateKey   string    `json:"private_key"` // the Ed25519 seed, base64url; never sent anywhere
	RegisteredAt time.Time `json:"registered_at"`
}

type runnerFile struct {
	Servers map[string]runnerEntry `json:"servers"`
}

func runnersPath(getenv func(string) string) (string, error) {
	dir, err := configDir(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "runners.json"), nil
}

func loadRunners(getenv func(string) string) (runnerFile, error) {
	f := runnerFile{Servers: map[string]runnerEntry{}}
	path, err := runnersPath(getenv)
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
	if f.Servers == nil {
		f.Servers = map[string]runnerEntry{}
	}
	return f, nil
}

func saveRunners(getenv func(string) string, f runnerFile) error {
	path, err := runnersPath(getenv)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return writeSecretFile(path, string(raw)+"\n")
}

// runnerKeyFor returns the runner registered from this machine for server, if any.
func runnerKeyFor(getenv func(string) string, server string) (daemon.RunnerKey, bool, error) {
	f, err := loadRunners(getenv)
	if err != nil {
		return daemon.RunnerKey{}, false, err
	}
	e, ok := f.Servers[server]
	if !ok {
		return daemon.RunnerKey{}, false, nil
	}
	seed, err := base64.RawURLEncoding.DecodeString(e.PrivateKey)
	if err != nil || len(seed) != ed25519.SeedSize {
		path, _ := runnersPath(getenv)
		return daemon.RunnerKey{}, false, &exitError{code: ExitConfig, msg: "the runner key in " + path + " is damaged", hint: "register this machine again: hub daemon login"}
	}
	return daemon.RunnerKey{RunnerID: e.RunnerID, InstanceID: e.InstanceID, PrivateKey: ed25519.NewKeyFromSeed(seed)}, true, nil
}

func newDaemonLoginCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "login [--name text]",
		Short: "Register this machine as a runner for your agent (owner-only)",
		Long: `Register this machine as a runner for your agent (ADR-0006): it makes an Ed25519 keypair, keeps the private key
in the config dir (runners.json, readable only by you; it never leaves this machine) and registers the public key
with the hub. hub daemon then gets short-lived agent tokens with it (an hour, renewed as it runs) instead of a
long-lived HUB_TOKEN_FILE, and reports its presence and inventory (harnesses, repos as normalised remotes).

Registering is owner-only: run it signed in as yourself (hub login), and confirm it on your terminal. Running it
again replaces this machine's runner (the old one is revoked). Revoke a runner with hub runners revoke <id>.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub daemon login",
				"Register this machine as a runner for your agent on "+s.server+"? It gets agent tokens with a key that stays here."); err != nil {
				return err
			}
			info, err := s.api.GetServerInfoWithResponse(cmd.Context())
			if err = checkBody(s.server, info, err); err != nil {
				return err
			}
			pub, priv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				return err
			}
			if name == "" {
				host, _ := os.Hostname()
				name = "hub daemon on " + host
			}
			resp, err := s.api.RegisterRunnerWithResponse(cmd.Context(), &client.RegisterRunnerParams{IdempotencyKey: newKey("")},
				client.RegisterRunnerRequest{Name: &name, PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			runner := resp.JSON201
			runners, err := loadRunners(opts.sys.env)
			if err != nil {
				return err
			}
			old, replaced := runners.Servers[s.server]
			runners.Servers[s.server] = runnerEntry{
				RunnerID: runner.Id, InstanceID: info.JSON200.InstanceId.String(), Name: runner.Name,
				PrivateKey: base64.RawURLEncoding.EncodeToString(priv.Seed()), RegisteredAt: runner.RegisteredAt,
			}
			if err := saveRunners(opts.sys.env, runners); err != nil {
				return err
			}
			if replaced {
				// Its private key is gone: nothing can use it any more, so it shouldn't stay registered either.
				if r, err := s.api.RevokeRunnerWithResponse(cmd.Context(), old.RunnerID); err != nil || r.StatusCode() != client.StatusNoContent {
					_, _ = fmt.Fprintf(stderr, "warning: couldn't revoke the runner this one replaces; revoke it with: hub runners revoke %s\n", old.RunnerID)
				}
			}
			if opts.json {
				return encode(stdout, runner)
			}
			_, err = fmt.Fprintf(stdout, "Registered runner %s (%s) for your agent. Start it with: hub daemon start\nRevoke it with: hub runners revoke %s\n",
				runner.Id, runner.Name, runner.Id)
			if err != nil {
				return err
			}
			offerSkillStub(opts, stdin, stderr)
			return offerDaemonStart(cmd.Context(), opts, stdin, stdout, stderr)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "the runner's name (default: hub daemon on <hostname>)")
	return cmd
}

func newRunnersCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "runners",
		Aliases: []string{"runner"},
		Short:   "List your agent's runners: where its sessions run, their presence and inventory",
		Long: `List the machines registered to run your agent's sessions (hub daemon login), with their presence (working,
idle or offline), harnesses and repos. Revoked runners are left out.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			all, err := listAll(func(after *string) ([]client.Runner, *string, error) {
				resp, err := s.api.ListRunnersWithResponse(cmd.Context(), &client.ListRunnersParams{After: after, Limit: intp(200)})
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
			this := ""
			if key, ok, _ := runnerKeyFor(opts.sys.env, s.server); ok {
				this = key.RunnerID
			}
			return renderRunners(stdout, all, this)
		},
	}
	revoke := &cobra.Command{
		Use:   "revoke <runner-id>",
		Short: "Revoke a runner: its tokens stop working at once (owner-only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub runners revoke", "Revoke runner "+args[0]+" on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.RevokeRunnerWithResponse(cmd.Context(), args[0])
			if err = checkStatus(s.server, resp, err, client.StatusNoContent); err != nil {
				return err
			}
			if runners, err := loadRunners(opts.sys.env); err == nil && runners.Servers[s.server].RunnerID == args[0] {
				delete(runners.Servers, s.server)
				if err := saveRunners(opts.sys.env, runners); err != nil {
					return err
				}
			}
			if opts.json {
				return encode(stdout, map[string]string{"revoked": args[0]})
			}
			_, err = fmt.Fprintf(stdout, "Revoked %s.\n", args[0])
			return err
		},
	}
	cmd.AddCommand(revoke, newRunnersKeepAwakeCmd(opts, stdin, stdout, stderr), newRunnerReposCmd(opts, stdin, stdout, stderr))
	return cmd
}

func newRunnersKeepAwakeCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "keep-awake <runner-id> on|off",
		Short: "Keep a runner's computer awake while its daemon runs a turn (owner-only, off by default)",
		Long: `Turn a runner's keep-awake setting on or off (#572). With it on, that machine's hub daemon holds an idle-sleep
assertion only while at least one turn runs (macOS caffeinate, Linux systemd-inhibit) and releases it when none does;
idle, the computer sleeps as usual. The daemon follows the setting within about 30 seconds; hub daemon --keep-awake
overrides it for one run. It asks the operating system and promises no more: closing a laptop's lid can still sleep it.
hub runners shows "keeping awake" while the assertion is held.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			on, ok := map[string]bool{"on": true, "off": false}[args[1]]
			if !ok {
				return &exitError{code: ExitUsage, msg: "keep-awake is on or off, not " + args[1], hint: "hub runners keep-awake <runner-id> on"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub runners keep-awake", "Turn keep-awake "+args[1]+" for runner "+args[0]+" on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.SetRunnerSettingsWithResponse(cmd.Context(), args[0], &client.SetRunnerSettingsParams{IdempotencyKey: newKey("")},
				client.SetRunnerSettingsRequest{KeepAwake: &on})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Keep-awake is %s for %s.\n", args[1], args[0])
			return err
		},
	}
}

func renderRunners(w io.Writer, runners []client.Runner, this string) error {
	if len(runners) == 0 {
		_, err := fmt.Fprintln(w, "No runners. Register this machine with: hub daemon login")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "  ID\tNAME\tPRESENCE\tAWAKE\tLAST SEEN\tSETUP\tHARNESSES\tISOLATION\tREPOS\tCLONES")
	for _, r := range runners {
		mark := " "
		if r.Id == this {
			mark = "*"
		}
		_, _ = fmt.Fprintf(tw, "%s %s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", mark, r.Id, r.Name, r.Presence, awakeLabel(r), when(r.LastSeenAt), setupSummary(r.Setup),
			orDash(strings.Join(r.Harnesses, ", ")), isolationLabel(r.Isolation), orDash(strings.Join(r.Repos, ", ")), humanBytes(r.ManagedClonesBytes))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if err := renderRunnerSetups(w, runners); err != nil {
		return err
	}
	if err := renderRunnerVersions(w, runners); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "(* = this machine; SETUP: what the runner's daemon found when it checked its machine, listed below (hub doctor checks the same here); REPOS: checked out, CLONES: disk used by the clones the runner made itself, hub runner repos says which repos it can serve; AWAKE: keeping awake now, on = keeps the computer awake while a turn runs, - = off; hub runners keep-awake <id> on|off; revoke a runner with hub runners revoke <id>)")
	return err
}

// renderRunnerVersions says, for each runner whose daemon doesn't match this hub, the hub's verdict (#813) in its own words
// and the fix: the check `hub doctor` can't make on its own machine, because only the hub knows its release.
func renderRunnerVersions(w io.Writer, runners []client.Runner) error {
	for _, r := range runners {
		for _, c := range r.Health.Checks {
			if c.Key != "versions" || c.Ok {
				continue
			}
			line := fmt.Sprintf("✗ %s (%s): %s", r.Id, r.Name, deref(c.Detail))
			if f := deref(c.Fix); f != "" {
				line += "\n      fix: " + f
			}
			if _, err := fmt.Fprintln(w, line+"\n"); err != nil {
				return err
			}
		}
	}
	return nil
}

// setupSummary is one cell for a runner's setup checks (#798): "ok" when all passed, "2 ✗" for two that failed, "-" when
// the daemon reported none (it predates them, or hasn't checked yet).
func setupSummary(s client.RunnerSetup) string {
	if len(s.Checks) == 0 {
		return "-"
	}
	failed := 0
	for _, c := range s.Checks {
		if c.Status == client.RunnerSetupFail {
			failed++
		}
	}
	if failed == 0 {
		return "ok"
	}
	return fmt.Sprintf("%d ✗", failed)
}

// renderRunnerSetups lists each runner's setup checks, ✓ or ✗ each, with the fix under a ✗: the same checks and fixes as hub
// doctor, as the daemon found them on its machine.
func renderRunnerSetups(w io.Writer, runners []client.Runner) error {
	for _, r := range runners {
		if len(r.Setup.Checks) == 0 {
			continue
		}
		title := fmt.Sprintf("\nSetup of %s (%s)", r.Id, r.Name)
		if r.Setup.Version != "" {
			title += ", daemon " + strings.TrimPrefix(r.Setup.Version, "v")
		}
		if _, err := fmt.Fprintln(w, title+":"); err != nil {
			return err
		}
		for _, c := range r.Setup.Checks {
			mark := map[client.RunnerSetupCheckStatus]string{client.RunnerSetupOk: "✓", client.RunnerSetupFail: "✗"}[c.Status]
			if mark == "" {
				mark = "–"
			}
			label := doctorLabels[c.Id]
			if label == "" {
				label = c.Id
			}
			line := fmt.Sprintf("  %s %s", mark, label)
			if c.Fix != "" {
				line += "\n      fix: " + c.Fix
			}
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	return nil
}

// awakeLabel is the runner's keep-awake state (#572): "keeping awake" while its daemon holds the idle-sleep assertion,
// "on" when the setting is on and no turn runs, else "-".
func awakeLabel(r client.Runner) string {
	switch {
	case r.KeepingAwake:
		return "keeping awake"
	case r.KeepAwake:
		return "on"
	}
	return "-"
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// runnerInventory is what this machine reports: the harnesses on PATH and the workdir's repos, as normalised
// remotes only (never local paths, ADR-0013).
func runnerInventory(running daemon.Recipe, repos []string) *daemon.RunnerInventory {
	inv := &daemon.RunnerInventory{Harnesses: []string{running.Harness}, Repos: repos}
	for _, name := range daemon.HarnessNames() {
		if r := daemon.Recipes[name]; name != running.Harness {
			if _, err := exec.LookPath(r.Bin); err == nil {
				inv.Harnesses = append(inv.Harnesses, name)
			}
		}
	}
	return inv
}

// workdirRepos are the workdir's git remotes as normalised remotes (never local paths, ADR-0013), origin first:
// that's the repo its sessions work in (#139).
func workdirRepos(ctx context.Context, workdir string) []string {
	return daemon.RemotesOf(ctx, workdir)
}

// isolationLabel is a runner's isolation as "nono 0.83.0", or "none".
func isolationLabel(i client.RunnerIsolation) string {
	if i.Version == nil || *i.Version == "" {
		return string(i.Name)
	}
	return string(i.Name) + " " + *i.Version
}
