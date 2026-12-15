package eventstore_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

type noted struct {
	Text string `json:"text"`
}

func (noted) EventType() string { return "test.noted" }

type acked struct {
	Of string `json:"of"`
}

func (acked) EventType() string { return "test.acked" }

const actor = "usr_01h455vb4pex5vsknk084sn02q"

func newPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

func note(texts ...string) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(texts))
	for i, s := range texts {
		out[i] = eventstore.NewEvent{Subject: "note:1", Scope: "org", Data: noted{Text: s}}
	}
	return out
}

func write(ctx context.Context, s *eventstore.Store, cmd eventstore.Command, events []eventstore.NewEvent) (eventstore.Outcome[string], error) {
	return eventstore.Execute(ctx, s, cmd, func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
		return eventstore.Decision[string]{Events: events, Result: "ok"}, nil
	})
}

func count(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM events").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestExecuteAppendsAndReads(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	via := eventstore.Via{Harness: "claude-code", Label: "fix flaky test"}

	out, err := write(ctx, s, eventstore.Command{ActorID: actor, Via: via, Operation: "test"}, note("a", "b"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadAfter(ctx, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || out.LastSeq != got[1].Seq || got[0].Seq >= got[1].Seq {
		t.Fatalf("unexpected events %+v (last seq %d)", got, out.LastSeq)
	}
	first := got[0]
	if first.ActorID != actor || first.Via != via || first.Type != "test.noted" || first.Version != 1 {
		t.Fatalf("envelope mismatch: %+v", first)
	}
	if !kernel.HasPrefix(first.ID, "evt") || got[1].CorrelationID != first.ID || first.CausationID != "" {
		t.Fatalf("ids: %+v", got)
	}
	var n noted
	if err := got[1].Decode(&n); err != nil || n.Text != "b" {
		t.Fatalf("payload: %v %+v", err, n)
	}
}

func TestDomainErrorRollsBack(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	_, err := eventstore.Execute(ctx, s, eventstore.Command{ActorID: actor}, func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
		return eventstore.Decision[string]{}, kernel.Conflict("already_done", "already done", "nothing to do")
	})
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "already_done" {
		t.Fatalf("err = %v", err)
	}
	if count(t, pool) != 0 {
		t.Fatal("events written despite error")
	}
}

func TestAppendOnly(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("a")); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"UPDATE events SET type = 'x'", "DELETE FROM events"} {
		if _, err := pool.Exec(ctx, q); err == nil {
			t.Errorf("%q should fail: events are append-only", q)
		}
	}
}

// projector stores note texts in a read table, optionally failing.
type projector struct{ fail bool }

func (projector) Name() string { return "notes" }
func (p projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	if p.fail {
		return errors.New("boom")
	}
	var n noted
	if err := e.Decode(&n); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "INSERT INTO notes (text) VALUES ($1)", n.Text)
	return err
}

func (projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "DELETE FROM notes")
	return err
}

func TestProjectorsRunInTheSameTransaction(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	if _, err := pool.Exec(ctx, "CREATE TABLE notes (text text)"); err != nil {
		t.Fatal(err)
	}
	ok := eventstore.New(pool, eventstore.Options{Projectors: []eventstore.Projector{projector{}}})
	if _, err := write(ctx, ok, eventstore.Command{ActorID: actor}, note("hello")); err != nil {
		t.Fatal(err)
	}
	broken := eventstore.New(pool, eventstore.Options{Projectors: []eventstore.Projector{projector{fail: true}}})
	if _, err := write(ctx, broken, eventstore.Command{ActorID: actor}, note("lost")); err == nil {
		t.Fatal("expected projector error")
	}
	var notes int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM notes").Scan(&notes)
	if notes != 1 || count(t, pool) != 1 {
		t.Fatalf("read model and log out of sync: notes=%d events=%d", notes, count(t, pool))
	}
}

// ackPolicy acknowledges every note; loop also acknowledges acks (an infinite chain).
type ackPolicy struct{ loop bool }

func (ackPolicy) Name() string { return "ack" }
func (p ackPolicy) React(_ context.Context, _ pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	if e.Type == "test.noted" || p.loop {
		return []eventstore.NewEvent{{Subject: e.Subject, Scope: e.Scope, Data: acked{Of: e.ID}}}, nil
	}
	return nil, nil
}

