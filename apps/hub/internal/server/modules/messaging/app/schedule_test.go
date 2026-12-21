package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// deactivatedPeople stands in for the identity module behind the Deactivated port.
type deactivatedPeople struct {
	mu  sync.Mutex
	ids map[string]bool
}

func (d *deactivatedPeople) deactivate(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ids[id] = true
}

func (d *deactivatedPeople) Deactivated(_ context.Context, _ pgx.Tx, ids []string) (map[string]bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]bool{}
	for _, id := range ids {
		out[id] = d.ids[id]
	}
	return out, nil
}

type scheduleEnv struct {
	svc, other *app.Service // two hubs on one database
	pool       *pgxpool.Pool
	clock      *movableClock
	off        *deactivatedPeople
}

func scheduleSetup(t *testing.T) scheduleEnv {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	clock := &movableClock{now: time.Now().UTC().Truncate(time.Second)}
	events := eventstore.New(pool, eventstore.Options{
		Guard: secretguard.Guard{}, Projectors: store.Projectors(), Policies: []eventstore.Policy{app.ReopenPolicy{}}, Clock: clock,
	})
	off := &deactivatedPeople{ids: map[string]bool{}}
	newHub := func() *app.Service {
		return app.New(events, pool, people, admins{}, nil, app.WithClock(clock), app.WithDeactivated(off))
	}
	env := scheduleEnv{svc: newHub(), other: newHub(), pool: pool, clock: clock, off: off}
	if _, err := env.svc.CreateChannel(ctx, actor("anna"), "k0", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	return env
}

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func (e scheduleEnv) schedulePost(t *testing.T, who, key, body string, in time.Duration) app.ScheduledView {
	t.Helper()
	v, err := e.svc.SchedulePost(context.Background(), actor(who), key, "dev", body, nil, "", e.clock.Now().Add(in))
	if err != nil {
		t.Fatalf("schedule %q: %v", body, err)
	}
	return v
}

func (e scheduleEnv) due(t *testing.T) int {
	t.Helper()
	n, err := e.svc.SendDueScheduled(context.Background(), quiet)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func errCode(err error) string {
	var ke *kernel.Error
	if errors.As(err, &ke) {
		return ke.Code
	}
	return ""
}

func countRows(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// A scheduled message is nothing in the thread list until its time, then an ordinary message of its author, exactly once.
func TestAScheduledMessageIsPostedAtItsTimeAsItsAuthor(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	v := env.schedulePost(t, "anna", "s1", "Restart the swarm", time.Hour)
	if v.Row.State != "pending" || v.Row.Version != 1 || !v.NewThread() || v.Row.AuthorID != "usr_anna" {
		t.Fatalf("scheduled: %+v", v.Row)
	}
	threads, _, err := env.svc.ListThreads(ctx, actor("bob"), "dev", "", 10, false)
	if err != nil || len(threads) != 0 {
		t.Fatalf("a scheduled message is nobody's thread yet: %v %v", len(threads), err)
	}

	env.clock.advance(59 * time.Minute)
	if n := env.due(t); n != 0 {
		t.Fatalf("posted %d a minute early", n)
	}
	env.clock.advance(2 * time.Minute)
	if n := env.due(t); n != 1 {
		t.Fatalf("posted %d at its time", n)
	}
	if n := env.due(t); n != 0 {
		t.Fatalf("posted it again: %d", n)
	}

	posted, err := env.svc.Message(ctx, v.Row.MessageID)
	if err != nil {
		t.Fatal(err)
	}
	if posted.Message.AuthorID != "usr_anna" || posted.Message.Body != "Restart the swarm" || posted.Message.ThreadID != posted.Message.ID ||
		posted.Message.ScheduledID == nil || *posted.Message.ScheduledID != v.Row.ID || posted.Message.ScheduledFor != nil {
		t.Fatalf("the message: %+v", posted.Message)
	}
	if after, err := env.svc.Scheduled(ctx, v.Row.ID); err != nil || after.Row.State != "sent" {
		t.Fatalf("scheduled after: %+v %v", after.Row.State, err)
	}
	// What the log says: scheduled, then one message.posted that carries the scheduled id.
	if got := eventTypes(t, env.pool, "message."); !same(got, "message.scheduled", "message.posted") {
		t.Fatalf("events: %v", got)
	}
}

// Two hubs on one database race for the same due messages: each is posted exactly once.
func TestTwoTimersPostEachScheduledMessageExactlyOnce(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	const n = 12
	ids := make([]string, n)
	for i := range ids {
		ids[i] = env.schedulePost(t, "anna", "", "Message", time.Hour+time.Duration(i)*time.Second).Row.MessageID
	}
	env.clock.advance(2 * time.Hour)

	var wg sync.WaitGroup
	var mu sync.Mutex
	posted := 0
	for i := range 6 {
		svc := env.svc
		if i%2 == 1 {
			svc = env.other
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := svc.SendDueScheduled(ctx, quiet)
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			posted += got
			mu.Unlock()
		}()
	}
	wg.Wait()
	if posted != n {
		t.Fatalf("the timers posted %d messages for %d scheduled", posted, n)
	}
	if got := countRows(t, env.pool, "SELECT count(*) FROM events WHERE type = 'message.posted'"); got != n {
		t.Fatalf("%d message.posted events for %d scheduled messages", got, n)
	}
	if got := countRows(t, env.pool, "SELECT count(*) FROM messages WHERE scheduled_id IS NOT NULL"); got != n {
		t.Fatalf("%d messages say they were scheduled", got)
	}
	for _, id := range ids {
		if m, err := env.svc.Message(ctx, id); err != nil || m.Message.Body != "Message" {
			t.Fatalf("message %s: %v", id, err)
		}
	}
}

// After downtime the hub posts what is overdue and says what it was scheduled for; what is more than a day late is not posted.
func TestOverdueMessagesArePostedLateOrNotAtAll(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	late := env.schedulePost(t, "anna", "", "Restart the swarm", time.Hour)
	tooLate := env.schedulePost(t, "anna", "", "Standup is at ten", 2*time.Hour)

	// The hub was down from before the first to 5 hours after it, and 25 hours after the second.
	env.clock.advance(6 * time.Hour)
	env.schedulePost(t, "bob", "", "Fresh", time.Minute)
	env.clock.advance(time.Minute)
	// Make the second one too late by moving its time back, as a longer downtime would have.
	if _, err := env.pool.Exec(ctx, "UPDATE scheduled_messages SET send_at = $2 WHERE id = $1", tooLate.Row.ID, env.clock.Now().Add(-25*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if n := env.due(t); n != 2 {
		t.Fatalf("posted %d, want the late one and the fresh one", n)
	}

	m, err := env.svc.Message(ctx, late.Row.MessageID)
	if err != nil {
		t.Fatal(err)
	}
	if m.Message.ScheduledFor == nil || !m.Message.ScheduledFor.Equal(late.Row.SendAt) {
		t.Fatalf("a message posted five hours late says what it was scheduled for: %+v", m.Message.ScheduledFor)
	}
	if _, err := env.svc.Message(ctx, tooLate.Row.MessageID); errCode(err) != "thread_not_found" {
		t.Fatalf("a message more than 24 hours late was posted: %v", err)
	}
	failed, err := env.svc.Scheduled(ctx, tooLate.Row.ID)
	if err != nil || failed.Row.State != "failed" || failed.Row.FailureCode != "schedule_overdue" {
		t.Fatalf("the overdue one: %+v %v", failed.Row, err)
	}
	// Its author sees it, with its text, until they cancel it.
	list, _, err := env.svc.ListScheduled(ctx, actor("anna"), "", 10)
	if err != nil || len(list) != 1 || list[0].Row.ID != tooLate.Row.ID || list[0].Row.Body != "Standup is at ten" {
		t.Fatalf("list after: %v %v", list, err)
	}
	if n := env.due(t); n != 0 {
		t.Fatalf("it was tried again: %d", n)
	}
}

// Authorization is checked again when it is sent: an author deactivated meanwhile posts nothing, and is told through the
// failed message.
func TestAnAuthorWhoLostAccessPostsNothing(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	v := env.schedulePost(t, "bob", "", "Morning!", time.Hour)
	env.off.deactivate("usr_bob")
	env.clock.advance(2 * time.Hour)
	if n := env.due(t); n != 0 {
		t.Fatalf("posted %d as a deactivated person", n)
	}
	got, err := env.svc.Scheduled(ctx, v.Row.ID)
	if err != nil || got.Row.State != "failed" || got.Row.FailureCode != "scheduled_author_inactive" {
		t.Fatalf("scheduled after: %+v %v", got.Row, err)
	}
	if n := countRows(t, env.pool, "SELECT count(*) FROM messages"); n != 0 {
		t.Fatalf("%d messages", n)
	}
}

// A reply loses its thread when the person can no longer see it: here a direct conversation of the agent's unit.
func TestAScheduledReplyFollowsTheThreadsVisibility(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	root, err := env.svc.Post(ctx, actor("anna"), "p1", "dev", "Starting on #309", nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	reply, err := env.svc.ScheduleReply(ctx, actor("bob"), "r1", root.Message.ID, "Checking in: is CI green?", nil, "", env.clock.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if reply.NewThread() || reply.Row.ThreadID != root.Message.ID {
		t.Fatalf("a reply: %+v", reply.Row)
	}
	// A direct conversation nobody sees but Anna and Bob: Carol can't schedule into it, as she can't post.
	dm, _, err := env.svc.StartDirect(ctx, actor("anna"), "d1", []string{"bob"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SchedulePostDirect(ctx, actor("carol"), "d2", dm.Space.ID, "psst", nil, "", nil, env.clock.Now().Add(time.Hour)); errCode(err) != "conversation_not_found" {
		t.Fatalf("carol schedules into anna and bob's conversation: %v", err)
	}
	if _, err := env.svc.ScheduleReply(ctx, actor("carol"), "r2", "msg_does_not_exist", "x", nil, "", env.clock.Now().Add(time.Hour)); errCode(err) != "thread_not_found" {
		t.Fatalf("a reply in an unknown thread: %v", err)
	}
	env.clock.advance(2 * time.Hour)
	if n := env.due(t); n != 1 {
		t.Fatalf("posted %d", n)
	}
	got, err := env.svc.Message(ctx, reply.Row.MessageID)
	if err != nil || got.Message.ThreadID != root.Message.ID || got.Message.AuthorID != "usr_bob" {
		t.Fatalf("the reply: %+v %v", got.Message, err)
	}
}

// A message is refused for a secret when it is scheduled: nothing of it is stored, in the log or the read model.
func TestTheSecretGuardRunsWhenSchedulingAndEditing(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	secret := "key: " + "AKIA" + "Q3MZ7TBLKX4NR2WH" // built in two parts so no scanner takes it for a real key
	if _, err := env.svc.SchedulePost(ctx, actor("anna"), "", "dev", secret, nil, "", env.clock.Now().Add(time.Hour)); errCode(err) != "secret_detected" {
		t.Fatalf("scheduling a secret: %v", err)
	}
	if n := countRows(t, env.pool, "SELECT count(*) FROM events WHERE type LIKE 'message.sched%'") + countRows(t, env.pool, "SELECT count(*) FROM scheduled_messages"); n != 0 {
		t.Fatalf("a refused message left %d traces", n)
	}
	v := env.schedulePost(t, "anna", "", "Fine", time.Hour)
	if _, err := env.svc.EditScheduled(ctx, actor("anna"), "", v.Row.ID, 1, &secret, nil); errCode(err) != "secret_detected" {
		t.Fatalf("editing in a secret: %v", err)
	}
	if got, _ := env.svc.Scheduled(ctx, v.Row.ID); got.Row.Body != "Fine" || got.Row.Version != 1 {
		t.Fatalf("a refused edit changed it: %+v", got.Row)
	}
}

// Cancelling before the time: never posted, and what it said is gone from the read model and the log.
func TestCancellingAScheduledMessageRemovesItsBody(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	v := env.schedulePost(t, "anna", "", "A draft nobody should read", time.Hour)
	edited := "A draft nobody should read, edited"
	if _, err := env.svc.EditScheduled(ctx, actor("anna"), "", v.Row.ID, 1, &edited, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.CancelScheduled(ctx, actor("bob"), v.Row.ID); errCode(err) != "scheduled_message_not_found" {
		t.Fatalf("someone else cancels it: %v", err)
	}
	if _, err := env.svc.CancelScheduled(ctx, actor("anna/agent"), v.Row.ID); errCode(err) != "scheduled_message_not_found" {
		t.Fatalf("her agent cancels it: %v", err)
	}
	got, err := env.svc.CancelScheduled(ctx, actor("anna"), v.Row.ID)
	if err != nil || got.Row.State != "cancelled" || got.Row.Body != "" {
		t.Fatalf("cancel: %+v %v", got.Row, err)
	}
	if _, err := env.svc.CancelScheduled(ctx, actor("anna"), v.Row.ID); errCode(err) != "scheduled_message_closed" {
		t.Fatalf("cancelling twice: %v", err)
	}
	env.clock.advance(2 * time.Hour)
	if n := env.due(t); n != 0 {
		t.Fatalf("posted %d after cancelling", n)
	}
	if n := countRows(t, env.pool, "SELECT count(*) FROM messages"); n != 0 {
		t.Fatalf("%d messages", n)
	}
	rows, err := env.pool.Query(ctx, "SELECT type, payload FROM events WHERE type LIKE 'message.sched%' ORDER BY seq")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var typ string
		var payload []byte
		if err := rows.Scan(&typ, &payload); err != nil {
			t.Fatal(err)
		}
		var p map[string]any
		if err := json.Unmarshal(payload, &p); err != nil {
			t.Fatal(err)
		}
		if body, ok := p["body"]; ok && body != "" {
			t.Fatalf("%s still holds its body: %v", typ, body)
		}
		seen++
	}
	if seen != 3 {
		t.Fatalf("events seen: %d", seen)
	}
}

// Editing and rescheduling go by version; only the author edits; send now posts through the same write path.
func TestEditRescheduleAndSendNow(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	v := env.schedulePost(t, "anna", "", "Restart the swarm", time.Hour)

	later := env.clock.Now().Add(3 * time.Hour)
	body := "Restart the swarm on #309"
	got, err := env.svc.EditScheduled(ctx, actor("anna"), "e1", v.Row.ID, 1, &body, &later)
	if err != nil || got.Row.Version != 2 || got.Row.Body != body || !got.Row.SendAt.Equal(later) {
		t.Fatalf("edit: %+v %v", got.Row, err)
	}
	if _, err := env.svc.EditScheduled(ctx, actor("anna"), "e2", v.Row.ID, 1, &body, &later); errCode(err) != "scheduled_message_version_mismatch" {
		t.Fatalf("a stale edit: %v", err)
	}
	if _, err := env.svc.EditScheduled(ctx, actor("bob"), "e3", v.Row.ID, 2, &body, nil); errCode(err) != "scheduled_message_not_found" {
		t.Fatalf("someone else's edit: %v", err)
	}
	soon := env.clock.Now().Add(10 * time.Second)
	if _, err := env.svc.EditScheduled(ctx, actor("anna"), "e4", v.Row.ID, 2, nil, &soon); errCode(err) != "schedule_too_soon" {
		t.Fatalf("rescheduling too soon: %v", err)
	}
	// The old time passes: nothing is posted at it.
	env.clock.advance(90 * time.Minute)
	if n := env.due(t); n != 0 {
		t.Fatalf("posted %d at the old time", n)
	}

	if _, err := env.svc.SendScheduledNow(ctx, actor("bob"), "n0", v.Row.ID); errCode(err) != "scheduled_message_not_found" {
		t.Fatalf("someone else sends it now: %v", err)
	}
	sent, err := env.svc.SendScheduledNow(ctx, actor("anna"), "n1", v.Row.ID)
	if err != nil || sent.Message.Body != body || sent.Message.AuthorID != "usr_anna" || sent.Message.ScheduledFor != nil {
		t.Fatalf("send now: %+v %v", sent.Message, err)
	}
	// A retry with the same key is the same message; a new key finds it sent.
	if again, err := env.svc.SendScheduledNow(ctx, actor("anna"), "n1", v.Row.ID); err != nil || again.Message.ID != sent.Message.ID {
		t.Fatalf("the retry: %v", err)
	}
	if _, err := env.svc.SendScheduledNow(ctx, actor("anna"), "n2", v.Row.ID); errCode(err) != "scheduled_message_closed" {
		t.Fatalf("sending twice: %v", err)
	}
	env.clock.advance(2 * time.Hour)
	if n := env.due(t); n != 0 {
		t.Fatalf("posted %d after it was sent now", n)
	}
	if n := countRows(t, env.pool, "SELECT count(*) FROM messages"); n != 1 {
		t.Fatalf("%d messages", n)
	}
}

// The limits: a minute ahead, 30 days, 50 pending per author; and an agent schedules as itself, which only it sees.
func TestSchedulingLimitsAndWhoSeesWhat(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	post := func(who string, in time.Duration) error {
		_, err := env.svc.SchedulePost(ctx, actor(who), "", "dev", "x", nil, "", env.clock.Now().Add(in))
		return err
	}
	if err := post("anna", 30*time.Second); errCode(err) != "schedule_too_soon" {
		t.Fatalf("30 seconds ahead: %v", err)
	}
	if err := post("anna", 31*24*time.Hour); errCode(err) != "schedule_too_far" {
		t.Fatalf("31 days ahead: %v", err)
	}
	for i := range 50 {
		if err := post("anna", time.Hour+time.Duration(i)*time.Minute); err != nil {
			t.Fatalf("scheduled message %d: %v", i+1, err)
		}
	}
	if err := post("anna", 5*time.Hour); errCode(err) != "too_many_scheduled_messages" {
		t.Fatalf("the 51st: %v", err)
	}
	// The limit is per author: Anna's agent and Bob have their own.
	if err := post("anna/agent", time.Hour); err != nil {
		t.Fatalf("her agent's first: %v", err)
	}
	if err := post("bob", time.Hour); err != nil {
		t.Fatalf("bob's first: %v", err)
	}

	// Anna lists hers (soonest first, paged); her agent's and Bob's are not among them.
	var all []app.ScheduledView
	after := ""
	for {
		page, next, err := env.svc.ListScheduled(ctx, actor("anna"), after, 20)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, page...)
		if next == "" {
			break
		}
		after = next
	}
	if len(all) != 50 {
		t.Fatalf("anna lists %d", len(all))
	}
	for i, v := range all {
		if v.Row.AuthorID != "usr_anna" || (i > 0 && v.Row.SendAt.Before(all[i-1].Row.SendAt)) {
			t.Fatalf("entry %d: %+v", i, v.Row)
		}
	}
	mine, _, err := env.svc.ListScheduled(ctx, actor("anna/agent"), "", 10)
	if err != nil || len(mine) != 1 || mine[0].Row.AuthorID != "agt_anna" {
		t.Fatalf("her agent's list: %v %v", mine, err)
	}
	// An agent's scheduled message is posted as the agent, never as its owner (ADR-0027).
	env.clock.advance(2 * time.Hour)
	env.due(t)
	m, err := env.svc.Message(ctx, mine[0].Row.MessageID)
	if err != nil || m.Message.AuthorID != "agt_anna" {
		t.Fatalf("the agent's message: %+v %v", m.Message, err)
	}
}

// A thread-scoped session token reaches only the scheduled messages in its own threads, as it writes only there.
func TestASessionTokenManagesOnlyItsOwnThreadsScheduledMessages(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	root, err := env.svc.Post(ctx, actor("anna"), "p1", "dev", "Thread A", nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	other, err := env.svc.Post(ctx, actor("anna"), "p2", "dev", "Thread B", nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	agentActor := actor("anna/agent") // the agent with no session token: it may write anywhere
	inA, err := env.svc.ScheduleReply(ctx, agentActor, "a1", root.Message.ID, "In A", nil, "", env.clock.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.ScheduleReply(ctx, agentActor, "a2", other.Message.ID, "In B", nil, "", env.clock.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	session := agentActor
	session.Session = &auth.Session{Scope: auth.ScopeThread, ThreadID: root.Message.ID, Threads: []string{root.Message.ID}}
	list, _, err := env.svc.ListScheduled(ctx, session, "", 10)
	if err != nil || len(list) != 1 || list[0].Row.ID != inA.Row.ID {
		t.Fatalf("the session's list: %v %v", list, err)
	}
	all, _, _ := env.svc.ListScheduled(ctx, agentActor, "", 10)
	var inB app.ScheduledView
	for _, v := range all {
		if v.Row.ID != inA.Row.ID {
			inB = v
		}
	}
	if _, err := env.svc.CancelScheduled(ctx, session, inB.Row.ID); errCode(err) != "scheduled_message_not_found" {
		t.Fatalf("a session cancels one in another thread: %v", err)
	}
	if _, err := env.svc.CancelScheduled(ctx, session, inA.Row.ID); err != nil {
		t.Fatalf("a session cancels its own: %v", err)
	}
}

// Deleting the message a scheduled message became removes the copy of its text too, in the log and the read model.
func TestDeletingTheMessageItBecameRemovesTheScheduledCopy(t *testing.T) {
	ctx := context.Background()
	env := scheduleSetup(t)
	v := env.schedulePost(t, "anna", "", "Something to take back", time.Hour)
	env.clock.advance(2 * time.Hour)
	env.due(t)
	if _, err := env.svc.DeleteMessage(ctx, actor("anna"), "x1", v.Row.MessageID, nil); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, env.pool, "SELECT count(*) FROM scheduled_messages WHERE body <> ''"); n != 0 {
		t.Fatalf("the read model keeps the text: %d", n)
	}
	if n := countRows(t, env.pool, "SELECT count(*) FROM events WHERE type = 'message.scheduled' AND payload->>'body' <> ''"); n != 0 {
		t.Fatalf("the log keeps the text: %d", n)
	}
}
