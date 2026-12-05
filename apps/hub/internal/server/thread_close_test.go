package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Closing and reopening a thread are for turns the owner started (#287, ADR-0034): a session woken by someone else
// (a `thread` token) or a sub-agent (`brief`) is refused, the owner's own turn (`agent`) and a plain agent token may.
func TestOnlyAnOwnerTurnClosesAndReopensThreads(t *testing.T) {
	ctx := context.Background()
	w := newScopeWorld(t)
	thread := w.woke.ThreadId

	talk := w.woken(t)
	if r, _ := talk.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key()}); true {
		wantScopeProblem(t, "close_thread with a thread token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if r, _ := talk.ReopenThreadWithResponse(ctx, thread, &client.ReopenThreadParams{IdempotencyKey: key()}); true {
		wantScopeProblem(t, "reopen_thread with a thread token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	brief := w.sessionToken(t, "brief", thread, "")
	if r, _ := brief.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key()}); true {
		wantScopeProblem(t, "close_thread with a brief token", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if r, _ := w.carol.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); r.JSON200 == nil || r.JSON200.Thread.State != client.ThreadStateOpen {
		t.Fatalf("the refused calls changed nothing: %s", r.Body)
	}

	owners := w.sessionToken(t, "agent", "", "")
	r, err := owners.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key()})
	if err != nil || r.JSON200 == nil || r.JSON200.State != client.ThreadStateClosed || r.JSON200.CloseReason == nil {
		t.Fatalf("an agent-scope session closes: %v %s", err, r.Body)
	}
	if r, _ := w.annasAgent.ReopenThreadWithResponse(ctx, thread, &client.ReopenThreadParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.ThreadStateOpen {
		t.Fatalf("a plain agent token reopens: %s", r.Body)
	}
	// Anyone who can see a channel's thread closes it, a person too; a direct conversation they can't see is not found.
	if r, _ := w.bob.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("bob closes a channel thread: %s", r.Body)
	}
	if r, _ := w.carol.CloseThreadWithResponse(ctx, w.annaBobRoot.ThreadId, &client.CloseThreadParams{IdempotencyKey: key()}); r.StatusCode() != 404 {
		t.Fatalf("carol can't see Anna and Bob's conversation: %d %s", r.StatusCode(), r.Body)
	}
}

// The state is in the thread's read, the lists, the stream and search; archived threads are filtered, never lost (#287).
func TestClosedThreadsAreVisibleEverywhereTheyShouldBe(t *testing.T) {
	ctx := context.Background()
	w := newScopeWorld(t)
	thread := w.elsewhere.ThreadId // Bob's thread in #ops
	follow := follow(t, w.carol, bootstrapSeq(t, w.carol))

	if r, _ := w.bob.CloseThreadWithResponse(ctx, thread, &client.CloseThreadParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("close: %s", r.Body)
	}
	var seen []string
	for len(seen) < 1 {
		if e := next(t, follow); e.Type == "thread.closed" {
			seen = append(seen, e.Type)
			if e.Payload["thread_id"] != thread || e.Payload["reason"] != "manual" || e.Payload["closed_by"] != w.bobMe.User.Id {
				t.Fatalf("thread.closed payload: %v", e.Payload)
			}
		}
	}
	list, _ := w.carol.ListThreadsWithResponse(ctx, "ops", &client.ListThreadsParams{})
	if list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].State != client.ThreadStateClosed {
		t.Fatalf("a closed thread is still in the list, marked: %s", list.Body)
	}
	found, _ := w.carol.SearchWithResponse(ctx, &client.SearchParams{Q: "deploy is:closed"})
	if found.JSON200 == nil || len(found.JSON200.Data) != 1 || found.JSON200.Data[0].State != client.SearchHitStateClosed {
		t.Fatalf("is:closed finds it: %s", found.Body)
	}
	if found, _ := w.carol.SearchWithResponse(ctx, &client.SearchParams{Q: "deploy is:archived"}); found.JSON200 == nil || len(found.JSON200.Data) != 0 {
		t.Fatalf("is:archived finds nothing yet: %s", found.Body)
	}

	// A reply from anyone brings it back.
	if r, _ := w.carol.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Thursday works for me"}); r.JSON201 == nil {
		t.Fatalf("reply: %s", r.Body)
	}
	if r, _ := w.carol.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); r.JSON200 == nil || r.JSON200.Thread.State != client.ThreadStateOpen || r.JSON200.Thread.ClosedAt != nil {
		t.Fatalf("a reply reopens: %s", r.Body)
	}
}

