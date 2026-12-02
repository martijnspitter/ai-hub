package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
)

func startSession(t *testing.T, c *client.ClientWithResponses, threadID, harness, resumeID, holder string) client.ThreadSession {
	t.Helper()
	r, err := c.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: threadID, Harness: harness, ResumeId: resumeID, Mode: client.WakeModeTalk, Holder: holder})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, r.Body)
	}
	return *r.JSON201
}

func holdSession(c *client.ClientWithResponses, id, holder string) *client.HoldThreadSessionResponse {
	r, _ := c.HoldThreadSessionWithResponse(context.Background(), id, &client.HoldThreadSessionParams{IdempotencyKey: key()},
		client.HoldThreadSessionRequest{Holder: holder, State: client.HoldThreadSessionStateWorking, HoldSeconds: ptr(60)})
	return r
}

func releaseSession(c *client.ClientWithResponses, id, holder string, state client.ReleaseThreadSessionRequestState) *client.ReleaseThreadSessionResponse {
	req := client.ReleaseThreadSessionRequest{State: state}
	if holder != "" {
		req.Holder = &holder
	}
	r, _ := c.ReleaseThreadSessionWithResponse(context.Background(), id, &client.ReleaseThreadSessionParams{IdempotencyKey: key()}, req)
	return r
}

func listSessions(t *testing.T, c *client.ClientWithResponses, params client.ListThreadSessionsParams) []client.ThreadSession {
	t.Helper()
	r, err := c.ListThreadSessionsWithResponse(context.Background(), &params)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_thread_sessions: %v %s", err, r.Body)
	}
	return r.JSON200.Data
}

// The hub records which session answers a thread for an agent, and which process holds it (#14, ADR-0006).
func TestAThreadIsBoundToOneSessionHeldByOneProcess(t *testing.T) {
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, me := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent what does the migration do?")
	followUp := reply(t, anna, thread.Id, "and is it safe?")

	// The daemon starts a session for the thread (any message in it names the thread) and holds it.
	first := startSession(t, annasAgent, followUp.Id, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "daemon-1")
	if first.ThreadId != thread.Id || first.State != client.ThreadSessionStateStarting || first.Agent.Id != me.Agent.Id ||
		first.Holder == nil || *first.Holder != "daemon-1" || first.HeldUntil == nil || first.ResumeId != "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93" {
		t.Fatalf("start_thread_session: %+v", first)
	}
	// Another process can't take it, start over it or release it while the hold lasts.
	if r := holdSession(annasAgent, first.Id, "daemon-2"); r.StatusCode() != 409 || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "thread_session_held" {
		t.Fatalf("holding a held session: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: thread.Id, Harness: "pi", ResumeId: "other", Mode: client.WakeModeTalk, Holder: "daemon-2"}); r.StatusCode() != 409 {
		t.Fatalf("starting over a held session: %d %s", r.StatusCode(), r.Body)
	}
	if r := releaseSession(anna, first.Id, "", client.ReleaseThreadSessionStateEnded); r.StatusCode() != 409 {
		t.Fatalf("the owner ending a held session: %d %s", r.StatusCode(), r.Body)
	}
	// The holder renews it while its turn runs, and releases it when the turn ends.
	if r := holdSession(annasAgent, first.Id, "daemon-1"); r.JSON200 == nil || r.JSON200.State != client.ThreadSessionStateWorking {
		t.Fatalf("hold_thread_session: %d %s", r.StatusCode(), r.Body)
	}
	if r := releaseSession(annasAgent, first.Id, "daemon-1", client.ReleaseThreadSessionStateIdle); r.JSON200 == nil ||
		r.JSON200.State != client.ThreadSessionStateIdle || r.JSON200.Holder != nil || r.JSON200.HeldUntil != nil {
		t.Fatalf("release_thread_session: %d %s", r.StatusCode(), r.Body)
	}
	// Released, another process may resume it.
	if r := holdSession(annasAgent, first.Id, "daemon-2"); r.JSON200 == nil || *r.JSON200.Holder != "daemon-2" {
		t.Fatalf("resuming a released session elsewhere: %d %s", r.StatusCode(), r.Body)
	}
	releaseSession(annasAgent, first.Id, "daemon-2", client.ReleaseThreadSessionStateIdle)

	// The owner and the agent see the binding; nobody else does.
	for name, c := range map[string]*client.ClientWithResponses{"agent": annasAgent, "owner": anna} {
		if got := listSessions(t, c, client.ListThreadSessionsParams{ThreadId: &thread.Id}); len(got) != 1 || got[0].Id != first.Id {
			t.Fatalf("%s lists the thread's session: %+v", name, got)
		}
	}
	if got := listSessions(t, bob, client.ListThreadSessionsParams{}); len(got) != 0 {
		t.Fatalf("bob sees anna's agent's sessions: %+v", got)
	}
	if r := holdSession(bobsAgent, first.Id, "bobs-daemon"); r.StatusCode() != 404 {
		t.Fatalf("bob's agent holding anna's agent's session: %d %s", r.StatusCode(), r.Body)
	}
	// Only the agent's runner starts and holds sessions.
	if r := holdSession(anna, first.Id, "daemon-1"); r.StatusCode() != 403 || r.ApplicationproblemJSONDefault.Code != "thread_sessions_agents_only" {
		t.Fatalf("a person holding a session: %d %s", r.StatusCode(), r.Body)
	}

	// A restart: the owner ends the session; the thread's next session is a new one, and the old one stays listed.
	if r := releaseSession(anna, first.Id, "", client.ReleaseThreadSessionStateEnded); r.JSON200 == nil || r.JSON200.State != client.ThreadSessionStateEnded {
		t.Fatalf("the owner ending a session: %d %s", r.StatusCode(), r.Body)
	}
	if r := holdSession(annasAgent, first.Id, "daemon-1"); r.StatusCode() != 409 || r.ApplicationproblemJSONDefault.Code != "thread_session_ended" {
		t.Fatalf("holding an ended session: %d %s", r.StatusCode(), r.Body)
	}
	second := startSession(t, annasAgent, thread.Id, "claude-code", "9b2d4e61-0c3a-4f7e-8d15-2a6c9e0b7f48", "daemon-1")
	if got := listSessions(t, anna, client.ListThreadSessionsParams{ThreadId: &thread.Id}); len(got) != 1 || got[0].Id != second.Id {
		t.Fatalf("open sessions after the restart: %+v", got)
	}
	all := []client.ThreadSessionState{client.ThreadSessionStateStarting, client.ThreadSessionStateEnded}
	if got := listSessions(t, anna, client.ListThreadSessionsParams{ThreadId: &thread.Id, State: &all}); len(got) != 2 || got[1].Id != first.Id {
		t.Fatalf("every session of the thread, newest first: %+v", got)
	}
	// Starting a new session while the thread has an open one ends it.
	third := startSession(t, annasAgent, thread.Id, "pi", "c51e0f2a-7d34-4b89-a6e1-3f9d2c8b0e75", "daemon-1")
	if got := listSessions(t, anna, client.ListThreadSessionsParams{ThreadId: &thread.Id}); len(got) != 1 || got[0].Id != third.Id {
		t.Fatalf("a new session replaces the open one: %+v", got)
	}
	if r := startSessionResponse(annasAgent, "msg_nope"); r.StatusCode() != 404 {
		t.Fatalf("a session for an unknown thread: %d %s", r.StatusCode(), r.Body)
	}
}

func startSessionResponse(c *client.ClientWithResponses, threadID string) *client.StartThreadSessionResponse {
	r, _ := c.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: threadID, Harness: "pi", ResumeId: "r", Mode: client.WakeModeTalk, Holder: "daemon-1"})
	return r
}

