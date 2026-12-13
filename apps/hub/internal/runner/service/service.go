// Package service runs hub daemon as a per-user background service (#686): a launchd agent on macOS, a systemd
// user unit on Linux. It writes the service file and drives launchctl or systemctl through an injected Exec (an
// argv, never a shell string), so tests record the commands and never touch the real service manager.
//
// The service file holds only what the service manager needs: the command (the person's login shell running
// `exec hub daemon run`, #710: the daemon gets the shell's environment at run time, none of it written here),
// HUB_CONFIG_DIR when it is set, and the log file. The daemon's settings live in daemon.env in
// the config dir, which `hub daemon run` reads; nothing secret is in either.
package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Label is the service's name: the launchd label, and the systemd unit without .service.
const Label = "ai-hub.daemon"

// MarkerEnv is set in the service's environment, so `hub daemon run` knows the service manager runs it.
const MarkerEnv = "HUB_DAEMON_SERVICE"

// ErrUnsupported: this OS has no service manager hub daemon knows (Windows, the BSDs).
var ErrUnsupported = errors.New("running hub daemon in the background is supported on macOS (launchd) and Linux (systemd)")

// Exec runs a command and returns its combined output.
type Exec func(ctx context.Context, name string, args ...string) ([]byte, error)

// Spec is what the service runs.
type Spec struct {
	Executable string            // the hub binary
	Args       []string          // daemon run
	Env        map[string]string // HUB_CONFIG_DIR, MarkerEnv: nothing secret
}

// State is where the service is.
type State string

const (
	NotInstalled State = "not installed"
	Stopped      State = "stopped"
	Running      State = "running"
)

// Status is the service's state and, while it runs, its process.
type Status struct {
	State State
	PID   int
}

// Other is a service file that isn't ours but runs hub daemon too (a hand-written launchd agent, say).
type Other struct {
	Name string // its launchd label or systemd unit
	File string // its service file
	// Running: the service manager has its job loaded (launchd) or active (systemd). False: the file is only
	// installed, and would start a second daemon at the next login.
	Running bool
	Remove  []string // the commands that stop (when it runs) and remove it, to show
}

// Manager installs and drives the service.
type Manager interface {
	Kind() string    // launchd or systemd
	File() string    // the service file
	LogFile() string // where the daemon's output goes
	// Install writes the service file. When it changed and the service manager has the old one loaded, it unloads it
	// (launchd, which stops it) or reloads its definitions (systemd); the caller then starts or restarts it.
	Install(ctx context.Context, s Spec) (changed bool, err error)
	// Current reports whether the service file is the one Install would write for s: installing it changes nothing.
	Current(s Spec) bool
	Start(ctx context.Context) error     // start it, loading it first when needed
	Restart(ctx context.Context) error   // restart it, or start a stopped one
	Stop(ctx context.Context) error      // stop it; it stays installed and starts again at login
	Uninstall(ctx context.Context) error // stop it and remove the service file
	Status(ctx context.Context) (Status, error)
	Others(ctx context.Context) ([]Other, error) // other services that run hub daemon
	Notes(ctx context.Context) []string          // what the person should know after a start (e.g. systemd's lingering)
}

// Env is where a Manager works.
type Env struct {
	GOOS          string
	Home          string
	UID           int
	User          string
	XDGConfigHome string // systemd units: $XDG_CONFIG_HOME/systemd/user (default ~/.config)
	XDGStateHome  string // the log on Linux: $XDG_STATE_HOME/ai-hub (default ~/.local/state)
	Exec          Exec
	Pause         time.Duration // between retries of a launchctl bootstrap that raced its bootout; zero: 500ms
}

// New is the service manager for this OS.
func New(e Env) (Manager, error) {
	if e.Home == "" {
		return nil, errors.New("no home folder: can't place the service file")
	}
	if e.Pause == 0 {
		e.Pause = 500 * time.Millisecond
	}
	switch e.GOOS {
	case "darwin":
		return &launchd{env: e}, nil
	case "linux":
		return &systemd{env: e}, nil
	}
	return nil, ErrUnsupported
}

// writeIfChanged writes content to path (its folder made), and says whether it changed.
func writeIfChanged(path, content string) (bool, error) {
	if holds(path, content) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return false, err
	}
	return true, os.Rename(tmp, path)
}

// holds reports whether the file at path holds content.
func holds(path, content string) bool {
	old, err := os.ReadFile(path)
	return err == nil && string(old) == content
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// runsHubDaemon: a command line runs `hub daemon` (an argv's words, or a shell string).
var runsHubDaemon = regexp.MustCompile(`(^|[\s/"'])hub\s+daemon(\s|$|["'])`)

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// checkNoNewline refuses a value that would break the service file's lines.
func checkNoNewline(values ...string) error {
	for _, v := range values {
		if strings.ContainsAny(v, "\n\r\x00") {
			return fmt.Errorf("can't write %q into a service file: it has a line break", v)
		}
	}
	return nil
}
