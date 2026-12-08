package server_test

import (
	"context"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// closeFixture is a #dev thread Bob started, in which Anna mentioned Bob, his agent and Carol, and a second thread that
// mentions Bob: what closing the first must settle (Bob's and his agent's items for it) and what it must leave.
type closeFixture struct {
	anna, annasAgent, bob, bobsAgent, carol *client.ClientWithResponses
	bobMe                                   client.Me
	root, other                             client.Message
}

func newCloseFixture(t *testing.T) closeFixture {
	t.Helper()
	base := startServer(t, true)
	f := closeFixture{}
	f.anna, _ = signIn(t, base, "anna@acme.test", "Anna", false)
	f.annasAgent, _ = signIn(t, base, "anna@acme.test", "Anna", true)
	f.bob, f.bobMe = signIn(t, base, "bob@acme.test", "Bob", false)
	f.bobsAgent, _ = signIn(t, base, "bob@acme.test", "Bob", true)
	f.carol, _ = signIn(t, base, "carol@acme.test", "Carol", false)
	createChannel(t, f.anna, "dev")
	f.root = post(t, f.bob, "dev", "Who can review the migration?")
	reply(t, f.anna, f.root.Id, "@bob first")
	reply(t, f.anna, f.root.Id, "@bob/agent second")
	reply(t, f.anna, f.root.Id, "@carol third")
	f.other = post(t, f.anna, "dev", "@bob something else, another thread")
	return f
}

func closeThread(t *testing.T, c *client.ClientWithResponses, thread string, openAsks client.CloseThreadRequestOpenAsks) *client.CloseThreadResponse {
	t.Helper()
	resp, err := c.CloseThreadWithResponse(context.Background(), thread, &client.CloseThreadParams{IdempotencyKey: key()},
		client.CloseThreadRequest{OpenAsks: &openAsks})
	if err != nil {
		t.Fatalf("close_thread: %v", err)
	}
	return resp
}

func archiveThread(t *testing.T, c *client.ClientWithResponses, thread string, openAsks client.CloseThreadRequestOpenAsks) *client.ArchiveThreadResponse {
	t.Helper()
	resp, err := c.ArchiveThreadWithResponse(context.Background(), thread, &client.ArchiveThreadParams{IdempotencyKey: key()},
		client.CloseThreadRequest{OpenAsks: &openAsks})
	if err != nil {
		t.Fatalf("archive_thread: %v", err)
	}
	return resp
}

func openItems(t *testing.T, c *client.ClientWithResponses) []string {
	t.Helper()
	return summary(withoutWakeAsks(inbox(t, c)))
}

// Closing is the explicit "done": it settles the closer's inbox for the thread, and their agent's, in the same write,
// and nobody else's (#545).
func TestClosingAThreadSettlesTheClosersAndTheirAgentsItemsOnly(t *testing.T) {
	t.Parallel()
	f := newCloseFixture(t)
	ctx := context.Background()
	if got, want := openItems(t, f.bob), []string{"mention:@bob something else, another thread", "reply:@carol third", "reply:@bob/agent second", "mention:@bob first"}; !slices.Equal(got, want) {
		t.Fatalf("bob's inbox before: got %q, want %q", got, want)
	}
	if got := openItems(t, f.bobsAgent); !slices.Equal(got, []string{"mention:@bob/agent second"}) {
		t.Fatalf("bob's agent's inbox before: %q", got)
	}
	pendingBefore, _ := f.bob.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{})

	if r := closeThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksRefuse); r.JSON200 == nil || r.JSON200.State != client.ThreadStateClosed {
		t.Fatalf("close: %d %s", r.StatusCode(), r.Body)
	}
	// Bob's and his agent's items of the thread are done; his other thread, and Carol's, are untouched.
	if got := openItems(t, f.bob); !slices.Equal(got, []string{"mention:@bob something else, another thread"}) {
		t.Fatalf("bob's inbox after: %q", got)
	}
	if got := openItems(t, f.bobsAgent); len(got) != 0 {
		t.Fatalf("his agent isn't woken on a finished thread: %q", got)
	}
	if got := openItems(t, f.carol); !slices.Equal(got, []string{"mention:@carol third"}) {
		t.Fatalf("carol's items stay: %q", got)
	}
	done := inbox(t, f.bob, client.InboxItemStateDone)
	if len(done) != 3 {
		t.Fatalf("the existing done event: %q", summary(done))
	}
	// The counts follow: inbox_pending in the bootstrap went down by the three items (the stream carries inbox.item_done).
	pendingAfter, _ := f.bob.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{})
	if pendingBefore.JSON200 == nil || pendingAfter.JSON200 == nil || pendingBefore.JSON200.InboxPending-pendingAfter.JSON200.InboxPending != 3 {
		t.Fatalf("inbox_pending: %s then %s", pendingBefore.Body, pendingAfter.Body)
	}

	// Closing again changes nothing: no second round of events.
	seq := bootstrapSeq(t, f.bob)
	if r := closeThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksRefuse); r.JSON200 == nil || bootstrapSeq(t, f.bob) != seq {
		t.Fatalf("a repeat writes nothing: %d %s", r.StatusCode(), r.Body)
	}
}

