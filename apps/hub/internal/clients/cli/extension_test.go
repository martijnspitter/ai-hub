package cli

import (
	"encoding/json"
	"errors"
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

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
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

	// Running it in a new thread of a channel queues an invocation in it, and the output names the thread; the arguments are the hub's
	// to check (#769).
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
	code, out, errOut = run(t, "command", "run", "standup", "--arg", "since=monday", "--channel", "dev")
	if code != ExitOK || !strings.Contains(out, "Queued cmi_") || !strings.Contains(out, "acme-standup/standup") || !strings.Contains(out, "the new thread msg_") || !strings.Contains(out, " in dev") {
		t.Fatalf("command run: %d %q %q", code, out, errOut)
	}
	var started client.CommandInvocation
	if code, out, errOut := run(t, "command", "run", "summary", "--channel", "dev", "--title", "Where are we?", "--json"); code != ExitOK || json.Unmarshal([]byte(out), &started) != nil ||
		started.ThreadId == nil || !strings.HasPrefix(*started.ThreadId, "msg_") {
		t.Fatalf("command run --channel --title --json: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", *started.ThreadId); code != ExitOK || !strings.Contains(out, "Where are we?") || !strings.Contains(out, "/summary") {
		t.Fatalf("the new thread: %d %q", code, out)
	}
	// --repo is the repo the new thread works in (#769): on the org's list, and only with --channel.
	if code, out, errOut := run(t, "command", "run", "summary", "--channel", "dev", "--repo", "github.com/acme/web-app"); code != ExitError || out != "" || !strings.Contains(errOut, "unknown_repo") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("a repo that isn't on the list: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "admin", "repos", "add", "github.com/acme/web-app"); code != ExitOK {
		t.Fatalf("admin repos add: %d %q %q", code, out, errOut)
	}
	var inRepo client.CommandInvocation
	if code, out, errOut := run(t, "command", "run", "summary", "--channel", "dev", "--repo", "github.com/acme/web-app", "--json"); code != ExitOK || json.Unmarshal([]byte(out), &inRepo) != nil || inRepo.ThreadId == nil {
		t.Fatalf("command run --channel --repo: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "read", *inRepo.ThreadId, "--json"); code != ExitOK || !strings.Contains(out, "github.com/acme/web-app") {
		t.Fatalf("the new thread's repo: %d %q", code, out)
	}
	// The thread to run in, or the channel to start one in: neither, and both, are refused at once, naming both flags.
	for name, args := range map[string][]string{
		"neither":               {"command", "run", "summary"},
		"both":                  {"command", "run", "summary", "--thread", *started.ThreadId, "--channel", "dev"},
		"a title with a thread": {"command", "run", "summary", "--thread", *started.ThreadId, "--title", "x"},
		"a title of two lines":  {"command", "run", "summary", "--channel", "dev", "--title", "x\ny"},
		"a channel that isn't":  {"command", "run", "summary", "--channel", "nope"},
		"a repo with a thread":  {"command", "run", "summary", "--thread", *started.ThreadId, "--repo", "github.com/acme/web-app"},
	} {
		code, _, errOut := run(t, args...)
		want := map[string]string{"neither": "thread_or_space", "both": "thread_or_space", "a title with a thread": "title_needs_space", "a title of two lines": "invalid_title", "a channel that isn't": "channel_not_found", "a repo with a thread": "repo_needs_space"}[name]
		if code == ExitOK || !strings.Contains(errOut, want) || !strings.Contains(errOut, "hint:") {
			t.Fatalf("%s: %d %q", name, code, errOut)
		}
		if want == "repo_needs_space" && !strings.Contains(errOut, "--repo:") {
			t.Fatalf("%s: the refusal names the flag: %q", name, errOut)
		}
		if want == "thread_or_space" && (!strings.Contains(errOut, "--thread:") || !strings.Contains(errOut, "--channel:") || !strings.Contains(errOut, "hub command run --thread") || !strings.Contains(errOut, "hub command run --channel")) {
			t.Fatalf("%s: the refusal names both flags: %q", name, errOut)
		}
	}
	// A refused argument is named as the flag that sets it (#680), with the hub's hint; --json prints the same.
	for _, extra := range [][]string{nil, {"--json"}} {
		args := append([]string{"command", "run", "acme-standup/standup", "--arg", "since=tomorrow", "--channel", "dev"}, extra...)
		if code, _, errOut := run(t, args...); code != ExitError || !strings.Contains(errOut, `--arg since: "tomorrow" is not one of: yesterday, monday`) || !strings.Contains(errOut, "hint:") {
			t.Fatalf("a bad argument %v: %d %q", extra, code, errOut)
		}
	}
	if code, _, errOut := run(t, "command", "run", "standup", "--arg", "a/b~c=1", "--channel", "dev"); code != ExitError || !strings.Contains(errOut, "--arg a/b~c: not an argument of standup") {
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
	// What stays are the hub's own commands, which every member has (ADR-0038 amendment 1).
	var left []client.Command
	if code, out, _ := run(t, "command", "list", "--json"); code != ExitOK || json.Unmarshal([]byte(out), &left) != nil || len(left) != 10 || left[0].Source != client.CommandSourceHub {
		t.Fatalf("commands after unlinking: %d %q", code, out)
	}
}

// The hub's commands are there with nothing linked; their prompts are readable before running one; a linked command of the same
// id takes the bare name and the hub's stays hub/<id>. A linked prompt is shown from its folder here, never fetched from the hub.
func TestHubCommandsAreThereAndYourOwnWinTheBareName(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	code, out, _ := run(t, "command", "list")
	if code != ExitOK || !strings.Contains(out, "hub/summarize") || !strings.Contains(out, "TYPE IT AS") || !strings.Contains(out, "subject:string*") {
		t.Fatalf("command list with nothing linked: %d %q", code, out)
	}
	code, out, errOut := run(t, "command", "show", "gate")
	if code != ExitOK || !strings.Contains(out, "hub/gate (hub, effects: read; prompt from the hub)") || !strings.Contains(out, "{{arg.subject}}") {
		t.Fatalf("command show gate: %d %q %q", code, out, errOut)
	}

	// Anna links her own gate: the bare name is hers, the hub's is hub/gate.
	dir := writeExtension(t, strings.Replace(standupManifest, `id = "summary"`, `id = "gate"`, 1))
	if code, _, errOut := run(t, "extension", "link", dir); code != ExitOK {
		t.Fatalf("link: %s", errOut)
	}
	code, out, _ = run(t, "command", "show", "gate")
	if code != ExitOK || !strings.Contains(out, "acme-standup/gate (linked") || !strings.Contains(out, dir) || !strings.Contains(out, promptMarker) {
		t.Fatalf("command show gate after linking: %d %q", code, out)
	}
	if code, out, _ := run(t, "command", "show", "hub/gate", "--json"); code != ExitOK || !strings.Contains(out, `"source":"hub"`) {
		t.Fatalf("command show hub/gate: %d %q", code, out)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
	if code, out, _ := run(t, "command", "run", "gate", "--channel", "dev"); code != ExitOK || !strings.Contains(out, "(acme-standup/gate)") {
		t.Fatalf("command run gate: %d %q", code, out)
	}
	if code, out, _ := run(t, "command", "run", "hub/gate", "--arg", "subject=430", "--channel", "dev"); code != ExitOK || !strings.Contains(out, "(hub/gate)") {
		t.Fatalf("command run hub/gate: %d %q", code, out)
	}
	if code, out, _ = run(t, "command", "list"); code != ExitOK {
		t.Fatalf("command list: %d %q", code, out)
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) > 1 && ((f[0] == "hub/gate" && f[1] != "hub/gate") || (f[0] == "acme-standup/gate" && f[1] != "gate")) {
			t.Fatalf("how each gate is typed: %q", out)
		}
	}

	// On a machine where it isn't linked there is nothing to show: the prompt never went to the hub.
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login again: %s", errOut)
	}
	if code, _, errOut := run(t, "command", "show", "acme-standup/gate"); code != ExitNotFound || !strings.Contains(errOut, "stays on the machine it was linked from") {
		t.Fatalf("a linked prompt elsewhere: %d %q", code, errOut)
	}
}

// A reference argument (#732): the list says what it takes, `--arg pr=acme/web-app#812` names the pull request, and the run prints
// what the hub resolved it to (state unknown in a thread that doesn't reference it, and in a new one).
func TestAReferenceArgumentTakesTheFormsOfAPullRequest(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, out, _ := run(t, "command", "list"); code != ExitOK || !strings.Contains(out, "pr:reference(pull_request)*") {
		t.Fatalf("command list: %d %q", code, out)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
	}
	code, out, errOut := run(t, "command", "run", "review", "--arg", "pr=acme/web-app#812", "--channel", "dev")
	if code != ExitOK || !strings.Contains(out, "(hub/review)") || !strings.Contains(out, "pr: acme/web-app#812 (state unknown)") {
		t.Fatalf("command run review: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "command", "run", "review", "--arg", "pr=https://github.com/acme/web-app/pull/812", "--channel", "dev", "--json"); code != ExitOK ||
		!strings.Contains(out, `"references":{"pr":{`) || !strings.Contains(out, `"kind":"pull_request"`) {
		t.Fatalf("command run review --json: %d %q", code, out)
	}
	// An issue's URL for a pull request is refused on the argument's flag.
	if code, _, errOut := run(t, "command", "run", "review", "--arg", "pr=https://github.com/acme/web-app/issues/9", "--channel", "dev"); code != ExitError ||
		!strings.Contains(errOut, "--arg pr:") || !strings.Contains(errOut, "takes a pull request") {
		t.Fatalf("an issue for a pull request: %d %q", code, errOut)
	}
}

func TestABareIDIsYourOwnCommandBeforeTheHubs(t *testing.T) {
	t.Parallel()
	cmd := func(ext, id string, source client.CommandSource) client.Command {
		return client.Command{ExtensionId: ext, Id: id, Source: source}
	}
	hubGate, mine, theirs := cmd("hub", "gate", client.CommandSourceHub), cmd("acme", "gate", client.CommandSourceLinked), cmd("beta", "gate", client.CommandSourceLinked)
	for name, tc := range map[string]struct {
		all  []client.Command
		ref  string
		want string
		code int
	}{
		"only the hub's":     {[]client.Command{hubGate}, "gate", "hub", ExitOK},
		"yours wins":         {[]client.Command{hubGate, mine}, "gate", "acme", ExitOK},
		"the hub's in full":  {[]client.Command{hubGate, mine}, "hub/gate", "hub", ExitOK},
		"two of yours":       {[]client.Command{hubGate, mine, theirs}, "gate", "", ExitUsage},
		"one of two in full": {[]client.Command{hubGate, mine, theirs}, "beta/gate", "beta", ExitOK},
		"none by that name":  {[]client.Command{hubGate}, "nope", "", ExitNotFound},
	} {
		got, err := resolveCommand(tc.all, tc.ref)
		var exit *exitError
		switch {
		case tc.code == ExitOK && (err != nil || got.ExtensionId != tc.want):
			t.Errorf("%s: %+v %v", name, got, err)
		case tc.code != ExitOK && (!errors.As(err, &exit) || exit.code != tc.code):
			t.Errorf("%s: want exit %d, got %v", name, tc.code, err)
		}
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
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %s", errOut)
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
	if code, out, errOut := run(t, "command", "run", "summary", "--channel", "dev", "--json"); code != ExitOK || !json.Valid([]byte(out)) || !strings.Contains(out, `"state":"queued"`) {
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
