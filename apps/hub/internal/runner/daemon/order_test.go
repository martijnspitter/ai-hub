package daemon_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/transcript"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The soft check of #608: after a turn a person's message started, the daemon reads the turn's order of events from the
// harness's own transcript. Recorded transcripts (testdata/order) stand in for what pi and Claude Code keep.

// orderConfig is a daemon whose fake harness keeps the recorded transcript fixture, where the daemon's check looks.
func orderConfig(t *testing.T, r rig, recipe daemon.Recipe, fixture string) daemon.Config {
	t.Helper()
	root := realTempDir(t)
	fixturePath, err := filepath.Abs(filepath.Join("testdata", "order", recipe.Harness+"-"+fixture+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := r.config(recipe, "FAKE_HARNESS_TRANSCRIPT="+fixturePath, "FAKE_HARNESS_TRANSCRIPT_ROOT="+root)
	cfg.Transcripts = transcript.Roots{ClaudeDir: filepath.Join(root, "claude"), PiAgentDir: filepath.Join(root, "pi-agent")}
	return cfg
}

func sessionsOf(t *testing.T, c *client.ClientWithResponses, thread string) []client.ThreadSession {
	t.Helper()
	states := []client.ThreadSessionState{client.ThreadSessionStateStarting, client.ThreadSessionStateWorking, client.ThreadSessionStateWaiting, client.ThreadSessionStateIdle, client.ThreadSessionStateEnded}
	resp, err := c.ListThreadSessionsWithResponse(context.Background(), &client.ListThreadSessionsParams{State: &states, ThreadId: &thread})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("list_thread_sessions: %v %s", err, resp.Body)
	}
	return resp.JSON200.Data
}

// actedNote is the session's quiet note once its turn is over (idle): the count and the tool, or 0.
func actedNote(t *testing.T, r rig, thread string) (int, string) {
	t.Helper()
	var s client.ThreadSession
	eventually(t, "the turn's session is idle", func() bool {
		list := sessionsOf(t, r.anna, thread)
		if len(list) != 1 || list[0].State != client.ThreadSessionStateIdle {
			return false
		}
		s = list[0]
		return true
	})
	if s.ActedBeforeSaying == nil {
		return 0, ""
	}
	tool := ""
	if s.ActedBeforeSayingTool != nil {
		tool = *s.ActedBeforeSayingTool
	}
	return *s.ActedBeforeSaying, tool
}

// A person's message starts a turn; what the harness did first decides whether its session gets the note. The same
// with both harnesses' transcripts.
func TestAPersonTriggeredTurnThatActedBeforeSayingGetsAQuietNote(t *testing.T) {
	t.Parallel()
	for _, recipe := range []daemon.Recipe{daemon.Pi, daemon.ClaudeCode} {
		for _, c := range []struct {
			fixture string
			count   int
			tool    string
		}{
			{"reply-then-edit", 0, ""},        // said first, then acted: no note
			{"reply-inside-then-edit", 0, ""}, // replied to another message of the thread: its output says where it went
			{"edit-then-reply", 1, "Edit"},    // acted first
			{"readonly-then-reply", 0, ""},    // only reading (read, git status, hub read, grep) before the reply
			{"command-then-reply", 1, "Bash"}, // `make check` is not read-only, even after `hub read` in one command line
		} {
			t.Run(recipe.Harness+"/"+c.fixture, func(t *testing.T) {
				t.Parallel()
				r := newRig(t)
				run(t, orderConfig(t, r, recipe, c.fixture))
				msg := dm(t, r.anna, "anna/agent", "Fix the billing rounding bug")
				count, tool := actedNote(t, r, msg.ThreadId)
				if count != c.count || tool != c.tool {
					t.Fatalf("the session's note: %d turns, tool %q; want %d, %q", count, tool, c.count, c.tool)
				}
			})
		}
	}
}

// Only the fact and the tool's name reach the hub: the transcript (a command, a file name, the plan) stays here.
func TestTheNoteCarriesNoContentOfTheTranscript(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	run(t, orderConfig(t, r, daemon.ClaudeCode, "edit-then-reply"))
	msg := dm(t, r.anna, "anna/agent", "Fix the billing rounding bug")
	actedNote(t, r, msg.ThreadId)
	list := sessionsOf(t, r.anna, msg.ThreadId)
	raw := mustJSON(t, list)
	for _, content := range []string{"invoice", "billing", "make check", "hub read", "Plan"} {
		if containsFold(raw, content) {
			t.Errorf("the session carries %q: %s", content, raw)
		}
	}
}

// No person talks to a sub-agent, and a lead woken because a sub-agent ended isn't answering one: neither is checked,
// though the transcript they leave is the same as a turn that acted first. The lead's own first turn (a person asked)
// is, and counts once.
func TestASubAgentAndALeadWakeAreNotChecked(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := orderConfig(t, r, daemon.ClaudeCode, "edit-then-reply")
	cfg.Env = append(cfg.Env, "FAKE_HARNESS_SWARM=start")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	swarm, first := leadASwarm(t, r, cfg)
	eventually(t, "the lead was woken twice: after each sub-agent ended", func() bool { return len(r.turnsIn(t, first.Thread)) == 3 })
	eventually(t, "both sub-agents ended", func() bool {
		sw := swarmOf(t, r.anna, swarm.Id)
		return len(sw.SubAgents) == 2 && sw.SubAgents[0].State == client.SubAgentStateDone && sw.SubAgents[1].State == client.SubAgentStateDone
	})
	eventually(t, "the lead's wakes ended", func() bool {
		for _, turn := range r.turnsIn(t, first.Thread) {
			if turn.End.IsZero() {
				return false
			}
		}
		return true
	})
	time.Sleep(300 * time.Millisecond) // a check that wrongly ran would have reported by now
	if count, _ := actedNote(t, r, first.Thread); count != 1 {
		t.Fatalf("the lead's session: %d noted turns, want only the first, which a person's message started", count)
	}
	for _, sub := range swarmOf(t, r.anna, swarm.Id).SubAgents {
		for _, s := range sessionsOf(t, r.anna, sub.ThreadId) {
			if s.ActedBeforeSaying != nil {
				t.Fatalf("a sub-agent's session has the note: %d", *s.ActedBeforeSaying)
			}
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}
