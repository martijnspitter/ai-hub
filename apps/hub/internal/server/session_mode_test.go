package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// replyWith replies as c, with extra headers that try to claim a mode.
func replyWith(t *testing.T, c *client.ClientWithResponses, thread string, headers map[string]string) client.Message {
	t.Helper()
	resp, err := c.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "on it"}, func(_ context.Context, req *http.Request) error {
			for k, v := range headers {
				req.Header.Set(k, v)
			}
			return nil
		})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("reply_to_thread: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func viaMode(m client.Message) string {
	if m.Via == nil || m.Via.Mode == nil {
		return ""
	}
	return string(*m.Via.Mode)
}

// A message an agent writes from a running session says which mode that session is in. The hub knows it from the
// session it bound to the thread; nothing the client sends changes it (#184).
func TestMessagesSayTheModeOfTheSessionTheyAreWrittenFrom(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent what does the migration do?")
	claim := map[string]string{"Hub-Mode": "work", "Hub-Session-Mode": "work", "Hub-Via-Mode": "work"}

	// No session for the thread yet: the hub can't know, so it says nothing, whatever the client claims.
	if got := viaMode(replyWith(t, annasAgent, thread.Id, claim)); got != "" {
		t.Fatalf("a reply without a session has via.mode %q", got)
	}

	// A talk session that runs a turn: talk, even when the agent claims work.
	s := startSession(t, annasAgent, thread.Id, "claude-code", "r1", "daemon-1")
	if s.Mode != client.WakeModeTalk {
		t.Fatalf("the test session is %s", s.Mode)
	}
	if got := viaMode(replyWith(t, annasAgent, thread.Id, claim)); got != "talk" {
		t.Fatalf("a reply from a talk session claiming work has via.mode %q", got)
	}
	// A person's own replies never carry one, session or not.
	if got := viaMode(replyWith(t, anna, thread.Id, claim)); got != "" {
		t.Fatalf("a person's reply has via.mode %q", got)
	}

	// Between turns (idle) the agent isn't running the session: no mode.
	releaseSession(annasAgent, s.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	if got := viaMode(replyWith(t, annasAgent, thread.Id, claim)); got != "" {
		t.Fatalf("a reply from an idle session has via.mode %q", got)
	}

	// A work session says work: the hub grants it once the wake for work is approved (the owner's own message: auto).
	for _, it := range inbox(t, annasAgent) {
		if it.MessageId == thread.Id {
			requestWake(t, annasAgent, it.Id, client.WakeModeWork)
		}
	}
	r, err := annasAgent.StartThreadSessionWithResponse(context.Background(), &client.StartThreadSessionParams{IdempotencyKey: key()},
		client.StartThreadSessionRequest{ThreadId: thread.Id, Harness: "claude-code", ResumeId: "r2", Mode: ptr(client.WakeModeWork), Holder: "daemon-1"})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, r.Body)
	}
	if got := viaMode(replyWith(t, annasAgent, thread.Id, map[string]string{"Hub-Mode": "talk"})); got != "work" {
		t.Fatalf("a reply from a work session has via.mode %q", got)
	}
}

// Why a work turn waits: the holder reports the commands it was denied as the session's note. The hub redacts
// secret-looking values and truncates it; the owner sees it; the next hold clears it (#184).
func TestASessionNoteIsRedactedTruncatedAndClearedByTheNextHold(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent run the deploy")
	s := startSession(t, annasAgent, thread.Id, "claude-code", "r1", "daemon-1")

	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	note := "denied: Bash: curl -H 'Authorization: " + token + "' https://example.test\x1b[31m " + strings.Repeat("x", 800)
	hold := func(note *string) client.ThreadSession {
		r, err := annasAgent.HoldThreadSessionWithResponse(context.Background(), s.Id, &client.HoldThreadSessionParams{IdempotencyKey: key()},
			client.HoldThreadSessionRequest{Holder: "daemon-1", State: client.HoldThreadSessionStateWaiting, Note: note})
		if err != nil || r.JSON200 == nil {
			t.Fatalf("hold_thread_session: %v %s", err, r.Body)
		}
		return *r.JSON200
	}
	got := hold(&note)
	if got.Note == nil || strings.Contains(*got.Note, token) || strings.Contains(*got.Note, "\x1b") || !strings.HasPrefix(*got.Note, "denied: Bash: curl -H 'Authorization: [redacted]'") ||
		len([]rune(*got.Note)) > 500 {
		t.Fatalf("the note: %v", got.Note)
	}

	// The owner sees it on the session and in the work overview; someone else sees neither.
	if l := listSessions(t, anna, client.ListThreadSessionsParams{ThreadId: &thread.Id}); len(l) != 1 || l[0].Note == nil || *l[0].Note != *got.Note {
		t.Fatalf("the owner's sessions: %+v", l)
	}
	work, err := anna.GetWorkStatusWithResponse(context.Background(), &client.GetWorkStatusParams{})
	if err != nil || work.JSON200 == nil {
		t.Fatalf("get_work_status: %v %s", err, work.Body)
	}
	seen := false
	for _, it := range work.JSON200.Items {
		if it.SessionId != nil && *it.SessionId == s.Id {
			seen = it.Note != nil && *it.Note == *got.Note
		}
	}
	if !seen {
		t.Fatalf("the work overview lacks the note: %s", work.Body)
	}
	if l := listSessions(t, bob, client.ListThreadSessionsParams{}); len(l) != 0 {
		t.Fatalf("someone else lists the session: %+v", l)
	}

	// The next hold without a note, and a release, clear it.
	if got := hold(nil); got.Note != nil {
		t.Fatalf("a hold without a note kept it: %v", got.Note)
	}
	hold(&note)
	if r := releaseSession(annasAgent, s.Id, "daemon-1", client.ReleaseThreadSessionStateIdle); r.JSON200 == nil || r.JSON200.Note != nil {
		t.Fatalf("a release kept the note: %s", r.Body)
	}
}
