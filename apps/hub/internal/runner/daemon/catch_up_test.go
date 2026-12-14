package daemon_test

import (
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Given an agent thread whose session sat idle past FreshFor, when someone writes in it again, then the new session is
// told to catch up (#285); the first wake of a thread and a resumed session get their own prompts.
func TestANewSessionOnAnOngoingThreadIsToldToCatchUp(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.ClaudeCode)
	clk := newClock()
	cfg.FreshFor, cfg.Now = time.Hour, clk.Now
	run(t, cfg)

	question := dm(t, r.anna, "anna/agent", "Start on the migration")
	eventually(t, "the first wake ran", func() bool { return len(r.turnsIn(t, question.ThreadId)) == 1 })
	first := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, question.ThreadId) })
	if first.Prompt != daemon.ClaudeCode.WorkPrompt(question.ThreadId, question.ChannelId, "", daemon.FirstWake) || first.Resumed {
		t.Fatalf("the first wake of a thread: %+v", first)
	}

	// The turn is over once its session is idle: a reply sooner arrives during the turn and adds a "messages arrived" note.
	eventually(t, "the first session is idle", func() bool {
		s := sessions(t, r.anna, question.ThreadId)
		return len(s) == 1 && s[0].State == client.ThreadSessionStateIdle
	})
	clk.advance(2 * time.Hour) // the session sat idle past FreshFor: nobody resumes it
	reply(t, r.anna, question.ThreadId, "Where do you stand?")
	eventually(t, "the second turn ran", func() bool { return len(r.turnsIn(t, question.ThreadId)) == 2 })
	second := r.turnsIn(t, question.ThreadId)[1]
	want := daemon.ClaudeCode.WorkPrompt(question.ThreadId, question.ChannelId, "", daemon.NewOnOngoing)
	if second.Resumed || second.Session == first.Session || second.Prompt != want {
		t.Fatalf("a new session on a thread with replies: %+v", second)
	}
	for _, s := range []string{"new session for an ongoing thread", "`hub memory`", "`hub read " + question.ThreadId + " --tail 40`", "--after"} {
		if !strings.Contains(second.Prompt, s) {
			t.Fatalf("the catch-up prompt lacks %q: %s", s, second.Prompt)
		}
	}
}
