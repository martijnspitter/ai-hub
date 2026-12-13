package cli

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/termstatus"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestSessionReportPerState(t *testing.T) {
	t.Parallel()
	str := func(s string) *string { return &s }
	failed := client.ThreadSessionEndReasonTurnFailed
	tests := []struct {
		name string
		s    client.ThreadSession
		want string
	}{
		{"starting", client.ThreadSession{State: client.ThreadSessionStateStarting}, "\x1b]7501;state=working:app=hub:msg=dHVybiBydW5uaW5n\x1b\\"},
		{"working", client.ThreadSession{State: client.ThreadSessionStateWorking}, "\x1b]7501;state=working:app=hub:msg=dHVybiBydW5uaW5n\x1b\\"},
		{"waiting for an answer", client.ThreadSession{State: client.ThreadSessionStateWaiting}, "\x1b]7501;state=blocked:kind=question:app=hub:msg=d2FpdGluZyBmb3IgYW4gYW5zd2Vy\x1b\\"},
		{"waiting on a usage limit", client.ThreadSession{State: client.ThreadSessionStateWaiting, Note: str("paused: usage limit until 14:30 (model=default, resume_after=2026-12-12T13:30:00Z)")}, "\x1b]7501;state=blocked:app=hub:msg=dXNhZ2UgbGltaXQgdW50aWwgMTQ6MzA=\x1b\\"},
		{"waiting with a note that says more", client.ThreadSession{State: client.ThreadSessionStateWaiting, Note: str("denied: curl https://example.test")}, "\x1b]7501;state=blocked:app=hub:msg=d2FpdGluZw==\x1b\\"},
		{"idle: the turn ended", client.ThreadSession{State: client.ThreadSessionStateIdle}, "\x1b]7501;state=done:app=hub:msg=dHVybiBmaW5pc2hlZA==\x1b\\"},
		{"a failed turn", client.ThreadSession{State: client.ThreadSessionStateIdle, EndReason: &failed}, "\x1b]7501;state=error:app=hub:msg=dHVybiBmYWlsZWQ=\x1b\\"},
		{"ended", client.ThreadSession{State: client.ThreadSessionStateEnded}, "\x1b]7501;state=done:app=hub:msg=c2Vzc2lvbiBlbmRlZA==\x1b\\"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := termstatus.Encode(sessionReport(tc.s)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDaemonReportPerState(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a    daemon.Activity
		want string
	}{
		{daemon.Activity{}, "\x1b]7501;state=idle:app=hub\x1b\\"},
		{daemon.Activity{Turns: 1}, "\x1b]7501;state=working:app=hub:msg=MSB0dXJu\x1b\\"},
		{daemon.Activity{Turns: 2}, "\x1b]7501;state=working:app=hub:msg=MiB0dXJucw==\x1b\\"},
		{daemon.Activity{Turns: 2, Waiting: 1, Reason: "usage limit until 14:30"}, "\x1b]7501;state=blocked:app=hub:msg=dXNhZ2UgbGltaXQgdW50aWwgMTQ6MzA=\x1b\\"},
		{daemon.Activity{Turns: 1, Waiting: 1}, "\x1b]7501;state=blocked:app=hub:msg=d2FpdGluZw==\x1b\\"},
	} {
		if got := termstatus.Encode(daemonReport(tc.a)); got != tc.want {
			t.Errorf("%+v: got %q, want %q", tc.a, got, tc.want)
		}
	}
}

// followWithTerminal runs hub session tail --follow with stdout a terminal (or not) and returns what it wrote.
func followWithTerminal(t *testing.T, tty bool, extra ...string) string {
	t.Helper()
	id, home := tailFixture(t)
	putPiTranscript(t, home, "pi.jsonl")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sys := testSystem(t, false)
	sys.isTerminal = func(io.Writer) bool { return tty }
	var out, errOut syncBuffer
	done := make(chan int, 1)
	go func() {
		done <- runWith(ctx, sys, append([]string{"session", "tail", id, "--follow"}, extra...), strings.NewReader(""), &out, &errOut)
	}()
	waitFor(t, &out, "Done.")
	cancel()
	if code := <-done; code != ExitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	return out.String()
}

func TestFollowingASessionOnATerminalReportsItsState(t *testing.T) {
	out := followWithTerminal(t, true)
	// The session was just started: working. Cancelled while working, the record is cleared.
	if !strings.Contains(out, "\x1b]7501;state=working:app=hub:msg=dHVybiBydW5uaW5n\x1b\\") || !strings.HasSuffix(out, "\x1b]7501;state=clear\x1b\\") {
		t.Fatalf("no state reported: %q", out)
	}
	if strings.Contains(out, "private thoughts") {
		t.Fatalf("a transcript leaked: %q", out)
	}
}

func TestFollowingASessionWritesNothingWhenStdoutIsNotATerminal(t *testing.T) {
	if out := followWithTerminal(t, false); strings.Contains(out, "7501") {
		t.Fatalf("wrote the program status to a pipe: %q", out)
	}
}

func TestFollowingASessionWritesNothingWithHubNoProgramStatus(t *testing.T) {
	setenv(t, termstatus.Off, "1")
	if out := followWithTerminal(t, true); strings.Contains(out, "7501") {
		t.Fatalf("wrote the program status although it is off: %q", out)
	}
}

func TestFollowingASessionWritesNothingWithJSON(t *testing.T) {
	if out := followWithTerminal(t, true, "--json"); strings.Contains(out, "7501") {
		t.Fatalf("wrote the program status into --json output: %q", out)
	}
}
