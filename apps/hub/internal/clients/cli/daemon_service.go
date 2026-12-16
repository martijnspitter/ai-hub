package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
)

// serviceSystem is how hub daemon reaches the service manager (#686): osServices wires launchd or systemd, tests a
// fake. A system without one (nil) can't run the daemon in the background, so a test never reaches launchctl.
type serviceSystem struct {
	manager    func() (service.Manager, error)
	executable func() (string, error) // the hub binary the service runs
}

func osServices(getenv func(string) string) *serviceSystem {
	return &serviceSystem{
		manager: func() (service.Manager, error) {
			home := getenv("HOME")
			if home == "" {
				var err error
				if home, err = os.UserHomeDir(); err != nil {
					return nil, err
				}
			}
			name := getenv("USER")
			if u, err := user.Current(); err == nil {
				name = u.Username
			}
			return service.New(service.Env{
				GOOS: runtime.GOOS, Home: home, UID: os.Getuid(), User: name,
				XDGConfigHome: getenv("XDG_CONFIG_HOME"), XDGStateHome: getenv("XDG_STATE_HOME"),
				Exec: func(ctx context.Context, name string, args ...string) ([]byte, error) {
					return exec.CommandContext(ctx, name, args...).CombinedOutput() //nolint:gosec // launchctl, systemctl, loginctl with fixed verbs
				},
			})
		},
		executable: runningBinary,
	}
}

// daemonManager is this machine's service manager, or why hub daemon can't run in the background here.
func daemonManager(opts *options) (service.Manager, error) {
	hint := "run it in the foreground instead: hub daemon run"
	if opts.sys.services == nil {
		return nil, &exitError{code: ExitConfig, msg: "this hub build can't run the daemon in the background", hint: hint}
	}
	m, err := opts.sys.services.manager()
	if errors.Is(err, service.ErrUnsupported) {
		return nil, &exitError{code: ExitConfig, msg: err.Error(), hint: hint}
	}
	if err != nil {
		return nil, &exitError{code: ExitConfig, msg: "can't reach the service manager: " + err.Error(), hint: hint}
	}
	return m, nil
}

func newDaemonStartCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start [--harness pi|claude-code] [flags]",
		Short: "Run your agent's daemon in the background: save the settings, install the service, start it",
		Long: `Save the daemon's settings in daemon.env (config dir, 0600), install the user service (a launchd agent on macOS,
a systemd user unit on Linux) and start it. It starts at login and again a little after it stops unexpectedly.

The settings are the flags you give, else the environment (HUB_SERVER, HUB_DAEMON_*), else what start saved before:
run it again with other flags to change them, and it restarts the daemon. The first time (no daemon.env yet) the
environment includes ~/.config/ai-hub/hub.env when there is one (make dev loads it): HUB_DAEMON_HOMES, the models and
the other HUB_DAEMON_* settings are saved from it, and start says what it saved. With no home folder named, the daemon works from
the folder you run start in. The first time on a terminal it asks for the harness (or give --harness).

The service starts hub daemon through your login shell ($SHELL -l -i -c 'exec hub daemon run'): the daemon sees your
shell's environment as a new terminal does (PATH, nvm, provider settings, API keys), and none of it is written to the
service file or to daemon.env. Restart it after changing your shell setup: hub daemon restart. A shell setup that
asks questions or waits for a terminal blocks the daemon: keep it quiet when the shell isn't interactive.

Owner-only (ADR-0027): when it would install the service or change the settings, it shows them and asks you to type
yes on a terminal; an agent's shell is refused. A start that changes nothing asks nothing.

It refuses while a daemon for the same hub runs in the foreground (hub daemon run), and when another launchd job or
systemd unit runs hub daemon (a hand-written one), saying how to remove it. Flags: hub daemon run --help.`,
		Args: daemonArgs,
	}
	f := bindDaemonFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		return startDaemonService(cmd.Context(), opts, f, false, stdin, stdout, stderr)
	}
	return cmd
}

