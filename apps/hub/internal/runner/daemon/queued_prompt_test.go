package daemon_test

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The note a turn gets when messages arrived during the previous one (#367): read them first.
func TestTheQueuedNoteSaysToReadWhatArrivedFirst(t *testing.T) {
	t.Parallel()
	p := daemon.ClaudeCode.WithQueuedNote(daemon.ClaudeCode.Prompt("msg_1", "spc_1", daemon.Resumed), "msg_1")
	for _, want := range []string{"messages arrived during your previous turn", "read them first", "`hub read msg_1 --new`"} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt lacks %q: %s", want, p)
		}
	}
}

// Given a turn that runs, when a follow-up arrives in the thread, then the next turn starts with the note and the
// first turn did not have it.
func TestAMessageDuringATurnMakesTheNextTurnReadItFirst(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	held, release := hold(t)
	cfg := r.config(daemon.Pi, held)
	run(t, cfg)

	a := dm(t, r.anna, "anna/agent", "Thread A")
	eventually(t, "the first turn runs", func() bool {
		s := sessions(t, r.anna, a.ThreadId)
		return len(s) == 1 && s[0].State == client.ThreadSessionStateWorking
	})
	more := reply(t, r.anna, a.ThreadId, "One more thing")
	eventually(t, "the daemon took the follow-up while the turn runs", func() bool {
		st := itemState(t, r.agent, more.Id)
		return st == client.InboxItemStateDelivered || st == client.InboxItemStateAcked
	})
	release()
	eventually(t, "both turns ran", func() bool { return len(r.turnsIn(t, a.ThreadId)) == 2 })
	turns := r.turnsIn(t, a.ThreadId)
	const note = "messages arrived during your previous turn"
	if strings.Contains(turns[0].Prompt, note) || !strings.Contains(turns[1].Prompt, note) {
		t.Fatalf("the notes: first %q, second %q", turns[0].Prompt, turns[1].Prompt)
	}
}
