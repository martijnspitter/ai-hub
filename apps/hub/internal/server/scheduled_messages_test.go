package server_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Send later (#309): a message written now and posted by the hub at a chosen time, as its author. These tests run a hub on
// a clock they move, and run its timer by hand.

// hubClock is the clock of the hub in these tests.
type hubClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *hubClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *hubClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// startServerWithClock runs a hub whose clock the test moves, and whose timer for scheduled messages the test runs (postDue).
func startServerWithClock(t *testing.T) (base string, clock *hubClock, databaseURL string) {
	t.Helper()
	clock = &hubClock{now: time.Now().UTC().Truncate(time.Second)}
	databaseURL = testpg.Database(t)
	base, _ = startServerOptions(t, true, databaseURL, func(*config.Config) {}, server.WithClock(clock), server.WithoutScheduledTimer())
	return base, clock, databaseURL
}

// postDue runs the timer that posts scheduled messages now and returns how many it posted.
func postDue(t *testing.T, base string) int {
	t.Helper()
	s, ok := servers.Load(base)
	if !ok {
		t.Fatalf("no server at %s", base)
	}
	n, err := s.(*server.Server).PostDueScheduled(context.Background())
	if err != nil {
		t.Fatalf("post due scheduled messages: %v", err)
	}
	return n
}

func schedule(t *testing.T, c *client.ClientWithResponses, channel, body string, at time.Time) *client.PostMessageResponse {
	t.Helper()
	r, err := c.PostMessageWithResponse(context.Background(), channel, &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: body, SendAt: &at})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func scheduledOf(t *testing.T, c *client.ClientWithResponses) []client.ScheduledMessage {
	t.Helper()
	r, err := c.ListScheduledMessagesWithResponse(context.Background(), &client.ListScheduledMessagesParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_scheduled_messages: %v %s", err, r.Body)
	}
	return r.JSON200.Data
}

func hasEvent(events <-chan client.Event, typ string, within time.Duration) (client.Event, bool) {
	deadline := time.After(within)
	for {
		select {
		case e := <-events:
			if e.Type == typ {
				return e, true
			}
		case <-deadline:
			return client.Event{}, false
		}
	}
}

// The whole life of a scheduled message over the API: 202 and a scheduled message only its author sees, edit, reschedule,
// posted at its time as an ordinary message that says it was scheduled, and what is closed stays closed.
func TestAScheduledMessageIsPostedAtItsTime(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, clock, _ := startServerWithClock(t)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	annasStream := follow(t, anna, bootstrapSeq(t, anna))
	bobsStream := follow(t, bob, bootstrapSeq(t, bob))

	at := clock.Now().Add(2 * time.Hour)
	r := schedule(t, anna, "dev", "Usage limit is reset: restart the swarm on #309.", at)
	s := r.JSON202
	if r.StatusCode() != http.StatusAccepted || s == nil || s.State != client.ScheduledMessageStatePending || s.Kind != client.ScheduledMessageKindNewThread ||
		s.Version != 1 || !s.SendAt.Equal(at) || s.ThreadId != s.MessageId || s.Id[:4] != "sch_" || s.Body != "Usage limit is reset: restart the swarm on #309." {
		t.Fatalf("post_message with send_at: %d %s", r.StatusCode(), r.Body)
	}
	// Nothing is posted: no thread, and Bob sees nothing of it, in a list or on his stream.
	threads, _ := bob.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{})
	if threads.JSON200 == nil || len(threads.JSON200.Data) != 0 {
		t.Fatalf("a scheduled message is a thread already: %s", threads.Body)
	}
	if got := scheduledOf(t, bob); len(got) != 0 {
		t.Fatalf("bob lists anna's: %+v", got)
	}
	if got := scheduledOf(t, anna); len(got) != 1 || got[0].Id != s.Id {
		t.Fatalf("anna's list: %+v", got)
	}
	if e, ok := hasEvent(annasStream, "message.scheduled", 5*time.Second); !ok || e.Payload["scheduled_id"] != s.Id {
		t.Fatalf("anna's stream has no message.scheduled: %+v", e)
	}

	// Edit and reschedule, with the version she read.
	body, later := "Restart the swarm on #309 and #310.", clock.Now().Add(3*time.Hour)
	stale, _ := anna.EditScheduledMessageWithResponse(ctx, s.Id, &client.EditScheduledMessageParams{IfMatch: `"7"`, IdempotencyKey: key()}, client.EditScheduledMessageRequest{Body: &body})
	if problem(stale.StatusCode(), stale.ApplicationproblemJSONDefault) != "scheduled_message_version_mismatch" || stale.StatusCode() != http.StatusPreconditionFailed {
		t.Fatalf("a stale edit: %d %s", stale.StatusCode(), stale.Body)
	}
	edited, _ := anna.EditScheduledMessageWithResponse(ctx, s.Id, &client.EditScheduledMessageParams{IfMatch: `"1"`, IdempotencyKey: key()}, client.EditScheduledMessageRequest{Body: &body, SendAt: &later})
	if edited.JSON200 == nil || edited.JSON200.Version != 2 || edited.JSON200.Body != body || !edited.JSON200.SendAt.Equal(later) {
		t.Fatalf("edit_scheduled_message: %d %s", edited.StatusCode(), edited.Body)
	}
	foreign, _ := bob.EditScheduledMessageWithResponse(ctx, s.Id, &client.EditScheduledMessageParams{IfMatch: `"2"`, IdempotencyKey: key()}, client.EditScheduledMessageRequest{Body: &body})
	if problem(foreign.StatusCode(), foreign.ApplicationproblemJSONDefault) != "scheduled_message_not_found" {
		t.Fatalf("bob edits anna's: %d %s", foreign.StatusCode(), foreign.Body)
	}

	// The old time passes: nothing. The new one: it is posted once, as Anna, saying which scheduled message it was.
	clock.advance(2*time.Hour + 5*time.Minute)
	if n := postDue(t, base); n != 0 {
		t.Fatalf("posted %d at the old time", n)
	}
	clock.advance(time.Hour)
	if n := postDue(t, base); n != 1 {
		t.Fatalf("posted %d at its time", n)
	}
	if n := postDue(t, base); n != 0 {
		t.Fatalf("posted it again: %d", n)
	}
	posted, _ := bob.GetMessageWithResponse(ctx, s.MessageId)
	if m := posted.JSON200; m == nil || m.Author.Handle != "anna" || m.Body != body || m.ScheduledId == nil || *m.ScheduledId != s.Id {
		t.Fatalf("the posted message: %s", posted.Body)
	}
	if e, ok := hasEvent(bobsStream, "message.posted", 5*time.Second); !ok || e.Payload["scheduled_id"] != s.Id || e.Actor.Handle != "anna" {
		t.Fatalf("bob's stream: %+v", e)
	}
	// Bob never saw the scheduling, only the message.
	for len(bobsStream) > 0 {
		if e := <-bobsStream; e.Type == "message.scheduled" {
			t.Fatalf("bob saw a scheduled message on his stream: %+v", e)
		}
	}
	if got := scheduledOf(t, anna); len(got) != 0 {
		t.Fatalf("anna's list after it was sent: %+v", got)
	}
	closed, _ := anna.EditScheduledMessageWithResponse(ctx, s.Id, &client.EditScheduledMessageParams{IfMatch: `"2"`, IdempotencyKey: key()}, client.EditScheduledMessageRequest{Body: &body})
	if problem(closed.StatusCode(), closed.ApplicationproblemJSONDefault) != "scheduled_message_closed" || closed.StatusCode() != http.StatusConflict {
		t.Fatalf("editing a sent one: %d %s", closed.StatusCode(), closed.Body)
	}
}

