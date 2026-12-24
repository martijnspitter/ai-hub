package server_test

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A runner removed for good never ends the command runs it took, so the hub ends them `failed` (#877): a reactor on
// runner.revoked, which also gets the runs of runners removed before the hub did this.

const (
	removedRunnerReactor = "extensions.removed_runner_runs"
	removedRunnerReason  = "the runner that ran this was removed; run it again"
)

func removeRunner(t *testing.T, c *client.ClientWithResponses, id string) {
	t.Helper()
	r, err := c.RevokeRunnerWithResponse(context.Background(), id)
	if err != nil || r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_runner: %v %d %s", err, r.StatusCode(), r.Body)
	}
}

// invocationIn is the agent's invocation in a state, or nil.
func invocationIn(t *testing.T, c *client.ClientWithResponses, state client.CommandInvocationState, id string) *client.CommandInvocation {
	t.Helper()
	for _, inv := range queuedListOf(t, c, state) {
		if inv.Id == id {
			return &inv
		}
	}
	return nil
}

// caughtUp waits until the reactor that ends a removed runner's runs has handled every event recorded so far.
func caughtUp(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var head int64
	if err := pool.QueryRow(context.Background(), `SELECT max(seq) FROM events`).Scan(&head); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the reactor handled the events", func() bool {
		var seq int64
		err := pool.QueryRow(context.Background(), `SELECT seq FROM reactor_checkpoints WHERE name = $1`, removedRunnerReactor).Scan(&seq)
		return err == nil && seq >= head
	})
}