// An agent that closes (in a turn its owner started, ADR-0034) clears only its own items, never its owner's (ADR-0027).
func TestAnAgentClosingNeverSettlesItsOwnersItems(t *testing.T) {
	t.Parallel()
	f := newCloseFixture(t)
	if r := closeThread(t, f.bobsAgent, f.root.Id, client.CloseThreadOpenAsksKeep); r.JSON200 == nil {
		t.Fatalf("close: %d %s", r.StatusCode(), r.Body)
	}
	if got := openItems(t, f.bobsAgent); len(got) != 0 {
		t.Fatalf("the agent's own item is done: %q", got)
	}
	if got, want := openItems(t, f.bob), []string{"mention:@bob something else, another thread", "reply:@carol third", "reply:@bob/agent second", "mention:@bob first"}; !slices.Equal(got, want) {
		t.Fatalf("the owner's items are untouched: got %q, want %q", got, want)
	}
}

func (f closeFixture) ask(t *testing.T, for_ string) client.Ask {
	t.Helper()
	return createAsk(t, f.annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge #12?", For: []string{for_}, ThreadId: &f.root.Id})
}

func askItems(items []client.InboxItem) []client.InboxItem {
	return slices.DeleteFunc(items, func(it client.InboxItem) bool {
		return it.Kind != client.InboxItemKindAsk || it.Ask == nil || it.Ask.Kind == client.AskKindWake
	})
}

// A question for you that is still open: the client can ask first (refuse: 409 naming it), keep it (the default, as
// before), or close anyway (cancel: the ask is cancelled with reason thread_closed, its item dismissed). Someone
// else's ask in the thread is left alone.
func TestClosingAThreadWithAnOpenAskForTheCloser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newCloseFixture(t)
	mine, theirs := f.ask(t, "bob"), f.ask(t, "carol")

	r := closeThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksRefuse)
	p := r.ApplicationproblemJSONDefault
	if r.StatusCode() != 409 || p == nil || p.Code != "thread_has_open_asks" || p.Hint == nil || p.Errors == nil || len(*p.Errors) != 1 ||
		(*p.Errors)[0].Field != mine.Id || (*p.Errors)[0].Detail != "May I merge #12?" {
		t.Fatalf("refuse: want 409 thread_has_open_asks naming only Bob's ask, got %d %s", r.StatusCode(), r.Body)
	}
	if g, _ := f.bob.GetThreadWithResponse(ctx, f.root.Id, &client.GetThreadParams{}); g.JSON200 == nil || g.JSON200.Thread.State != client.ThreadStateOpen || len(askItems(inbox(t, f.bob))) != 1 {
		t.Fatalf("nothing was closed or settled: %s", g.Body)
	}
	if r := archiveThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksRefuse); r.StatusCode() != 409 {
		t.Fatalf("archive asks the same: %d %s", r.StatusCode(), r.Body)
	}

	if r := closeThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksCancel); r.JSON200 == nil || r.JSON200.State != client.ThreadStateClosed {
		t.Fatalf("close anyway: %d %s", r.StatusCode(), r.Body)
	}
	got, _ := f.annasAgent.GetAskWithResponse(ctx, mine.Id, &client.GetAskParams{})
	if got.JSON200 == nil || got.JSON200.State != client.AskStateCancelled || got.JSON200.CancelReason == nil || *got.JSON200.CancelReason != "thread_closed" {
		t.Fatalf("the asker sees it closed without an answer: %s", got.Body)
	}
	if len(askItems(inbox(t, f.bob))) != 0 || len(askItems(inbox(t, f.bob, client.InboxItemStateDismissed))) != 1 {
		t.Fatalf("Bob's ask item is dismissed, not done")
	}
	if a, _ := f.annasAgent.GetAskWithResponse(ctx, theirs.Id, &client.GetAskParams{}); a.JSON200 == nil || a.JSON200.State != client.AskStateOpen || len(askItems(inbox(t, f.carol))) != 1 {
		t.Fatalf("Carol's ask in the same thread stays open: %s", a.Body)
	}
	if a := answerAsk(f.bob, mine.Id, "approve"); a.StatusCode() != 409 {
		t.Fatalf("a cancelled ask can't be answered: %d %s", a.StatusCode(), a.Body)
	}
}

