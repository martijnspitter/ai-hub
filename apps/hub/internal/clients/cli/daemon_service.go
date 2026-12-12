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
run it again with other flags to change them, and it restarts the daemon. With no home folder named, the daemon
works from the folder you run start in. It records the PATH of this shell: the harness, node, git and hub must be on
it. The first time on a terminal it asks for the harness (or give --harness).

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
	opts := *base
	opts.sys.getenv = withDaemonEnv(base.sys.env, saved)
	getenv := opts.sys.env
	if err := askHarness(&opts, f, stdin, stderr); err != nil {
		return err
	}
	if err := f.fromEnv(getenv); err != nil {
		return err
	}
	cwd, _ := os.Getwd()
	server := serverURL(getenv, opts.server)
	settings, err := f.settings(getenv, server, base.sys.env("PATH"), cwd)
	if err != nil {
		return err
	}
	if err := checkDaemonStart(ctx, &opts, m, f, settings); err != nil {
		return err
	}
	for _, w := range pathWarnings(settings) {
		_, _ = fmt.Fprintln(stderr, "warning: "+w)
	}
	exe, err := opts.sys.services.executable()
	if err != nil {
		return &exitError{code: ExitError, msg: "can't tell which hub binary is running: " + err.Error()}
	}
	env := map[string]string{"PATH": settings["PATH"], service.MarkerEnv: "1"}
	if dir := base.sys.env("HUB_CONFIG_DIR"); dir != "" {
		env["HUB_CONFIG_DIR"] = absPath(dir)
	}
	spec := service.Spec{Executable: exe, Args: []string{"daemon", "run"}, Env: env}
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
		sep, show := "=", func(v string) string { return v }
		if k == "PATH" { // a long list: its size, and whether it changed
			sep, show = ": ", func(v string) string { return "this shell's (" + folders(v) + ")" }
		}
		switch {
		case !now:
			fmt.Fprintf(b, "  %s: removed (was %s)\n", k, show(old))
		case was && old != v && k == "PATH":
			fmt.Fprintf(b, "  %s%s%s (changed)\n", k, sep, show(v))
		case was && old != v:
			fmt.Fprintf(b, "  %s%s%s (was %s)\n", k, sep, show(v), old)
		case !was && len(saved) > 0:
			fmt.Fprintf(b, "  %s%s%s (new)\n", k, sep, show(v))
		default:
			fmt.Fprintf(b, "  %s%s%s\n", k, sep, show(v))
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
func checkDaemonStart(ctx context.Context, opts *options, m service.Manager, f *daemonFlags, settings map[string]string) error {
	recipe, ok := daemon.Recipes[f.harness]
	if !ok {
		return &exitError{code: ExitUsage, msg: "unknown harness " + f.harness, hint: "use one of: " + strings.Join(daemon.HarnessNames(), ", ")}
	}
	if f.bin != "" {
		recipe.Bin = f.bin
	}
	if _, err := lookPathIn(recipe.Bin, settings["PATH"]); err != nil {
		return &exitError{code: ExitConfig, msg: "can't find " + recipe.Bin + " on this shell's PATH", hint: "install it, or pass its path with --harness-bin: the background daemon uses the PATH of the shell that runs hub daemon start"}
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
	if err := refuseOtherServices(m); err != nil {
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

// refuseOtherServices refuses to start next to a hand-written launchd job or systemd unit that runs hub daemon: two
// daemons for one runner. It says how to remove it.
func refuseOtherServices(m service.Manager) error {
	others, _ := m.Others() // a folder it can't read: nothing found
	if len(others) == 0 {
		return nil
	}
	var b strings.Builder
	for _, o := range others {
		fmt.Fprintf(&b, "  %s (%s):\n", o.Name, o.File)
		for _, c := range o.Remove {
			b.WriteString("    " + c + "\n")
		}
	}
	return &exitError{
		code: ExitConflict,
		msg:  fmt.Sprintf("another %s service runs hub daemon:\n%s", m.Kind(), strings.TrimRight(b.String(), "\n")),
		hint: "remove it with the commands above (hub daemon start replaces it), then run hub daemon start again",
	}
}

// pathWarnings: hub must be on the recorded PATH, since woken sessions reach the hub through it.
func pathWarnings(settings map[string]string) []string {
	var out []string
	if _, err := lookPathIn("hub", settings["PATH"]); err != nil {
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
	_, _ = fmt.Fprintf(w, "Saved the settings in %s: harness %s, home %s, hub %s, and this shell's PATH.\n",
		res.SettingsFile, res.Settings["HUB_DAEMON_HARNESS"], homes, res.Settings["HUB_SERVER"])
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