// finishedEvents counts the command.finished events the log holds about an invocation.
func finishedEvents(t *testing.T, pool *pgxpool.Pool, invocationID string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM events WHERE type = 'command.finished' AND payload->>'invocation_id' = $1`,
		invocationID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRemovingARunnerEndsTheRunsItTookAndNoOthers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	w := newMintWorld(t)
	linkStandup(t, w.anna)
	run := func() client.CommandInvocation {
		t.Helper()
		r := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil)
		if r.JSON201 == nil {
			t.Fatalf("run: %d %s", r.StatusCode(), r.Body)
		}
		return *r.JSON201
	}
	take := func(c *client.ClientWithResponses, inv client.CommandInvocation) client.CommandInvocation {
		t.Helper()
		if r := startInvocation(c, inv.Id); r.JSON200 == nil {
			t.Fatalf("start: %d %s", r.StatusCode(), r.Body)
		}
		return inv
	}
	desktop, priv := registerRunner(t, w.anna, "desktop")
	other := runnerClient(t, w.base, desktop.Id, priv)
	mine, elsewhere, loose, queued := take(w.runner, run()), take(other, run()), take(w.annasAgent, run()), run()

	// Carol reads the thread: her stream is told how the run ended.
	resp, stream := openStream(t, ctx, w.base, w.carolTokenPerson, "", "")
	defer func() { _ = resp.Body.Close() }()
	removeRunner(t, w.anna, w.runnerID)
	var told map[string]any
	for told == nil {
		select {
		case f, ok := <-stream:
			if !ok {
				t.Fatal("the stream ended before command.finished")
			}
			if f.event == "command.finished" {
				raw, err := json.Marshal(f.data.Payload)
				if err != nil || json.Unmarshal(raw, &told) != nil {
					t.Fatalf("payload: %v", err)
				}
			}
		case <-ctx.Done():
			t.Fatal("no command.finished on the thread's stream")
		}
	}
	if told["invocation_id"] != mine.Id || told["state"] != "failed" || told["reason"] != removedRunnerReason || told["thread_id"] != w.woke.ThreadId {
		t.Fatalf("told: %v", told)
	}

	pool := openPool(t, w.databaseURL)
	caughtUp(t, pool)
	failed := invocationIn(t, w.annasAgent, client.CommandInvocationStateFailed, mine.Id)
	if failed == nil || failed.Reason == nil || *failed.Reason != removedRunnerReason {
		t.Fatalf("the removed runner's run: %+v", failed)
	}
	for name, id := range map[string]string{"another runner's": elsewhere.Id, "one taken with no runner": loose.Id} {
		if invocationIn(t, w.annasAgent, client.CommandInvocationStateRunning, id) == nil {
			t.Fatalf("%s run is no longer running", name)
		}
	}
	if invocationIn(t, w.annasAgent, client.CommandInvocationStateQueued, queued.Id) == nil {
		t.Fatal("the queued invocation no longer waits")
	}

	// Run again, and the queued one, are another runner's to take.
	for _, inv := range []client.CommandInvocation{run(), queued} {
		if r := startInvocation(other, inv.Id); r.JSON200 == nil || r.JSON200.State != client.CommandInvocationStateRunning || r.JSON200.RunnerId == nil || *r.JSON200.RunnerId != desktop.Id {
			t.Fatalf("another runner taking %s: %d %s", inv.Id, r.StatusCode(), r.Body)
		}
	}
	// Removing it again changes nothing.
	removeRunner(t, w.anna, w.runnerID)
	caughtUp(t, pool)
	if n := finishedEvents(t, pool, mine.Id); n != 1 {
		t.Fatalf("command.finished events: %d", n)
	}
}

func TestARemovedRunnersResultCardShowsThatTheRunFailed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	if r, _ := w.anna.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, reviewRequest()); r.JSON201 == nil {
		t.Fatalf("link: %s", r.Body)
	}
	inv, run := runningReview(t, w)
	posted := postResult(t, run, inv.Id, "", reviewAnswer)
	if posted.JSON201 == nil {
		t.Fatalf("post_command_result: %d %s", posted.StatusCode(), posted.Body)
	}

	removeRunner(t, w.anna, w.runnerID)
	pool := openPool(t, w.databaseURL)
	caughtUp(t, pool)
	got, _ := w.anna.GetMessageWithResponse(ctx, posted.JSON201.Id)
	if got.JSON200 == nil {
		t.Fatalf("get_message: %s", got.Body)
	}
	if frame := resultCard(t, got.JSON200)["frame"].(map[string]any); frame["state"] != "failed" || frame["reason"] != removedRunnerReason {
		t.Fatalf("the card's frame: %+v", frame)
	}
}

// A hub that upgrades holds runs of runners removed before it ended them: the new reactor reads the log from the start. The
// same way, an event delivered again ends nothing twice.
func TestRunsOfRunnersRemovedEarlierAreEndedOnceAfterAnUpgrade(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	linkStandup(t, w.anna)
	inv := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	startInvocation(w.runner, inv.Id)
	pool := openPool(t, w.databaseURL)
	caughtUp(t, pool)

	// The hub as it was: nothing reads the revoke (the checkpoint is past every event).
	restart := func(seq *int64) (*client.ClientWithResponses, *client.ClientWithResponses) {
		t.Helper()
		w.stop()
		if seq == nil {
			if _, err := pool.Exec(ctx, `DELETE FROM reactor_checkpoints WHERE name = $1`, removedRunnerReactor); err != nil {
				t.Fatal(err)
			}
		} else if _, err := pool.Exec(ctx, `UPDATE reactor_checkpoints SET seq = $2 WHERE name = $1`, removedRunnerReactor, *seq); err != nil {
			t.Fatal(err)
		}
		base, stop := startServerWith(t, true, w.databaseURL, func(c *config.Config) { c.DataDir = w.dataDir })
		w.base, w.stop = base, stop
		token, _ := devUser(t, base, "anna@acme.test", "Anna")
		return api(t, base, client.Credentials{Token: token}), api(t, base, client.Credentials{Token: agentToken(t, base, token)})
	}
	never := int64(math.MaxInt64)
	anna, agent := restart(&never)
	removeRunner(t, anna, w.runnerID)
	if invocationIn(t, agent, client.CommandInvocationStateRunning, inv.Id) == nil {
		t.Fatal("the run should still be running, as on a hub from before")
	}

	// The upgraded hub has no checkpoint for the reactor.
	_, agent = restart(nil)
	caughtUp(t, pool)
	if invocationIn(t, agent, client.CommandInvocationStateFailed, inv.Id) == nil {
		t.Fatal("the stuck run wasn't ended")
	}

	// Every event again, the revoke among them.
	from := int64(0)
	_, _ = restart(&from)
	caughtUp(t, pool)
	if n := finishedEvents(t, pool, inv.Id); n != 1 {
		t.Fatalf("command.finished events: %d", n)
	}
}

// The start of a run and the removal of its runner at the same time: the start was authorized before the removal committed,
// and must not leave a run nobody ends. The test holds the append lock so both wait for it, the removal first.
func TestARunCannotStartOnARunnerBeingRemoved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	linkStandup(t, w.anna)
	inv := runCommand(t, w.anna, "acme-standup", "summary", w.woke.Id, nil).JSON201
	pool := openPool(t, w.databaseURL)

	hold, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hold.Rollback(ctx) }()
	const appendLockKey = int64(0x4855425f45565453) // eventstore's
	if _, err := hold.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, appendLockKey); err != nil {
		t.Fatal(err)
	}
	waiting := func(n int) {
		t.Helper()
		eventually(t, "writes waiting for the append lock", func() bool {
			var got int
			err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks l JOIN pg_database d ON d.oid = l.database
				WHERE d.datname = current_database() AND l.locktype = 'advisory' AND NOT l.granted`).Scan(&got)
			return err == nil && got >= n
		})
	}
	removed := make(chan int, 1)
	go func() {
		r, err := w.anna.RevokeRunnerWithResponse(ctx, w.runnerID)
		if err != nil {
			removed <- 0
			return
		}
		removed <- r.StatusCode()
	}()
	waiting(1)
	started := make(chan *client.StartCommandInvocationResponse, 1)
	go func() {
		r, _ := w.runner.StartCommandInvocationWithResponse(ctx, inv.Id, &client.StartCommandInvocationParams{IdempotencyKey: key()})
		started <- r
	}()
	waiting(2)
	if err := hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	if status := <-removed; status != http.StatusNoContent {
		t.Fatalf("revoke_runner: %d", status)
	}
	r := <-started
	wantExtProblem(t, "a removed runner starting", http.StatusForbidden, "runner_removed", r.StatusCode(), r.ApplicationproblemJSONDefault)
	if invocationIn(t, w.annasAgent, client.CommandInvocationStateQueued, inv.Id) == nil {
		t.Fatal("the invocation should still wait for a runner")
	}
}