type daemonStartResult struct {
	Action       string            `json:"action"` // started, restarted, unchanged
	State        service.State     `json:"state"`
	PID          int               `json:"pid,omitempty"`
	Manager      string            `json:"manager"`
	ServiceFile  string            `json:"service_file"`
	LogFile      string            `json:"log_file"`
	SettingsFile string            `json:"settings_file"`
	Settings     map[string]string `json:"settings"`
	Notes        []string          `json:"notes,omitempty"`
	FromHubEnv   []string          `json:"from_hub_env,omitempty"` // settings taken from hub.env (the first start)
}

// startDaemonService is hub daemon start. confirmed: the owner already said yes on this terminal (hub daemon login's
// offer); otherwise a start that installs the service or changes its settings asks them (confirmDaemonStart).
func startDaemonService(ctx context.Context, base *options, f *daemonFlags, confirmed bool, stdin io.Reader, stdout, stderr io.Writer) error {
	m, err := daemonManager(base)
	if err != nil {
		return err
	}
	saved, err := loadDaemonEnv(base.sys.env)
	if err != nil {
		return err
	}
	delete(saved, "PATH") // an older start recorded it; the login shell gives the PATH now
	first := len(saved) == 0
	opts := *base
	opts.sys.getenv = withDaemonEnv(base.sys.env, saved)
	var fromHubEnv map[string]string
	if first {
		// No settings saved yet: what make dev's hub.env sets for the daemon is carried over, beneath the environment.
		if fromHubEnv, err = hubEnvForDaemon(base.sys.env); err != nil {
			return err
		}
		opts.sys.getenv = withFallbackEnv(opts.sys.getenv, fromHubEnv)
	}
	getenv := opts.sys.env
	if err := askHarness(&opts, f, stdin, stderr); err != nil {
		return err
	}
	if err := f.fromEnv(getenv); err != nil {
		return err
	}
	cwd, _ := os.Getwd()
	server := serverURL(getenv, opts.server)
	settings, err := f.settings(getenv, server, cwd)
	if err != nil {
		return err
	}
	path := base.sys.env("PATH") // the login shell's differs a little; this is what start can check
	if err := checkDaemonStart(ctx, &opts, m, f, settings, path); err != nil {
		return err
	}
	for _, w := range pathWarnings(path) {
		_, _ = fmt.Fprintln(stderr, "warning: "+w)
	}
	exe, err := opts.sys.services.executable()
	if err != nil {
		return &exitError{code: ExitError, msg: "can't tell which hub binary is running: " + err.Error()}
	}
	spec := daemonServiceSpec(base, exe)
	if !confirmed {
		if err := confirmDaemonStart(base, m, spec, saved, settings, stdin, stderr); err != nil {
			return err
		}
	}
	settingsFile, err := saveDaemonEnv(base.sys.env, settings)
	if err != nil {
		return err
	}
	res := daemonStartResult{Manager: m.Kind(), ServiceFile: m.File(), LogFile: m.LogFile(), SettingsFile: settingsFile, Settings: settings}
	for k, v := range fromHubEnv {
		if settings[k] == v && base.sys.env(k) == "" {
			res.FromHubEnv = append(res.FromHubEnv, k)
		}
	}
	slices.Sort(res.FromHubEnv)
	res.Action, err = applyDaemonService(ctx, m, spec, !maps.Equal(saved, settings))
	if err != nil {
		return &exitError{code: ExitError, msg: "couldn't start the background daemon: " + err.Error(), hint: "see hub daemon status and hub daemon logs; hub daemon run runs it in the foreground"}
	}
	if st, err := m.Status(ctx); err == nil {
		res.State, res.PID = st.State, st.PID
	}
	res.Notes = m.Notes(ctx)
	if opts.json {
		return encode(stdout, res)
	}
	return renderDaemonStart(stdout, res)
}