func TestPoliciesAddFollowUpsWithCausation(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{Policies: []eventstore.Policy{ackPolicy{}}})
	out, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("a"))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Events) != 2 {
		t.Fatalf("events: %+v", out.Events)
	}
	n, a := out.Events[0], out.Events[1]
	if a.Type != "test.acked" || a.ActorID != eventstore.SystemActor || a.CausationID != n.ID || a.CorrelationID != n.CorrelationID {
		t.Fatalf("follow-up provenance: %+v", a)
	}

	loop := eventstore.New(pool, eventstore.Options{Policies: []eventstore.Policy{ackPolicy{loop: true}}})
	if _, err := write(ctx, loop, eventstore.Command{ActorID: actor}, note("b")); err == nil {
		t.Fatal("an endless policy chain must fail")
	}
}

type rejectGuard struct{ word string }

func (g rejectGuard) Check(events []eventstore.NewEvent) error {
	for _, e := range events {
		if n, ok := e.Data.(noted); ok && n.Text == g.word {
			return kernel.Invalid("secret_detected", "looks like a secret", "remove it")
		}
	}
	return nil
}

func TestGuardRejectsBeforeAnythingIsStored(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{Guard: rejectGuard{word: "hunter2"}})
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("fine", "hunter2")); err == nil {
		t.Fatal("guard should reject")
	}
	if count(t, pool) != 0 {
		t.Fatal("nothing may be stored when the guard rejects")
	}
}

func TestIdempotencyKeyReplays(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	cmd := eventstore.Command{ActorID: actor, Operation: "post_note", IdempotencyKey: "k1", RequestHash: "h1"}

	first, err := write(ctx, s, cmd, note("once"))
	if err != nil || first.Replayed {
		t.Fatalf("first: %v %+v", err, first)
	}
	second, err := write(ctx, s, cmd, note("once"))
	if err != nil || !second.Replayed || second.Result != "ok" || second.LastSeq != first.LastSeq {
		t.Fatalf("second: %v %+v", err, second)
	}
	if count(t, pool) != 1 {
		t.Fatalf("events = %d, want 1", count(t, pool))
	}

	reused := cmd
	reused.RequestHash = "h2"
	_, err = write(ctx, s, reused, note("different"))
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "idempotency_key_reused" {
		t.Fatalf("reused key: %v", err)
	}

	// Another actor may use the same key independently.
	other := cmd
	other.ActorID = "usr_01h455vb4pex5vsknk084sn02r"
	if out, err := write(ctx, s, other, note("theirs")); err != nil || out.Replayed {
		t.Fatalf("other actor: %v %+v", err, out)
	}
}

// Keys older than the retention are forgotten: a retry after that runs again (#139).
func TestOldIdempotencyKeysAreForgotten(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	cmd := eventstore.Command{ActorID: actor, Operation: "post_note", IdempotencyKey: "old", RequestHash: "h"}
	if _, err := write(ctx, s, cmd, note("once")); err != nil {
		t.Fatal(err)
	}
	if n, err := s.ForgetIdempotencyKeys(ctx, time.Now().Add(-eventstore.IdempotencyKeyRetention)); err != nil || n != 0 {
		t.Fatalf("forgetting keys within the retention: %d %v", n, err)
	}
	if out, err := write(ctx, s, cmd, note("once")); err != nil || !out.Replayed {
		t.Fatalf("a retry within the retention: %v %+v", err, out)
	}
	if n, err := s.ForgetIdempotencyKeys(ctx, time.Now().Add(time.Second)); err != nil || n != 1 {
		t.Fatalf("forgetting keys past the retention: %d %v", n, err)
	}
	if out, err := write(ctx, s, cmd, note("again")); err != nil || out.Replayed {
		t.Fatalf("a retry after the key was forgotten: %v %+v", err, out)
	}
}

