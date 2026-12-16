package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newDaemonServiceCmds(opts *options, stdin io.Reader, stdout, stderr io.Writer) []*cobra.Command {
	return []*cobra.Command{
		newDaemonStatusCmd(opts, stdout), newDaemonLogsCmd(opts, stdout),
		daemonControlCmd(opts, stdin, stdout, stderr, "stop", "Stop the background daemon: it stays installed and starts again at login"),
		daemonControlCmd(opts, stdin, stdout, stderr, "restart", "Restart the background daemon"),
		daemonControlCmd(opts, stdin, stdout, stderr, "uninstall", "Stop the background daemon and remove its service (the settings stay in daemon.env). Owner-only: it asks on a terminal"),
	}
}

// daemonControlCmd is stop, restart or uninstall of the background daemon. Uninstall is the owner's, like start
// (#686): it asks on a terminal and is refused elsewhere. Stop and restart change nothing the daemon may do.
func daemonControlCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer, verb, short string) *cobra.Command {
	return &cobra.Command{
		Use: verb, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			m, err := daemonManager(opts)
			if err != nil {
				return err
			}
			st, err := m.Status(ctx)
			if err != nil {
				return &exitError{code: ExitError, msg: err.Error()}
			}
			if verb == "uninstall" && st.State != service.NotInstalled {
				if err := confirmOwnerAction(opts, stdin, stderr, "hub daemon uninstall",
					"Stop your agent's background daemon and remove its service ("+m.File()+")? Its settings stay in daemon.env."); err != nil {
					return err
				}
			}
			text, err := controlDaemon(ctx, m, st, verb)
			if err != nil {
				return err
			}
			if st, err = m.Status(ctx); err != nil {
				return &exitError{code: ExitError, msg: err.Error()}
			}
			if opts.json {
				return encode(stdout, map[string]any{"state": st.State, "pid": st.PID})
			}
			_, err = fmt.Fprintln(stdout, text)
			return err
		},
	}
}

func controlDaemon(ctx context.Context, m service.Manager, st service.Status, verb string) (string, error) {
	if st.State == service.NotInstalled {
		if verb == "restart" {
			return "", &exitError{code: ExitNotFound, msg: "your agent's daemon isn't installed in the background", hint: "start it with: hub daemon start"}
		}
		return "Your agent's daemon isn't installed in the background: nothing to " + verb + ".", nil
	}
	var err error
	text := ""
	switch verb {
	case "stop":
		err, text = m.Stop(ctx), "Stopped your agent's daemon. It starts again at login; hub daemon start starts it now."
	case "restart":
		err, text = m.Restart(ctx), "Restarted your agent's daemon in the background."
	default:
		err, text = m.Uninstall(ctx), "Stopped your agent's daemon and removed its service ("+m.File()+"). Its settings stay; hub daemon start installs it again."
	}
	if err != nil {
		return "", &exitError{code: ExitError, msg: "couldn't " + verb + " the background daemon: " + err.Error()}
	}
	return text, nil
}

type daemonStatusResult struct {
	Manager       string               `json:"manager,omitempty"`
	State         string               `json:"state"` // running, stopped, not installed, unavailable (no service manager here)
	PID           int                  `json:"pid,omitempty"`
	ServiceFile   string               `json:"service_file,omitempty"`
	LogFile       string               `json:"log_file,omitempty"`
	SettingsFile  string               `json:"settings_file"`
	Settings      map[string]string    `json:"settings"`
	ForegroundPID int                  `json:"foreground_pid,omitempty"` // a hub daemon run holding the runner
	Runner        *daemonRunnerStatus  `json:"runner,omitempty"`
	OtherServices []daemonOtherService `json:"other_services,omitempty"` // hand-written services that run hub daemon too
	Warnings      []string             `json:"warnings,omitempty"`
	Log           []string             `json:"log,omitempty"`
	LastFailed    string               `json:"last_failed_turn,omitempty"` // the log line of the last failed turn
}

// daemonOtherService is a hand-written launchd job or systemd unit that runs hub daemon: running, or only installed.
type daemonOtherService struct {
	Name   string     `json:"name"`
	File   string     `json:"file"`
	State  otherState `json:"state"` // running, installed
	Remove []string   `json:"remove"`
}

type daemonRunnerStatus struct {
	ID       string `json:"id"`
	Server   string `json:"server"`
	Presence string `json:"presence,omitempty"` // as the hub sees it; empty when it couldn't be asked
	Error    string `json:"error,omitempty"`
}

func newDaemonStatusCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "The background daemon: running or not, its pid, the runner on the hub, the settings, the last lines of the log",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := daemonStatus(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, res)
			}
			return renderDaemonStatus(stdout, res)
		},
	}
}

func daemonStatus(ctx context.Context, base *options) (daemonStatusResult, error) {
	opts, err := daemonOptions(base)
	if err != nil {
		return daemonStatusResult{}, err
	}
	res := daemonStatusResult{State: "unavailable"}
	if res.Settings, err = loadDaemonEnv(base.sys.env); err != nil {
		return res, err
	}
	if res.SettingsFile, err = daemonEnvPath(base.sys.env); err != nil {
		return res, err
	}
	if m, err := daemonManager(base); err != nil {
		res.Warnings = append(res.Warnings, err.Error())
	} else {
		res.Manager, res.ServiceFile, res.LogFile = m.Kind(), m.File(), m.LogFile()
		st, err := m.Status(ctx)
		if err != nil {
			res.Warnings = append(res.Warnings, err.Error())
		}
		res.State, res.PID = string(st.State), st.PID
		res.Log = lastLines(res.LogFile, 10)
		res.LastFailed = lastFailedTurn(lastLines(res.LogFile, 2000))
		others, _ := m.Others(ctx)
		for _, o := range others {
			res.OtherServices = append(res.OtherServices, daemonOtherService{Name: o.Name, File: o.File, State: stateOfOther(o), Remove: o.Remove})
			res.Warnings = append(res.Warnings, describeOther(o)+". Remove it: "+strings.Join(o.Remove, "; "))
		}
	}
	server := serverURL(opts.sys.env, opts.server)
	res.ForegroundPID = foregroundDaemonPID(opts, server)
	res.Runner = runnerStatus(ctx, opts, server)
	if len(res.Settings) > 0 {
		res.Warnings = append(res.Warnings, settingsWarnings(res.Settings, base.sys.env("PATH"))...)
	}
	return res, nil
}

// foregroundDaemonPID is the pid of a hub daemon run holding this machine's runner for server outside the service; 0 for none.
func foregroundDaemonPID(opts *options, server string) int {
	dir, err := configDir(opts.sys.env)
	if err != nil {
		return 0
	}
	if h, _ := service.Held(service.LockPath(dir, server)); h != nil && !h.Service {
		return h.PID
	}
	return 0
}

// runnerStatus is this machine's runner for server and its presence on the hub; nil when the machine has none.
func runnerStatus(ctx context.Context, opts *options, server string) *daemonRunnerStatus {
	key, ok, err := runnerKeyFor(opts.sys.env, server)
	if err != nil || !ok {
		return nil
	}
	r := &daemonRunnerStatus{ID: key.RunnerID, Server: server}
	s, err := newSession(opts)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	resp, err := s.api.ListRunnersWithResponse(ctx, &client.ListRunnersParams{Limit: intp(200)})
	if err = checkBody(s.server, resp, err); err != nil {
		r.Error = err.Error()
		return r
	}
	for _, rr := range resp.JSON200.Data {
		if rr.Id == key.RunnerID {
			r.Presence = string(rr.Presence)
			return r
		}
	}
	r.Error = "the hub doesn't list it (revoked?): register this machine again with hub daemon login"
	return r
}

// settingsWarnings: the harness (and hub) must be on this shell's PATH, as a sign they are on the login shell's.
func settingsWarnings(settings map[string]string, path string) []string {
	bin := settings["HUB_DAEMON_HARNESS_BIN"]
	if bin == "" {
		if r, ok := daemon.Recipes[settings["HUB_DAEMON_HARNESS"]]; ok {
			bin = r.Bin
		}
	}
	var out []string
	if _, err := lookPathIn(bin, path); bin != "" && err != nil {
		out = append(out, bin+" isn't on this shell's PATH: the daemon runs in your login shell, so check that your shell setup puts it on the PATH, then hub daemon restart")
	}
	return append(out, pathWarnings(path)...)
}