// daemonServiceSpec is the service start installs for the hub binary exe (hub doctor asks the service manager whether
// its file is this one).
func daemonServiceSpec(base *options, exe string) service.Spec {
	env := map[string]string{service.MarkerEnv: "1"} // nothing from the shell: the login shell supplies it at run time
	if dir := base.sys.env("HUB_CONFIG_DIR"); dir != "" {
		env["HUB_CONFIG_DIR"] = absPath(dir)
	}
	return loginShellSpec(base.sys.env("SHELL"), exe, env)
}

// confirmDaemonStart asks the owner on a terminal before start installs the service (or rewrites its file) or changes
// the saved settings (#686, ADR-0027 §5): the harness, homes, isolation and permission mode decide what every later
// wake may do, like the wake policy. An agent's tool shell is no terminal, so there it is refused: an agent doesn't
// install or reconfigure its own background daemon. A start that changes neither asks nothing.
func confirmDaemonStart(opts *options, m service.Manager, spec service.Spec, saved, settings map[string]string, stdin io.Reader, stderr io.Writer) error {
	install, changed := !m.Current(spec), !maps.Equal(saved, settings)
	if !install && !changed {
		return nil
	}
	path, err := daemonEnvPath(opts.sys.env)
	if err != nil {
		return err
	}
	var b strings.Builder
	if install {
		fmt.Fprintf(&b, "Install your agent's daemon as a background %s service (%s) for %s?\n", m.Kind(), m.File(), settings["HUB_SERVER"])
		b.WriteString("It starts at login and wakes your agent's sessions")
	} else {
		fmt.Fprintf(&b, "Change the settings of your agent's background daemon for %s?\n", settings["HUB_SERVER"])
		b.WriteString("It restarts and wakes your agent's sessions")
	}
	fmt.Fprintf(&b, " with these settings (saved in %s):\n", path)
	writeSettingsChange(&b, saved, settings)
	return confirmOwnerAction(opts, stdin, stderr, "hub daemon start", strings.TrimRight(b.String(), "\n"))
}