// The cleanup deletes by age, so it must not scan every key ever stored (#149: idempotency_keys_created_at).
func TestForgettingIdempotencyKeysUsesTheAgeIndex(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	if _, err := pool.Exec(ctx, `
		INSERT INTO idempotency_keys (actor_id, key, operation, request_hash, created_at)
		SELECT 'usr_x', 'k' || i, 'op', 'h', now() - make_interval(secs => i) FROM generate_series(1, 20000) AS i;
		ANALYZE idempotency_keys`); err != nil {
		t.Fatal(err)
	}
	rows, err := pool.Query(ctx, `EXPLAIN DELETE FROM idempotency_keys WHERE created_at < now() - interval '20000 seconds'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan += line + "\n"
	}
	if !strings.Contains(plan, "idempotency_keys_created_at") {
		t.Fatalf("the cleanup should use the created_at index, plan:\n%s", plan)
	}
}

func TestConcurrentRetriesWithTheSameKeyWriteOnce(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	cmd := eventstore.Command{ActorID: actor, Operation: "post_note", IdempotencyKey: "race", RequestHash: "h"}

	var wg sync.WaitGroup
	var fresh atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := write(ctx, s, cmd, note("x"))
			if err != nil {
				t.Error(err)
				return
			}
			if !out.Replayed {
				fresh.Add(1)
			}
		}()
	}
	wg.Wait()
	if fresh.Load() != 1 || count(t, pool) != 1 {
		t.Fatalf("fresh executions = %d, events = %d; want 1 and 1", fresh.Load(), count(t, pool))
	}
}

// slowProjector widens the window between append and commit, where a reader could skip events
// if seq order and commit order differed.
type slowProjector struct{}

func (slowProjector) Name() string { return "slow" }
func (slowProjector) Project(context.Context, pgx.Tx, eventstore.Recorded) error {
	time.Sleep(time.Duration(rand.IntN(2000)) * time.Microsecond)
	return nil
}
func (slowProjector) Reset(context.Context, pgx.Tx) error { return nil }

func TestCursorReadersNeverSkipEventsUnderConcurrentWrites(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{Projectors: []eventstore.Projector{slowProjector{}}})

	const writers, perWriter = 8, 20
	var wg sync.WaitGroup
	for w := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range perWriter {
				if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note(fmt.Sprintf("%d-%d", w, i))); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	var seen []int64
	var cursor int64
	readAll := func() {
		batch, err := s.ReadAfter(ctx, cursor, 1000)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range batch {
			seen = append(seen, e.Seq)
			cursor = e.Seq
		}
	}
	for finished := false; !finished; {
		select {
		case <-done:
			finished = true
		default:
		}
		readAll()
	}
	readAll()

	if len(seen) != writers*perWriter {
		t.Fatalf("cursor reader saw %d events, want %d: it skipped some", len(seen), writers*perWriter)
	}
}

// recordingReactor remembers what it handled and fails the first attempt for one event type.
type recordingReactor struct {
	mu       sync.Mutex
	handled  map[string]int
	failOnce map[string]bool
}

func (*recordingReactor) Name() string { return "recorder" }
func (r *recordingReactor) Handle(_ context.Context, e eventstore.Recorded) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var n noted
	_ = e.Decode(&n)
	if r.failOnce[n.Text] {
		delete(r.failOnce, n.Text)
		return errors.New("transient failure")
	}
	r.handled[n.Text]++
	return nil
}

func (r *recordingReactor) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	sum := 0
	for _, n := range r.handled {
		sum += n
	}
	return sum
}

// runReactor runs r until until() holds, then stops the runner and waits for it: the runner saves the checkpoint of
// the event it was handling before it returns, so a test can read the checkpoint right after (#764).
func runReactor(t *testing.T, s *eventstore.Store, l *eventstore.Listener, r eventstore.Reactor, until func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	runner := eventstore.NewRunner(s, []eventstore.Reactor{r}, eventstore.RunnerOptions{PollInterval: 20 * time.Millisecond, Wake: l})
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	deadline := time.Now().Add(10 * time.Second)
	for !until() {
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("reactor did not catch up in time")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestReactorsResumeFromTheirCheckpointAndRetry(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	l := eventstore.NewListener(pool, slog.New(slog.DiscardHandler))
	lctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() { _ = l.Run(lctx) }()

	r := &recordingReactor{handled: map[string]int{}, failOnce: map[string]bool{"b": true}}
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("a", "b", "c")); err != nil {
		t.Fatal(err)
	}
	runReactor(t, s, l, r, func() bool { return r.total() == 3 })

	// Restart: only new events are delivered.
	last, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("d", "e"))
	if err != nil {
		t.Fatal(err)
	}
	runReactor(t, s, l, r, func() bool { return r.total() == 5 })

	for _, k := range []string{"a", "b", "c", "d", "e"} {
		if r.handled[k] != 1 {
			t.Errorf("%s handled %d times, want exactly 1 (b after one retry)", k, r.handled[k])
		}
	}
	var seq int64
	if err := pool.QueryRow(ctx, "SELECT seq FROM reactor_checkpoints WHERE name = 'recorder'").Scan(&seq); err != nil || seq != last.LastSeq {
		t.Fatalf("checkpoint = %d (%v), want %d", seq, err, last.LastSeq)
	}
}

// stoppingReactor stops its runner while it handles one note, as a hub shutting down does.
type stoppingReactor struct {
	recordingReactor
	stopAt string
	stop   context.CancelFunc
}

func (*stoppingReactor) Name() string { return "stopper" }
func (r *stoppingReactor) Handle(ctx context.Context, e eventstore.Recorded) error {
	var n noted
	_ = e.Decode(&n)
	if n.Text == r.stopAt {
		r.stop()
	}
	return r.recordingReactor.Handle(ctx, e)
}

// A runner stopped while a reactor handles an event still saves that event's checkpoint, so the event isn't
// delivered again after a restart, and it hands the reactor no further event (#764).
func TestAStoppedRunnerKeepsTheCheckpointOfTheEventItHandled(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	first, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("a", "b"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("c")); err != nil {
		t.Fatal(err)
	}

	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	r := &stoppingReactor{recordingReactor: recordingReactor{handled: map[string]int{}}, stopAt: "b", stop: cancel}
	runner := eventstore.NewRunner(s, []eventstore.Reactor{r}, eventstore.RunnerOptions{PollInterval: 20 * time.Millisecond})
	if err := runner.Run(rctx); err != nil {
		t.Fatal(err)
	}

	if r.handled["a"] != 1 || r.handled["b"] != 1 || r.handled["c"] != 0 {
		t.Errorf("handled %v, want a and b once and c not at all", r.handled)
	}
	var seq int64
	if err := pool.QueryRow(ctx, "SELECT seq FROM reactor_checkpoints WHERE name = 'stopper'").Scan(&seq); err != nil || seq != first.LastSeq {
		t.Fatalf("checkpoint = %d (%v), want %d (b's)", seq, err, first.LastSeq)
	}
}

// poisonReactor fails every attempt at one note.
type poisonReactor struct {
	recordingReactor
	poison   string
	attempts int
}

func (*poisonReactor) Name() string { return "poisoned" }
func (r *poisonReactor) Handle(ctx context.Context, e eventstore.Recorded) error {
	var n noted
	_ = e.Decode(&n)
	if n.Text == r.poison {
		r.mu.Lock()
		r.attempts++
		r.mu.Unlock()
		return errors.New("always fails")
	}
	return r.recordingReactor.Handle(ctx, e)
}

func TestAReactorDeadLettersAnEventThatKeepsFailingAndMovesOn(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	s := eventstore.New(pool, eventstore.Options{})
	l := eventstore.NewListener(pool, slog.New(slog.DiscardHandler))
	lctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() { _ = l.Run(lctx) }()

	var logs syncBuffer
	r := &poisonReactor{recordingReactor: recordingReactor{handled: map[string]int{}}, poison: "b"}
	if _, err := write(ctx, s, eventstore.Command{ActorID: actor}, note("a", "b", "c")); err != nil {
		t.Fatal(err)
	}
	runner := eventstore.NewRunner(s, []eventstore.Reactor{r}, eventstore.RunnerOptions{
		PollInterval: 20 * time.Millisecond, Wake: l, MaxAttempts: 3, MaxBackoff: time.Millisecond,
		Logger: slog.New(slog.NewTextHandler(&logs, nil)),
	})
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runner.Run(rctx) }()
	for r.total() < 2 && rctx.Err() == nil {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}

	if r.handled["a"] != 1 || r.handled["c"] != 1 || r.attempts != 3 {
		t.Fatalf("handled %v, %d attempts at the poisoned event; want a and c once, b 3 times", r.handled, r.attempts)
	}
	if out := logs.String(); !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "dead-lettered") ||
		!strings.Contains(out, "reactor=poisoned") || !strings.Contains(out, "seq=") || !strings.Contains(out, "type=") {
		t.Fatalf("the dead letter is logged at Error with reactor, seq and type: %s", out)
	}
	var n, attempts int
	if err := pool.QueryRow(ctx, `SELECT count(*), coalesce(max(attempts), 0) FROM reactor_dead_letters WHERE reactor = 'poisoned'`).Scan(&n, &attempts); err != nil || n != 1 || attempts != 3 {
		t.Fatalf("dead letters = %d (attempts %d), %v; want 1 (3)", n, attempts, err)
	}
}

// syncBuffer is a log sink the test reads while the runner may still write.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
