package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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
// comes from the file: a service gets the recorded PATH from its service file.
func withDaemonEnv(getenv func(string) string, saved map[string]string) func(string) string {
	return func(name string) string {
		if v := getenv(name); v != "" || name == "PATH" {
			return v
		}
		return saved[name]
	}
}