// Reply and direct conversations take send_at too; send now posts through the same write path; cancel removes the text.
func TestScheduledRepliesDirectMessagesSendNowAndCancel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, clock, databaseURL := startServerWithClock(t)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	createChannel(t, anna, "dev")
	root := post(t, bob, "dev", "Starting on #309")
	at := clock.Now().Add(time.Hour)

	// A reply: 202 with a reply, in the thread.
	reply, _ := anna.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Is CI green yet?", SendAt: &at})
	if r := reply.JSON202; r == nil || r.Kind != client.ScheduledMessageKindReply || r.ThreadId != root.Id || r.MessageId == r.ThreadId {
		t.Fatalf("reply_to_thread with send_at: %d %s", reply.StatusCode(), reply.Body)
	}
	// It can't answer an ask.
	ask := "ask_01jd7k6n9fexbr5q2w8y3zt4hr"
	bad, _ := anna.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "yes", SendAt: &at, AnswersAskId: &ask})
	if problem(bad.StatusCode(), bad.ApplicationproblemJSONDefault) != "schedule_cannot_answer_ask" {
		t.Fatalf("a scheduled answer to an ask: %d %s", bad.StatusCode(), bad.Body)
	}
	// A direct conversation Carol isn't in is as unknown to her as for a live post.
	dm, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()}, client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	direct, _ := anna.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "Morning!", SendAt: &at})
	if direct.JSON202 == nil || direct.JSON202.ChannelId != dm.JSON201.Id || direct.JSON202.Kind != client.ScheduledMessageKindNewThread {
		t.Fatalf("post_direct_message with send_at: %d %s", direct.StatusCode(), direct.Body)
	}
	hidden, _ := carol.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "psst", SendAt: &at})
	if problem(hidden.StatusCode(), hidden.ApplicationproblemJSONDefault) != "conversation_not_found" {
		t.Fatalf("carol schedules into anna and bob's conversation: %d %s", hidden.StatusCode(), hidden.Body)
	}

	// Send now: posted at once, as a live message, and the scheduled one is sent.
	sent, _ := anna.SendScheduledMessageNowWithResponse(ctx, reply.JSON202.Id, &client.SendScheduledMessageNowParams{IdempotencyKey: key()})
	if m := sent.JSON201; m == nil || m.Id != reply.JSON202.MessageId || m.ThreadId != root.Id || m.Author.Handle != "anna" || m.Body != "Is CI green yet?" {
		t.Fatalf("send_scheduled_message_now: %d %s", sent.StatusCode(), sent.Body)
	}
	again, _ := anna.SendScheduledMessageNowWithResponse(ctx, reply.JSON202.Id, &client.SendScheduledMessageNowParams{IdempotencyKey: key()})
	if problem(again.StatusCode(), again.ApplicationproblemJSONDefault) != "scheduled_message_closed" {
		t.Fatalf("sending it twice: %d %s", again.StatusCode(), again.Body)
	}
	other, _ := bob.SendScheduledMessageNowWithResponse(ctx, direct.JSON202.Id, &client.SendScheduledMessageNowParams{IdempotencyKey: key()})
	if problem(other.StatusCode(), other.ApplicationproblemJSONDefault) != "scheduled_message_not_found" {
		t.Fatalf("bob sends anna's now: %d %s", other.StatusCode(), other.Body)
	}

	// Cancel: the text is gone from the answer, the read model and the log, and nothing is posted.
	cancelled, _ := anna.CancelScheduledMessageWithResponse(ctx, direct.JSON202.Id)
	if c := cancelled.JSON200; c == nil || c.State != client.ScheduledMessageStateCancelled || c.Body != "" {
		t.Fatalf("cancel_scheduled_message: %d %s", cancelled.StatusCode(), cancelled.Body)
	}
	var withBody int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM events WHERE type = 'message.scheduled' AND payload->>'body' = 'Morning!'").Scan(&withBody); err != nil || withBody != 0 {
		t.Fatalf("the log keeps a cancelled message's text: %d %v", withBody, err)
	}
	again2, _ := anna.CancelScheduledMessageWithResponse(ctx, direct.JSON202.Id)
	if problem(again2.StatusCode(), again2.ApplicationproblemJSONDefault) != "scheduled_message_closed" {
		t.Fatalf("cancelling twice: %d %s", again2.StatusCode(), again2.Body)
	}
	clock.advance(2 * time.Hour)
	if n := postDue(t, base); n != 0 {
		t.Fatalf("posted %d after cancelling", n)
	}
}

