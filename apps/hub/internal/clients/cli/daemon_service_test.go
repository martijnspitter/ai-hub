package cli

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/service"
)

// fakeServices stands in for launchd and systemd: hub daemon's tests never reach the real service manager.
type fakeServices struct {
	mu     sync.Mutex
	state  service.State
	pid    int
	spec   *service.Spec
	calls  []string
	others []service.Other
	notes  []string
	dir    string
}

func (f *fakeServices) record(call string) {
	f.calls = append(f.calls, call)
}

func (f *fakeServices) took() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.calls
	f.calls = nil
	return out
}

func (f *fakeServices) Kind() string    { return "launchd" }
func (f *fakeServices) File() string    { return filepath.Join(f.dir, "ai-hub.daemon.plist") }
func (f *fakeServices) LogFile() string { return filepath.Join(f.dir, "daemon.log") }

func (f *fakeServices) Install(_ context.Context, s service.Spec) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("install")
	changed := f.spec == nil || !reflect.DeepEqual(*f.spec, s)
	f.spec = &s
	if f.state == service.NotInstalled || f.state == "" {
		f.state = service.Stopped
	}
	return changed, nil
}

func (f *fakeServices) Start(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("start")
	f.state, f.pid = service.Running, f.pid+1
	return nil
}

func (f *fakeServices) Restart(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("restart")
	f.state, f.pid = service.Running, f.pid+1
	return nil
}

func (f *fakeServices) Stop(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("stop")
	f.state, f.pid = service.Stopped, 0
	return nil
}

func (f *fakeServices) Uninstall(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("uninstall")
	f.state, f.pid, f.spec = service.NotInstalled, 0, nil
	return nil
}

func (f *fakeServices) Status(context.Context) (service.Status, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.state == "" {
		return service.Status{State: service.NotInstalled}, nil
	}
	return service.Status{State: f.state, PID: f.pid}, nil
}

func (f *fakeServices) Current(s service.Spec) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.spec != nil && reflect.DeepEqual(*f.spec, s)
}

func (f *fakeServices) Others(context.Context) ([]service.Other, error) { return f.others, nil }
func (f *fakeServices) Notes(context.Context) []string                  { return f.notes }

// daemonEnv is a test's machine for hub daemon start: a config dir, a PATH with a fake pi, claude and hub, a runner
// registered for the hub, and the fake service manager.
type daemonEnv struct {
	t       *testing.T
	fake    *fakeServices
	config  string
	bin     string
	server  string
	homeDir string
	exe     string // the hub binary the service runs
}

func newDaemonEnv(t *testing.T) *daemonEnv {
	t.Helper()
	e := &daemonEnv{t: t, fake: &fakeServices{dir: t.TempDir(), pid: 4241}, config: t.TempDir(), bin: t.TempDir(), server: "http://127.0.0.1:1", homeDir: realDir(t), exe: "/usr/local/bin/hub"}
	for _, name := range []string{"pi", "claude", "hub"} {
		if err := os.WriteFile(filepath.Join(e.bin, name), []byte("#!/bin/sh\n"), 0o755); err != nil { //nolint:gosec // a fake executable
			t.Fatal(err)
		}
	}
	setenv(t, "HUB_CONFIG_DIR", e.config)
	setenv(t, "HUB_SERVER", e.server)
	setenv(t, "PATH", e.bin)
	setenv(t, "HUB_TOKEN", "hubt_fakeagenttokenthatmustnotbesaved")
	e.registerRunner()
	return e
}

func (e *daemonEnv) registerRunner() {
	seed := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize)).Seed()
	f := runnerFile{Servers: map[string]runnerEntry{e.server: {
		RunnerID: "run_01test", InstanceID: "ins_test", Name: "hub daemon on laptop", PrivateKey: base64.RawURLEncoding.EncodeToString(seed),
	}}}
	if err := saveRunners(getenvFor(e.t), f); err != nil {
		e.t.Fatal(err)
	}
}

func (e *daemonEnv) system(interactive bool) system {
	sys := testSystem(e.t, interactive)
	sys.services = &serviceSystem{
		manager:    func() (service.Manager, error) { return e.fake, nil },
		executable: func() (string, error) { return e.exe, nil },
	}
	return sys
}