// "Nothing open here" is derived from what the other modules hold, and the quiet rule asks the same port: a live
// session, an open ask, an open task and an unfinished handoff each take the suggestion away until they are done (#287).
func TestWhatIsOpenInAThreadTakesTheSuggestionToCloseAway(t *testing.T) {
	ctx := context.Background()
	f := newHandoffFixture(t)
	nothingOpen := func(what string, want bool) {
		t.Helper()
		r, err := f.anna.GetThreadWithResponse(ctx, f.thread, &client.GetThreadParams{})
		if err != nil || r.JSON200 == nil {
			t.Fatalf("%s: get_thread: %v %s", what, err, r.Body)
		}
		if got := r.JSON200.Thread.NothingOpen; got != want {
			t.Fatalf("%s: nothing_open = %v, want %v", what, got, want)
		}
		list, _ := f.anna.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{})
		if list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].NothingOpen != want {
			t.Fatalf("%s: the channel list says the same: %s", what, list.Body)
		}
	}
	nothingOpen("a thread of one message", true)

	// A task: open until it is cancelled.
	task, _ := f.anna.CreateTaskWithResponse(ctx, &client.CreateTaskParams{IdempotencyKey: key()}, client.CreateTaskRequest{ThreadId: f.thread, Title: "Add the retry column"})
	if task.JSON201 == nil {
		t.Fatalf("create_task: %s", task.Body)
	}
	nothingOpen("an open task", false)
	if r, _ := f.anna.CancelTaskWithResponse(ctx, task.JSON201.Id, &client.CancelTaskParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("cancel_task: %s", r.Body)
	}
	nothingOpen("a cancelled task", true)

	// An ask: open until it is answered.
	ask := createAsk(t, f.annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge #12?", For: []string{"bob"}, ThreadId: &f.thread})
	nothingOpen("an open ask", false)
	if r := answerAsk(f.bob, ask.Id, "approve"); r.JSON200 == nil {
		t.Fatalf("answer: %s", r.Body)
	}
	nothingOpen("an answered ask", true)

	// A live session: until it ends.
	s := startSession(t, f.annasAgent, f.thread, "pi", "r1", "daemon-1")
	nothingOpen("a live session", false)
	releaseSession(f.annasAgent, s.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	nothingOpen("an idle session", false)
	releaseSession(f.annasAgent, s.Id, "daemon-1", client.ReleaseThreadSessionStateEnded)
	nothingOpen("an ended session", true)

	// A handoff: until it is declined (its approval card is an ask, which is answered with it).
	h := f.request(t, f.annasAgent, "bob/agent")
	if h.JSON201 == nil {
		t.Fatalf("create_handoff: %s", h.Body)
	}
	nothingOpen("an unfinished handoff", false)
	if r := answerAsk(f.bob, h.JSON201.AskId, "decline"); r.JSON200 == nil {
		t.Fatalf("decline: %s", r.Body)
	}
	nothingOpen("a declined handoff", true)

	// Closed, the suggestion is gone: it is only for open threads.
	if r, _ := f.anna.CloseThreadWithResponse(ctx, f.thread, &client.CloseThreadParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.NothingOpen {
		t.Fatalf("a closed thread: %s", r.Body)
	}
}
