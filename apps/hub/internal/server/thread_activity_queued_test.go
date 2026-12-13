package server_test

import (
	"slices"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// waitForActivityEvent reads the stream until a thread.agent_activity_changed event satisfies match, or fails after a deadline.
func waitForActivityEvent(t *testing.T, ch <-chan client.Event, match func(map[string]any) bool) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case e := <-ch:
			if e.Type == "thread.agent_activity_changed" && match(e.Payload) {
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for the thread.agent_activity_changed event")
		}
	}
}

// expectNoActivityEvent fails if a thread.agent_activity_changed event arrives within a short bounded wait.
func expectNoActivityEvent(t *testing.T, ch <-chan client.Event) {
	t.Helper()
	quiet := time.After(500 * time.Millisecond)
	for {
		select {
		case e := <-ch:
			if e.Type == "thread.agent_activity_changed" {
				t.Fatalf("a stranger heard: %v", e.Payload)
			}
		case <-quiet:
			return
		}
	}
}

func queuedIDs(t *testing.T, c *client.ClientWithResponses, thread string) []string {
	t.Helper()
	r := threadActivity(t, c, thread)
	if r.JSON200 == nil || len(r.JSON200.Agents) != 1 {
		t.Fatalf("get_thread_activity: %d %s", r.StatusCode(), r.Body)
	}
	a := r.JSON200.Agents[0]
	if a.QueuedCount == nil || a.QueuedMessageIds == nil || *a.QueuedCount != len(*a.QueuedMessageIds) {
		t.Fatalf("queued fields: %s", r.Body)
	}
	return *a.QueuedMessageIds
}

// TestAMessageDuringATurnIsQueuedInTheActivity covers #367: a message that arrives while the agent's turn in the thread
// runs is named in the activity, for everyone who can read the thread and nobody else, until the agent replies or the turn
// ends; a message to an idle agent is not queued.
func TestAMessageDuringATurnIsQueuedInTheActivity(t *testing.T) {
	t.Parallel()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	registerRunner(t, anna, "anna's laptop")
	annaSees, carolSees := follow(t, anna, bootstrapSeq(t, anna)), follow(t, carol, bootstrapSeq(t, carol))

	// A message to an idle agent: "will pick this up", nothing queued behind a turn.
	item := dmItem(t, anna, "anna/agent", annasAgent, "Review #12 please.")
	thread := item.ThreadId
	if ids := queuedIDs(t, anna, thread); len(ids) != 0 {
		t.Fatalf("a message to an idle agent: %v", ids)
	}
	session := startSession(t, annasAgent, thread, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "daemon-1")
	holdSession(annasAgent, session.Id, "daemon-1")
	if ids := queuedIDs(t, anna, thread); len(ids) != 0 {
		t.Fatalf("the turn runs, nothing waits: %v", ids)
	}

	// Two messages during the turn: both wait, in order; the state stays working, and since doesn't move.
	before := threadActivity(t, anna, thread).JSON200.Agents[0].Since
	first := reply(t, anna, thread, "Also check the e2e.")
	second := reply(t, anna, thread, "And the docs.")
	if ids := queuedIDs(t, anna, thread); !slices.Equal(ids, []string{first.Id, second.Id}) {
		t.Fatalf("queued: %v, want %v", ids, []string{first.Id, second.Id})
	}
	got := threadActivity(t, anna, thread).JSON200.Agents[0]
	if got.State != client.AgentActivityStateWorking || !got.Since.Equal(before) {
		t.Fatalf("the state: %+v", got)
	}
	holdSession(annasAgent, session.Id, "daemon-1") // a renewal keeps them
	if ids := queuedIDs(t, anna, thread); len(ids) != 2 {
		t.Fatalf("after a renewal: %v", ids)
	}
	// The stream tells the thread's readers, with count and ids.
	waitForActivityEvent(t, annaSees, func(p map[string]any) bool {
		return p["queued_count"] == float64(2) && p["state"] == "working"
	})

	// Someone who can't read the thread: 404, and no event.
	if r := threadActivity(t, carol, thread); r.StatusCode() != 404 {
		t.Fatalf("a stranger: %d %s", r.StatusCode(), r.Body)
	}
	expectNoActivityEvent(t, carolSees)

	// The agent's reply answers what waited; the turn goes on.
	reply(t, annasAgent, thread, "Done with the first part.")
	if ids := queuedIDs(t, anna, thread); len(ids) != 0 {
		t.Fatalf("after the agent's reply: %v", ids)
	}

	// Another message waits; the turn ends: nothing is queued (the next turn takes it), and a new turn starts clean.
	reply(t, anna, thread, "One more.")
	if ids := queuedIDs(t, anna, thread); len(ids) != 1 {
		t.Fatalf("queued again: %v", ids)
	}
	releaseSession(annasAgent, session.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	if states := activityStates(t, anna, thread); len(states) != 0 {
		t.Fatalf("after the turn: %v", states) // the runner starts the next turn, which takes the waiting message
	}
	next := startSession(t, annasAgent, thread, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "daemon-1")
	holdSession(annasAgent, next.Id, "daemon-1")
	if ids := queuedIDs(t, anna, thread); len(ids) != 0 {
		t.Fatalf("a new turn starts clean: %v", ids)
	}
}
