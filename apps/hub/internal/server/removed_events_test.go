package server_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// Tasks were removed in 0.4.0 (ADR-0010 amendment), but ADR-0015 keeps their events in the log. A log that still holds
// task.* events must start, rebuild and keep serving: no projector reads them any more, so they are skipped.
func TestLogWithRemovedTaskEventsStartsAndRebuilds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, stop := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	anna, _ := signIn(t, base, "anna@acme.test", "Anna Adams", false) // the first person: admin
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "something to work on")

	for _, e := range []struct{ typ, payload string }{
		{"task.created", `{"task_id":"tsk_01old","thread_id":"` + thread.Id + `","space_id":"spc_x","channel":"dev","title":"Add the column"}`},
		{"task.claimed", `{"task_id":"tsk_01old","agent_id":"agt_x","lease_expires_at":"2026-01-01T00:00:00Z"}`},
		{"task.completed", `{"task_id":"tsk_01old","result":"done"}`},
		{"task.something_never_seen", `{}`},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO events (id, type, version, occurred_at, actor_id, subject, scope, correlation_id, payload)
			VALUES ('evt_'||replace(gen_random_uuid()::text, '-', ''), $1, 1, now(), 'agt_x', 'task:tsk_01old', 'org', 'cor_old', $2::jsonb)`,
			e.typ, e.payload); err != nil {
			t.Fatal(err)
		}
	}
	anna2, _ := signIn(t, base, "anna@acme.test", "Anna Adams", false)
	before := readModels(t, pool)
	if r := rebuild(t, anna2, "all"); r.JSON200 == nil {
		t.Fatalf("rebuild all with task events in the log: %d %s", r.StatusCode(), r.Body)
	}
	after := readModels(t, pool)
	if !reflect.DeepEqual(after, before) {
		t.Fatal("a rebuild changed the read models")
	}

	// A restart on the same log.
	stop()
	base2, _ := startServerOn(t, true, databaseURL)
	anna3, _ := signIn(t, base2, "anna@acme.test", "Anna Adams", false)
	post(t, anna3, "dev", "still here")
}
