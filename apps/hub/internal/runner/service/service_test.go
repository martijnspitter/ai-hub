package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// recorder stands in for launchctl, systemctl and loginctl: it records every argv and answers from a table. Nothing
// here ever runs a real service manager.
type recorder struct {
	mu      sync.Mutex
	calls   []string
	answers map[string]answer // by the argv's prefix
}

type answer struct {
	out string
	err error
}

func (r *recorder) exec(_ context.Context, name string, args ...string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	argv := strings.Join(append([]string{name}, args...), " ")
	r.calls = append(r.calls, argv)
	best := ""
	for prefix := range r.answers {
		if strings.HasPrefix(argv, prefix) && len(prefix) > len(best) {
			best = prefix
		}
	}
	if best == "" {
		return nil, nil
	}
	return []byte(r.answers[best].out), r.answers[best].err
}

func (r *recorder) took() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := slices.Clone(r.calls)
	r.calls = nil
	return out
}

var errExit = errors.New("exit status 113")

func newManager(t *testing.T, goos string) (Manager, *recorder, string) {
	t.Helper()
	home := t.TempDir()
	r := &recorder{answers: map[string]answer{}}
	m, err := New(Env{GOOS: goos, Home: home, UID: 501, User: "anna", Exec: r.exec, Pause: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m, r, home
}

var spec = Spec{
	Executable: "/Users/anna/go/bin/hub", Args: []string{"daemon", "run"},
	Env: map[string]string{"PATH": "/opt/homebrew/bin:/usr/bin:/bin", MarkerEnv: "1", "HUB_CONFIG_DIR": "/tmp/a & b"},
}

func TestLaunchdInstallsStartsAndStops(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	m, r, home := newManager(t, "darwin")
	if m.File() != filepath.Join(home, "Library/LaunchAgents/ai-hub.daemon.plist") || m.LogFile() != filepath.Join(home, "Library/Logs/ai-hub/daemon.log") {
		t.Fatalf("paths: %s %s", m.File(), m.LogFile())
	}
	if st, _ := m.Status(ctx); st.State != NotInstalled {
		t.Fatalf("before: %+v", st)
	}
	r.answers["launchctl print"] = answer{err: errExit} // not loaded
	if m.Current(spec) {
		t.Fatal("not installed, yet current")
	}
	changed, err := m.Install(ctx, spec)
	if err != nil || !changed || !m.Current(spec) {
		t.Fatalf("install: %v %v", changed, err)
	}
	plist, _ := os.ReadFile(m.File())
	for _, want := range []string{
		"<string>ai-hub.daemon</string>", "<string>/Users/anna/go/bin/hub</string>\n\t\t<string>daemon</string>\n\t\t<string>run</string>",
		"<key>PATH</key>\n\t\t<string>/opt/homebrew/bin:/usr/bin:/bin</string>", "<string>/tmp/a &amp; b</string>",
		"<key>RunAtLoad</key>\n\t<true/>", "<key>SuccessfulExit</key>\n\t\t<false/>", "<integer>30</integer>",
		"<key>StandardErrorPath</key>\n\t<string>" + m.LogFile() + "</string>",
	} {
		if !strings.Contains(string(plist), want) {
			t.Errorf("the plist lacks %q:\n%s", want, plist)
		}
	}
	if label, program := readPlist(plist); label != Label || program != "/Users/anna/go/bin/hub daemon run" {
		t.Errorf("our plist reads as %q %q", label, program)
	}
	if st, _ := m.Status(ctx); st.State != Stopped {
		t.Fatalf("installed, not loaded: %+v", st)
	}
	r.took()

	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if got := r.took(); !slices.Equal(got, []string{"launchctl print gui/501/ai-hub.daemon", "launchctl bootstrap gui/501 " + m.File()}) {
		t.Fatalf("start: %q", got)
	}

	r.answers["launchctl print"] = answer{out: "gui/501/ai-hub.daemon = {\n\tstate = running\n\tpid = 4242\n}\n"}
	if st, _ := m.Status(ctx); st.State != Running || st.PID != 4242 {
		t.Fatalf("running: %+v", st)
	}
	if changed, err := m.Install(ctx, spec); err != nil || changed {
		t.Fatalf("the same spec again: %v %v", changed, err)
	}
	r.took()
	if err := m.Restart(ctx); err != nil {
		t.Fatal(err)
	}
	if got := r.took(); !slices.Equal(got, []string{"launchctl print gui/501/ai-hub.daemon", "launchctl kickstart -k gui/501/ai-hub.daemon"}) {
		t.Fatalf("restart: %q", got)
	}
	// A new spec while loaded: launchd keeps what it loaded, so the old definition is unloaded first.
	other := spec
	other.Env = map[string]string{"PATH": "/usr/bin"}
	if m.Current(other) {
		t.Fatal("another spec is current")
	}
	if changed, err := m.Install(ctx, other); err != nil || !changed {
		t.Fatalf("a new spec: %v %v", changed, err)
	}
	if got := r.took(); !slices.Equal(got, []string{"launchctl print gui/501/ai-hub.daemon", "launchctl bootout gui/501/ai-hub.daemon"}) {
		t.Fatalf("install over a loaded one: %q", got)
	}
	if err := m.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if got := r.took(); !slices.Equal(got, []string{"launchctl print gui/501/ai-hub.daemon", "launchctl bootout gui/501/ai-hub.daemon"}) {
		t.Fatalf("stop: %q", got)
	}
	if err := m.Uninstall(ctx); err != nil || fileExists(m.File()) {
		t.Fatalf("uninstall: %v", err)
	}
	if st, _ := m.Status(ctx); st.State != NotInstalled {
		t.Fatalf("after uninstall: %+v", st)
	}
}

// A bootstrap right after a bootout can fail while launchd tears the old job down: start tries again.
func TestLaunchdStartRetriesABootstrap(t *testing.T) {
	t.Parallel()
	m, r, _ := newManager(t, "darwin")
	r.answers["launchctl print"] = answer{err: errExit}
	r.answers["launchctl bootstrap"] = answer{out: "Bootstrap failed: 5: Input/output error", err: errExit}
	err := m.Start(t.Context())
	if err == nil || !strings.Contains(err.Error(), "Input/output error") {
		t.Fatalf("start: %v", err)
	}
	if n := len(r.took()); n != 6 {
		t.Fatalf("calls: %d", n)
	}
}

func TestSystemdInstallsStartsAndStops(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	m, r, home := newManager(t, "linux")
	if m.File() != filepath.Join(home, ".config/systemd/user/ai-hub-daemon.service") || m.LogFile() != filepath.Join(home, ".local/state/ai-hub/daemon.log") {
		t.Fatalf("paths: %s %s", m.File(), m.LogFile())
	}
	weird := spec
	weird.Env = map[string]string{"PATH": `/opt/50%/bin:/usr/bin`, "HUB_CONFIG_DIR": `/tmp/"q"`}
	weird.Executable = "/home/anna/$bin/hub"
	if m.Current(weird) {
		t.Fatal("not installed, yet current")
	}
	if changed, err := m.Install(ctx, weird); err != nil || !changed || !m.Current(weird) || m.Current(spec) {
		t.Fatalf("install: %v %v", changed, err)
	}
	unit, _ := os.ReadFile(m.File())
	for _, want := range []string{
		`ExecStart="/home/anna/$$bin/hub" "daemon" "run"`, `Environment="PATH=/opt/50%%/bin:/usr/bin"`, `Environment="HUB_CONFIG_DIR=/tmp/\"q\""`,
		"Restart=on-failure\nRestartSec=30", "StandardOutput=append:" + m.LogFile(), "WantedBy=default.target",
	} {
		if !strings.Contains(string(unit), want) {
			t.Errorf("the unit lacks %q:\n%s", want, unit)
		}
	}
	if got := r.took(); !slices.Equal(got, []string{"systemctl --user daemon-reload"}) {
		t.Fatalf("install: %q", got)
	}
	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if got := r.took(); !slices.Equal(got, []string{"systemctl --user enable --now ai-hub-daemon.service"}) {
		t.Fatalf("start: %q", got)
	}
	r.answers["systemctl --user show"] = answer{out: "ActiveState=active\nMainPID=777\n"}
	if st, _ := m.Status(ctx); st.State != Running || st.PID != 777 {
		t.Fatalf("running: %+v", st)
	}
	r.answers["systemctl --user show"] = answer{out: "ActiveState=failed\nMainPID=0\n"}
	if st, _ := m.Status(ctx); st.State != Stopped {
		t.Fatalf("failed: %+v", st)
	}
	r.took()
	_ = m.Restart(ctx)
	_ = m.Stop(ctx)
	if got := r.took(); !slices.Equal(got, []string{
		"systemctl --user enable ai-hub-daemon.service", "systemctl --user restart ai-hub-daemon.service", "systemctl --user stop ai-hub-daemon.service",
	}) {
		t.Fatalf("restart, stop: %q", got)
	}
	if err := m.Uninstall(ctx); err != nil || fileExists(m.File()) {
		t.Fatalf("uninstall: %v", err)
	}
	if got := r.took(); !slices.Equal(got, []string{"systemctl --user disable --now ai-hub-daemon.service", "systemctl --user daemon-reload"}) {
		t.Fatalf("uninstall: %q", got)
	}
}

func TestSystemdSaysWhenItNeedsLingering(t *testing.T) {
	t.Parallel()
	m, r, _ := newManager(t, "linux")
	r.answers["loginctl show-user anna"] = answer{out: "Linger=no\n"}
	if notes := m.Notes(t.Context()); len(notes) != 1 || !strings.Contains(notes[0], "loginctl enable-linger anna") {
		t.Fatalf("no linger: %q", notes)
	}
	r.answers["loginctl show-user anna"] = answer{out: "Linger=yes\n"}
	if notes := m.Notes(t.Context()); len(notes) != 0 {
		t.Fatalf("linger: %q", notes)
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A hand-written launchd agent that runs hub daemon is found, loaded or only installed, with the commands that remove it.
func TestOtherLaunchdAgentsAreFoundRunningOrInstalled(t *testing.T) {
	t.Parallel()
	m, rec, home := newManager(t, "darwin")
	agents := filepath.Join(home, "Library/LaunchAgents")
	writeFile(t, agents, "nl.example.hub-daemon.plist", `<?xml version="1.0"?><plist version="1.0"><dict>
<key>Label</key><string>nl.example.hub-daemon</string>
<key>ProgramArguments</key><array><string>/Users/anna/go/bin/hub</string><string>daemon</string><string>--harness</string><string>pi</string></array>
</dict></plist>`)
	writeFile(t, agents, "sh.plist", `<plist><dict><key>Label</key><string>sh-wrapper</string><key>ProgramArguments</key><array>
<string>/bin/sh</string><string>-c</string><string>cd ~/src &amp;&amp; exec hub daemon --harness pi</string></array></dict></plist>`)
	writeFile(t, agents, "com.example.other.plist", `<plist><dict><key>Label</key><string>com.example.other</string><key>Program</key><string>/usr/local/bin/hubris</string></dict></plist>`)
	if _, err := m.Install(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	rec.took()
	// nl.example.hub-daemon is loaded; sh-wrapper is not (launchctl print fails).
	rec.answers = map[string]answer{"launchctl print gui/501/sh-wrapper": {err: errExit}}
	others, err := m.Others(t.Context())
	if err != nil || len(others) != 2 || others[0].Name != "nl.example.hub-daemon" || others[1].Name != "sh-wrapper" {
		t.Fatalf("others: %+v %v", others, err)
	}
	if !others[0].Running || others[1].Running {
		t.Fatalf("running: %+v", others)
	}
	if !slices.Equal(others[0].Remove, []string{"launchctl bootout gui/501/nl.example.hub-daemon", "rm " + filepath.Join(agents, "nl.example.hub-daemon.plist")}) {
		t.Fatalf("remove running: %q", others[0].Remove)
	}
	if !slices.Equal(others[1].Remove, []string{"rm " + filepath.Join(agents, "sh.plist")}) {
		t.Fatalf("remove installed: %q", others[1].Remove)
	}
	if got := rec.took(); !slices.Equal(got, []string{"launchctl print gui/501/nl.example.hub-daemon", "launchctl print gui/501/sh-wrapper"}) {
		t.Fatalf("calls: %q", got)
	}
}

func TestNoOtherServicesAreFoundWhenNoneRunsHubDaemon(t *testing.T) {
	t.Parallel()
	m, rec, home := newManager(t, "darwin")
	if others, err := m.Others(t.Context()); err != nil || len(others) != 0 {
		t.Fatalf("no folder: %+v %v", others, err)
	}
	writeFile(t, filepath.Join(home, "Library/LaunchAgents"), "x.plist", `<plist><dict><key>Label</key><string>x</string><key>Program</key><string>/usr/local/bin/hubris</string></dict></plist>`)
	lm, _, lhome := newManager(t, "linux")
	writeFile(t, filepath.Join(lhome, ".config/systemd/user"), "web.service", "[Service]\nExecStart=/usr/bin/hub-server serve\n")
	if others, err := m.Others(t.Context()); err != nil || len(others) != 0 {
		t.Fatalf("launchd: %+v %v", others, err)
	}
	if others, err := lm.Others(t.Context()); err != nil || len(others) != 0 {
		t.Fatalf("systemd: %+v %v", others, err)
	}
	if got := rec.took(); len(got) != 0 {
		t.Fatalf("calls: %q", got)
	}
}

func TestOtherSystemdUnitsAreFoundActiveOrInstalled(t *testing.T) {
	t.Parallel()
	lm, rec, lhome := newManager(t, "linux")
	units := filepath.Join(lhome, ".config/systemd/user")
	writeFile(t, units, "my-hub.service", "[Service]\nExecStart=/home/anna/bin/hub daemon --harness pi\n")
	writeFile(t, units, "old-hub.service", "[Service]\nExecStart=/home/anna/bin/hub daemon --harness pi\n")
	writeFile(t, units, "web.service", "[Service]\nExecStart=/usr/bin/hub-server serve\n")
	rec.answers = map[string]answer{"systemctl --user is-active --quiet old-hub.service": {err: errExit}}
	others, err := lm.Others(t.Context())
	if err != nil || len(others) != 2 || others[0].Name != "my-hub.service" || others[1].Name != "old-hub.service" {
		t.Fatalf("units: %+v %v", others, err)
	}
	if !others[0].Running || others[1].Running {
		t.Fatalf("running: %+v", others)
	}
	if !slices.Equal(others[0].Remove, []string{"systemctl --user disable --now my-hub.service", "rm " + filepath.Join(units, "my-hub.service"), "systemctl --user daemon-reload"}) {
		t.Fatalf("remove active: %q", others[0].Remove)
	}
	if !slices.Equal(others[1].Remove, []string{"rm " + filepath.Join(units, "old-hub.service"), "systemctl --user daemon-reload"}) {
		t.Fatalf("remove installed: %q", others[1].Remove)
	}
	if got := rec.took(); !slices.Equal(got, []string{"systemctl --user is-active --quiet my-hub.service", "systemctl --user is-active --quiet old-hub.service"}) {
		t.Fatalf("calls: %q", got)
	}
}

func TestOtherSystemsAreUnsupported(t *testing.T) {
	t.Parallel()
	if _, err := New(Env{GOOS: "windows", Home: t.TempDir()}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("windows: %v", err)
	}
}

func TestOneDaemonHoldsARunnersLock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := LockPath(dir, "https://hub.acme.test")
	if path == LockPath(dir, "http://127.0.0.1:8080") || filepath.Dir(path) != dir {
		t.Fatalf("lock paths: %s", path)
	}
	if h, err := Held(path); h != nil || err != nil {
		t.Fatalf("nobody yet: %+v %v", h, err)
	}
	lock, other, err := Acquire(path, Holder{PID: 4242, Service: true})
	if err != nil || other != nil {
		t.Fatalf("acquire: %+v %v", other, err)
	}
	if h, err := Held(path); err != nil || h == nil || *h != (Holder{PID: 4242, Service: true}) {
		t.Fatalf("held: %+v %v", h, err)
	}
	second, other, err := Acquire(path, Holder{PID: 99})
	if err != nil || second != nil || other == nil || other.PID != 4242 || !other.Service || !strings.Contains(other.Describe(), "background daemon (pid 4242)") {
		t.Fatalf("a second daemon: %+v %v", other, err)
	}
	lock.Release()
	if h, _ := Held(path); h != nil {
		t.Fatalf("released: %+v", h)
	}
	again, other, err := Acquire(path, Holder{PID: 99})
	if err != nil || other != nil {
		t.Fatalf("after release: %+v %v", other, err)
	}
	again.Release()
}
