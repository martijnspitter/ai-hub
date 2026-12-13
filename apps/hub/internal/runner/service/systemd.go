package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// systemd is a systemd user unit (Linux): $XDG_CONFIG_HOME/systemd/user/<Label>.service, enabled for default.target so
// it starts at login; systemd restarts a daemon that failed (after 30 seconds), and its output is appended to
// $XDG_STATE_HOME/ai-hub/daemon.log.
type systemd struct{ env Env }

func (s *systemd) unit() string { return strings.ReplaceAll(Label, ".", "-") + ".service" }
func (s *systemd) Kind() string { return "systemd" }

func (s *systemd) File() string {
	base := s.env.XDGConfigHome
	if base == "" {
		base = filepath.Join(s.env.Home, ".config")
	}
	return filepath.Join(base, "systemd", "user", s.unit())
}

func (s *systemd) LogFile() string {
	base := s.env.XDGStateHome
	if base == "" {
		base = filepath.Join(s.env.Home, ".local", "state")
	}
	return filepath.Join(base, "ai-hub", "daemon.log")
}

func (s *systemd) systemctl(ctx context.Context, args ...string) ([]byte, error) {
	args = append([]string{"--user"}, args...)
	out, err := s.env.Exec(ctx, "systemctl", args...)
	if err != nil {
		return out, fmt.Errorf("systemctl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func (s *systemd) Install(ctx context.Context, spec Spec) (bool, error) {
	unit, err := s.unitFile(spec)
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(s.LogFile()), 0o700); err != nil {
		return false, err
	}
	changed, err := writeIfChanged(s.File(), unit)
	if err != nil || !changed {
		return changed, err
	}
	_, err = s.systemctl(ctx, "daemon-reload")
	return true, err
}

func (s *systemd) Current(spec Spec) bool {
	unit, err := s.unitFile(spec)
	return err == nil && holds(s.File(), unit)
}

func (s *systemd) Start(ctx context.Context) error {
	_, err := s.systemctl(ctx, "enable", "--now", s.unit())
	return err
}

func (s *systemd) Restart(ctx context.Context) error {
	if _, err := s.systemctl(ctx, "enable", s.unit()); err != nil {
		return err
	}
	_, err := s.systemctl(ctx, "restart", s.unit())
	return err
}

func (s *systemd) Stop(ctx context.Context) error {
	if !fileExists(s.File()) {
		return nil
	}
	_, err := s.systemctl(ctx, "stop", s.unit()) // still enabled: it starts again at login
	return err
}

func (s *systemd) Uninstall(ctx context.Context) error {
	if !fileExists(s.File()) {
		return nil
	}
	if _, err := s.systemctl(ctx, "disable", "--now", s.unit()); err != nil {
		return err
	}
	if err := os.Remove(s.File()); err != nil && !os.IsNotExist(err) {
		return err
	}
	_, err := s.systemctl(ctx, "daemon-reload")
	return err
}

func (s *systemd) Status(ctx context.Context) (Status, error) {
	if !fileExists(s.File()) {
		return Status{State: NotInstalled}, nil
	}
	out, err := s.systemctl(ctx, "show", s.unit(), "--property=ActiveState,MainPID")
	if err != nil {
		return Status{}, err
	}
	st := Status{State: Stopped}
	for line := range strings.Lines(string(out)) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "ActiveState":
			if value == "active" || value == "activating" || value == "reloading" {
				st.State = Running
			}
		case "MainPID":
			st.PID, _ = strconv.Atoi(value)
		}
	}
	if st.State != Running {
		st.PID = 0
	}
	return st, nil
}

// Notes says when the service stops at logout: without lingering, systemd stops a person's user units when their
// last session ends, and starts them only at their next login.
func (s *systemd) Notes(ctx context.Context) []string {
	if s.env.User == "" {
		return nil
	}
	out, err := s.env.Exec(ctx, "loginctl", "show-user", s.env.User, "--property=Linger")
	if err != nil || strings.TrimSpace(string(out)) != "Linger=no" {
		return nil
	}
	return []string{"It runs while you're logged in. To keep it running after you log out, and start it at boot: loginctl enable-linger " + s.env.User}
}

// Others are the user units other than ours whose ExecStart runs hub daemon.
func (s *systemd) Others(ctx context.Context) ([]Other, error) {
	dir := filepath.Dir(s.File())
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var others []Other
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".service" || e.Name() == s.unit() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(raw)) {
			cmd, ok := strings.CutPrefix(strings.TrimSpace(line), "ExecStart=")
			if ok && runsHubDaemon.MatchString(cmd) {
				o := Other{Name: e.Name(), File: path, Remove: []string{"rm " + shellQuote(path), "systemctl --user daemon-reload"}}
				// is-active exits 0 only for an active unit.
				if _, err := s.env.Exec(ctx, "systemctl", "--user", "is-active", "--quiet", e.Name()); err == nil {
					o.Running = true
					o.Remove = append([]string{"systemctl --user disable --now " + e.Name()}, o.Remove...)
				}
				others = append(others, o)
				break
			}
		}
	}
	return others, nil
}

func (s *systemd) unitFile(spec Spec) (string, error) {
	if err := checkNoNewline(append([]string{spec.Executable, s.LogFile()}, spec.Args...)...); err != nil {
		return "", err
	}
	words := make([]string, 0, len(spec.Args)+1)
	for _, a := range append([]string{spec.Executable}, spec.Args...) {
		words = append(words, systemdQuote(strings.ReplaceAll(a, "$", "$$")))
	}
	var b strings.Builder
	b.WriteString(`# Written by hub daemon start (AI Hub). Don't edit: run hub daemon start again with other flags.
[Unit]
Description=AI Hub: your agent's daemon (hub daemon run)

[Service]
Type=simple
ExecStart=` + strings.Join(words, " ") + "\n")
	for _, k := range sortedKeys(spec.Env) {
		if err := checkNoNewline(k, spec.Env[k]); err != nil {
			return "", err
		}
		b.WriteString("Environment=" + systemdQuote(k+"="+spec.Env[k]) + "\n")
	}
	b.WriteString(`Restart=on-failure
RestartSec=30
StandardOutput=append:` + strings.ReplaceAll(s.LogFile(), "%", "%%") + `
StandardError=append:` + strings.ReplaceAll(s.LogFile(), "%", "%%") + `

[Install]
WantedBy=default.target
`)
	return b.String(), nil
}

// systemdQuote is a double-quoted word for a unit file: backslashes and quotes escaped, % doubled (a specifier).
func systemdQuote(v string) string {
	v = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%").Replace(v)
	return `"` + v + `"`
}