// The problems of scheduling, with their codes: too soon, too far, over 50 pending, and a secret is refused at once.
func TestSchedulingProblems(t *testing.T) {
	t.Parallel()
	base, clock, databaseURL := startServerWithClock(t)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	code := func(r *client.PostMessageResponse) string {
		return problem(r.StatusCode(), r.ApplicationproblemJSONDefault)
	}

	if r := schedule(t, anna, "dev", "x", clock.Now().Add(30*time.Second)); code(r) != "schedule_too_soon" || r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("30 seconds ahead: %d %s", r.StatusCode(), r.Body)
	}
	if r := schedule(t, anna, "dev", "x", clock.Now().Add(31*24*time.Hour)); code(r) != "schedule_too_far" {
		t.Fatalf("31 days ahead: %d %s", r.StatusCode(), r.Body)
	}
	secret := "key: " + "AKIA" + "Q3MZ7TBLKX4NR2WH" // two parts, so no scanner takes it for a real key
	if r := schedule(t, anna, "dev", secret, clock.Now().Add(time.Hour)); code(r) != "secret_detected" {
		t.Fatalf("a secret: %d %s", r.StatusCode(), r.Body)
	}
	if r := schedule(t, anna, "nowhere", "x", clock.Now().Add(time.Hour)); code(r) != "channel_not_found" {
		t.Fatalf("an unknown channel: %d %s", r.StatusCode(), r.Body)
	}
	var stored int
	if err := pool.QueryRow(context.Background(), "SELECT (SELECT count(*) FROM scheduled_messages) + (SELECT count(*) FROM events WHERE type LIKE 'message.sched%')").Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("a refused message left %d traces: %v", stored, err)
	}
	for i := range 50 {
		if r := schedule(t, anna, "dev", "x", clock.Now().Add(time.Hour+time.Duration(i)*time.Minute)); r.JSON202 == nil {
			t.Fatalf("scheduled message %d: %d %s", i+1, r.StatusCode(), r.Body)
		}
	}
	if r := schedule(t, anna, "dev", "x", clock.Now().Add(5*time.Hour)); code(r) != "too_many_scheduled_messages" || r.StatusCode() != http.StatusConflict {
		t.Fatalf("the 51st: %d %s", r.StatusCode(), r.Body)
	}
	// Paged, soonest first.
	page, _ := anna.ListScheduledMessagesWithResponse(context.Background(), &client.ListScheduledMessagesParams{Limit: ptr(20)})
	if page.JSON200 == nil || len(page.JSON200.Data) != 20 || page.JSON200.NextCursor == nil {
		t.Fatalf("the first page: %s", page.Body)
	}
}