// An ask for several people isn't Anna's to withdraw: closing anyway cancels only what is for her alone. The ask for Anna
// and Bob stays open with Bob's item; only Anna's own item for it is dismissed (#545).
func TestClosingAnywayLeavesAnAskForSeveralPeopleOpen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newCloseFixture(t)
	ask := func(question string, for_ ...string) client.Ask {
		return createAsk(t, f.bobsAgent, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: question, For: for_, ThreadId: &f.root.Id})
	}
	shared, alone := ask("May we merge #12?", "anna", "bob"), ask("May I merge #13?", "anna")

	if r := closeThread(t, f.anna, f.root.Id, client.CloseThreadOpenAsksRefuse); r.StatusCode() != 409 ||
		r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Errors == nil || len(*r.ApplicationproblemJSONDefault.Errors) != 2 {
		t.Fatalf("refuse names both asks, they are still open for Anna: %d %s", r.StatusCode(), r.Body)
	}
	if r := closeThread(t, f.anna, f.root.Id, client.CloseThreadOpenAsksCancel); r.JSON200 == nil || r.JSON200.State != client.ThreadStateClosed {
		t.Fatalf("close anyway: %d %s", r.StatusCode(), r.Body)
	}
	if a, _ := f.bobsAgent.GetAskWithResponse(ctx, shared.Id, &client.GetAskParams{}); a.JSON200 == nil || a.JSON200.State != client.AskStateOpen {
		t.Fatalf("the ask for Anna and Bob stays open: %s", a.Body)
	}
	if len(askItems(inbox(t, f.bob))) != 1 {
		t.Fatalf("Bob's item for it stays open")
	}
	if len(askItems(inbox(t, f.anna))) != 0 || len(askItems(inbox(t, f.anna, client.InboxItemStateDismissed))) != 2 {
		t.Fatalf("Anna's items for both asks are dismissed")
	}
	got, _ := f.bobsAgent.GetAskWithResponse(ctx, alone.Id, &client.GetAskParams{})
	if got.JSON200 == nil || got.JSON200.State != client.AskStateCancelled || got.JSON200.CancelReason == nil || *got.JSON200.CancelReason != "thread_closed" {
		t.Fatalf("the ask for Anna alone is cancelled with thread_closed: %s", got.Body)
	}
	if a := answerAsk(f.bob, shared.Id, "approve"); a.StatusCode() != 200 {
		t.Fatalf("Bob can still answer the shared ask: %d %s", a.StatusCode(), a.Body)
	}
}

// Without a choice an open ask stays as it was before #545 (the default doesn't change for existing clients).
func TestClosingKeepsAnOpenAskByDefault(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newCloseFixture(t)
	mine := f.ask(t, "bob")
	resp, err := f.bob.CloseThreadWithResponse(ctx, f.root.Id, &client.CloseThreadParams{IdempotencyKey: key()}, client.CloseThreadRequest{})
	if err != nil || resp.JSON200 == nil || resp.JSON200.State != client.ThreadStateClosed {
		t.Fatalf("close without a body: %v %s", err, resp.Body)
	}
	if a, _ := f.annasAgent.GetAskWithResponse(ctx, mine.Id, &client.GetAskParams{}); a.JSON200 == nil || a.JSON200.State != client.AskStateOpen || len(askItems(inbox(t, f.bob))) != 1 {
		t.Fatalf("the ask and its item stay open: %s", a.Body)
	}
}

