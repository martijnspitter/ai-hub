package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeSecurity emulates the macOS `security` tool in memory, so the keychain store is tested without a keychain.
type fakeSecurity struct {
	items map[string]string // account → password, for service ai-hub
	calls [][]string
	stdin []string
}

func (f *fakeSecurity) run(_ context.Context, stdin, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string{name}, args...))
	f.stdin = append(f.stdin, stdin)
	if name != "security" {
		return nil, errors.New("unexpected tool " + name)
	}
	notFound := &toolError{tool: name, code: securityNotFound, stderr: "The specified item could not be found in the keychain."}
	switch {
	case slices.Equal(args, []string{"-i"}):
		fields := strings.Fields(stdin)
		if len(fields) != 8 || fields[0] != "add-generic-password" || fields[1] != "-U" || fields[3] != keychainService {
			return nil, errors.New("unexpected interactive command " + stdin)
		}
		f.items[fields[5]] = fields[7]
		return nil, nil
	case args[0] == "find-generic-password":
		if v, ok := f.items[args[4]]; ok {
			return []byte(v + "\n"), nil
		}
		return nil, notFound
	case args[0] == "delete-generic-password":
		if _, ok := f.items[args[4]]; !ok {
			return nil, notFound
		}
		delete(f.items, args[4])
		return nil, nil
	}
	return nil, errors.New("unexpected command")
}

func TestKeychainStoreKeepsTheTokenOutOfArgvAndTheFile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	security := &fakeSecurity{items: map[string]string{}}
	sys := system{getenv: getenvFor(t), keychain: keychainStore{run: security.run}, run: security.run}
	const server, token = "http://127.0.0.1:8091", "hubt_fake-token-for-tests"

	var warn bytes.Buffer
	if err := saveLogin(ctx, sys, server, token, credential{Handle: "anna"}, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("save: %v %q", err, warn.String())
	}
	for _, call := range security.calls {
		if slices.Contains(call, token) {
			t.Fatalf("the token must never be in argv: %v", call)
		}
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "credentials.json"))
	if strings.Contains(string(raw), token) || !strings.Contains(string(raw), `"store": "keychain"`) {
		t.Fatalf("credentials.json: %s", raw)
	}
	if got, err := loginToken(ctx, sys, server); err != nil || got != token {
		t.Fatalf("load: %q %v", got, err)
	}
	if err := forgetLogin(ctx, sys, server); err != nil || len(security.items) != 0 {
		t.Fatalf("forget: %v %v", err, security.items)
	}
	if got, err := loginToken(ctx, sys, server); err != nil || got != "" {
		t.Fatalf("after forget: %q %v", got, err)
	}
	if err := (keychainStore{run: security.run}).remove(ctx, server); err != nil {
		t.Fatalf("removing a missing item: %v", err)
	}
	if err := (keychainStore{run: security.run}).set(ctx, server, "hubt_with space"); err == nil {
		t.Fatal("values the interactive command can't carry must be refused")
	}
}

func TestWithoutAKeychainTheTokenGoesToTheFileWithAWarning(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	failing := keychainStore{run: func(context.Context, string, string, ...string) ([]byte, error) {
		return nil, &toolError{tool: "security", code: 51, stderr: "User interaction is not allowed."}
	}}
	var warn bytes.Buffer
	sys := system{getenv: getenvFor(t), keychain: failing, run: failing.run}
	if err := saveLogin(ctx, sys, "http://hub.test", "hubt_fake-token-for-tests", credential{}, &warn); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), "couldn't store the token in the OS keychain") {
		t.Fatalf("warning: %q", warn.String())
	}
	info, err := os.Stat(filepath.Join(dir, "credentials.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("credentials.json: %v %v", err, info)
	}
	if got, _ := loginToken(ctx, sys, "http://hub.test"); got != "hubt_fake-token-for-tests" {
		t.Fatalf("file token: %q", got)
	}
}

func TestSecretServiceStorePassesTheTokenOnStdin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	var calls [][]string
	var stdins []string
	store := secretServiceStore{run: func(_ context.Context, stdin, name string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{name}, args...))
		stdins = append(stdins, stdin)
		if args[0] == "lookup" {
			return nil, &toolError{tool: name, code: 1}
		}
		return nil, nil
	}}
	if err := store.set(ctx, "http://hub.test", "hubt_fake-token-for-tests"); err != nil {
		t.Fatal(err)
	}
	if stdins[0] != "hubt_fake-token-for-tests" || slices.Contains(calls[0], "hubt_fake-token-for-tests") ||
		!slices.Equal(calls[0][len(calls[0])-4:], []string{"service", keychainService, "server", "http://hub.test"}) {
		t.Fatalf("store: %v %q", calls[0], stdins[0])
	}
	if got, err := store.get(ctx, "http://hub.test"); err != nil || got != "" {
		t.Fatalf("lookup of a missing secret: %q %v", got, err)
	}
}

func TestKeychainIsChosenByOSAndNeverWithHubConfigDir(t *testing.T) {
	t.Parallel()
	found := func(string) (string, error) { return "/usr/bin/tool", nil }
	missing := func(string) (string, error) { return "", errors.New("not found") }
	setenv(t, "HUB_CONFIG_DIR", "")
	if s := keychainFor("darwin", found, nil, getenvFor(t)); s == nil || s.kind() != storeKeychain {
		t.Fatalf("darwin: %v", s)
	}
	if s := keychainFor("linux", found, nil, getenvFor(t)); s == nil || s.kind() != storeSecretService {
		t.Fatalf("linux: %v", s)
	}
	if s := keychainFor("linux", missing, nil, getenvFor(t)); s != nil {
		t.Fatalf("linux without secret-tool: %v", s)
	}
	if s := keychainFor("windows", found, nil, getenvFor(t)); s != nil {
		t.Fatalf("windows: %v", s)
	}
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	if s := keychainFor("darwin", found, nil, getenvFor(t)); s != nil {
		t.Fatalf("HUB_CONFIG_DIR must keep tokens in its file: %v", s)
	}
}
