package app_test

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// movableClock is the clock of the hub in these tests: events are stamped with it and the timers read it.
type movableClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *movableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *movableClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// openIn is what the other modules would say is open: the thread ids it holds.
type openIn struct {
	mu      sync.Mutex
	threads map[string]bool
}

func (o *openIn) set(id string, open bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.threads[id] = open
}

func (o *openIn) work(_ context.Context, _ store.DBTX, ids []string) ([]string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var out []string
	for _, id := range ids {
		if o.threads[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func closeSetup(t *testing.T) (*app.Service, *pgxpool.Pool, *movableClock, *openIn) {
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
	open := &openIn{threads: map[string]bool{}}
	events := eventstore.New(pool, eventstore.Options{
		Projectors: store.Projectors(), Policies: []eventstore.Policy{app.ReopenPolicy{}}, Clock: clock,
	})
	return app.New(events, pool, people, admins{}, nil, app.WithClock(clock), app.WithOpenWork(open.work)), pool, clock, open
}

func stateOf(t *testing.T, svc *app.Service, who, thread string) app.ThreadView {
	t.Helper()
	p, err := svc.ReadThread(context.Background(), actor(who), thread, app.ThreadRead{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	return p.Thread
}

func eventTypes(t *testing.T, pool *pgxpool.Pool, prefix string) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), "SELECT type FROM events WHERE type LIKE $1 ORDER BY seq", prefix+"%")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var ty string
		if err := rows.Scan(&ty); err != nil {
			t.Fatal(err)
		}
		out = append(out, ty)
	}
	return out
}

func same(got []string, want ...string) bool {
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

// Anyone who can see a thread closes it and reopens it; closing twice records one event (#287).
func TestClosingAndReopeningAThread(t *testing.T) {
	ctx := context.Background()
	svc, pool, clock, _ := closeSetup(t)
	if _, err := svc.CreateChannel(ctx, actor("anna"), "k1", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	root, err := svc.Post(ctx, actor("anna"), "k2", "dev", "Starting on #287", nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	thread := root.Message.ID
	if v := stateOf(t, svc, "bob", thread); v.Thread.State != "open" || !v.NothingOpen || v.Thread.ClosedAt != nil {
		t.Fatalf("a new thread is open with nothing open in it: %+v", v)
	}

	clock.advance(time.Minute)
	v, err := svc.CloseThread(ctx, actor("bob/agent"), "c1", thread, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.Thread.State != "closed" || v.Thread.CloseReason != "manual" || v.Thread.ClosedAt == nil || v.NothingOpen {
		t.Fatalf("closed by Bob's agent: %+v", v.Thread)
	}
	if _, err := svc.CloseThread(ctx, actor("carol"), "c2", thread, ""); err != nil {
		t.Fatal(err)
	}
	if got := eventTypes(t, pool, "thread."); !same(got, "thread.closed") {
		t.Fatalf("closing a closed thread records nothing: %v", got)
	}

	v, err = svc.ReopenThread(ctx, actor("anna"), "r1", thread)
	if err != nil {
		t.Fatal(err)
	}
	if v.Thread.State != "open" || v.Thread.ClosedAt != nil || v.Thread.CloseReason != "" || !v.NothingOpen {
		t.Fatalf("reopened: %+v", v.Thread)
	}
	if _, err := svc.ReopenThread(ctx, actor("anna"), "r2", thread); err != nil {
		t.Fatal(err)
	}
	if got := eventTypes(t, pool, "thread."); !same(got, "thread.closed", "thread.reopened") {
		t.Fatalf("reopening an open thread records nothing: %v", got)
	}
}

// A thread in a direct conversation the actor can't see doesn't exist for them: they can't close it either.
func TestClosingADirectThreadNeedsToSeeIt(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := closeSetup(t)
	dm, _, err := svc.StartDirect(ctx, actor("anna"), "k1", []string{"bob"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := svc.PostDirect(ctx, actor("anna"), "k2", dm.Space.ID, "Can you review?", nil, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CloseThread(ctx, actor("carol"), "c1", m.Message.ID, ""); err == nil {
		t.Fatal("carol can't see the conversation")
	}
	if _, err := svc.ReopenThread(ctx, actor("carol"), "c2", m.Message.ID); err == nil {
		t.Fatal("carol can't see the conversation")
	}
	if v, err := svc.CloseThread(ctx, actor("bob"), "c3", m.Message.ID, ""); err != nil || v.Thread.State != "closed" {
		t.Fatalf("bob sees it: %v %+v", err, v.Thread)
	}
}

// Any new message reopens a closed thread, and unarchives and reopens an archived one (#287).
func TestANewMessageReopensAndUnarchives(t *testing.T) {
	ctx := context.Background()
	svc, pool, clock, _ := closeSetup(t)
	if _, err := svc.CreateChannel(ctx, actor("anna"), "k1", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	root, err := svc.Post(ctx, actor("anna"), "k2", "dev", "Starting", nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	thread := root.Message.ID
	if _, err := svc.CloseThread(ctx, actor("anna"), "c1", thread, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Reply(ctx, actor("bob"), "p1", thread, "One more thing", nil, "", ""); err != nil {
		t.Fatal(err)
	}
	if v := stateOf(t, svc, "anna", thread); v.Thread.State != "open" {
		t.Fatalf("a reply reopens a closed thread: %+v", v.Thread)
	}

	if _, err := svc.CloseThread(ctx, actor("anna"), "c2", thread, ""); err != nil {
		t.Fatal(err)
	}
	clock.advance(49 * time.Hour)
	if n, err := svc.ArchiveClosed(ctx, 48*time.Hour); err != nil || n != 1 {
		t.Fatalf("archived %d, %v", n, err)
	}
	v := stateOf(t, svc, "anna", thread)
	if v.Thread.State != "archived" || v.Thread.ArchivedAt == nil {
		t.Fatalf("archived: %+v", v.Thread)
	}
	if _, err := svc.Reply(ctx, actor("carol"), "p2", thread, "Is this still true?", nil, "", ""); err != nil {
		t.Fatal(err)
	}
	if v := stateOf(t, svc, "anna", thread); v.Thread.State != "open" || v.Thread.ArchivedAt != nil || v.Thread.ClosedAt != nil {
		t.Fatalf("a reply unarchives and reopens: %+v", v.Thread)
	}
	want := []string{"thread.closed", "thread.reopened", "thread.closed", "thread.archived", "thread.unarchived", "thread.reopened"}
	if got := eventTypes(t, pool, "thread."); !same(got, want...) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// Archived threads are left out of a channel's thread list unless asked for, and the thread stays readable (#287).
func TestArchivedThreadsAreHiddenFromLists(t *testing.T) {
	ctx := context.Background()
	svc, _, clock, _ := closeSetup(t)
	if _, err := svc.CreateChannel(ctx, actor("anna"), "k1", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	a, _ := svc.Post(ctx, actor("anna"), "k2", "dev", "Old", nil, "", "")
	b, _ := svc.Post(ctx, actor("anna"), "k3", "dev", "New", nil, "", "")
	if _, err := svc.CloseThread(ctx, actor("anna"), "c1", a.Message.ID, ""); err != nil {
		t.Fatal(err)
	}
	clock.advance(3 * 24 * time.Hour)
	if _, err := svc.ArchiveClosed(ctx, 48*time.Hour); err != nil {
		t.Fatal(err)
	}
	ids := func(archived bool) []string {
		views, _, err := svc.ListThreads(ctx, actor("anna"), "dev", "", 10, archived)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, v := range views {
			out = append(out, v.Thread.ID)
		}
		return out
	}
	if got := ids(false); !same(got, b.Message.ID) {
		t.Fatalf("the list hides the archived thread: %v", got)
	}
	if got := ids(true); !same(got, a.Message.ID) {
		t.Fatalf("archived=true lists only archived threads: %v", got)
	}
	if v := stateOf(t, svc, "bob", a.Message.ID); v.Thread.State != "archived" {
		t.Fatalf("still readable by id: %+v", v.Thread)
	}
	sums, err := svc.ThreadSummaries(ctx, []string{a.Message.ID, b.Message.ID})
	if err != nil || !sums[a.Message.ID].Archived || sums[b.Message.ID].Archived {
		t.Fatalf("summaries say which is archived: %+v %v", sums, err)
	}
}

// The quiet rule closes a thread after 14 days with nothing open in it, never one with something open, and counts the
// quiet from the last message or reopening (#287).
func TestTheQuietRuleClosesThreadsWithNothingOpen(t *testing.T) {
	ctx := context.Background()
	const limit = 14 * 24 * time.Hour
	svc, pool, clock, open := closeSetup(t)
	if _, err := svc.CreateChannel(ctx, actor("anna"), "k1", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	quiet, _ := svc.Post(ctx, actor("anna"), "k2", "dev", "Nothing happens here", nil, "", "")
	busy, _ := svc.Post(ctx, actor("anna"), "k3", "dev", "Something is open here", nil, "", "")
	open.set(busy.Message.ID, true)

	clock.advance(limit - time.Hour)
	if n, err := svc.CloseQuiet(ctx, limit); err != nil || n != 0 {
		t.Fatalf("13 days and 23 hours is not quiet enough: %d %v", n, err)
	}
	if v := stateOf(t, svc, "anna", busy.Message.ID); v.NothingOpen {
		t.Fatal("something open means no suggestion to close")
	}
	clock.advance(2 * time.Hour)
	if n, err := svc.CloseQuiet(ctx, limit); err != nil || n != 1 {
		t.Fatalf("closed %d, %v", n, err)
	}
	if v := stateOf(t, svc, "anna", quiet.Message.ID); v.Thread.State != "closed" || v.Thread.CloseReason != "inactive" {
		t.Fatalf("closed by the quiet rule: %+v", v.Thread)
	}
	if v := stateOf(t, svc, "anna", busy.Message.ID); v.Thread.State != "open" {
		t.Fatalf("an open ask, handoff or session keeps the thread open: %+v", v.Thread)
	}
	// The work finishes, but the thread isn't touched: closed at the next look. Reopened by hand it stays open for 14 more days.
	open.set(busy.Message.ID, false)
	if _, err := svc.CloseQuiet(ctx, limit); err != nil {
		t.Fatal(err)
	}
	if v := stateOf(t, svc, "anna", busy.Message.ID); v.Thread.State != "closed" {
		t.Fatalf("closed once nothing is open: %+v", v.Thread)
	}
	if _, err := svc.ReopenThread(ctx, actor("anna"), "r1", quiet.Message.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.CloseQuiet(ctx, limit); err != nil || n != 0 {
		t.Fatalf("a reopened thread isn't closed again at once: %d %v", n, err)
	}
	clock.advance(limit + time.Minute)
	if n, err := svc.CloseQuiet(ctx, limit); err != nil || n != 1 {
		t.Fatalf("closed again after another 14 quiet days: %d %v", n, err)
	}
	// A limit of 0 turns the rule off.
	if _, err := svc.ReopenThread(ctx, actor("anna"), "r2", quiet.Message.ID); err != nil {
		t.Fatal(err)
	}
	clock.advance(365 * 24 * time.Hour)
	if n, err := svc.CloseQuiet(ctx, 0); err != nil || n != 0 {
		t.Fatalf("off: %d %v", n, err)
	}
	_ = pool
}
