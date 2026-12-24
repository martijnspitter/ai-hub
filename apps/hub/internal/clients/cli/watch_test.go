package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// syncBuffer is a bytes.Buffer that a running command writes to while the test reads it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// startWatch runs `hub watch args…` until the returned stop func cancels it, which returns its exit code.
func startWatch(t *testing.T, args ...string) (stdout, stderr *syncBuffer, stop func() int) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	out, errOut := &syncBuffer{}, &syncBuffer{}
	code := make(chan int, 1)
	go func() {
		code <- runWith(ctx, testSystem(t, false), append([]string{"watch"}, args...), strings.NewReader(""), out, errOut)
	}()
	stopped := false
	var exit int
	stop = func() int {
		if !stopped {
			stopped = true
			cancel()
			exit = <-code
		}
		return exit
	}
	t.Cleanup(func() { stop() })
	return out, errOut, stop
}

// waitFor polls out until it contains want.
func waitFor(t *testing.T, out *syncBuffer, want string) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second) // a ceiling for a hang, not pacing: CI under load is slow
	for !strings.Contains(out.String(), want) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %q in:\n%s", want, out.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWatchPrintsNewMessagesLive(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	for _, ch := range []string{"dev", "random"} {
		if code, _, errOut := run(t, "channels", "create", ch); code != ExitOK {
			t.Fatalf("create %s: %s", ch, errOut)
		}
	}

	channel, _, stopChannel := startWatch(t, "#dev")
	waitFor(t, channel, "Watching #dev (Ctrl-C to stop)")

	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	setenv(t, "HUB_HARNESS", "claude-code")
	setenv(t, "HUB_SESSION_LABEL", "#9 watch")
	_, out, _ := run(t, "post", "dev", "Starting on #9.")
	thread := threadID.FindString(out)
	waitFor(t, channel, "Anna's agent (@anna/agent) · claude-code · #9 watch · ")
	waitFor(t, channel, "new thread "+thread+"\n  Starting on #9.\n")

	jsonOut, jsonBanner, stopJSON := startWatch(t, thread, "--json")
	thread1, _, stopThread := startWatch(t, thread)
	waitFor(t, thread1, "Watching thread "+thread+" in #dev")
	waitFor(t, jsonBanner, "Watching thread "+thread) // with --json the banner goes to stderr

	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_HARNESS", "")
	setenv(t, "HUB_SESSION_LABEL", "")
	run(t, "post", "random", "Elsewhere.")
	run(t, "reply", thread, "Line one\nline two")
	waitFor(t, channel, "reply in "+thread+"\n  Line one\n  line two\n")
	waitFor(t, thread1, "Anna (@anna) · ")
	waitFor(t, jsonOut, "Line one")

	if strings.Contains(channel.String(), "Elsewhere.") {
		t.Fatalf("watching #dev printed a message from #random:\n%s", channel.String())
	}
	if strings.Contains(thread1.String(), "Starting on #9.") || strings.Contains(thread1.String(), "reply in") {
		t.Fatalf("watching a thread printed something else:\n%s", thread1.String())
	}
	lines := strings.Split(strings.TrimSpace(jsonOut.String()), "\n")
	var e struct {
		Seq     int64          `json:"seq"`
		Type    string         `json:"type"`
		Payload map[string]any `json:"payload"`
	}
	if len(lines) != 1 || json.Unmarshal([]byte(lines[0]), &e) != nil || e.Type != "message.posted" ||
		e.Payload["thread_id"] != thread || e.Seq == 0 {
		t.Fatalf("watch --json: %q", jsonOut.String())
	}

	for name, stop := range map[string]func() int{"channel": stopChannel, "thread": stopThread, "json": stopJSON} {
		if code := stop(); code != ExitOK {
			t.Fatalf("stopping the %s watch: exit %d, want 0", name, code)
		}
	}
}

func TestWatchUnknownTargetFails(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "watch", "nope"); code != ExitNotFound || !strings.Contains(errOut, "hint:") {
		t.Fatalf("watch nope: %d %q", code, errOut)
	}
}

