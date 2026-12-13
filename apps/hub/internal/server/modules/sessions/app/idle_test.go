package app_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

type directory struct{}

func (directory) Profiles(context.Context, []string) (map[string]auth.Profile, error) {
	return map[string]auth.Profile{}, nil
}

func (directory) ProfilesByHandle(context.Context, []string) (map[string]auth.Profile, error) {
	return map[string]auth.Profile{}, nil
}

func (directory) Unit(_ context.Context, id string) ([]string, error) { return []string{id}, nil }

type noRunners struct{}

func (noRunners) RunnerRepos(context.Context, string) ([]string, error)        { return nil, nil }
func (noRunners) RunnerServes(context.Context, string) ([]string, error)       { return nil, nil }
func (noRunners) ConnectedRunners(context.Context, string) ([]string, error)   { return nil, nil }
func (noRunners) RunnerCanOpenViews(context.Context, string) ([]string, error) { return nil, nil }

// clock is a clock the test moves. Event times come from the database; the sweep compares them with this clock.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestTheHubEndsSessionsThatSatIdleForTheLimitAndNoOthers(t *testing.T) {
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	c := &clock{now: time.Now().UTC()}
	threadOf := func(_ context.Context, _ auth.Actor, ref string) (string, error) { return ref, nil }
	svc := app.New(eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()}), pool, directory{}, noRunners{}, threadOf, c)
	agent := auth.Actor{Kind: auth.KindAgent, ID: "agt_anna", UserID: "usr_anna", Credential: auth.CredentialAgent}
	const limit = 7 * 24 * time.Hour

	start := func(thread string) string {
		t.Helper()
		v, err := svc.Start(ctx, agent, "start-"+thread, app.Start{ThreadRef: thread, Harness: "pi", ResumeID: "r-" + thread, Mode: domain.ModeTalk, Holder: "daemon-1"})
		if err != nil {
			t.Fatal(err)
		}
		return v.Session.ID
	}
	release := func(id string) {
		t.Helper()
		if _, err := svc.Release(ctx, agent, "rel-"+id+time.Now().String(), id, "daemon-1", domain.StateIdle, ""); err != nil {
			t.Fatal(err)
		}
	}
	hold := func(id, state string, d time.Duration) {
		t.Helper()
		if _, err := svc.Hold(ctx, agent, "hold-"+id+time.Now().String(), id, "daemon-1", state, "", d); err != nil {
			t.Fatal(err)
		}
	}
	state := func(id string) (string, *string) {
		t.Helper()
		v, err := svc.Session(ctx, agent, id)
		if err != nil {
			t.Fatal(err)
		}
		reason := v.Session.EndReason
		return v.Session.State, reason
	}

	idle, working, waiting, stale := start("msg_idle"), start("msg_working"), start("msg_waiting"), start("msg_stale")
	release(idle)
	hold(working, domain.StateWorking, time.Hour)
	hold(waiting, domain.StateWaiting, time.Hour)
	release(stale)

	// Within the limit nothing ends.
	c.advance(limit - time.Hour)
	if got, err := svc.EndIdle(ctx, limit); err != nil || got != 0 {
		t.Fatalf("a sweep within the limit ended %d: %v", got, err)
	}

	// Past it, the idle session ends with its reason; working and waiting sessions never do (their holds ran out
	// long ago: a stalled turn is not this sweep's to end).
	c.advance(2 * time.Hour)
	// The race: this session became active again after the sweep's list was read; the sweep decides again on the
	// locked session and leaves it alone.
	released := stale
	hold(released, domain.StateWorking, time.Hour)
	if got, err := svc.EndIdle(ctx, limit); err != nil || got != 1 {
		t.Fatalf("the sweep ended %d: %v", got, err)
	}
	if st, reason := state(idle); st != domain.StateEnded || reason == nil || *reason != domain.ReasonIdleTimeout {
		t.Fatalf("the idle session: %s %v", st, reason)
	}
	for id, want := range map[string]string{working: domain.StateWorking, waiting: domain.StateWaiting, stale: domain.StateWorking} {
		if st, reason := state(id); st != want || reason != nil {
			t.Errorf("%s: %s %v, want %s untouched", id, st, reason, want)
		}
	}
	if got, err := svc.EndIdle(ctx, limit); err != nil || got != 0 {
		t.Fatalf("a second sweep ended %d: %v", got, err)
	}

	// An idle session whose hold hasn't expired is left alone, however old; once the hold ends, it ends.
	held := start("msg_held")
	hold(held, domain.StateIdle, time.Hour)
	c.advance(30 * time.Minute)
	if got, err := svc.EndIdle(ctx, 10*time.Minute); err != nil || got != 0 {
		t.Fatalf("a sweep over a held session ended %d: %v", got, err)
	}
	c.advance(time.Hour)
	if got, err := svc.EndIdle(ctx, 10*time.Minute); err != nil || got < 1 {
		t.Fatalf("a sweep after the hold ended %d: %v", got, err)
	}
	if st, reason := state(held); st != domain.StateEnded || reason == nil || *reason != domain.ReasonIdleTimeout {
		t.Fatalf("the held session after its hold: %s %v", st, reason)
	}
}
