package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// credential is what `hub login` remembers per hub server. The person token itself is in Store (the OS keychain when
// there is one, ADR-0027); Token holds it only when Store is the file.
type credential struct {
	Token   string    `json:"token,omitempty"`
	Store   string    `json:"store,omitempty"` // storeKeychain, storeSecretService or storeFile (empty: file)
	Handle  string    `json:"handle"`
	Email   string    `json:"email"`
	SavedAt time.Time `json:"saved_at"`
}

type credentialFile struct {
	Servers map[string]credential `json:"servers"`
}

// configDir is $HUB_CONFIG_DIR, or <user config dir>/ai-hub.
func configDir(getenv func(string) string) (string, error) {
	if d := getenv("HUB_CONFIG_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ai-hub"), nil
}

func credentialsPath(getenv func(string) string) (string, error) {
	dir, err := configDir(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "credentials.json"), nil
}

func loadCredentials(getenv func(string) string) (credentialFile, error) {
	f := credentialFile{Servers: map[string]credential{}}
	path, err := credentialsPath(getenv)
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
func saveCredentials(getenv func(string) string, f credentialFile) error {
	path, err := credentialsPath(getenv)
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

// saveLogin remembers a sign-in to server: the token goes into the OS keychain if there is one, else (with a
// warning) into credentials.json.
func saveLogin(ctx context.Context, sys system, server, token string, entry credential, warn io.Writer) error {
	creds, err := loadCredentials(sys.env)
	if err != nil {
		return err
	}
	if old, ok := creds.Servers[server]; ok && old.Store != "" && old.Store != storeFile {
		_ = storeOfKind(old.Store, sys).remove(ctx, server)
	}
	entry.Store, entry.Token = storeFile, token
	if sys.keychain != nil {
		err := sys.keychain.set(ctx, server, token)
		if err == nil {
			entry.Store, entry.Token = sys.keychain.kind(), ""
		} else {
			_, _ = fmt.Fprintf(warn, "warning: couldn't store the token in the OS keychain (%v)\n", err)
		}
	}
	if entry.Store == storeFile && sys.env("HUB_CONFIG_DIR") == "" {
		path, _ := credentialsPath(sys.env)
		_, _ = fmt.Fprintf(warn, "warning: storing your token in %s (readable only by you); "+
			"without an OS keychain, agents running as you can read it there\n", path)
	}
	creds.Servers[server] = entry
	return saveCredentials(sys.env, creds)
}

// forgetLogin removes server's sign-in from credentials.json and the keychain.
func forgetLogin(ctx context.Context, sys system, server string) error {
	creds, err := loadCredentials(sys.env)
	if err != nil {
		return err
	}
	if old, ok := creds.Servers[server]; ok {
		if err := storeOfKind(old.Store, sys).remove(ctx, server); err != nil {
			return fmt.Errorf("remove the token from the keychain: %w", err)
		}
	}
	delete(creds.Servers, server)
	return saveCredentials(sys.env, creds)
}

// loginToken returns the person token `hub login` stored for server, or "".
func loginToken(ctx context.Context, sys system, server string) (string, error) {
	creds, err := loadCredentials(sys.env)
	if err != nil {
		return "", err
	}
	entry, ok := creds.Servers[server]
	if !ok {
		return "", nil
	}
	if entry.Store == "" || entry.Store == storeFile {
		return entry.Token, nil
	}
	token, err := storeOfKind(entry.Store, sys).get(ctx, server)
	if err != nil {
		return "", &exitError{
			code: ExitUnauthenticated, msg: "can't read your token from the OS keychain: " + err.Error(),
			hint: "unlock your keychain, or sign in again with `hub login`",
		}
	}
	return token, nil
}

// tokenFromFile reads the token in HUB_TOKEN_FILE (e.g. an agent token minted with `hub agent token --out`).
func tokenFromFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", &exitError{code: ExitConfig, msg: "can't read HUB_TOKEN_FILE: " + err.Error(), hint: "point HUB_TOKEN_FILE at a file holding one token"}
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", &exitError{code: ExitConfig, msg: "HUB_TOKEN_FILE " + path + " is empty", hint: "mint an agent token into it: hub agent token --out " + path}
	}
	return token, nil
}