// serveHubAt runs a hub on addr ("127.0.0.1:0" for any port) against databaseURL until stop is called.
func serveHubAt(t *testing.T, databaseURL, addr string) (base string, stop func()) {
	t.Helper()
	return serveHubWrapped(t, databaseURL, addr, nil)
}

// sniffListener flags when a client has sent a request whose bytes contain needle, so a test can wait on the hub
// having received it instead of sleeping.
type sniffListener struct {
	net.Listener
	needle []byte
	seen   atomic.Bool
}

type sniffConn struct {
	net.Conn
	l *sniffListener
}

func (l *sniffListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	return sniffConn{c, l}, err
}

func (c sniffConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if bytes.Contains(b[:n], c.l.needle) {
		c.l.seen.Store(true)
	}
	return n, err
}

// serveHubWrapped is serveHubAt with the listener passed through wrap (when not nil).
func serveHubWrapped(t *testing.T, databaseURL, addr string, wrap func(net.Listener) net.Listener) (base string, stop func()) {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = databaseURL
	cfg.DataDir = t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), withEmbedded(t))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if wrap != nil {
		ln = wrap(ln)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	var once sync.Once
	stop = func() {
		once.Do(func() {
			cancel()
			if err := <-done; err != nil {
				t.Error(err)
			}
			s.Close()
		})
	}
	t.Cleanup(stop)
	return "http://" + ln.Addr().String(), stop
}

func TestWatchReconnectsAndResumesAfterTheHubRestarts(t *testing.T) {
	// Not parallel: the restarted hub takes back the port it had, which a parallel test's hub could have taken meanwhile.
	databaseURL := testpg.Database(t)
	base, stop := serveHubAt(t, databaseURL, "127.0.0.1:0")
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", base)
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	out, errOut, stopWatch := startWatch(t, "dev")
	waitFor(t, out, "Watching #dev")
	run(t, "post", "dev", "Before the restart.")
	waitFor(t, out, "Before the restart.")

	stop()
	waitFor(t, errOut, "reconnecting in")
	serveHubAt(t, databaseURL, strings.TrimPrefix(base, "http://"))
	run(t, "post", "dev", "While it was reconnecting.")
	run(t, "post", "dev", "After the restart.")
	waitFor(t, out, "After the restart.")

	got := out.String()
	if strings.Count(got, "Before the restart.") != 1 || strings.Count(got, "While it was reconnecting.") != 1 ||
		strings.Index(got, "While it was reconnecting.") > strings.Index(got, "After the restart.") {
		t.Fatalf("want each message once and in order:\n%s", got)
	}
	if code := stopWatch(); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
}