// An owner's scheduled message wakes their agent as the owner's own words do (#68): the hub's wake decision for it is the
// same as for a live message, and not the ask Bob's gets. The wake follows the message's author, never the timer.
func TestAnOwnersScheduledMessageWakesTheirAgentLikeALiveOne(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, clock, _ := startServerWithClock(t)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	registerRunner(t, anna, "anna's laptop")

	scheduledDM := func(from *client.ClientWithResponses, body string) client.Message {
		dm, _ := from.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()}, client.CreateDirectConversationRequest{Participants: []string{"anna/agent"}})
		c := dm.JSON201
		if c == nil {
			c = dm.JSON200
		}
		at := clock.Now().Add(time.Hour)
		r, _ := from.PostDirectMessageWithResponse(ctx, c.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: body, SendAt: &at, Addressed: &[]string{"anna/agent"}})
		if r.JSON202 == nil {
			t.Fatalf("schedule %q: %d %s", body, r.StatusCode(), r.Body)
		}
		clock.advance(2 * time.Hour)
		if n := postDue(t, base); n != 1 {
			t.Fatalf("posted %d", n)
		}
		m, _ := from.GetMessageWithResponse(ctx, r.JSON202.MessageId)
		if m.JSON200 == nil {
			t.Fatalf("the posted message: %s", m.Body)
		}
		return *m.JSON200
	}
	itemOf := func(m client.Message) client.InboxItem {
		for _, it := range inbox(t, annasAgent) {
			if it.MessageId == m.Id {
				return it
			}
		}
		t.Fatalf("no item in Anna's agent's inbox for %q", m.Body)
		return client.InboxItem{}
	}

	fromAnna := scheduledDM(anna, "Restart the swarm on #309, the limit is reset.")
	if fromAnna.Author.Handle != "anna" {
		t.Fatalf("the author: %+v", fromAnna.Author)
	}
	item := itemOf(fromAnna)
	if item.Wake == nil || item.Wake.State != client.InboxItemWakeApproved || item.Wake.AskId != nil {
		t.Fatalf("the wake decision of the owner's scheduled message: %+v", item.Wake)
	}
	if w := requestWake(t, annasAgent, item.Id, client.WakeModeWork); w.Decision != client.WakeRuleAuto || w.Reason != client.WakeRequestReasonOwnTrigger {
		t.Fatalf("work wake for the owner's scheduled message: %+v", w)
	}
	// Bob's scheduled message to the agent is Bob's: the owner is asked, as for a live one.
	fromBob := scheduledDM(bob, "Can you look at the flaky test?")
	if w := itemOf(fromBob).Wake; w == nil || w.State != client.InboxItemWakePending {
		t.Fatalf("the wake decision of bob's scheduled message: %+v", w)
	}
}

