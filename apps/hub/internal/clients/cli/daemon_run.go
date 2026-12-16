package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
)

// daemonOptions is opts with daemon.env beneath the environment: what hub daemon run and start read their settings from.
func daemonOptions(opts *options) (*options, error) {
	saved, err := loadDaemonEnv(opts.sys.env)
	if err != nil {
		return nil, err
	}
	o := *opts
	o.sys.getenv = withDaemonEnv(opts.sys.env, saved)
	return &o, nil
}

// runDaemon is the daemon in the foreground (hub daemon run; what the background service runs). Running as this
// machine's runner, it holds the runner's lock until it stops, so a second daemon for the same hub refuses to start. A
// daemon on a plain agent token (HUB_TOKEN, HUB_TOKEN_FILE) is no runner and takes no lock.
func runDaemon(ctx context.Context, base *options, f *daemonFlags, stderr io.Writer) error {
	opts, err := daemonOptions(base)
	if err != nil {
		return err
	}
	getenv := opts.sys.env
	if err := f.fromEnv(getenv); err != nil {
		return err
	}
	recipe, ok := daemon.Recipes[f.harness]
	if !ok {
		return &exitError{code: ExitUsage, msg: "unknown harness " + f.harness, hint: "use one of: " + strings.Join(daemon.HarnessNames(), ", ")}
	}
	if f.bin != "" {
		recipe.Bin = f.bin
	}
	if _, err := exec.LookPath(recipe.Bin); err != nil {
		return &exitError{code: ExitConfig, msg: fmt.Sprintf("can't find %s: %v", recipe.Bin, err), hint: "install it, or pass its path with --harness-bin"}
	}
	if f.permissionMode != "" && f.permissionMode != daemon.PermissionAcceptEdits && f.permissionMode != daemon.PermissionBypassPermissions {
		return &exitError{code: ExitUsage, msg: "unknown --claude-permission-mode " + f.permissionMode, hint: "use acceptEdits or bypassPermissions"}
	}
	limitWindow, keepAwake, err := f.limitAndKeepAwake(getenv)
	if err != nil {
		return err
	}
	homeArgs := f.homes
	if f.workdir != "" {
		homeArgs = []string{f.workdir}
	}
	sandbox, err := newSandboxConfig(ctx, getenv, f.isolation, recipe.Harness, f.claudeTokenFile, f.allowDomains)
	if err != nil {
		return err
	}
	dirs, err := daemonHomeDirs(getenv, homeArgs, f.fs.Changed("home") || f.workdir != "", f.reposDir)
	if err != nil {
		return err
	}
	// Named to this run, not the working directory (or the start's) the daemon falls back to.
	explicitHomes := len(homeArgs) > 0 || getenv(envHomes) != "" || getenv(envHome) != "" || f.reposDir != ""
	if getenv("HUB_TOKEN") == "" && getenv("HUB_TOKEN_FILE") == "" { // as this machine's runner: one daemon per runner
		lock, err := holdDaemonLock(opts)
		if err != nil {
			return err
		}
		defer lock.Release()
	}
	creds, err := daemonCredentials(ctx, opts)
	if err != nil {
		return err
	}
	defer creds.cleanup()
	s := creds.session
	if err := refuseSrtWithLocalHub(ctx, sandbox.name, s.server); err != nil {
		return err
	}
	if err := requireAgent(ctx, s); err != nil {
		return err
	}
	homes, repos := daemonHomes(ctx, dirs, explicitHomes)
	var inventory *daemon.RunnerInventory
	if creds.runnerID != "" {
		inventory = runnerInventory(recipe, repos)
	}
	var handler slog.Handler = slog.NewTextHandler(stderr, nil)
	if opts.json {
		handler = slog.NewJSONHandler(stderr, nil)
	}
	warnSkillStub(opts, stderr)
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	onActivity, attach, stopStatus := daemonTerminalStatus(opts.progress())
	defer stopStatus()
	d := daemon.New(daemon.Config{
		API: s.api, Server: s.server, TokenFile: creds.tokenFile, SessionTokenDir: creds.tokenDir, Recipe: recipe, Homes: homes, ClaudePermissionMode: f.permissionMode,
		Isolation: sandbox.name, IsolationVersion: sandbox.version, ClaudeCredential: sandbox.claudeCredential, AllowDomains: f.allowDomains, Env: opts.sys.envList(),
		MaxParallel: f.maxParallel, FreshFor: f.freshFor, LimitWindow: limitWindow, Logger: slog.New(handler), LogHarnessOutput: f.debug, Runner: inventory,
		RunnerID: creds.runnerID, KeepAwake: keepAwake, Model: f.model, SubAgentModel: f.subAgentModel, MaxSubAgents: f.maxSubAgents, SwarmKeyFile: swarmKeyFile(),
		ExtensionDir: linkedDirFor(opts.sys, s.server), OnActivity: onActivity, Viewers: daemon.RexDetector{}.Detect,
		Setup: daemonSetupChecks(opts, recipe), Version: buildinfo.Get().Version,
	})
	attach(d)
	return d.Run(ctx)
}

