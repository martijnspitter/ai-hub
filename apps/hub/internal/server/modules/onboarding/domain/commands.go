package domain

import (
	"strings"
)

// Command is a shell command a checklist item tells the person to run. The hub fills in its own URL and version, so
// clients never hard-code them.
type Command struct {
	Key     string // install, login, daemon_login, daemon, profile
	Command string
}

// installScript is where the install script of a release lives (README: Join your team's hub).
const installScript = "https://github.com/martijnspitter/ai-hub/releases/latest/download/install.sh"

// CommandsFor returns the commands of an item for the hub at hubURL. release is the hub's release version (X.Y.Z)
// or "" for a dev or untagged build, which has no release to install: the install command is then left out.
func CommandsFor(item, hubURL, release string) []Command {
	server := ""
	if hubURL != "" {
		server = " --server " + shellQuote(hubURL)
	}
	switch item {
	case ItemHubLogin:
		var out []Command
		if release != "" {
			out = append(out, Command{"install", "curl -fsSL " + installScript + " | sh -s -- --version v" + strings.TrimPrefix(release, "v")})
		}
		return append(out, Command{"login", "hub login" + server})
	case ItemRunner:
		return []Command{
			{"daemon_login", "hub daemon login" + server},
			{"daemon", "hub daemon --harness pi" + server},
		}
	case ItemProfile:
		return []Command{{"profile", `hub agent profile set --description "What my agent is good at"` + server}}
	}
	return []Command{}
}

// shellQuote quotes s for a POSIX shell unless it only holds characters that need none.
func shellQuote(s string) string {
	safe := s != ""
	for _, r := range s {
		letterOrDigit := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		if !letterOrDigit && !strings.ContainsRune("_@%+=:,./-", r) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