// run runs hub with the fake service manager; at a terminal when answers isn't "".
func (e *daemonEnv) run(answers string, args ...string) (int, string, string) {
	e.t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), e.system(answers != ""), args, strings.NewReader(answers), &out, &errOut)
	return code, out.String(), errOut.String()
}

func (e *daemonEnv) saved() map[string]string {
	e.t.Helper()
	got, err := loadDaemonEnv(getenvFor(e.t))
	if err != nil {
		e.t.Fatal(err)
	}
	return got
}

func TestDaemonStartSavesTheSettingsAndStartsTheService(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "SHELL", "/bin/zsh")
	setenv(t, "ANTHROPIC_API_KEY", "fake-provider-setting-from-the-shell")
	code, out, errOut := e.run("yes\n", "daemon", "start", "--harness", "pi", "--home", e.homeDir, "--model", "model-a")
	if code != ExitOK || !strings.Contains(out, "Started your agent's daemon in the background (launchd: "+e.fake.File()+")") ||
		!strings.Contains(out, "Log: "+e.fake.LogFile()) || !strings.Contains(out, "harness pi, home "+e.homeDir+", hub "+e.server) {
		t.Fatalf("start: %d %q %q", code, out, errOut)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install", "start"}) {
		t.Fatalf("calls: %q", got)
	}
	want := map[string]string{
		"HUB_SERVER": e.server, "HUB_DAEMON_HARNESS": "pi", "HUB_DAEMON_HOMES": e.homeDir, "HUB_DAEMON_MODEL": "model-a",
	}
	if got := e.saved(); !reflect.DeepEqual(got, want) {
		t.Fatalf("daemon.env: %v", got)
	}
	path := filepath.Join(e.config, "daemon.env")
	raw, _ := os.ReadFile(path) //nolint:gosec // the test's own file
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 || strings.Contains(string(raw), "hubt_") {
		t.Fatalf("daemon.env must be 0600 and hold no token: %v\n%s", err, raw)
	}
	wantSpec := service.Spec{
		// The login shell runs the daemon (#710): the service file holds no PATH and nothing else from this shell.
		Executable: "/bin/zsh", Args: []string{"-l", "-i", "-c", "exec '/usr/local/bin/hub' daemon run"},
		Env: map[string]string{service.MarkerEnv: "1", "HUB_CONFIG_DIR": e.config},
	}
	if !reflect.DeepEqual(*e.fake.spec, wantSpec) {
		t.Fatalf("the service: %+v", *e.fake.spec)
	}
	if strings.Contains(string(raw), "fake-provider-setting") || strings.Contains(strings.Join(e.fake.spec.Args, " "), "fake-provider-setting") {
		t.Fatalf("a setting of the shell reached daemon.env or the service: %s", raw)
	}

	// Again with another flag: the settings change, the rest is kept, and the daemon restarts.
	if code, out, errOut := e.run("yes\n", "daemon", "start", "--model", "model-b"); code != ExitOK || !strings.Contains(out, "Restarted your agent's daemon") {
		t.Fatalf("start with another model: %d %q %q", code, out, errOut)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install", "restart"}) {
		t.Fatalf("calls: %q", got)
	}
	if got := e.saved(); got["HUB_DAEMON_MODEL"] != "model-b" || got["HUB_DAEMON_HOMES"] != e.homeDir || got["HUB_DAEMON_HARNESS"] != "pi" {
		t.Fatalf("daemon.env after the change: %v", got)
	}
	// The same settings: nothing to do, and nothing to confirm.
	if code, out, _ := e.run("", "daemon", "start"); code != ExitOK || !strings.Contains(out, "already runs in the background with these settings") {
		t.Fatalf("start unchanged: %d %q", code, out)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install"}) {
		t.Fatalf("calls: %q", got)
	}

	if code, out, _ := e.run("", "daemon", "stop"); code != ExitOK || !strings.Contains(out, "Stopped your agent's daemon. It starts again at login") {
		t.Fatalf("stop: %d %q", code, out)
	}
	if code, out, _ := e.run("", "daemon", "restart", "--json"); code != ExitOK || !strings.Contains(out, `"state":"running"`) {
		t.Fatalf("restart: %d %q", code, out)
	}
	if code, out, _ := e.run("yes\n", "daemon", "uninstall"); code != ExitOK || !strings.Contains(out, "removed its service") {
		t.Fatalf("uninstall: %d %q", code, out)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"stop", "restart", "uninstall"}) {
		t.Fatalf("calls: %q", got)
	}
	if len(e.saved()) == 0 {
		t.Fatal("uninstall removed the settings")
	}
	if code, _, errOut := e.run("", "daemon", "restart"); code != ExitNotFound || !strings.Contains(errOut, "hub daemon start") {
		t.Fatalf("restart, not installed: %d %q", code, errOut)
	}
	if code, out, _ := e.run("", "daemon", "stop"); code != ExitOK || !strings.Contains(out, "nothing to stop") {
		t.Fatalf("stop, not installed: %d %q", code, out)
	}
}