// fakeNotifyTools puts stand-ins for the desktop notification tools first on PATH; each appends its arguments, one
// per line, to the returned log.
func fakeNotifyTools(t *testing.T) (log string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("desktop notifications use macOS or Linux tools")
	}
	dir := t.TempDir()
	log = filepath.Join(dir, "notifications.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"" + log + "\"\n"
	for _, name := range []string{"terminal-notifier", "notify-send"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func TestWatchNotifyRaisesADesktopNotificationForNewInboxItems(t *testing.T) {
	log := fakeNotifyTools(t)
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")

	out, _, stop := startWatch(t, "#dev", "--notify")
	waitFor(t, out, "Watching #dev (Ctrl-C to stop)")

	dm, err := bob.CreateDirectConversationWithResponse(t.Context(), &client.CreateDirectConversationParams{IdempotencyKey: "dm-1"},
		client.CreateDirectConversationRequest{Participants: []string{"anna"}})
	if err != nil || dm.JSON201 == nil {
		t.Fatalf("direct conversation: %v", err)
	}
	if resp, err := bob.PostDirectMessageWithResponse(t.Context(), dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: "dm-2"},
		client.PostMessageRequest{Body: "Lunch?\nAt noon."}); err != nil || resp.JSON201 == nil {
		t.Fatalf("direct message: %v", err)
	}

	deadline := time.Now().Add(60 * time.Second) // a ceiling for a hang, not pacing: CI under load is slow
	for {
		got, _ := os.ReadFile(log)
		if strings.Contains(string(got), "Bob sent you a message\n") {
			if !strings.Contains(string(got), "Lunch? At noon.\n") {
				t.Fatalf("the notification previews the message on one line:\n%s", got)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no desktop notification; tool log:\n%s", got)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if strings.Contains(out.String(), "Lunch?") {
		t.Fatalf("the direct message isn't in #dev, so watch doesn't print it:\n%s", out.String())
	}
	if code := stop(); code != ExitOK {
		t.Fatalf("stop: exit %d", code)
	}
}

func TestNotifyWithoutAToolIsAUsageError(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{{"watch", "dev", "--notify"}} {
		code, _, errOut := run(t, args...)
		if code != ExitUsage || !strings.Contains(errOut, "desktop notifications aren't available") || !strings.Contains(errOut, "hint:") {
			t.Errorf("%v: exit %d\n%s", args, code, errOut)
		}
	}
}

// hub watch prints an edit and a deletion as one line each (#129), with the termsafe rules; a thread watch sees only
// its own.
func TestWatchShowsEditsAndDeletions(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	run(t, "channels", "create", "dev")
	agentToken := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agentToken)
	_, out, _ := run(t, "post", "dev", "Working on #9.")
	thread := threadID.FindString(out)
	_, out, _ = run(t, "reply", thread, "A typo", "--json")
	reply := ""
	for _, id := range threadID.FindAllString(out, -1) {
		if id != thread {
			reply = id
		}
	}
	if reply == "" {
		t.Fatalf("hub reply printed no message id: %s", out)
	}
	_, out, _ = run(t, "post", "dev", "Another thread")
	other := threadID.FindString(out)

	setenv(t, "HUB_TOKEN", "")
	channel, _, stopChannel := startWatch(t, "#dev")
	waitFor(t, channel, "Watching #dev")
	inThread, _, stopThread := startWatch(t, thread)
	waitFor(t, inThread, "Watching thread "+thread)

	setenv(t, "HUB_TOKEN", agentToken)
	if code, _, errOut := run(t, "edit", thread, "Done with #9: \x1b[31mgreen\x1b[0m\nsecond line"); code != ExitOK {
		t.Fatalf("hub edit: %s", errOut)
	}
	if code, _, errOut := run(t, "delete", reply); code != ExitOK {
		t.Fatalf("hub delete: %s", errOut)
	}
	if code, _, errOut := run(t, "edit", other, "Elsewhere, edited"); code != ExitOK {
		t.Fatalf("hub edit other: %s", errOut)
	}

	edited := thread + " edited by Anna's agent (@anna/agent) · "
	waitFor(t, channel, edited)
	waitFor(t, channel, ": Done with #9: <U+001B>[31mgreen<U+001B>[0m …\n")
	waitFor(t, channel, reply+" (reply in "+thread+") deleted by Anna's agent (@anna/agent) · ")
	waitFor(t, channel, other+" edited by")
	waitFor(t, inThread, edited)
	waitFor(t, inThread, reply+" deleted by Anna's agent (@anna/agent) · ")
	stopChannel()
	stopThread()
	if strings.Contains(inThread.String(), other) || strings.Contains(channel.String(), "\x1b") {
		t.Fatalf("the thread watch printed another thread, or an escape reached the terminal:\n%s", inThread.String())
	}
}

// The terminal UI was removed (#516): `hub tui` is an unknown command.
func TestTUICommandIsGone(t *testing.T) {
	t.Parallel()
	code, _, errOut := run(t, "tui")
	if code == ExitOK || !strings.Contains(errOut, "unknown command") {
		t.Fatalf("hub tui: exit %d\n%s", code, errOut)
	}
}
