package app_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// directory knows nobody: tasks only need it to show who is in them.
type directory struct{}

func (directory) Profiles(context.Context, []string) (map[string]auth.Profile, error) {
	return map[string]auth.Profile{}, nil
}

func (directory) ProfilesByHandle(context.Context, []string) (map[string]auth.Profile, error) {
	return map[string]auth.Profile{}, nil
}

func (directory) Unit(_ context.Context, id string) ([]string, error) { return []string{id}, nil }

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

func TestALeaseThatEndsOpensTheTaskAgain(t *testing.T) {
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
	threadOf := func(_ context.Context, _ auth.Actor, ref string) (app.Thread, error) {
		return app.Thread{ID: ref, SpaceID: "spc_dev", Channel: "dev"}, nil
	}
	svc := app.New(eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()}), pool, directory{}, threadOf, c)

	creator := auth.Actor{Kind: auth.KindUser, ID: "usr_anna", UserID: "usr_anna", Credential: auth.CredentialPerson}
	bob := auth.Actor{Kind: auth.KindAgent, ID: "agt_bob", UserID: "usr_bob", Credential: auth.CredentialAgent}
	carol := auth.Actor{Kind: auth.KindAgent, ID: "agt_carol", UserID: "usr_carol", Credential: auth.CredentialAgent}
	task, err := svc.Create(ctx, creator, "k1", app.Create{ThreadRef: "msg_1", Title: "Add the column"})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := svc.Claim(ctx, bob, "k2", task.Task.ID, 5*time.Minute)
	if err != nil || claimed.Task.State != domain.StateClaimed {
		t.Fatalf("claim: %+v %v", claimed.Task.State, err)
	}

	// While the lease holds, the sweep leaves it alone and nobody else can claim it.
	c.advance(4 * time.Minute)
	if n, err := svc.ExpireLeases(ctx); err != nil || n != 0 {
		t.Fatalf("sweep while the lease holds: %d %v", n, err)
	}
	if _, err := svc.Claim(ctx, carol, "k3", task.Task.ID, 0); err == nil {
		t.Fatal("claimed a task whose lease holds")
	}

	// Bob renews at the last minute, so the lease runs from then.
	if _, err := svc.Renew(ctx, bob, "k4", task.Task.ID, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	c.advance(4 * time.Minute)
	if n, err := svc.ExpireLeases(ctx); err != nil || n != 0 {
		t.Fatalf("sweep after a renewal: %d %v", n, err)
	}

	// Without another renewal the lease ends and the sweep opens the task again, once.
	c.advance(2 * time.Minute)
	if n, err := svc.ExpireLeases(ctx); err != nil || n != 1 {
		t.Fatalf("sweep after the lease ended: %d %v", n, err)
	}
	if n, err := svc.ExpireLeases(ctx); err != nil || n != 0 {
		t.Fatalf("a second sweep: %d %v", n, err)
	}
	open, err := svc.Get(ctx, task.Task.ID)
	if err != nil || open.Task.State != domain.StateOpen || open.Task.ClaimedBy != nil || open.Task.Ready == nil || !*open.Task.Ready {
		t.Fatalf("after the sweep: %+v %v", open.Task, err)
	}
	if _, err := svc.Renew(ctx, bob, "k5", task.Task.ID, 0); err == nil {
		t.Fatal("renewed a claim the sweep ended")
	}

	// Carol claims it; when her lease ends unnoticed by the sweep, Dave's claim takes it over and records the expiry.
	if _, err := svc.Claim(ctx, carol, "k6", task.Task.ID, time.Minute); err != nil {
		t.Fatal(err)
	}
	c.advance(2 * time.Minute)
	dave := auth.Actor{Kind: auth.KindAgent, ID: "agt_dave", UserID: "usr_dave", Credential: auth.CredentialAgent}
	taken, ok, err := svc.ClaimReady(ctx, dave, "k7", app.ClaimFilter{}, 0)
	if err != nil || !ok || taken.Task.ID != task.Task.ID || *taken.Task.ClaimedBy != "agt_dave" {
		t.Fatalf("claim-ready over an expired lease: %+v %v %v", taken.Task, ok, err)
	}
	var expiries int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'task.lease_expired'`).Scan(&expiries); err != nil || expiries != 2 {
		t.Fatalf("task.lease_expired events: %d %v", expiries, err)
	}
}