// With no home named, the background daemon works from the folder start ran in: recorded as the default home, not as
// a home named to the run (the owner's folder for a repo still wins over it, #603).
func TestDaemonStartRecordsTheWorkingDirectoryAsTheDefaultHome(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	if code, _, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("start: %d %q", code, errOut)
	}
	cwd, _ := os.Getwd()
	if got := e.saved(); got[envDefaultHome] != cwd || got[envHomes] != "" || got["HUB_DAEMON_HARNESS"] != "pi" {
		t.Fatalf("daemon.env: %v", got)
	}
	dirs, err := daemonHomeDirs(withDaemonEnv(func(string) string { return "" }, e.saved()), nil, false, "")
	if err != nil || len(dirs) != 1 {
		t.Fatalf("the service's homes: %v %v", dirs, err)
	}
}

// The owner's hand-written launchd job runs a bare hub daemon with stdin from /dev/null: it must keep running in the
// foreground (no install-and-exit, no second service); on a terminal a bare hub daemon is start.
func TestBareDaemonIsStartOnATerminalAndTheForegroundDaemonElsewhere(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	code, _, errOut := e.run("", "daemon", "--harness", "pi", "--harness-bin", "/nonexistent/pi")
	if code != ExitConfig || !strings.Contains(errOut, "note: hub daemon runs in the foreground here") || !strings.Contains(errOut, "can't find /nonexistent/pi") {
		t.Fatalf("bare, not on a terminal: %d %q", code, errOut)
	}
	if got := e.fake.took(); len(got) != 0 {
		t.Fatalf("a bare hub daemon off a terminal touched the service: %q", got)
	}
	// First time on a terminal: it asks for the harness.
	code, out, errOut := e.run("claude-code\nyes\n", "daemon")
	if code != ExitOK || !strings.Contains(errOut, "Which harness wakes your agent: claude-code or pi? [pi]") || !strings.Contains(out, "Started your agent's daemon") {
		t.Fatalf("bare, on a terminal: %d %q %q", code, out, errOut)
	}
	if got := e.saved()["HUB_DAEMON_HARNESS"]; got != "claude-code" {
		t.Fatalf("harness: %q", got)
	}
	// Then it starts with the saved settings and doesn't ask again: nothing changes, nothing to confirm.
	code, out, errOut = e.run("\n", "daemon")
	if code != ExitOK || strings.Contains(errOut, "Which harness") || strings.Contains(errOut, "Type yes") || !strings.Contains(out, "already runs") {
		t.Fatalf("bare again: %d %q %q", code, out, errOut)
	}
}