// A runner passes min_age so that a live session polling without it gets fresh items first (#14).
func TestNextInboxItemWithMinAgeLeavesFreshItemsToOthers(t *testing.T) {
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	post(t, anna, "dev", "@anna/agent rerun CI please")

	if it := nextItem(t, annasAgent, client.NextInboxItemParams{MinAge: ptr(60)}); it != nil {
		t.Fatalf("a fresh item is left to others: %+v", it)
	}
	// A long-poll returns it as soon as it is old enough.
	start := time.Now()
	it := nextItem(t, annasAgent, client.NextInboxItemParams{MinAge: ptr(2), Wait: ptr(10)})
	if it == nil || time.Since(start) > 5*time.Second {
		t.Fatalf("min_age long-poll: %+v after %s", it, time.Since(start))
	}
}

// A live session takes only the items of threads whose session it holds (#83); the rest stays for the runner.
func TestNextInboxItemWithHolderTakesOnlyThatHoldersThreads(t *testing.T) {
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	mine := post(t, anna, "dev", "@anna/agent what does the migration do?")
	other := post(t, anna, "dev", "@anna/agent rerun CI please")
	const live = "pi-bridge@laptop/3f0c2a8e"

	// Holding no thread's session, the live session gets nothing.
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{Holder: ptr(live)}); it != nil {
		t.Fatalf("a holder of nothing got %+v", it)
	}
	// It takes the thread: its items come to it, the other thread's don't.
	s := startSession(t, annasAgent, mine.Id, "pi", "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", live)
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{Holder: ptr(live)}); it == nil || it.ThreadId != mine.Id {
		t.Fatalf("the holder's thread: %+v", it)
	}
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{Holder: ptr(live)}); it != nil {
		t.Fatalf("another thread's item went to the holder: %+v", it)
	}
	// A long-poll wakes for a thread it takes while it waits.
	go func() {
		time.Sleep(500 * time.Millisecond)
		_, _ = annasAgent.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
			client.StartThreadSessionRequest{ThreadId: other.Id, Harness: "pi", ResumeId: "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", Mode: client.WakeModeTalk, Holder: live})
	}()
	start := time.Now()
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{Holder: ptr(live), Wait: ptr(10)}); it == nil || it.ThreadId != other.Id || time.Since(start) > 5*time.Second {
		t.Fatalf("after taking the other thread: %+v after %s", it, time.Since(start))
	}
	// Once it gives a thread up (or its hold expires), the thread's new items aren't the holder's any more.
	if r := releaseSession(annasAgent, s.Id, live, client.ReleaseThreadSessionStateEnded); r.JSON200 == nil {
		t.Fatalf("release: %s", r.Body)
	}
	reply(t, anna, mine.Id, "@anna/agent and is it safe?")
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{Holder: ptr(live)}); it != nil {
		t.Fatalf("a released thread's item went to the holder: %+v", it)
	}
	if it := nextItem(t, annasAgent, client.NextInboxItemParams{}); it == nil || it.ThreadId != mine.Id {
		t.Fatalf("the runner's item: %+v", it)
	}
}
