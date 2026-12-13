package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
)

// daemon.env holds hub daemon's settings (#686): hub daemon start writes it, hub daemon run reads it beneath its flags
// and the environment, so the background service runs with the settings it was started with and nothing is copied
// into a plist or unit by hand. One KEY=value per line, read by hub itself (not a shell file). No secrets: the runner's
// key stays in runners.json (ADR-0030), and an agent token is never saved here.
const daemonEnvName = "daemon.env"

const daemonEnvHeader = `# hub daemon's settings: hub daemon start writes them, hub daemon run reads them (flags and the environment win).
# Change them with: hub daemon start <flags>. No secrets here: the runner's key is in runners.json.
`

func daemonEnvPath(getenv func(string) string) (string, error) {
	dir, err := configDir(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, daemonEnvName), nil
}

// loadDaemonEnv reads daemon.env; a missing file is no settings.
func loadDaemonEnv(getenv func(string) string) (map[string]string, error) {
	path, err := daemonEnvPath(getenv)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path) //nolint:gosec // the config dir's own file
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, &exitError{code: ExitConfig, msg: "can't read " + path + ": " + err.Error()}
	}
	out := map[string]string{}
	for line := range strings.Lines(string(raw)) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && strings.TrimSpace(k) != "" {
			out[strings.TrimSpace(k)] = v
		}
	}
	return out, nil
}

// saveDaemonEnv writes daemon.env (0600), sorted by key.
func saveDaemonEnv(getenv func(string) string, settings map[string]string) (string, error) {
	path, err := daemonEnvPath(getenv)
	if err != nil {
		return "", err
	}
	keys := make([]string, 0, len(settings))
	for k := range settings {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var b strings.Builder
	b.WriteString(daemonEnvHeader)
	for _, k := range keys {
		b.WriteString(k + "=" + settings[k] + "\n")
	}
	return path, writeSecretFile(path, b.String())
}

// withDaemonEnv is getenv with daemon.env beneath it: the environment wins, the saved settings fill in. PATH never
// comes from the file: the service runs in the login shell, which gives it its PATH.
func withDaemonEnv(getenv func(string) string, saved map[string]string) func(string) string {
	return func(name string) string {
		if v := getenv(name); v != "" || name == "PATH" {
			return v
		}
		return saved[name]
	}
}

// The settings hub.env may carry for the daemon (make dev loads it, #710): the daemon's own variables, and the hub's
// HUB_MAX_SUB_AGENTS as the daemon's cap when it sets none. Nothing else is taken: hub.env holds the server's settings,
// and some of them are secrets that never belong in daemon.env.
const envHubMaxSubAgents = "HUB_MAX_SUB_AGENTS"

func daemonSettingNames() []string {
	names := []string{envHomes, envHome}
	for _, s := range daemonSettings {
		names = append(names, s.env)
	}
	return names
}

// hubEnvForDaemon reads the daemon's settings from hub.env in the config dir (KEY=value lines, as make dev loads them: an
// optional `export `, optional quotes around the value); a missing file is none.
func hubEnvForDaemon(getenv func(string) string) (map[string]string, error) {
	dir, err := configDir(getenv)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "hub.env")
	raw, err := os.ReadFile(path) //nolint:gosec // the config dir's own file
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, &exitError{code: ExitConfig, msg: "can't read " + path + ": " + err.Error()}
	}
	names := daemonSettingNames()
	out := map[string]string{}
	for line := range strings.Lines(string(raw)) {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "export "))
		k, v, ok := strings.Cut(line, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		if k == envHubMaxSubAgents {
			k = "HUB_DAEMON_MAX_SUB_AGENTS"
		}
		if v != "" && slices.Contains(names, k) {
			out[k] = v
		}
	}
	return out, nil
}

// withFallbackEnv is getenv with fallback beneath it: the environment and daemon.env win. The hub's own
// HUB_MAX_SUB_AGENTS in the environment stands in for the daemon's cap when that is not set.
func withFallbackEnv(getenv func(string) string, fallback map[string]string) func(string) string {
	return func(name string) string {
		if v := getenv(name); v != "" {
			return v
		}
		if v := fallback[name]; v != "" {
			return v
		}
		if name == "HUB_DAEMON_MAX_SUB_AGENTS" {
			return getenv(envHubMaxSubAgents)
		}
		return ""
	}
}

// loginShellSpec is the service's command (#710): the person's login shell runs hub daemon run, so the harness gets
// the environment a new terminal has (PATH, nvm, provider settings, API keys) without any of it written into the service
// file or daemon.env (ADR-0012). I chose the shell's own `-l -i -c 'exec …'` over reading `$SHELL -lic env` once: exec leaves
// one process (the daemon, with no shell above it), nothing needs parsing (a value with a newline, a function that
// prints), and a restart reads the setup again. shell is $SHELL, /bin/sh when unset.
func loginShellSpec(shell, exe string, env map[string]string) service.Spec {
	if shell == "" || !filepath.IsAbs(shell) {
		shell = "/bin/sh"
	}
	return service.Spec{Executable: shell, Args: []string{"-l", "-i", "-c", "exec " + shellWord(exe) + " daemon run"}, Env: env}
}

// shellWord quotes s as one word for a POSIX shell (and fish).
func shellWord(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
