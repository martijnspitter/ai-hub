package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// credential is what `hub login` stores per hub server.
type credential struct {
	Token   string    `json:"token"`
	Handle  string    `json:"handle"`
	Email   string    `json:"email"`
	SavedAt time.Time `json:"saved_at"`
}

type credentialFile struct {
	Servers map[string]credential `json:"servers"`
}

// configDir is $HUB_CONFIG_DIR, or <user config dir>/ai-hub.
func configDir() (string, error) {
	if d := os.Getenv("HUB_CONFIG_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ai-hub"), nil
}

func credentialsPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "credentials.json"), nil
}

func loadCredentials() (credentialFile, error) {
	f := credentialFile{Servers: map[string]credential{}}
	path, err := credentialsPath()
	if err != nil {
		return f, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return f, fmt.Errorf("read %s: %w", path, err)
	}
	if f.Servers == nil {
		f.Servers = map[string]credential{}
	}
	return f, nil
}

// saveCredentials writes the file readable by the current user only.
func saveCredentials(f credentialFile) error {
	path, err := credentialsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
