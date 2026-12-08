package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func threadActivity(t *testing.T, c *client.ClientWithResponses, thread string) *client.GetThreadActivityResponse {
	t.Helper()
	r, err := c.GetThreadActivityWithResponse(context.Background(), thread)
	if err != nil {
		t.Fatalf("get_thread_activity: %v", err)
	}
	return r
}

// states are the agents' states in the thread, as the read says.
func activityStates(t *testing.T, c *client.ClientWithResponses, thread string) []string {
	t.Helper()
	r := threadActivity(t, c, thread)
	if r.JSON200 == nil {
		t.Fatalf("get_thread_activity: %d %s", r.StatusCode(), r.Body)
	}
	out := []string{}
	for _, a := range r.JSON200.Agents {
		out = append(out, string(a.State))
	}
	return out
}

func sameStates(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// activityEvents are the thread.agent_activity_changed payload states the stream delivers, in order, until n arrived.
func activityEvents(t *testing.T, ch <-chan client.Event, n int) []map[string]any {
	t.Helper()
	var out []map[string]any
	for len(out) < n {
		if e := next(t, ch); e.Type == "thread.agent_activity_changed" {
			out = append(out, e.Payload)
		}
	}
	return out
}

// TestThreadReadersSeeWhatAnAgentIsDoing covers #279: everyone who can read a thread learns that an agent will answer,
// and what it is doing until the reply arrives, from the event stream; nobody else hears anything about it.
func TestThreadReadersSeeWhatAnAgentIsDoing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	registerRunner(t, anna, "anna's laptop")
	bobSees, carolSees := follow(t, bob, bootstrapSeq(t, bob)), follow(t, carol, bootstrapSeq(t, carol))

	// Bob writes to Anna's agent, which needs Anna's approval: Bob sees that it waits for her, and which ask.
	item := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	thread := item.ThreadId
	if item.Wake == nil || item.Wake.AskId == nil {
		t.Fatalf("the wake decision: %+v", item.Wake)
	}
	got := threadActivity(t, bob, thread)
	if got.JSON200 == nil || len(got.JSON200.Agents) != 1 || got.JSON200.Agents[0].State != client.AgentActivityStateNeedsApproval ||
		got.JSON200.Agents[0].AskId == nil || *got.JSON200.Agents[0].AskId != *item.Wake.AskId ||
		got.JSON200.Agents[0].Agent.Handle != "anna/agent" || got.JSON200.Agents[0].Agent.OnBehalfOf == nil {
		t.Fatalf("activity while the owner is asked: %s", got.Body)
	}
	ev := activityEvents(t, bobSees, 1)[0]
	if ev["state"] != "needs_approval" || ev["agent_name"] != "Anna's agent" || ev["owner_name"] != "Anna" || ev["thread_id"] != thread || ev["ask_id"] != *item.Wake.AskId {
		t.Fatalf("the event: %v", ev)
	}
	// Anna reads her agent's direct conversations with Bob too (her unit); Carol is no part of it: 404, and no event.
	if s := activityStates(t, anna, thread); !sameStates(s, "needs_approval") {
		t.Fatalf("the owner's view: %v", s)
	}
	if r := threadActivity(t, carol, thread); r.StatusCode() != 404 {
		t.Fatalf("a stranger reading the activity of a direct thread: %d %s", r.StatusCode(), r.Body)
	}

	// Anna approves: Bob sees it will be picked up; the runner is connected.
	if r := answerAsk(anna, *item.Wake.AskId, "approve"); r.JSON200 == nil {
		t.Fatalf("answer_ask: %d %s", r.StatusCode(), r.Body)
	}
	if s := activityStates(t, bob, thread); !sameStates(s, "queued") {
		t.Fatalf("after the approval: %v", s)
	}
	if r := threadActivity(t, bob, thread); r.JSON200.Agents[0].RunnerOffline {
		t.Fatalf("a connected runner is offline: %s", r.Body)
	}

	// The runner starts the session, works, and finishes: starting → working → nothing. A renewal says nothing new.
	session := startSession(t, annasAgent, thread, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "daemon-1")
	if s := activityStates(t, bob, thread); !sameStates(s, "starting") {
		t.Fatalf("after the session started: %v", s)
	}
	holdSession(annasAgent, session.Id, "daemon-1")
	before := threadActivity(t, bob, thread).JSON200.Agents[0].Since
	time.Sleep(10 * time.Millisecond)
	holdSession(annasAgent, session.Id, "daemon-1") // a renewal
	if s := activityStates(t, bob, thread); !sameStates(s, "working") {
		t.Fatalf("while it works: %v", s)
	}
	if after := threadActivity(t, bob, thread).JSON200.Agents[0].Since; !after.Equal(before) {
		t.Fatalf("a renewal moved since: %v -> %v", before, after)
	}
	reply(t, annasAgent, thread, "The test depends on the clock; fixed in #12.")
	if s := activityStates(t, bob, thread); !sameStates(s, "working") {
		t.Fatalf("a reply while the turn still runs: %v", s)
	}
	releaseSession(annasAgent, session.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	if s := activityStates(t, bob, thread); len(s) != 0 {
		t.Fatalf("after the turn: %v", s)
	}
	// What the stream said, in order: asked, queued, starting, working, idle.
	var states []string
	for _, p := range activityEvents(t, bobSees, 4) {
		states = append(states, p["state"].(string))
	}
	if !sameStates(states, "queued", "starting", "working", "idle") {
		t.Fatalf("the events after the first: %v", states)
	}

	// Anna's own message needs no approval; a turn that fails says so, and the agent's reply clears it.
	own := dmItem(t, anna, "anna/agent", annasAgent, "Summarise #12 for me.")
	if s := activityStates(t, anna, own.ThreadId); !sameStates(s, "queued") {
		t.Fatalf("the owner's message: %v", s)
	}
	second := startSession(t, annasAgent, own.ThreadId, "pi", "9b2d4e61-0c3a-4f7e-8d15-2a6c9e0b7f48", "daemon-1")
	rel, _ := annasAgent.ReleaseThreadSessionWithResponse(ctx, second.Id, &client.ReleaseThreadSessionParams{IdempotencyKey: key()},
		client.ReleaseThreadSessionRequest{Holder: ptr("daemon-1"), State: client.ReleaseThreadSessionStateEnded, Reason: ptr(client.ThreadSessionEndReasonTurnFailed)})
	if rel.JSON200 == nil {
		t.Fatalf("release with turn_failed: %d %s", rel.StatusCode(), rel.Body)
	}
	if s := activityStates(t, anna, own.ThreadId); !sameStates(s, "failed") {
		t.Fatalf("after a failed turn: %v", s)
	}
	reply(t, annasAgent, own.ThreadId, "Sorry, here it is after all.")
	if s := activityStates(t, anna, own.ThreadId); len(s) != 0 {
		t.Fatalf("after the reply: %v", s)
	}

	// Carol heard nothing of it, however much happened.
	select {
	case e := <-carolSees:
		if e.Type == "thread.agent_activity_changed" {
			t.Fatalf("a stranger heard of an agent's activity: %v", e.Payload)
		}
	default:
	}
	for len(carolSees) > 0 {
		if e := <-carolSees; e.Type == "thread.agent_activity_changed" {
			t.Fatalf("a stranger heard of an agent's activity: %v", e.Payload)
		}
	}
}

// A message to an agent that has no runner waits for one, and the thread says its runner is offline.
func TestThreadActivityShowsAnOfflineRunner(t *testing.T) {
	t.Parallel()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	item := dmItem(t, bob, "anna/agent", annasAgent, "Are you there?")
	r := threadActivity(t, bob, item.ThreadId)
	if r.JSON200 == nil || len(r.JSON200.Agents) != 1 || r.JSON200.Agents[0].State != client.AgentActivityStateQueued || !r.JSON200.Agents[0].RunnerOffline {
		t.Fatalf("a message to an agent without a runner: %d %s", r.StatusCode(), r.Body)
	}
}