func renderDaemonStatus(w io.Writer, res daemonStatusResult) error {
	line := "Background daemon: " + res.State
	if res.PID > 0 {
		line += fmt.Sprintf(" (pid %d)", res.PID)
	}
	if res.Manager != "" {
		line += " · " + res.Manager + ": " + res.ServiceFile
	}
	_, _ = fmt.Fprintln(w, line)
	if res.LogFile != "" {
		_, _ = fmt.Fprintf(w, "  log: %s (hub daemon logs -f)\n", res.LogFile)
	}
	if res.ForegroundPID > 0 {
		_, _ = fmt.Fprintf(w, "A hub daemon runs in the foreground for this hub (pid %d).\n", res.ForegroundPID)
	}
	if r := res.Runner; r != nil {
		presence := r.Presence
		if presence == "" {
			presence = "unknown (" + r.Error + ")"
		}
		_, _ = fmt.Fprintf(w, "Runner %s on %s: %s (hub runners)\n", r.ID, r.Server, presence)
	}
	renderDaemonSettings(w, res.SettingsFile, res.Settings)
	for _, warning := range res.Warnings {
		_, _ = fmt.Fprintln(w, "warning: "+warning)
	}
	if res.LastFailed != "" {
		_, _ = fmt.Fprintln(w, "Last failed turn: "+res.LastFailed)
	}
	if len(res.Log) > 0 {
		_, _ = fmt.Fprintln(w, "Last lines of the log:")
		for _, l := range res.Log {
			_, _ = fmt.Fprintln(w, "  "+l)
		}
	}
	return nil
}

func renderDaemonSettings(w io.Writer, file string, settings map[string]string) {
	if len(settings) == 0 {
		_, _ = fmt.Fprintf(w, "No saved settings (%s): hub daemon start saves them.\n", file)
		return
	}
	_, _ = fmt.Fprintf(w, "Settings (%s):\n", file)
	keys := make([]string, 0, len(settings))
	for k := range settings {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if k == "PATH" {
			continue // saved by an older start; the login shell gives the PATH now
		}
		_, _ = fmt.Fprintf(w, "  %s=%s\n", k, settings[k])
	}
}

func newDaemonLogsCmd(opts *options, stdout io.Writer) *cobra.Command {
	var follow bool
	var lines int
	cmd := &cobra.Command{
		Use:   "logs [-f] [-n lines]",
		Short: "Show the background daemon's log; -f follows it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := daemonManager(opts)
			if err != nil {
				return err
			}
			path := m.LogFile()
			if _, err := os.Stat(path); err != nil {
				return &exitError{code: ExitNotFound, msg: "no log at " + path + " yet", hint: "start the daemon in the background: hub daemon start"}
			}
			for _, l := range lastLines(path, lines) {
				if _, err := fmt.Fprintln(stdout, l); err != nil {
					return err
				}
			}
			if !follow {
				return nil
			}
			return followLog(cmd.Context(), path, stdout, 500*time.Millisecond)
		},
	}
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "keep printing what the daemon logs, until Ctrl-C")
	cmd.Flags().IntVarP(&lines, "lines", "n", 50, "how many of the last lines to show first")
	return cmd
}

// lastFailedTurn is the last log line (of lines, oldest first) that says a turn failed, or "": what the daemon logs at
// WARN for a failed turn, with the harness's message when it gave one (#710).
func lastFailedTurn(lines []string) string {
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "msg=\"turn failed") || strings.Contains(lines[i], "msg=\"giving up on the item") {
			return lines[i]
		}
	}
	return ""
}

// lastLines are the last n lines of the file (from at most its last 256 KiB); none when it can't be read.
func lastLines(path string, n int) []string {
	f, err := os.Open(path) //nolint:gosec // the daemon's own log
	if err != nil || n <= 0 {
		return nil
	}
	defer func() { _ = f.Close() }()
	const window = 256 << 10
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	start := max(info.Size()-window, 0)
	buf := make([]byte, info.Size()-start)
	if _, err := f.ReadAt(buf, start); err != nil && err != io.EOF {
		return nil
	}
	all := strings.Split(strings.TrimRight(string(buf), "\n"), "\n")
	if start > 0 && len(all) > 0 {
		all = all[1:] // a cut line
	}
	if len(all) == 1 && all[0] == "" {
		return nil
	}
	return all[max(len(all)-n, 0):]
}

// followLog prints what is appended to the file until ctx ends; it starts over when the file is truncated.
func followLog(ctx context.Context, path string, w io.Writer, every time.Duration) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	offset := info.Size()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.Size() < offset {
			offset = 0
		}
		if info.Size() == offset {
			continue
		}
		f, err := os.Open(path) //nolint:gosec // the daemon's own log
		if err != nil {
			continue
		}
		n, _ := io.Copy(w, io.NewSectionReader(f, offset, info.Size()-offset))
		_ = f.Close()
		offset += n
	}
}