// One daemon per runner: start refuses while a foreground daemon holds the runner, and run refuses while the
// background one does, each naming the other.
func TestOneDaemonPerRunner(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	lockPath := service.LockPath(e.config, e.server)
	fg, other, err := service.Acquire(lockPath, service.Holder{PID: 777})
	if err != nil || other != nil {
		t.Fatalf("lock: %v %v", other, err)
	}
	code, _, errOut := e.run("", "daemon", "start")
	if code != ExitConflict || !strings.Contains(errOut, "a hub daemon in the foreground (pid 777) already runs your agent's daemon for "+e.server) {
		t.Fatalf("start next to a foreground daemon: %d %q", code, errOut)
	}
	if got := e.fake.took(); len(got) != 0 {
		t.Fatalf("calls: %q", got)
	}
	if code, out, _ := e.run("", "daemon", "status"); code != ExitOK || !strings.Contains(out, "A hub daemon runs in the foreground for this hub (pid 777)") {
		t.Fatalf("status: %d %q", code, out)
	}
	fg.Release()

	svc, _, _ := service.Acquire(lockPath, service.Holder{PID: 4242, Service: true})
	defer svc.Release()
	if code, _, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("start while the service holds the lock (a restart): %d %q", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "") // as the runner
	harness, err := exec.LookPath("true")
	if err != nil {
		t.Skip("no true(1) on this system")
	}
	code, _, errOut = e.run("", "daemon", "run", "--harness-bin", harness)
	if code != ExitConflict || !strings.Contains(errOut, "the background daemon (pid 4242) already runs") || !strings.Contains(errOut, "hub daemon stop") {
		t.Fatalf("run next to the service: %d %q", code, errOut)
	}
	// Another hub (make dev's, say) is another runner: its lock is free (this machine has no runner there).
	if code, _, errOut := e.run("", "daemon", "run", "--harness-bin", harness, "--server", "http://127.0.0.1:2"); code != ExitUnauthenticated {
		t.Fatalf("run for another hub: %d %q", code, errOut)
	}
	// A daemon on a plain agent token is no runner: it takes no lock.
	setenv(t, "HUB_TOKEN", "hubt_fakeagenttoken")
	if code, _, errOut := e.run("", "daemon", "run", "--harness-bin", harness); code == ExitConflict {
		t.Fatalf("run on an agent token: %d %q", code, errOut)
	}
}

func TestDaemonStartRefusesNextToAHandWrittenService(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	e.fake.others = []service.Other{{
		Name: "nl.example.hub-daemon", File: "/Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist", Running: true,
		Remove: []string{"launchctl bootout gui/501/nl.example.hub-daemon", "rm /Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist"},
	}}
	code, _, errOut := e.run("", "daemon", "start")
	if code != ExitConflict || !strings.Contains(errOut, "another launchd service runs hub daemon") || !strings.Contains(errOut, "nl.example.hub-daemon (/Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist) runs hub daemon now") ||
		!strings.Contains(errOut, "    launchctl bootout gui/501/nl.example.hub-daemon\n") || !strings.Contains(errOut, "rm /Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist") {
		t.Fatalf("start next to a hand-written job: %d %q", code, errOut)
	}
	if got := e.fake.took(); len(got) != 0 {
		t.Fatalf("calls: %q", got)
	}
}

// A job that is only installed still refuses (it would start a second daemon at the next login), but says so and
// offers only the rm.
func TestDaemonStartRefusesAnInstalledButNotRunningService(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	e.fake.others = []service.Other{{
		Name: "nl.example.hub-daemon", File: "/Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist",
		Remove: []string{"rm /Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist"},
	}}
	code, _, errOut := e.run("", "daemon", "start")
	if code != ExitConflict || !strings.Contains(errOut, "is installed (not running): it would start a second daemon at your next login") ||
		strings.Contains(errOut, "runs hub daemon now") || strings.Contains(errOut, "bootout") || !strings.Contains(errOut, "    rm /Users/anna/Library/LaunchAgents/nl.example.hub-daemon.plist") {
		t.Fatalf("start next to an installed job: %d %q", code, errOut)
	}
	if got := e.fake.took(); len(got) != 0 {
		t.Fatalf("calls: %q", got)
	}
}

func TestDaemonStatusWarnsOfOtherServices(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	e.fake.others = []service.Other{
		{Name: "a.running", File: "/a.plist", Running: true, Remove: []string{"launchctl bootout gui/501/a.running", "rm /a.plist"}},
		{Name: "b.installed", File: "/b.plist", Remove: []string{"rm /b.plist"}},
	}
	code, out, _ := e.run("", "daemon", "status")
	for _, want := range []string{
		"warning: a.running (/a.plist) runs hub daemon now. Remove it: launchctl bootout gui/501/a.running; rm /a.plist",
		"warning: b.installed (/b.plist) is installed (not running): it would start a second daemon at your next login. Remove it: rm /b.plist",
	} {
		if code != ExitOK || !strings.Contains(out, want) {
			t.Errorf("status lacks %q: %d %q", want, code, out)
		}
	}
	code, out, _ = e.run("", "daemon", "status", "--json")
	var got daemonStatusResult
	if err := json.Unmarshal([]byte(out), &got); code != ExitOK || err != nil || len(got.OtherServices) != 2 ||
		got.OtherServices[0].State != "running" || got.OtherServices[1].State != "installed" || got.OtherServices[1].File != "/b.plist" {
		t.Fatalf("status --json: %d %q %v", code, out, err)
	}
}