// A thread-scoped session token schedules and manages only in its own thread (ADR-0034), as it writes only there.
func TestASessionTokenSchedulesOnlyInItsOwnThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	session := w.woken(t) // thread scope on the thread Carol's message started
	at := time.Now().Add(time.Hour)

	own, _ := session.ReplyToThreadWithResponse(ctx, w.woke.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "I'll check back.", SendAt: &at})
	if own.JSON202 == nil || own.JSON202.ThreadId != w.woke.ThreadId {
		t.Fatalf("a scheduled reply in the session's own thread: %d %s", own.StatusCode(), own.Body)
	}
	elsewhere, _ := session.ReplyToThreadWithResponse(ctx, w.elsewhere.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Hi", SendAt: &at})
	wantScopeProblem(t, "a scheduled reply elsewhere", elsewhere.StatusCode(), elsewhere.ApplicationproblemJSONDefault)
	newThread, _ := session.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "A new thread", SendAt: &at})
	wantScopeProblem(t, "a scheduled new thread", newThread.StatusCode(), newThread.ApplicationproblemJSONDefault)

	// The agent's own scheduled message in another thread isn't the session's to see or touch.
	other, _ := w.annasAgent.ReplyToThreadWithResponse(ctx, w.elsewhere.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "Later", SendAt: &at})
	if other.JSON202 == nil {
		t.Fatalf("the agent schedules in #ops: %d %s", other.StatusCode(), other.Body)
	}
	if got := scheduledOf(t, session); len(got) != 1 || got[0].Id != own.JSON202.Id {
		t.Fatalf("the session's list: %+v", got)
	}
	if got := scheduledOf(t, w.annasAgent); len(got) != 2 {
		t.Fatalf("the agent's own list: %+v", got)
	}
	cancel, _ := session.CancelScheduledMessageWithResponse(ctx, other.JSON202.Id)
	if problem(cancel.StatusCode(), cancel.ApplicationproblemJSONDefault) != "scheduled_message_not_found" {
		t.Fatalf("the session cancels one in another thread: %d %s", cancel.StatusCode(), cancel.Body)
	}
	if mine, _ := session.CancelScheduledMessageWithResponse(ctx, own.JSON202.Id); mine.JSON200 == nil || mine.JSON200.State != client.ScheduledMessageStateCancelled {
		t.Fatalf("the session cancels its own: %d %s", mine.StatusCode(), mine.Body)
	}
	// Anna's person token never lists the agent's: they are different authors (ADR-0027).
	if got := scheduledOf(t, w.anna); len(got) != 0 {
		t.Fatalf("anna lists her agent's scheduled messages: %+v", got)
	}
}
