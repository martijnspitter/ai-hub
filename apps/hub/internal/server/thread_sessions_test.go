package server_test

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func startSession(t *testing.T, c *client.ClientWithResponses, threadID, harness, resumeID, holder string) client.ThreadSession {
	t.Helper()
	r, err := c.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: threadID, Harness: harness, ResumeId: resumeID, Mode: ptr(client.WakeModeTalk), Holder: holder})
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
	t.Parallel()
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
		client.StartThreadSessionRequest{ThreadId: thread.Id, Harness: "pi", ResumeId: "other", Mode: ptr(client.WakeModeTalk), Holder: "daemon-2"}); r.StatusCode() != 409 {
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
		client.StartThreadSessionRequest{ThreadId: threadID, Harness: "pi", ResumeId: "r", Mode: ptr(client.WakeModeTalk), Holder: "daemon-1"})
	return r
}

// A turn a person's message started that acted before saying what it would do leaves a quiet note on its session: a
// count and the tool's name, never what it did (#608, ADR-0012).
func TestASessionShowsThatItActedBeforeSayingAndHoldsNoContent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent fix the billing bug")
	s := startSession(t, annasAgent, thread.Id, "pi", "r1", "daemon-1")
	if s.ActedBeforeSaying != nil {
		t.Fatalf("a new session has a note: %v", *s.ActedBeforeSaying)
	}
	report := func(c *client.ClientWithResponses, holder string, body client.ReportThreadSessionActedBeforeSayingRequest) *client.ReportThreadSessionActedBeforeSayingResponse {
		body.Holder = holder
		r, _ := c.ReportThreadSessionActedBeforeSayingWithResponse(ctx, s.Id, &client.ReportThreadSessionActedBeforeSayingParams{IdempotencyKey: key()}, body)
		return r
	}
	for _, tool := range []string{"Edit", "Bash"} {
		if r := report(annasAgent, "daemon-1", client.ReportThreadSessionActedBeforeSayingRequest{Tool: tool}); r.StatusCode() != 204 {
			t.Fatalf("report_thread_session_acted_before_saying: %d %s", r.StatusCode(), r.Body)
		}
	}
	for _, who := range []*client.ClientWithResponses{annasAgent, anna} {
		got := listSessions(t, who, client.ListThreadSessionsParams{})
		if len(got) != 1 || got[0].ActedBeforeSaying == nil || *got[0].ActedBeforeSaying != 2 || got[0].ActedBeforeSayingTool == nil || *got[0].ActedBeforeSayingTool != "Bash" {
			t.Fatalf("the session's note: %+v", got)
		}
	}
	// Who may report: the holder, an agent, for its own session; and only a tool's name.
	if r := report(annasAgent, "daemon-2", client.ReportThreadSessionActedBeforeSayingRequest{Tool: "Edit"}); r.StatusCode() != 409 {
		t.Fatalf("another holder: %d %s", r.StatusCode(), r.Body)
	}
	if r := report(anna, "daemon-1", client.ReportThreadSessionActedBeforeSayingRequest{Tool: "Edit"}); r.StatusCode() != 403 {
		t.Fatalf("a person: %d %s", r.StatusCode(), r.Body)
	}
	if r := report(bobsAgent, "daemon-1", client.ReportThreadSessionActedBeforeSayingRequest{Tool: "Edit"}); r.StatusCode() != 404 {
		t.Fatalf("another agent: %d %s", r.StatusCode(), r.Body)
	}
	if r := report(annasAgent, "daemon-1", client.ReportThreadSessionActedBeforeSayingRequest{Tool: "make check"}); r.StatusCode() != 400 && r.StatusCode() != 422 {
		t.Fatalf("a command as the tool: %d %s", r.StatusCode(), r.Body)
	}
	raw := `{"holder":"daemon-1","tool":"Edit","command":"delete billing/invoice.go","text":"fix the billing bug"}`
	if rr, err := annasAgent.ReportThreadSessionActedBeforeSayingWithBodyWithResponse(ctx, s.Id, &client.ReportThreadSessionActedBeforeSayingParams{IdempotencyKey: key()}, "application/json", strings.NewReader(raw)); err != nil || rr.StatusCode() >= 500 {
		t.Fatalf("a report with content fields: %v %d %s", err, rr.StatusCode(), rr.Body)
	}
	rows, err := pool.Query(ctx, `SELECT payload::text FROM events WHERE type = 'thread_session.acted_before_saying'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		for _, content := range []string{"invoice", "billing", "delete", "make check"} {
			if strings.Contains(payload, content) {
				t.Errorf("the event holds %q: %s", content, payload)
			}
		}
	}
	rows.Close()
	// A rebuild replays the events into the same note.
	if r := rebuild(t, anna, "sessions"); r.StatusCode() != 200 && r.StatusCode() != 202 && r.StatusCode() != 204 {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if got := listSessions(t, annasAgent, client.ListThreadSessionsParams{}); len(got) != 1 || got[0].ActedBeforeSaying == nil || *got[0].ActedBeforeSaying < 2 {
		t.Fatalf("after a rebuild: %+v", got)
	}
}
