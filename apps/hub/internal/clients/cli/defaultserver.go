package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// The hub `hub login --server <url>` signed in to is remembered as this machine's default hub (#799): later commands
// need no --server and no HUB_SERVER. It is a setting, not a secret: config.json in the config dir, next to
// credentials.json (which holds the tokens, per hub). The order everywhere (serverURL, so the daemon too): --server,
// $HUB_SERVER, this saved hub, then the local default.
const configFileName = "config.json"

type configFile struct {
	// Server is the default hub's base URL.
	Server string `json:"server,omitempty"`
}

func configPath(getenv func(string) string) (string, error) {
	dir, err := configDir(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

// savedServer is the default hub `hub login --server` saved; "" when there is none (or the file can't be read: the
// local default then applies, and the next login writes it again).
func savedServer(getenv func(string) string) string {
	path, err := configPath(getenv)
	if err != nil {
		return ""
	}
	raw, err := os.ReadFile(path) //nolint:gosec // the config dir's own file
	if err != nil {
		return ""
	}
	var f configFile
	if json.Unmarshal(raw, &f) != nil {
		return ""
	}
	return strings.TrimRight(f.Server, "/")
}

// saveServer remembers server as the default hub.
func saveServer(getenv func(string) string, server string) error {
	path, err := configPath(getenv)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(configFile{Server: server}, "", "  ")
	if err != nil {
		return err
	}
	return writeSecretFile(path, string(raw)+"\n")
}
