package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Where `hub login` keeps the person token (ADR-0027 §5): in the OS keychain when there is one, so it isn't a plain
// file next to the agent's work. The keychains are reached through their standard command-line tools, with the
// token on stdin, never in argv.

// tokenStore keeps one person token per hub server.
type tokenStore interface {
	// kind is what credentials.json records, so the token is read back from the same place.
	kind() string
	// get returns the server's token, or "" if there is none.
	get(ctx context.Context, server string) (string, error)
	set(ctx context.Context, server, token string) error
	remove(ctx context.Context, server string) error
}

// Token store kinds, as recorded in credentials.json.
const (
	storeKeychain      = "keychain"       // macOS Keychain
	storeSecretService = "secret-service" // Linux Secret Service (GNOME Keyring, KWallet, …)
	storeFile          = "file"           // credentials.json itself (0600)
)

// keychainService names the hub's entries in the OS keychain; the account (attribute) is the server URL.
const keychainService = "ai-hub"

// commandRunner runs an OS tool with stdin and returns its stdout. Tests fake it so they never touch a real keychain.
type commandRunner func(ctx context.Context, stdin, name string, args ...string) ([]byte, error)

func runCommand(ctx context.Context, stdin, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return out, &toolError{tool: name, code: exit.ExitCode(), stderr: strings.TrimSpace(stderr.String())}
		}
		return out, err
	}
	return out, nil
}

// toolError is a keychain tool that ran and failed.
type toolError struct {
	tool   string
	code   int
	stderr string
}

func (e *toolError) Error() string {
	return fmt.Sprintf("%s failed (exit %d): %s", e.tool, e.code, e.stderr)
}

// keychainStore keeps tokens in the macOS Keychain with the `security` tool.
type keychainStore struct{ run commandRunner }

func (keychainStore) kind() string { return storeKeychain }

// securityNotFound is `security`'s exit code for "The specified item could not be found in the keychain."
const securityNotFound = 44

func (s keychainStore) get(ctx context.Context, server string) (string, error) {
	out, err := s.run(ctx, "", "security", "find-generic-password", "-s", keychainService, "-a", server, "-w")
	var tool *toolError
	if errors.As(err, &tool) && tool.code == securityNotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (s keychainStore) set(ctx context.Context, server, token string) error {
	// `security -i` reads commands from stdin, so the token never shows up in the process list. It splits them on
	// whitespace; we don't rely on its quoting, so only plain values are allowed (tokens and URLs are).
	for _, v := range []string{server, token} {
		if v == "" || strings.ContainsAny(v, "\"'\\ \t\r\n") {
			return fmt.Errorf("can't store the token for %q in the keychain: empty, or contains quotes, backslashes or whitespace", server)
		}
	}
	cmd := fmt.Sprintf("add-generic-password -U -s %s -a %s -w %s\n", keychainService, server, token)
	if _, err := s.run(ctx, cmd, "security", "-i"); err != nil {
		return err
	}
	// In interactive mode a failing command doesn't fail `security` itself: read the token back.
	stored, err := s.get(ctx, server)
	if err != nil {
		return err
	}
	if stored != token {
		return errors.New("the keychain didn't keep the token")
	}
	return nil
}

func (s keychainStore) remove(ctx context.Context, server string) error {
	_, err := s.run(ctx, "", "security", "delete-generic-password", "-s", keychainService, "-a", server)
	var tool *toolError
	if errors.As(err, &tool) && tool.code == securityNotFound {
		return nil
	}
	return err
}

// secretServiceStore keeps tokens in the Linux Secret Service with libsecret's `secret-tool`.
type secretServiceStore struct{ run commandRunner }

func (secretServiceStore) kind() string { return storeSecretService }

func (s secretServiceStore) get(ctx context.Context, server string) (string, error) {
	out, err := s.run(ctx, "", "secret-tool", "lookup", "service", keychainService, "server", server)
	var tool *toolError
	// secret-tool lookup exits 1 with no output when there is no such secret.
	if errors.As(err, &tool) && tool.code == 1 && len(out) == 0 && tool.stderr == "" {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (s secretServiceStore) set(ctx context.Context, server, token string) error {
	_, err := s.run(ctx, token, "secret-tool", "store", "--label", "AI Hub ("+server+")", "service", keychainService, "server", server)
	return err
}

func (s secretServiceStore) remove(ctx context.Context, server string) error {
	_, err := s.run(ctx, "", "secret-tool", "clear", "service", keychainService, "server", server)
	return err
}

// fileStore keeps tokens in credentials.json (0600): the fallback without a keychain, and the only store when
// HUB_CONFIG_DIR is set, so scratch configs (tests, manual runs) never touch the real keychain.
type fileStore struct{ getenv func(string) string }

func (fileStore) kind() string { return storeFile }

func (f fileStore) get(_ context.Context, server string) (string, error) {
	creds, err := loadCredentials(f.getenv)
	if err != nil {
		return "", err
	}
	return creds.Servers[server].Token, nil
}

// set and remove are no-ops: the token is written with the rest of the server's entry in credentials.json.
func (fileStore) set(context.Context, string, string) error { return nil }
func (fileStore) remove(context.Context, string) error      { return nil }

// keychainFor returns the OS keychain on this machine, or nil if there is none: the macOS Keychain, or the Secret
// Service on Linux when `secret-tool` is installed. With HUB_CONFIG_DIR set it is always nil.
func keychainFor(goos string, lookPath func(string) (string, error), run commandRunner, getenv func(string) string) tokenStore {
	if getenv("HUB_CONFIG_DIR") != "" {
		return nil
	}
	switch goos {
	case "darwin":
		if _, err := lookPath("security"); err == nil {
			return keychainStore{run: run}
		}
	case "linux":
		if _, err := lookPath("secret-tool"); err == nil {
			return secretServiceStore{run: run}
		}
	}
	return nil
}

// systemKeychain is the OS keychain of this machine, if any.
func systemKeychain(getenv func(string) string) tokenStore {
	return keychainFor(runtime.GOOS, exec.LookPath, runCommand, getenv)
}

// storeOfKind returns the store a credentials.json entry says its token is in.
func storeOfKind(kind string, sys system) tokenStore {
	switch kind {
	case storeKeychain:
		return keychainStore{run: sys.run}
	case storeSecretService:
		return secretServiceStore{run: sys.run}
	default:
		return fileStore{getenv: sys.env}
	}
}
