package cli

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub whoami` with a session token says the session, its mode, the scope and who triggered the turn (ADR-0034, #276).
func TestWhoamiSaysWhatASessionTokenIsLimitedTo(t *testing.T) {
	t.Parallel()
	mode, runner := client.WakeModeTalk, "run_1"
	thread, trigger := "msg_root", []string{"usr_carol"}
	me := &client.Me{Via: &client.Via{RunnerId: &runner}, Session: &client.MeSession{
		Scope: client.MeSessionScopeThread, SessionId: "ses_abc", Mode: &mode, ThreadId: &thread, TriggerActorIds: &trigger,
	}}
	got := sessionLines(me)
	for _, want := range []string{"session ses_abc (talk mode) on runner run_1", "scope thread: thread msg_root", "triggered by usr_carol"} {
		if !strings.Contains(got, want) {
			t.Errorf("whoami lacks %q:\n%s", want, got)
		}
	}
	if sessionLines(&client.Me{}) != "" {
		t.Errorf("a token without a session has session lines")
	}
}

func TestBylineNamesTheSession(t *testing.T) {
	t.Parallel()
	harness, id := "pi", "ses_01jd7k6n9fexbr5q2w8y3zt4hs"
	m := client.Message{Via: &client.Via{Harness: &harness, SessionId: &id}}
	if got := byline(m); !strings.Contains(got, "pi · session 3zt4hs") {
		t.Errorf("byline = %q", got)
	}
}
