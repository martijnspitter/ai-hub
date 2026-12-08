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
	"slices"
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
			if err != nil {
				return unreachable(s.server, err)
			}
			if info.JSON200 == nil {
				return problemError(info.ApplicationproblemJSONDefault, info.StatusCode())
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
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
			_, err = fmt.Fprintf(stdout, "Registered runner %s (%s) for your agent. Start it with: hub daemon\nRevoke it with: hub runners revoke %s\n",
				runner.Id, runner.Name, runner.Id)
			return err
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "the runner's name (default: hub daemon on <hostname>)")
	return cmd
}

func newRunnersCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runners",
		Short: "List your agent's runners: where its sessions run, their presence and inventory",
		Long: `List the machines registered to run your agent's sessions (hub daemon login), with their presence (working,
idle or offline), harnesses and repos. Revoked runners are left out.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var all []client.Runner
			var after *string
			for {
				resp, err := s.api.ListRunnersWithResponse(cmd.Context(), &client.ListRunnersParams{After: after, Limit: intp(200)})
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				all = append(all, resp.JSON200.Data...)
				if after = resp.JSON200.NextCursor; after == nil {
					break
				}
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
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.StatusCode() != client.StatusNoContent {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
	cmd.AddCommand(revoke)
	return cmd
}

func renderRunners(w io.Writer, runners []client.Runner, this string) error {
	if len(runners) == 0 {
		_, err := fmt.Fprintln(w, "No runners. Register this machine with: hub daemon login")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "  ID\tNAME\tPRESENCE\tLAST SEEN\tHARNESSES\tISOLATION\tREPOS")
	for _, r := range runners {
		mark := " "
		if r.Id == this {
			mark = "*"
		}
		_, _ = fmt.Fprintf(tw, "%s %s\t%s\t%s\t%s\t%s\t%s\t%s\n", mark, r.Id, r.Name, r.Presence, when(r.LastSeenAt),
			orDash(strings.Join(r.Harnesses, ", ")), isolationLabel(r.Isolation), orDash(strings.Join(r.Repos, ", ")))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "(* = this machine; revoke a runner with hub runners revoke <id>)")
	return err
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
	repos := []string{}
	out, err := exec.CommandContext(ctx, "git", "-C", workdir, "remote").Output()
	if err != nil {
		return repos
	}
	remotes := strings.Fields(string(out))
	if i := slices.Index(remotes, "origin"); i > 0 {
		remotes[0], remotes[i] = remotes[i], remotes[0]
	}
	for _, remote := range remotes {
		url, err := exec.CommandContext(ctx, "git", "-C", workdir, "remote", "get-url", remote).Output()
		if err != nil {
			continue
		}
		if repo, ok := daemon.NormalizeRemote(string(url)); ok && !slices.Contains(repos, repo) {
			repos = append(repos, repo)
		}
	}
	return repos
}

// isolationLabel is a runner's isolation as "nono 0.83.0", or "none".
func isolationLabel(i client.RunnerIsolation) string {
	if i.Version == nil || *i.Version == "" {
		return string(i.Name)
	}
	return string(i.Name) + " " + *i.Version
}
