package cli

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub doctor` (#798): this machine's setup for the hub, one line per check, each failure with the command that fixes
// it. The checks that need no hub (skill, harness, daemon service) are in internal/runner/setupcheck, where the daemon
// reports the same results later; the three that ask the hub (reachable and compatible, signed in, runner online) are
// here. It reuses what hub info, whoami, skill status and daemon status compute.

type doctorReport struct {
	OK     bool                `json:"ok"`
	Checks []setupcheck.Result `json:"checks"`
}

// doctorLabels name the checks for people; the JSON has the ids.
var doctorLabels = map[string]string{
	setupcheck.IDHub: "hub", setupcheck.IDLogin: "signed in", setupcheck.IDSkill: "hub skill", setupcheck.IDHarness: "harness",
	setupcheck.IDDaemon: "daemon", setupcheck.IDRunner: "runner",
}

func newDoctorCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check this machine's setup for the hub, and say how to fix each problem",
		Long: `Check this machine's setup for the hub: one line per check, ✓ or ✗, and for each ✗ the command that fixes it.

  hub           the hub is reachable, and this hub CLI is compatible with it and not behind it (hub update)
  signed in     you are signed in as a person (hub login)
  hub skill     the hub skill is installed and current for each harness found (hub skill install)
  harness       the harness the daemon runs is found and starts: pi --version, claude --version
                (hub daemon start --harness <other> when it isn't, and another is), and its recipe lets the agent run
                hub in every mode (Claude Code: --allowedTools "Bash(hub *)"; hub update when this binary's doesn't)
  daemon        the daemon's background service is installed and running, on this hub binary (hub daemon start,
                hub daemon restart when it still runs an older one)
  runner        this machine's runner is registered and online on the hub (hub daemon login; hub daemon logs)

A check that an earlier one makes moot is skipped (nothing is asked of a hub that can't be reached). Run it first when
something doesn't work. Nothing secret is printed: no token, no key.

--json prints {"ok": bool, "checks": [{"id", "status", "detail", "fix"}]}, status being ok, fail or skipped; fix is
empty unless the check failed. The exit code is 0 when every check passed and 7 (configuration) when one failed.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := runDoctor(cmd.Context(), opts)
			if opts.json {
				if err := encode(stdout, report); err != nil {
					return err
				}
			} else if err := renderDoctor(stdout, report); err != nil {
				return err
			}
			if report.OK {
				return nil
			}
			failed := 0
			for _, c := range report.Checks {
				if c.Status == setupcheck.Fail {
					failed++
				}
			}
			return &exitError{
				code: ExitConfig, msg: fmt.Sprintf("%d of %d checks failed", failed, len(report.Checks)),
				hint: "run the fix under each ✗, then hub doctor again",
			}
		},
	}
}

func renderDoctor(w io.Writer, r doctorReport) error {
	for _, c := range r.Checks {
		mark := "✓"
		switch c.Status {
		case setupcheck.Fail:
			mark = "✗"
		case setupcheck.Skipped:
			mark = "–"
		}
		detail := c.Detail
		if c.Status == setupcheck.Skipped {
			detail = "skipped: " + detail
		}
		if _, err := fmt.Fprintf(w, "%s %-10s %s\n", mark, doctorLabels[c.ID], detail); err != nil {
			return err
		}
		if c.Fix != "" {
			if _, err := fmt.Fprintf(w, "  fix: %s\n", c.Fix); err != nil {
				return err
			}
		}
	}
	return nil
}

// runDoctor runs every check, in the order of setupcheck.IDs. It never fails as a whole: a check that can't run says so.
func runDoctor(ctx context.Context, base *options) doctorReport {
	// The hub checks say how this CLI stands against the hub themselves, so the per-command warning stays quiet.
	o := *base
	o.stderr = io.Discard
	opts := &o

	hub := hubCheck(ctx, opts)
	login := setupcheck.Skip(setupcheck.IDLogin, "the hub check failed: "+hub.Detail)
	runner := setupcheck.Skip(setupcheck.IDRunner, "the hub check failed")
	if hub.Passed() {
		login = loginCheck(ctx, opts)
		runner = setupcheck.Skip(setupcheck.IDRunner, "you aren't signed in")
		if login.Passed() {
			runner = runnerCheck(ctx, opts)
		}
	}
	machine := machineChecks(ctx, opts)
	done := map[string]setupcheck.Result{}
	for _, c := range []setupcheck.Result{hub, login, machine[0], machine[1], machine[2], runner} {
		done[c.ID] = c
	}
	report := doctorReport{OK: true}
	for _, id := range setupcheck.IDs() {
		report.Checks = append(report.Checks, done[id])
		report.OK = report.OK && done[id].Passed()
	}
	return report
}

