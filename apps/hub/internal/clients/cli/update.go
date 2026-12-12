package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/selfupdate"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
)

// updateSystem is how `hub update` and the new-version notice reach the world: where releases come from, which binary
// is running, and the clock. Only code sets it (osUpdates, tests): there is no flag or environment variable that
// changes where binaries come from. nil disables the notice (tests that don't care) and fails `hub update`.
type updateSystem struct {
	source       selfupdate.Source
	executable   func() (string, error)
	goos, goarch string
	now          func() time.Time
	stderrIsTTY  func(io.Writer) bool
	checkTimeout time.Duration // how long the background check may take at all
	exitWait     time.Duration // how long a finished command waits for a running check before it exits
	current      string        // the running version
	// refreshSkill runs the installed binary's `hub skill install --refresh`, so a stub written by the old version is
	// rewritten with the new one's text (#607). nil: don't. It is best effort; its output is what it refreshed.
	refreshSkill func(ctx context.Context, exe string) ([]byte, error)
}

func osUpdates() *updateSystem {
	v := buildinfo.Get().Version
	return &updateSystem{
		source:       selfupdate.Source{UserAgent: "hub/" + v},
		executable:   runningBinary,
		goos:         runtime.GOOS,
		goarch:       runtime.GOARCH,
		now:          time.Now,
		stderrIsTTY:  writerIsTerminal,
		checkTimeout: 3 * time.Second,
		exitWait:     150 * time.Millisecond,
		current:      v,
		refreshSkill: func(ctx context.Context, exe string) ([]byte, error) {
			return exec.CommandContext(ctx, exe, "skill", "install", "--refresh").Output() //nolint:gosec // the binary we just installed
		},
	}
}

func runningBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// updateCheck is the daily look for a newer release, running next to the command. It never blocks it: the check runs
// in the background with its own timeout, the command waits at most exitWait for it when it is done (a fast command
// then exits without the answer), and an answer that arrives is used by the next run, from the cache.
type updateCheck struct {
	u      *updateSystem
	dir    string
	done   chan struct{}
	cancel context.CancelFunc
}

func startUpdateCheck(sys system, args []string) *updateCheck {
	u := sys.updates
	if u == nil || sys.env("HUB_NO_UPDATE_CHECK") == "1" || sys.env("HUB_HARNESS") != "" ||
		!buildinfo.IsRelease(u.current) || (len(args) > 0 && args[0] == "update") {
		return nil
	}
	dir, err := configDir(sys.env)
	if err != nil {
		return nil
	}
	c := &updateCheck{u: u, dir: dir}
	if selfupdate.Due(dir, u.now()) {
		ctx, cancel := context.WithTimeout(context.Background(), u.checkTimeout)
		c.cancel, c.done = cancel, make(chan struct{})
		go func() {
			defer close(c.done)
			defer cancel()
			u.source.Refresh(ctx, dir, u.now())
		}()
	}
	return c
}

// finish waits briefly for a running check, then prints the notice when the cache knows a newer release.
func (c *updateCheck) finish(opts *options, rawStderr io.Writer, stderr io.Writer) {
	if c == nil {
		return
	}
	if c.done != nil {
		select {
		case <-c.done:
		case <-time.After(c.u.exitWait):
		}
		c.cancel()
	}
	if opts.json || !c.u.stderrIsTTY(rawStderr) {
		return
	}
	if latest := selfupdate.Cached(c.dir); buildinfo.Older(c.u.current, latest) {
		_, _ = fmt.Fprintf(stderr, "hub %s is available (you have %s): run `hub update`\n", latest, c.u.current)
	}
}

type updateResult struct {
	Updated bool   `json:"updated"`
	From    string `json:"from"`
	To      string `json:"to"`
	Path    string `json:"path,omitempty"`
	Asset   string `json:"asset,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	// DaemonRestarted: the background daemon ran, and was restarted on the new binary (#686).
	DaemonRestarted bool `json:"daemon_restarted,omitempty"`
}

func newUpdateCmd(opts *options, stdout io.Writer) *cobra.Command {
	var version string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update this hub CLI to the latest release (or --version vX.Y.Z)",
		Long: `Update this hub CLI in place to the latest release of AI Hub, or to --version vX.Y.Z.

The release comes from GitHub (` + selfupdate.Repo + `) over HTTPS, for this OS and CPU. Its SHA-256 must match the
checksums.txt of the same release (it refuses without one), and the binary is written next to the running one and
renamed over it, so a failed update changes nothing. hub only notices new releases once a day, on a terminal;
HUB_NO_UPDATE_CHECK=1 turns that off.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUpdate(cmd.Context(), opts, stdout, version)
		},
	}
	cmd.Flags().StringVar(&version, "version", "", "install this release (vX.Y.Z) instead of the latest")
	return cmd
}