// Archive works from any state: an open thread is closed first (with the inbox settled), a closed one is archived at once,
// an archived one stays; a new message brings it back (#545).
func TestArchiveFromAnyState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newCloseFixture(t)
	seq := bootstrapSeq(t, f.bob)

	r := archiveThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksRefuse)
	if r.JSON200 == nil || r.JSON200.State != client.ThreadStateArchived || r.JSON200.ArchivedAt == nil || r.JSON200.CloseReason == nil {
		t.Fatalf("archive an open thread: %d %s", r.StatusCode(), r.Body)
	}
	if got := openItems(t, f.bob); !slices.Equal(got, []string{"mention:@bob something else, another thread"}) {
		t.Fatalf("the open thread was closed first, so Bob's items for it are done: %q", got)
	}
	events := follow(t, f.bob, seq)
	var types []string
	for len(types) < 2 {
		switch e := next(t, events); e.Type {
		case "thread.closed":
			types = append(types, e.Type)
			if e.Payload["closed_by"] != f.bobMe.User.Id || e.Payload["reason"] != "manual" {
				t.Fatalf("thread.closed: %v", e.Payload)
			}
		case "thread.archived":
			types = append(types, e.Type)
			if e.Payload["reason"] != "manual" {
				t.Fatalf("thread.archived says who archived it: %v", e.Payload)
			}
		}
	}
	if !slices.Equal(types, []string{"thread.closed", "thread.archived"}) {
		t.Fatalf("closed first, then archived: %v", types)
	}
	if list, _ := f.carol.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{}); list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].Id != f.other.Id {
		t.Fatalf("an archived thread leaves the channel list at once: %s", list.Body)
	}

	// Repeat: nothing changes.
	seq = bootstrapSeq(t, f.bob)
	if r := archiveThread(t, f.bob, f.root.Id, client.CloseThreadOpenAsksRefuse); r.JSON200 == nil || r.JSON200.State != client.ThreadStateArchived || bootstrapSeq(t, f.bob) != seq {
		t.Fatalf("archiving an archived thread changes nothing: %d %s", r.StatusCode(), r.Body)
	}
	// A new message reopens it, from archived too.
	reply(t, f.carol, f.root.Id, "one more thing")
	if g, _ := f.carol.GetThreadWithResponse(ctx, f.root.Id, &client.GetThreadParams{}); g.JSON200 == nil || g.JSON200.Thread.State != client.ThreadStateOpen {
		t.Fatalf("a message reopens an archived thread: %s", g.Body)
	}

	// A closed thread is archived straight away.
	if r := closeThread(t, f.bob, f.other.Id, client.CloseThreadOpenAsksKeep); r.JSON200 == nil {
		t.Fatalf("close: %s", r.Body)
	}
	if r := archiveThread(t, f.bob, f.other.Id, client.CloseThreadOpenAsksKeep); r.JSON200 == nil || r.JSON200.State != client.ThreadStateArchived {
		t.Fatalf("archive a closed thread: %d %s", r.StatusCode(), r.Body)
	}
}

// Archiving has the same rights as closing: a thread you can't see is not found, like an unknown id, and a session token
// outside the owner's turn is refused (ADR-0034).
func TestArchivingNeedsTheRightsOfClosing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	thread := w.woke.ThreadId

	hidden := archiveThreadOf(t, w.carol, w.annaBobRoot.ThreadId)
	unknown := archiveThreadOf(t, w.carol, "msg_00000000000000000000000000")
	if hidden.StatusCode() != 404 || unknown.StatusCode() != 404 || hidden.ApplicationproblemJSONDefault.Code != unknown.ApplicationproblemJSONDefault.Code {
		t.Fatalf("an outsider is answered as for an unknown id: %d %s, %d %s", hidden.StatusCode(), hidden.Body, unknown.StatusCode(), unknown.Body)
	}
	if g, _ := w.anna.GetThreadWithResponse(ctx, w.annaBobRoot.ThreadId, &client.GetThreadParams{}); g.JSON200 == nil || g.JSON200.Thread.State != client.ThreadStateOpen {
		t.Fatalf("the refused call changed nothing: %s", g.Body)
	}

	for what, c := range map[string]*client.ClientWithResponses{"a thread token": w.woken(t), "a brief token": w.sessionToken(t, "brief", thread, "")} {
		r := archiveThreadOf(t, c, thread)
		wantScopeProblem(t, "archive_thread with "+what, r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if g, _ := w.carol.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); g.JSON200 == nil || g.JSON200.Thread.State != client.ThreadStateOpen {
		t.Fatalf("the refused calls changed nothing: %s", g.Body)
	}
	if r := archiveThreadOf(t, w.sessionToken(t, "agent", "", ""), thread); r.JSON200 == nil || r.JSON200.State != client.ThreadStateArchived {
		t.Fatalf("an owner's turn archives: %d %s", r.StatusCode(), r.Body)
	}
}

func archiveThreadOf(t *testing.T, c *client.ClientWithResponses, thread string) *client.ArchiveThreadResponse {
	t.Helper()
	return archiveThread(t, c, thread, client.CloseThreadOpenAsksKeep)
}