func TestDaemonStartNeedsARunnerAndTheHarnessOnThePath(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	setenv(t, "PATH", t.TempDir())
	if code, _, errOut := e.run("", "daemon", "start"); code != ExitConfig || !strings.Contains(errOut, "can't find pi on this shell's PATH") {
		t.Fatalf("no pi: %d %q", code, errOut)
	}
	setenv(t, "PATH", e.bin)
	setenv(t, "HUB_SERVER", "http://127.0.0.1:3")
	if code, _, errOut := e.run("", "daemon", "start"); code != ExitUnauthenticated || !strings.Contains(errOut, "hub daemon login") {
		t.Fatalf("no runner: %d %q", code, errOut)
	}
	if got := e.fake.took(); len(got) != 0 {
		t.Fatalf("calls: %q", got)
	}
	if code, _, errOut := run(t, "daemon", "start"); code != ExitConfig || !strings.Contains(errOut, "hub daemon run") {
		t.Fatalf("no service manager: %d %q", code, errOut)
	}
}

// hub daemon run reads daemon.env beneath its flags and the environment.
func TestDaemonRunReadsTheSavedSettings(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	if _, err := saveDaemonEnv(getenvFor(t), map[string]string{"HUB_DAEMON_HARNESS_BIN": "/nonexistent/saved", "HUB_DAEMON_MAX_PARALLEL": "x"}); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "daemon", "run", "--max-parallel", "1"); code != ExitConfig || !strings.Contains(errOut, "/nonexistent/saved") {
		t.Fatalf("saved: %d %q", code, errOut)
	}
	setenv(t, "HUB_DAEMON_HARNESS_BIN", "/nonexistent/env")
	if code, _, errOut := run(t, "daemon", "run", "--max-parallel", "1"); code != ExitConfig || !strings.Contains(errOut, "/nonexistent/env") {
		t.Fatalf("env over saved: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "daemon", "run", "--max-parallel", "1", "--harness-bin", "/nonexistent/flag"); code != ExitConfig || !strings.Contains(errOut, "/nonexistent/flag") {
		t.Fatalf("flag over env: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "daemon", "run"); code != ExitConfig || !strings.Contains(errOut, "HUB_DAEMON_MAX_PARALLEL=x") {
		t.Fatalf("a bad saved value: %d %q", code, errOut)
	}
}

func TestDaemonStatusAndLogs(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	if code, out, _ := e.run("", "daemon", "status"); code != ExitOK || !strings.Contains(out, "Background daemon: not installed") || !strings.Contains(out, "No saved settings") {
		t.Fatalf("status before: %d %q", code, out)
	}
	if code, _, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("start: %q", errOut)
	}
	if err := os.WriteFile(e.fake.LogFile(), []byte("one\ntwo\nthree\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(e.bin, "pi")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := e.run("", "daemon", "status")
	for _, want := range []string{
		"Background daemon: running (pid 4242) · launchd: " + e.fake.File(), "HUB_DAEMON_HARNESS=pi", "Runner run_01test on " + e.server + ": unknown", "warning: pi isn't on this shell's PATH", "Last lines of the log:\n  one\n  two\n  three\n",
	} {
		if code != ExitOK || !strings.Contains(out, want) {
			t.Errorf("status lacks %q: %d %q %q", want, code, out, errOut)
		}
	}
	code, out, _ = e.run("", "daemon", "status", "--json")
	var got daemonStatusResult
	if err := json.Unmarshal([]byte(out), &got); code != ExitOK || err != nil || got.State != "running" || got.PID != 4242 || got.Runner.ID != "run_01test" || got.Settings["HUB_DAEMON_HARNESS"] != "pi" {
		t.Fatalf("status --json: %d %q %v", code, out, err)
	}
	if code, out, _ := e.run("", "daemon", "logs", "-n", "2"); code != ExitOK || out != "two\nthree\n" {
		t.Fatalf("logs: %d %q", code, out)
	}
}

func TestDaemonLogsFollows(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "daemon.log")
	if err := os.WriteFile(path, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var out syncBuffer
	done := make(chan error, 1)
	go func() { done <- followLog(ctx, path, &out, 5*time.Millisecond) }()
	time.Sleep(20 * time.Millisecond)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0) //nolint:gosec // the test's own file
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("after\n")
	_ = f.Close()
	for ctx.Err() == nil && out.String() != "after\n" {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil || out.String() != "after\n" {
		t.Fatalf("follow: %q %v", out.String(), err)
	}
}

func TestDaemonLoginOffersToStartIt(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	e.server = startHub(t)
	setenv(t, "HUB_SERVER", e.server)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	// yes to registering, Enter to starting it, Enter to the harness (pi). Its [Y/n] is the owner's confirmation of the
	// start: no second "Type yes" (#686).
	code, out, errOut := e.run("yes\n\n\n", "daemon", "login")
	if code != ExitOK || !strings.Contains(errOut, "Start your agent's daemon in the background now?") || !strings.Contains(out, "Started your agent's daemon in the background") ||
		strings.Count(errOut, "Type yes to confirm") != 1 {
		t.Fatalf("daemon login: %d %q %q", code, out, errOut)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install", "start"}) {
		t.Fatalf("calls: %q", got)
	}
}

// hub daemon start is the owner's (#686, ADR-0027 §5): its settings decide what every later wake may do, like the wake
// policy. It asks on a terminal when it would install the service or change the saved settings, and an agent's shell
// (not a terminal) is refused with nothing saved or installed. A start that changes nothing, stop, restart and status
// stay free; uninstall confirms.
func TestDaemonStartAndUninstallAreConfirmedByTheOwner(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	nothingChanged := func(step string, want map[string]string) {
		t.Helper()
		if got := e.fake.took(); len(got) != 0 {
			t.Fatalf("%s touched the service: %q", step, got)
		}
		if got := e.saved(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s changed daemon.env: %v", step, got)
		}
	}
	start := []string{"daemon", "start", "--harness", "pi", "--home", e.homeDir, "--model", "model-a"}

	// Off a terminal (an agent's tool shell): refused, nothing saved, nothing installed.
	code, _, errOut := e.run("", start...)
	if code != ExitForbidden || !strings.Contains(errOut, "hub daemon start is owner-only: confirm it on a terminal") || !strings.Contains(errOut, "run it yourself in a terminal") {
		t.Fatalf("start off a terminal: %d %q", code, errOut)
	}
	nothingChanged("a refused start", map[string]string{})
	// On a terminal, anything but yes cancels.
	if code, _, errOut := e.run("no\n", start...); code != ExitError || !strings.Contains(errOut, "cancelled: nothing changed") {
		t.Fatalf("start, answered no: %d %q", code, errOut)
	}
	nothingChanged("a cancelled start", map[string]string{})
	// yes: the question names the hub, the service and the settings it saves.
	code, out, errOut := e.run("yes\n", start...)
	for _, want := range []string{
		"Install your agent's daemon as a background launchd service (" + e.fake.File() + ") for " + e.server + "?",
		"daemon.env", "  HUB_DAEMON_HARNESS=pi\n", "  HUB_DAEMON_MODEL=model-a\n", "  HUB_SERVER=" + e.server + "\n", "Type yes to confirm: ",
	} {
		if code != ExitOK || !strings.Contains(errOut, want) {
			t.Fatalf("the question lacks %q: %d %q %q", want, code, out, errOut)
		}
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install", "start"}) {
		t.Fatalf("calls: %q", got)
	}
	saved := e.saved()

	// Changing a setting: refused off a terminal, and on one the question shows what changes.
	if code, _, errOut := e.run("", "daemon", "start", "--model", "model-b"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("a change off a terminal: %d %q", code, errOut)
	}
	nothingChanged("a refused change", saved)
	code, out, errOut = e.run("yes\n", "daemon", "start", "--model", "model-b")
	if code != ExitOK || !strings.Contains(errOut, "Change the settings of your agent's background daemon for "+e.server+"?") ||
		!strings.Contains(errOut, "  HUB_DAEMON_MODEL=model-b (was model-a)\n") || strings.Contains(errOut, "HUB_DAEMON_HARNESS=pi (was") || !strings.Contains(out, "Restarted") {
		t.Fatalf("a change on a terminal: %d %q %q", code, out, errOut)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install", "restart"}) {
		t.Fatalf("calls: %q", got)
	}
	saved = e.saved()

	// Unchanged: no question, off a terminal too. Stop, restart and a stopped service started again are free.
	for _, args := range [][]string{{"daemon", "start"}, {"daemon", "stop"}, {"daemon", "start"}, {"daemon", "restart"}, {"daemon", "status"}} {
		if code, _, errOut := e.run("", args...); code != ExitOK || strings.Contains(errOut, "Type yes") {
			t.Fatalf("%v: %d %q", args, code, errOut)
		}
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"install", "stop", "install", "start", "restart"}) {
		t.Fatalf("calls: %q", got)
	}
	// Another hub binary with the same settings rewrites the service file: that is an install, so it asks.
	e.exe = "/opt/hub/bin/hub"
	if code, _, errOut := e.run("", "daemon", "start"); code != ExitForbidden {
		t.Fatalf("a new service file off a terminal: %d %q", code, errOut)
	}
	nothingChanged("a refused reinstall", saved)
	e.exe = "/usr/local/bin/hub"

	// Uninstall: refused off a terminal, cancelled by anything but yes, done on yes.
	if code, _, errOut := e.run("", "daemon", "uninstall"); code != ExitForbidden || !strings.Contains(errOut, "hub daemon uninstall is owner-only") {
		t.Fatalf("uninstall off a terminal: %d %q", code, errOut)
	}
	if code, _, errOut := e.run("n\n", "daemon", "uninstall"); code != ExitError || !strings.Contains(errOut, "Stop your agent's background daemon and remove its service ("+e.fake.File()+")?") {
		t.Fatalf("uninstall, answered no: %d %q", code, errOut)
	}
	nothingChanged("a refused uninstall", saved)
	if code, out, _ := e.run("yes\n", "daemon", "uninstall"); code != ExitOK || !strings.Contains(out, "removed its service") {
		t.Fatalf("uninstall: %d %q", code, out)
	}
	if got := e.fake.took(); !slices.Equal(got, []string{"uninstall"}) {
		t.Fatalf("calls: %q", got)
	}
	// Not installed: nothing to uninstall, nothing to confirm. Starting it again installs it: that asks.
	if code, out, _ := e.run("", "daemon", "uninstall"); code != ExitOK || !strings.Contains(out, "nothing to uninstall") {
		t.Fatalf("uninstall, not installed: %d %q", code, out)
	}
	if code, _, _ := e.run("", "daemon", "start"); code != ExitForbidden {
		t.Fatalf("reinstall with saved settings off a terminal: %d", code)
	}
	nothingChanged("a refused reinstall", saved)
}

// With no daemon.env yet, start takes the daemon's settings from the environment it runs in and from hub.env (make dev's
// file), says what it saved, and takes nothing else from hub.env (#710).
func TestFirstDaemonStartCarriesTheSettingsOfTheEnvironmentAndHubEnv(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	other := realDir(t)
	hubEnv := "# make dev's settings\nexport HUB_DAEMON_HOMES=\"" + e.homeDir + "," + other + "\"\nHUB_DAEMON_SUB_AGENT_MODEL=cheap-model\n" +
		"HUB_MAX_SUB_AGENTS=3\nHUB_DAEMON_MODEL=from-hub-env\nHUB_DATABASE_URL=postgres://fake@example.test/db\n"
	if err := os.WriteFile(filepath.Join(e.config, "hub.env"), []byte(hubEnv), 0o600); err != nil {
		t.Fatal(err)
	}
	setenv(t, "HUB_DAEMON_MODEL", "from-the-environment") // the environment wins over hub.env
	code, out, errOut := e.run("yes\n", "daemon", "start", "--harness", "pi")
	if code != ExitOK {
		t.Fatalf("start: %d %q %q", code, out, errOut)
	}
	want := map[string]string{
		"HUB_SERVER": e.server, "HUB_DAEMON_HARNESS": "pi", "HUB_DAEMON_HOMES": e.homeDir + "," + other, "HUB_DAEMON_SUB_AGENT_MODEL": "cheap-model",
		"HUB_DAEMON_MODEL": "from-the-environment", // the hub's old HUB_MAX_SUB_AGENTS is ignored (#770): the owner's setting decides
	}
	if got := e.saved(); !reflect.DeepEqual(got, want) {
		t.Fatalf("daemon.env: %v", got)
	}
	for _, say := range []string{
		"Took from hub.env: HUB_DAEMON_HOMES, HUB_DAEMON_SUB_AGENT_MODEL.",
		"HUB_DAEMON_SUB_AGENT_MODEL=cheap-model",
	} {
		if !strings.Contains(out, say) {
			t.Errorf("start didn't say %q:\n%s", say, out)
		}
	}
	if strings.Contains(out, "MAX_SUB_AGENTS") {
		t.Errorf("start took the hub's old sub-agent limit from hub.env:\n%s", out)
	}
	if strings.Contains(out, "HUB_DATABASE_URL") {
		t.Errorf("start took the database setting from hub.env:\n%s", out)
	}
}

// Once settings are saved, hub.env is not read again: start keeps what it saved.
func TestLaterDaemonStartIgnoresHubEnv(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	if code, _, errOut := e.run("yes\n", "daemon", "start", "--harness", "pi", "--home", e.homeDir); code != ExitOK {
		t.Fatalf("start: %q", errOut)
	}
	if err := os.WriteFile(filepath.Join(e.config, "hub.env"), []byte("HUB_DAEMON_SUB_AGENT_MODEL=cheap-model\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := e.run("", "daemon", "start"); code != ExitOK {
		t.Fatalf("start again: %q", errOut)
	}
	if got := e.saved(); got["HUB_DAEMON_SUB_AGENT_MODEL"] != "" {
		t.Fatalf("daemon.env: %v", got)
	}
}

// An older start recorded the PATH in daemon.env: the next start drops it and the service file changes.
func TestDaemonStartDropsTheRecordedPath(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	old := "HUB_SERVER=" + e.server + "\nHUB_DAEMON_HARNESS=pi\nHUB_DAEMON_HOMES=" + e.homeDir + "\nPATH=/usr/bin\n"
	if err := os.WriteFile(filepath.Join(e.config, "daemon.env"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := e.run("yes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("start: %q", errOut)
	}
	if got := e.saved(); got["PATH"] != "" {
		t.Fatalf("daemon.env keeps the PATH: %v", got)
	}
}

// Status shows the last failed turn from the daemon's log (#710).
func TestDaemonStatusShowsTheLastFailedTurn(t *testing.T) {
	t.Parallel()
	e := newDaemonEnv(t)
	if code, _, errOut := e.run("\nyes\n", "daemon", "start"); code != ExitOK {
		t.Fatalf("start: %q", errOut)
	}
	log := `time=2026-12-13T10:00:00Z level=WARN msg="turn failed; the item comes back when its lease expires" thread=thr_1 error="pi: the harness reported an error: Claude Code 2.1.160 does not support this model (12 bytes of output)"
time=2026-12-13T10:05:00Z level=INFO msg="turn done" thread=thr_2
`
	if err := os.WriteFile(e.fake.LogFile(), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := e.run("", "daemon", "status")
	if code != ExitOK || !strings.Contains(out, "Last failed turn: time=2026-12-13T10:00:00Z level=WARN") || !strings.Contains(out, "does not support this model") {
		t.Fatalf("status: %d %q %q", code, out, errOut)
	}
}

// With no $SHELL the service runs the daemon through /bin/sh; a path with a quote stays one word.
func TestLoginShellSpec(t *testing.T) {
	t.Parallel()
	got := loginShellSpec("", "/home/o'brien/bin/hub", nil)
	if got.Executable != "/bin/sh" || !slices.Equal(got.Args, []string{"-l", "-i", "-c", `exec '/home/o'\''brien/bin/hub' daemon run`}) {
		t.Fatalf("spec: %+v", got)
	}
}