// writeSettingsChange lists the settings start saves, each changed one with what it was, and the ones it drops.
func writeSettingsChange(b *strings.Builder, saved, settings map[string]string) {
	keys := slices.Collect(maps.Keys(settings))
	for k := range saved {
		if _, ok := settings[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		v, now := settings[k]
		old, was := saved[k]
		switch {
		case !now:
			fmt.Fprintf(b, "  %s: removed (was %s)\n", k, old)
		case was && old != v:
			fmt.Fprintf(b, "  %s=%s (was %s)\n", k, v, old)
		case !was && len(saved) > 0:
			fmt.Fprintf(b, "  %s=%s (new)\n", k, v)
		default:
			fmt.Fprintf(b, "  %s=%s\n", k, v)
		}
	}
}

// applyDaemonService installs the service and makes it run the current settings: starts it when it doesn't run,
// restarts it when its file or the settings changed.
func applyDaemonService(ctx context.Context, m service.Manager, spec service.Spec, settingsChanged bool) (string, error) {
	changed, err := m.Install(ctx, spec)
	if err != nil {
		return "", err
	}
	st, err := m.Status(ctx)
	if err != nil {
		return "", err
	}
	switch {
	case st.State != service.Running:
		return "started", m.Start(ctx)
	case changed || settingsChanged:
		return "restarted", m.Restart(ctx)
	}
	return "unchanged", nil
}

// askHarness asks which harness to run the first time start runs on a terminal without one.
func askHarness(opts *options, f *daemonFlags, stdin io.Reader, stderr io.Writer) error {
	if f.fs.Changed("harness") || opts.sys.env("HUB_DAEMON_HARNESS") != "" || opts.json || !opts.sys.interactive(stdin) {
		return nil
	}
	names := daemon.HarnessNames()
	_, _ = fmt.Fprintf(stderr, "Which harness wakes your agent: %s? [%s] ", strings.Join(names, " or "), f.harness)
	answer, err := readLine(stdin)
	if err != nil {
		return err
	}
	if answer = strings.TrimSpace(answer); answer == "" {
		return nil
	}
	if _, ok := daemon.Recipes[answer]; !ok {
		return &exitError{code: ExitUsage, msg: "unknown harness " + answer, hint: "use one of: " + strings.Join(names, ", ")}
	}
	return f.fs.Set("harness", answer)
}

// checkDaemonStart refuses a start that couldn't run: an unknown or missing harness, a sandbox that isn't there, no
// runner on this machine for the hub, a hand-written service that runs hub daemon too, or a daemon in the foreground.
func checkDaemonStart(ctx context.Context, opts *options, m service.Manager, f *daemonFlags, settings map[string]string, path string) error {
	recipe, ok := daemon.Recipes[f.harness]
	if !ok {
		return &exitError{code: ExitUsage, msg: "unknown harness " + f.harness, hint: "use one of: " + strings.Join(daemon.HarnessNames(), ", ")}
	}
	if f.bin != "" {
		recipe.Bin = f.bin
	}
	if _, err := lookPathIn(recipe.Bin, path); err != nil {
		return &exitError{code: ExitConfig, msg: "can't find " + recipe.Bin + " on this shell's PATH", hint: "install it, or pass its path with --harness-bin: the background daemon runs in your login shell, so put it on the PATH your shell setup (.zshrc, .profile) gives"}
	}
	if f.permissionMode != "" && f.permissionMode != daemon.PermissionAcceptEdits && f.permissionMode != daemon.PermissionBypassPermissions {
		return &exitError{code: ExitUsage, msg: "unknown --claude-permission-mode " + f.permissionMode, hint: "use acceptEdits or bypassPermissions"}
	}
	if _, err := newSandboxConfig(ctx, opts.sys.env, f.isolation, recipe.Harness, f.claudeTokenFile, f.allowDomains); err != nil {
		return err
	}
	server := settings["HUB_SERVER"]
	if _, ok, err := runnerKeyFor(opts.sys.env, server); err != nil {
		return err
	} else if !ok {
		return &exitError{
			code: ExitUnauthenticated, msg: "this machine isn't your agent's runner on " + server + " yet",
			hint: "register it once: hub daemon login (it offers to start the daemon)",
		}
	}
	if err := refuseOtherServices(ctx, m); err != nil {
		return err
	}
	dir, err := configDir(opts.sys.env)
	if err != nil {
		return err
	}
	if h, err := service.Held(service.LockPath(dir, server)); err == nil && h != nil && !h.Service {
		return otherDaemonError(*h, server)
	}
	return nil
}

// otherState is whether a hand-written service's job runs or is only installed.
type otherState string

const (
	otherRunning   otherState = "running"
	otherInstalled otherState = "installed"
)

func stateOfOther(o service.Other) otherState {
	if o.Running {
		return otherRunning
	}
	return otherInstalled
}

// describeOther says what a hand-written service is: running now, or installed and starting at the next login.
func describeOther(o service.Other) string {
	if o.Running {
		return fmt.Sprintf("%s (%s) runs hub daemon now", o.Name, o.File)
	}
	return fmt.Sprintf("%s (%s) is installed (not running): it would start a second daemon at your next login", o.Name, o.File)
}

// refuseOtherServices refuses to start next to a hand-written launchd job or systemd unit that runs hub daemon: two
// daemons for one runner, now or at the next login. It says which of the two it is, and how to remove it.
func refuseOtherServices(ctx context.Context, m service.Manager) error {
	others, _ := m.Others(ctx) // a folder it can't read: nothing found
	if len(others) == 0 {
		return nil
	}
	var b strings.Builder
	header := fmt.Sprintf("another %s service is installed that runs hub daemon:", m.Kind())
	for _, o := range others {
		if o.Running {
			header = fmt.Sprintf("another %s service runs hub daemon:", m.Kind())
		}
		fmt.Fprintf(&b, "  %s:\n", describeOther(o))
		for _, c := range o.Remove {
			b.WriteString("    " + c + "\n")
		}
	}
	return &exitError{
		code: ExitConflict,
		msg:  header + "\n" + strings.TrimRight(b.String(), "\n"),
		hint: "remove it with the commands above (hub daemon start replaces it), then run hub daemon start again",
	}
}

// pathWarnings: hub must be on the PATH, since woken sessions reach the hub through it. The daemon's own PATH is
// the login shell's; this checks the shell that runs the command, which is the best start and status can do.
func pathWarnings(path string) []string {
	var out []string
	if _, err := lookPathIn("hub", path); err != nil {
		out = append(out, "hub isn't on this shell's PATH: your agent's sessions reach the hub through it. Install it (make install, or deploy/install.sh) and run hub daemon start again")
	}
	return out
}

func renderDaemonStart(w io.Writer, res daemonStartResult) error {
	homes := res.Settings[envHomes]
	if homes == "" {
		homes = res.Settings[envDefaultHome]
	}
	if d := res.Settings["HUB_DAEMON_REPOS_DIR"]; d != "" {
		homes = strings.TrimPrefix(homes+", the repos in "+d, ", ")
	}
	_, _ = fmt.Fprintf(w, "Saved the settings in %s: harness %s, home %s, hub %s.\n",
		res.SettingsFile, res.Settings["HUB_DAEMON_HARNESS"], homes, res.Settings["HUB_SERVER"])
	if len(res.FromHubEnv) > 0 {
		_, _ = fmt.Fprintf(w, "Took from hub.env: %s.\n", strings.Join(res.FromHubEnv, ", "))
	}
	var others []string
	for _, k := range slices.Sorted(maps.Keys(res.Settings)) {
		switch k {
		case "HUB_SERVER", "HUB_DAEMON_HARNESS", envHomes, envDefaultHome:
		default:
			others = append(others, k+"="+res.Settings[k])
		}
	}
	if len(others) > 0 {
		_, _ = fmt.Fprintf(w, "Also saved: %s.\n", strings.Join(others, ", "))
	}
	_, _ = fmt.Fprintln(w, "The daemon runs in your login shell: it sees your shell's environment as a new terminal does. Restart it after changing your shell setup (hub daemon restart).")
	switch res.Action {
	case "started":
		_, _ = fmt.Fprintf(w, "Started your agent's daemon in the background (%s: %s). It starts at login, and again if it stops.\n", res.Manager, res.ServiceFile)
	case "restarted":
		_, _ = fmt.Fprintf(w, "Restarted your agent's daemon in the background with these settings (%s: %s).\n", res.Manager, res.ServiceFile)
	default:
		_, _ = fmt.Fprintf(w, "Your agent's daemon already runs in the background with these settings (%s: %s).\n", res.Manager, res.ServiceFile)
	}
	for _, n := range res.Notes {
		_, _ = fmt.Fprintln(w, n)
	}
	_, err := fmt.Fprintf(w, "Log: %s (hub daemon logs -f). Status: hub daemon status. Stop: hub daemon stop.\n", res.LogFile)
	return err
}

// offerDaemonStart ends hub daemon login on a terminal: start the daemon in the background now? Yes is the default.
func offerDaemonStart(ctx context.Context, opts *options, stdin io.Reader, stdout, stderr io.Writer) error {
	if opts.json || !opts.sys.interactive(stdin) || opts.sys.services == nil {
		return nil
	}
	_, _ = io.WriteString(stderr, "\nStart your agent's daemon in the background now? It starts at login, and again if it stops. [Y/n] ")
	answer, err := readLine(stdin)
	if err != nil {
		return err
	}
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "" && a != "y" && a != "yes" {
		_, _ = io.WriteString(stderr, "Not started. Start it any time with: hub daemon start\n")
		return nil
	}
	// Its [Y/n] on this terminal is the owner's confirmation: no second question.
	return startDaemonService(ctx, opts, bindDaemonFlags(pflag.NewFlagSet("start", pflag.ContinueOnError)), true, stdin, stdout, stderr)
}