// hubCheck: the hub answers, and this CLI is compatible with it and not behind it. It asks without a token (the server
// info is public), so it works when you aren't signed in.
func hubCheck(ctx context.Context, opts *options) setupcheck.Result {
	server := serverURL(opts.sys.env, opts.server)
	s, err := openSessionOf(opts, server, client.Credentials{}, false)
	if err != nil {
		return setupcheck.Failure(setupcheck.IDHub, err.Error(), hintOf(err))
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := s.api.GetServerInfoWithResponse(ctx)
	if err = checkBody(server, resp, err); err != nil {
		return setupcheck.Failure(setupcheck.IDHub, err.Error(), "check the address (--server or HUB_SERVER) and that the hub runs, then run hub doctor again")
	}
	info := resp.JSON200
	v, err := opts.sys.versions()
	if err != nil {
		return setupcheck.Failure(setupcheck.IDHub, err.Error(), "reinstall hub")
	}
	state := fmt.Sprintf("hub %s at %s, this CLI %s", info.Version, server, v.version)
	switch v.compatibilityWith(info) {
	case incompatible:
		return setupcheck.Failure(setupcheck.IDHub, "this CLI (API "+v.apiVersion+") can't talk to the hub (API "+info.ApiVersion+"): "+state, updateFix(info.Version))
	case olderThanHub:
		return setupcheck.Failure(setupcheck.IDHub, "this CLI is older than the hub: "+state, updateFix(info.Version))
	}
	return setupcheck.Pass(setupcheck.IDHub, state+", compatible")
}

// updateFix is the command that gives this machine a CLI that matches a hub running hubVersion.
func updateFix(hubVersion string) string {
	if !buildinfo.IsRelease(hubVersion) {
		return "make install (this hub isn't a release build: install the CLI from the same source)"
	}
	return "hub update --version " + hubVersion
}

// hintOf is an error's hint, or its message when it has none.
func hintOf(err error) string {
	if _, hint := exitCodeAndHint(err); hint != "" {
		return hint
	}
	return err.Error()
}

// loginCheck: the token in use belongs to a person. Whoami's call, so it says what whoami says.
func loginCheck(ctx context.Context, opts *options) setupcheck.Result {
	s, err := openSession(opts, false)
	if err != nil {
		return setupcheck.Failure(setupcheck.IDLogin, err.Error(), hintOf(err))
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := s.api.GetMeWithResponse(ctx, &client.GetMeParams{})
	if err = checkBody(s.server, resp, err); err != nil {
		if code, _ := exitCodeAndHint(err); code == ExitUnauthenticated {
			return setupcheck.Failure(setupcheck.IDLogin, "not signed in to "+s.server+" ("+err.Error()+")", "hub login")
		}
		return setupcheck.Failure(setupcheck.IDLogin, err.Error(), hintOf(err))
	}
	me := resp.JSON200
	if me.ActingAs.Type == client.ActorTypeAgent {
		return setupcheck.Failure(setupcheck.IDLogin,
			"this shell holds your agent's token (HUB_TOKEN or HUB_TOKEN_FILE), so every command acts as "+me.ActingAs.DisplayName+", not as you",
			"run hub doctor in a shell without HUB_TOKEN and HUB_TOKEN_FILE, signed in with hub login")
	}
	return setupcheck.Pass(setupcheck.IDLogin, fmt.Sprintf("signed in as %s (@%s)", me.User.DisplayName, me.User.Handle))
}

// runnerCheck: this machine's runner is registered, the hub lists it, and it is connected.
func runnerCheck(ctx context.Context, opts *options) setupcheck.Result {
	do, err := daemonOptions(opts)
	if err != nil {
		return setupcheck.Failure(setupcheck.IDRunner, err.Error(), hintOf(err))
	}
	return runnerResult(runnerStatus(ctx, do, serverURL(do.sys.env, do.server)))
}

// runnerResult says what a runner's status (nil: this machine has none) means.
func runnerResult(r *daemonRunnerStatus) setupcheck.Result {
	switch {
	case r == nil:
		return setupcheck.Failure(setupcheck.IDRunner, "this machine has no runner registered for this hub", "hub daemon login")
	case strings.HasPrefix(r.Error, "the hub doesn't list it"):
		return setupcheck.Failure(setupcheck.IDRunner, "runner "+r.ID+" isn't listed by the hub any more (revoked?)", "hub daemon login")
	case r.Error != "":
		return setupcheck.Failure(setupcheck.IDRunner, "can't ask the hub about runner "+r.ID+": "+r.Error, "hub daemon status")
	case r.Presence == string(client.RunnerPresenceOffline):
		return setupcheck.Failure(setupcheck.IDRunner, "runner "+r.ID+" is registered but offline: no daemon is connected", "hub daemon logs")
	}
	return setupcheck.Pass(setupcheck.IDRunner, "runner "+r.ID+" is online ("+r.Presence+")")
}

// machineChecks runs the three checks that need no hub: skill, harness, daemon, in that order.
func machineChecks(ctx context.Context, opts *options) [3]setupcheck.Result {
	do, err := daemonOptions(opts) // the settings the daemon runs with: daemon.env beneath the environment
	if err != nil {
		bad := setupcheck.Failure(setupcheck.IDDaemon, err.Error(), hintOf(err))
		return [3]setupcheck.Result{skillCheck(opts), setupcheck.Skip(setupcheck.IDHarness, "the daemon's settings can't be read"), bad}
	}
	return [3]setupcheck.Result{skillCheck(opts), harnessCheck(ctx, do), daemonCheck(ctx, do)}
}

func skillCheck(opts *options) setupcheck.Result {
	home, err := skillHome(opts)
	if err != nil {
		return setupcheck.Failure(setupcheck.IDSkill, err.Error(), hintOf(err))
	}
	return setupcheck.Skill(home, buildinfo.Get().Version)
}

// harnessCheck checks the harness the daemon is set to run: its saved or given name and path, else pi.
func harnessCheck(ctx context.Context, do *options) setupcheck.Result {
	name := do.sys.env("HUB_DAEMON_HARNESS")
	if name == "" {
		name = daemon.Pi.Harness
	}
	recipe, ok := daemon.Recipes[name]
	if !ok {
		return setupcheck.Failure(setupcheck.IDHarness, "the daemon is set to run an unknown harness, "+name, "hub daemon start --harness "+daemon.Pi.Harness)
	}
	use := setupcheck.Harness{Name: name, Bin: recipe.Bin}
	if bin := do.sys.env("HUB_DAEMON_HARNESS_BIN"); bin != "" {
		use.Bin = bin
	}
	return harnessCheckOf(ctx, do, use, recipe)
}

// harnessCheckOf checks that use is found and starts, and names the other harnesses the daemon knows when it is missing; then that
// its recipe lets the agent run hub.
func harnessCheckOf(ctx context.Context, do *options, use setupcheck.Harness, recipe daemon.Recipe) setupcheck.Result {
	var others []setupcheck.Harness
	for _, n := range daemon.HarnessNames() {
		if n != use.Name {
			others = append(others, setupcheck.Harness{Name: n, Bin: daemon.Recipes[n].Bin})
		}
	}
	res := setupcheck.CheckHarness(ctx, do.sys.exec, do.sys.env("PATH"), use, others)
	if res.Passed() {
		// It starts; can its recipe run hub? Every prompt depends on it (#819). Same check, same id.
		if modes := recipe.ModesWithoutHub(); len(modes) > 0 {
			return setupcheck.HubBlocked(use, modes)
		}
	}
	return res
}

func daemonCheck(ctx context.Context, do *options) setupcheck.Result {
	p := setupcheck.DaemonProbe{Version: buildinfo.Get().Version, Run: do.sys.exec}
	p.Manager, p.ManagerErr = daemonManager(do)
	if do.sys.services != nil {
		if exe, err := do.sys.services.executable(); err == nil {
			p.Binary, p.Spec = exe, daemonServiceSpec(do, exe)
		}
	}
	p.ForegroundPID = foregroundDaemonPID(do, serverURL(do.sys.env, do.server))
	return setupcheck.CheckDaemon(ctx, p)
}

// runProgram starts a program and returns its combined output (the harness's --version, ps).
func runProgram(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput() //nolint:gosec // the harness the daemon runs, and ps
}
