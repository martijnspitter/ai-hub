package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const promptMarker = "PROMPT-TEXT-STAYS-HERE-7f3a"

const standupManifest = `
id = "acme-standup"
name = "Standup"
version = "0.1.0"

[[commands]]
kind = "prompt"
id = "standup"
title = "Write my standup"
description = "Three lines for the team channel."
effects = "write"
prompt = "prompts/standup.md"

[[commands.args]]
id = "since"
title = "Since"
type = "choice"
options = ["yesterday", "monday"]
default = "yesterday"

[[commands]]
kind = "prompt"
id = "summary"
title = "Summarise the thread"
effects = "read"
prompt = "prompts/summary.md"
`

func writeExtension(t *testing.T, manifest string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"hub-extension.toml": manifest,
		"prompts/standup.md": "Read what my agent's threads did and write three lines. " + promptMarker,
		"prompts/summary.md": "Summarise this thread. " + promptMarker,
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// recordingProxy forwards to the hub and keeps every request body, to show what leaves the machine.
func recordingProxy(t *testing.T, hub string) (proxy string, bodies func() string) {
	t.Helper()
	target, err := url.Parse(hub)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var seen strings.Builder
	rp := httputil.NewSingleHostReverseProxy(target)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen.WriteString(r.URL.Path + " " + string(raw) + "\n")
		mu.Unlock()
		r.Body = io.NopCloser(strings.NewReader(string(raw)))
		rp.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func() string { mu.Lock(); defer mu.Unlock(); return seen.String() }
}

func TestLinkingAnExtensionTellsTheHubTheCatalogAndNeverThePrompt(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	proxy, sent := recordingProxy(t, startHub(t))
	setenv(t, "HUB_SERVER", proxy)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	dir := writeExtension(t, standupManifest)

	if code, out, _ := run(t, "extension", "list"); code != ExitOK || !strings.Contains(out, "No extensions linked") {
		t.Fatalf("list before: %d %q", code, out)
	}
	code, out, errOut := run(t, "extension", "link", dir)
	if code != ExitOK || !strings.Contains(out, "Linked acme-standup 0.1.0") || !strings.Contains(out, "acme-standup/standup") || !strings.Contains(out, "effects: write") {
		t.Fatalf("link: %d %q %q", code, out, errOut)
	}
	// The prompt text, and where it is, never reach the hub.
	if body := sent(); !strings.Contains(body, "/v1/me/extensions") || strings.Contains(body, promptMarker) || strings.Contains(body, "prompts/") {
		t.Fatalf("what the CLI sent:\n%s", body)
	}

	// This machine remembers the folder; the hub knows the catalog.
	if code, out, _ := run(t, "extension", "list"); code != ExitOK || !strings.Contains(out, "acme-standup") || !strings.Contains(out, dir) || !strings.Contains(out, "Standup") {
		t.Fatalf("list: %d %q", code, out)
	}
	code, out, _ = run(t, "command", "list")
	if code != ExitOK || !strings.Contains(out, "acme-standup/standup") || !strings.Contains(out, "since:choice(yesterday|monday)=yesterday") || !strings.Contains(out, "read") {
		t.Fatalf("command list: %d %q", code, out)
	}

	// Running it queues an invocation; the arguments are the hub's to check.
	code, out, errOut = run(t, "command", "run", "standup", "--arg", "since=monday")
	if code != ExitOK || !strings.Contains(out, "Queued cmi_") || !strings.Contains(out, "acme-standup/standup") {
		t.Fatalf("command run: %d %q %q", code, out, errOut)
	}
	// A refused argument is named as the flag that sets it (#680), with the hub's hint; --json prints the same.
	for _, extra := range [][]string{nil, {"--json"}} {
		args := append([]string{"command", "run", "acme-standup/standup", "--arg", "since=tomorrow"}, extra...)
		if code, _, errOut := run(t, args...); code != ExitError || !strings.Contains(errOut, `--arg since: "tomorrow" is not one of: yesterday, monday`) || !strings.Contains(errOut, "hint:") {
			t.Fatalf("a bad argument %v: %d %q", extra, code, errOut)
		}
	}
	if code, _, errOut := run(t, "command", "run", "standup", "--arg", "a/b~c=1"); code != ExitError || !strings.Contains(errOut, "--arg a/b~c: not an argument of standup") {
		t.Fatalf("an unknown argument: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "command", "run", "nothing"); code != ExitNotFound || !strings.Contains(errOut, "hub command list") {
		t.Fatalf("an unknown command: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "command", "run", "standup", "--arg", "oops"); code != ExitUsage || !strings.Contains(errOut, "name=value") {
		t.Fatalf("a malformed --arg: %d %q", code, errOut)
	}
	if body := sent(); strings.Contains(body, promptMarker) {
		t.Fatalf("a prompt left the machine:\n%s", body)
	}

	// Unlinking forgets it here and on the hub.
	if code, out, _ := run(t, "extension", "unlink", "acme-standup"); code != ExitOK || !strings.Contains(out, "Unlinked acme-standup") {
		t.Fatalf("unlink: %d %q", code, out)
	}
	if code, out, _ := run(t, "extension", "list", "--json"); code != ExitOK || strings.TrimSpace(out) != "[]" {
		t.Fatalf("list after unlinking: %d %q", code, out)
	}
	if code, out, _ := run(t, "command", "list", "--json"); code != ExitOK || strings.TrimSpace(out) != "[]" {
		t.Fatalf("commands after unlinking: %d %q", code, out)
	}
}

func TestLinkRefusesAManifestThatIsNotInV1(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	for name, c := range map[string]struct{ manifest, want string }{
		"hooks":   {standupManifest + "\n[hooks]\non = \"x\"\n", "[hooks] is not in v1"},
		"unknown": {"flavour = \"x\"\n" + standupManifest, "unknown key flavour"},
		"script":  {strings.Replace(standupManifest, `kind = "prompt"`, `kind = "script"`, 1), `kind "script" is not in v1`},
	} {
		code, _, errOut := run(t, "extension", "link", writeExtension(t, c.manifest))
		if code != ExitUsage || !strings.Contains(errOut, c.want) || !strings.Contains(errOut, "hint:") {
			t.Fatalf("%s: %d %q", name, code, errOut)
		}
	}
	// A missing prompt file or manifest is refused too, before the hub hears anything.
	dir := writeExtension(t, standupManifest)
	_ = os.Remove(filepath.Join(dir, "prompts", "summary.md"))
	if code, _, errOut := run(t, "extension", "link", dir); code != ExitUsage || !strings.Contains(errOut, "prompts/summary.md doesn't exist") {
		t.Fatalf("a missing prompt: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "extension", "link", t.TempDir()); code != ExitUsage || !strings.Contains(errOut, "no hub-extension.toml") {
		t.Fatalf("no manifest: %d %q", code, errOut)
	}
	if code, out, _ := run(t, "extension", "list", "--json"); code != ExitOK || strings.TrimSpace(out) != "[]" {
		t.Fatalf("a refused link was remembered: %q", out)
	}
}

func TestAnAgentCannotLinkOrUnlink(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	dir := writeExtension(t, standupManifest)
	if code, _, errOut := run(t, "extension", "link", dir); code != ExitOK {
		t.Fatalf("link: %s", errOut)
	}
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut := run(t, "extension", "link", dir); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("an agent linking: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "extension", "unlink", "acme-standup"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("an agent unlinking: %d %q", code, errOut)
	}
	// It may list, and run a command of its owner's catalog for itself.
	if code, out, _ := run(t, "command", "list"); code != ExitOK || !strings.Contains(out, "acme-standup/summary") {
		t.Fatalf("the agent's command list: %d %q", code, out)
	}
	if code, out, errOut := run(t, "command", "run", "summary", "--json"); code != ExitOK || !json.Valid([]byte(out)) || !strings.Contains(out, `"state":"queued"`) {
		t.Fatalf("the agent running a command: %d %q %q", code, out, errOut)
	}
}

// The daemon finds a linked extension's folder through the same file `hub extension link` writes, for its own hub only, and sees
// a link or an unlink at once.
func TestTheDaemonFindsALinkedExtensionsFolderForItsOwnHubOnly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sys := system{getenv: func(k string) string {
		if k == "HUB_CONFIG_DIR" {
			return dir
		}
		return ""
	}}
	find := linkedDirFor(sys, "https://hub.acme.test")
	if _, ok := find("acme-gate"); ok {
		t.Fatal("found an extension nobody linked")
	}
	if err := rememberLinked(sys, linkedExtension{Server: "https://hub.acme.test", ID: "acme-gate", Dir: "/src/gate"}); err != nil {
		t.Fatal(err)
	}
	if err := rememberLinked(sys, linkedExtension{Server: "https://other.test", ID: "acme-gate", Dir: "/src/elsewhere"}); err != nil {
		t.Fatal(err)
	}
	if got, ok := find("acme-gate"); !ok || got != "/src/gate" {
		t.Fatalf("linked for this hub: %q %v", got, ok)
	}
	if err := forgetLinked(sys, "https://hub.acme.test", "acme-gate"); err != nil {
		t.Fatal(err)
	}
	if _, ok := find("acme-gate"); ok {
		t.Fatal("found an extension that was unlinked")
	}
}