func runUpdate(ctx context.Context, opts *options, stdout io.Writer, want string) error {
	u := opts.sys.updates
	if u == nil {
		return &exitError{code: ExitError, msg: "this build can't update itself", hint: "install the hub CLI with deploy/install.sh or make install"}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if want != "" && !selfupdate.ValidTag(want) {
		return &exitError{code: ExitUsage, msg: fmt.Sprintf("%q isn't a release version", want), hint: "use --version vX.Y.Z, e.g. --version v0.2.0"}
	}
	tag := want
	if tag == "" {
		latest, err := u.source.Latest(ctx)
		if err != nil {
			return &exitError{
				code: ExitUnavailable, msg: "couldn't find the latest release: " + err.Error(),
				hint: "check your connection, or give a version: hub update --version vX.Y.Z",
			}
		}
		tag = latest
	}
	res := updateResult{From: u.current, To: tag}
	// Without --version never go backwards: a build newer than the latest release is up to date.
	if sameVersion(u.current, tag) || (want == "" && buildinfo.Older(tag, u.current)) {
		res.To = u.current
		return printUpdate(opts, stdout, res, "hub "+u.current+" is up to date")
	}
	exe, err := u.executable()
	if err != nil {
		return &exitError{code: ExitError, msg: "can't tell which hub binary is running: " + err.Error()}
	}
	got, err := u.source.Install(ctx, tag, u.goos, u.goarch, exe)
	if err != nil {
		return &exitError{
			code: ExitError, msg: "update failed, nothing was changed: " + err.Error(),
			hint: "try again, or install with deploy/install.sh; if the checksum didn't match, don't use that download",
		}
	}
	res.Updated, res.Path, res.Asset, res.SHA256 = true, got.Path, got.Asset, got.SHA256
	text := fmt.Sprintf("Updated hub %s -> %s\n  %s (%s, sha256 verified)", u.current, tag, got.Path, got.Asset)
	if u.refreshSkill != nil {
		// An installed hub skill stub carries the version that wrote it: the new binary rewrites it. Never fails the update.
		if out, err := u.refreshSkill(ctx, exe); err != nil {
			_, _ = fmt.Fprintln(opts.stderr, "warning: couldn't refresh the hub skill stub: "+err.Error()+"; run: hub skill install")
		} else if s := strings.TrimSpace(string(out)); s != "" {
			text += "\n" + s
		}
	}
	if restartDaemonAfterUpdate(ctx, opts) {
		res.DaemonRestarted = true
		text += "\nRestarted your agent's background daemon on " + tag
	}
	return printUpdate(opts, stdout, res, text)
}

// restartDaemonAfterUpdate restarts the background daemon when it runs, so it runs the binary just installed (#686).
// Best effort: a failure is a warning, never a failed update. A daemon that isn't ours (hub daemon run, a hand-written
// launchd job) is left alone.
func restartDaemonAfterUpdate(ctx context.Context, opts *options) bool {
	if opts.sys.services == nil {
		return false
	}
	m, err := opts.sys.services.manager()
	if err != nil {
		return false
	}
	if st, err := m.Status(ctx); err != nil || st.State != service.Running {
		return false
	}
	if err := m.Restart(ctx); err != nil {
		_, _ = fmt.Fprintln(opts.stderr, "warning: couldn't restart your agent's background daemon: "+err.Error()+"; run: hub daemon restart")
		return false
	}
	return true
}

func sameVersion(a, b string) bool {
	return strings.TrimPrefix(a, "v") == strings.TrimPrefix(b, "v")
}

func printUpdate(opts *options, stdout io.Writer, res updateResult, text string) error {
	if opts.json {
		return json.NewEncoder(stdout).Encode(res)
	}
	_, err := fmt.Fprintln(stdout, text)
	return err
}

func writerIsTerminal(w io.Writer) bool {
	f, ok := w.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(f.Fd())
}