// limitAndKeepAwake are --limit-window and the keep-awake override, from the flags, else the environment.
func (f *daemonFlags) limitAndKeepAwake(getenv func(string) string) (window time.Duration, keepAwake *bool, err error) {
	window = f.limitWindow
	if !f.fs.Changed("limit-window") {
		if window, err = envDuration(getenv, "HUB_DAEMON_LIMIT_WINDOW", daemon.DefaultLimitWindow); err != nil {
			return 0, nil, err
		}
	}
	switch v := getenv("HUB_DAEMON_KEEP_AWAKE"); {
	case f.fs.Changed("keep-awake"):
		keepAwake = &f.keepAwake
	case v != "":
		b, err := strconv.ParseBool(v)
		if err != nil {
			return 0, nil, &exitError{code: ExitConfig, msg: "HUB_DAEMON_KEEP_AWAKE=" + v + " isn't true or false", hint: "use true or false, or unset it to follow your runner's setting"}
		}
		keepAwake = &b
	}
	return window, keepAwake, nil
}

func daemonHomes(ctx context.Context, dirs []string, explicit bool) ([]daemon.Home, []string) {
	homes := make([]daemon.Home, 0, len(dirs))
	var repos []string
	for _, dir := range dirs {
		h := daemon.Home{Dir: dir, Repos: workdirRepos(ctx, dir), Explicit: explicit}
		homes = append(homes, h)
		for _, r := range h.Repos {
			if !slices.Contains(repos, r) {
				repos = append(repos, r)
			}
		}
	}
	return homes, repos
}

// holdDaemonLock takes this runner's lock (one daemon per hub server on this machine), or names who holds it.
func holdDaemonLock(opts *options) (*service.Lock, error) {
	dir, err := configDir(opts.sys.env)
	if err != nil {
		return nil, err
	}
	server := serverURL(opts.sys.env, opts.server)
	me := service.Holder{PID: os.Getpid(), Service: opts.sys.env(service.MarkerEnv) == "1"}
	lock, other, err := service.Acquire(service.LockPath(dir, server), me)
	if err != nil {
		return nil, &exitError{code: ExitConfig, msg: "can't take the daemon's lock in " + dir + ": " + err.Error()}
	}
	if other != nil {
		return nil, otherDaemonError(*other, server)
	}
	return lock, nil
}

func otherDaemonError(other service.Holder, server string) error {
	hint := fmt.Sprintf("stop that one first (Ctrl-C in its terminal, or kill %d)", other.PID)
	if other.Service {
		hint = "it runs in the background: hub daemon status shows it, hub daemon logs -f follows it, hub daemon stop stops it"
	}
	return &exitError{code: ExitConflict, msg: other.Describe() + " already runs your agent's daemon for " + server, hint: hint}
}
