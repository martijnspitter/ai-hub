package app_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"log/slog"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/runnerauth"
)

const hubInstance = "6ad4d4d7-7101-4405-b822-8604a387dd78"

func TestARunnerThatStopsReportingIsMarkedOffline(t *testing.T) {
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
	svc := app.New(eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()}), pool, c, app.WithInstanceID(hubInstance))

	anna, err := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	if err != nil {
		t.Fatal(err)
	}
	owner := auth.Actor{Kind: auth.KindUser, ID: anna.ID, UserID: anna.ID, Credential: auth.CredentialPerson}
	pub, priv, _ := ed25519.GenerateKey(nil)
	r, err := svc.RegisterRunner(ctx, owner, "k1", "laptop", base64.RawURLEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	signed, err := runnerauth.Sign(priv, r.Runner.ID, hubInstance, c.Now())
	if err != nil {
		t.Fatal(err)
	}
	issued, err := svc.IssueRunnerToken(ctx, signed)
	if err != nil {
		t.Fatal(err)
	}
	runner, err := svc.Authenticate(ctx, issued.Token, "", "", "")
	if err != nil || runner.RunnerID != r.Runner.ID || runner.ID != issued.Agent.ID {
		t.Fatalf("authenticate the runner token: %+v %v", runner, err)
	}
	if _, err := svc.ReportRunnerStatus(ctx, runner, domain.PresenceIdle, domain.Inventory{}); err != nil {
		t.Fatal(err)
	}

	// Its token was used just now: it stays connected.
	c.advance(app.RunnerStaleAfter)
	if n, err := svc.MarkStaleRunnersOffline(ctx); err != nil || n != 0 {
		t.Fatalf("sweep while fresh: %d %v", n, err)
	}
	// Past RunnerStaleAfter without a request it is offline.
	c.advance(app.RunnerStaleAfter)
	if n, err := svc.MarkStaleRunnersOffline(ctx); err != nil || n != 1 {
		t.Fatalf("sweep: %d %v", n, err)
	}
	presence, _, err := svc.AgentPresence(ctx, issued.Agent.ID)
	if err != nil || presence != domain.PresenceOffline {
		t.Fatalf("presence after the sweep: %s %v", presence, err)
	}
	if n, err := svc.MarkStaleRunnersOffline(ctx); err != nil || n != 0 {
		t.Fatalf("sweeping again: %d %v", n, err)
	}
}

// Expired runner tokens are deleted a day after they expire, except each runner's most recently used one, which
// says when it was last seen (#139).
func TestExpiredRunnerTokensAreDeleted(t *testing.T) {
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
	svc := app.New(eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()}), pool, c, app.WithInstanceID(hubInstance))
	anna, err := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	if err != nil {
		t.Fatal(err)
	}
	owner := auth.Actor{Kind: auth.KindUser, ID: anna.ID, UserID: anna.ID, Credential: auth.CredentialPerson}
	pub, priv, _ := ed25519.GenerateKey(nil)
	r, err := svc.RegisterRunner(ctx, owner, "k1", "laptop", base64.RawURLEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	issue := func(use bool) {
		t.Helper()
		signed, err := runnerauth.Sign(priv, r.Runner.ID, hubInstance, c.Now())
		if err != nil {
			t.Fatal(err)
		}
		issued, err := svc.IssueRunnerToken(ctx, signed)
		if err != nil {
			t.Fatal(err)
		}
		if use {
			if _, err := svc.Authenticate(ctx, issued.Token, "", "", ""); err != nil {
				t.Fatal(err)
			}
		}
		c.advance(app.RunnerTokenTTL)
	}
	issue(true)
	issue(true) // the most recently used one
	issue(false)

	// Expired, but not a day ago yet: all stay.
	if n, err := svc.DeleteExpiredRunnerTokens(ctx); err != nil || n != 0 {
		t.Fatalf("delete within the retention: %d %v", n, err)
	}
	c.advance(app.RunnerTokenRetention + time.Minute)
	if n, err := svc.DeleteExpiredRunnerTokens(ctx); err != nil || n != 2 {
		t.Fatalf("delete past the retention: %d %v", n, err)
	}
	runners, _, err := svc.ListRunners(ctx, owner, "", 10)
	if err != nil || len(runners) != 1 || runners[0].LastSeenAt == nil {
		t.Fatalf("the runner after its old tokens are gone: %+v %v", runners, err)
	}
	if n, err := svc.DeleteExpiredRunnerTokens(ctx); err != nil || n != 0 {
		t.Fatalf("deleting again: %d %v", n, err)
	}
}

// Work for someone else needs a connected runner that reports isolation (#182).
func TestWorkForOthersNeedsAConnectedIsolatedRunner(t *testing.T) {
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	svc := app.New(eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()}), pool, &clock{now: time.Now().UTC()}, app.WithInstanceID(hubInstance))
	anna, err := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	if err != nil {
		t.Fatal(err)
	}
	owner := auth.Actor{Kind: auth.KindUser, ID: anna.ID, UserID: anna.ID, Credential: auth.CredentialPerson}
	issuedToken, err := svc.IssueAgentToken(ctx, owner, "t")
	if err != nil {
		t.Fatal(err)
	}
	agent := issuedToken.Agent
	if err := svc.RequireIsolatedRunner(ctx, agent.ID); code(err) != "isolated_runner_required" {
		t.Fatalf("no runner: %v", err)
	}
	start := func(isolation string) auth.Actor {
		pub, priv, _ := ed25519.GenerateKey(nil)
		r, err := svc.RegisterRunner(ctx, owner, "k-"+isolation, isolation, base64.RawURLEncoding.EncodeToString(pub))
		if err != nil {
			t.Fatal(err)
		}
		signed, _ := runnerauth.Sign(priv, r.Runner.ID, hubInstance, time.Now().UTC())
		issued, err := svc.IssueRunnerToken(ctx, signed)
		if err != nil {
			t.Fatal(err)
		}
		a, err := svc.Authenticate(ctx, issued.Token, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	report := func(a auth.Actor, presence, isolation string) {
		inv := domain.Inventory{Isolation: isolation}
		if isolation != "" {
			inv.IsolationVersion = "1.0"
		}
		if _, err := svc.ReportRunnerStatus(ctx, a, presence, inv); err != nil {
			t.Fatal(err)
		}
	}
	plain := start("none")
	report(plain, domain.PresenceIdle, "none")
	if err := svc.RequireIsolatedRunner(ctx, agent.ID); code(err) != "isolated_runner_required" {
		t.Fatalf("a runner without isolation: %v", err)
	}
	sandboxed := start("nono")
	report(sandboxed, domain.PresenceOffline, "nono")
	if err := svc.RequireIsolatedRunner(ctx, agent.ID); code(err) != "isolated_runner_required" {
		t.Fatalf("an offline isolated runner: %v", err)
	}
	report(sandboxed, domain.PresenceIdle, "nono")
	if err := svc.RequireIsolatedRunner(ctx, agent.ID); err != nil {
		t.Fatalf("a connected isolated runner: %v", err)
	}
}

// Two runners reporting the same repo record one repo (ADR-0013, #149); a rebuild brings the same repos back.
func TestARepoIsDiscoveredOnceAcrossRunners(t *testing.T) {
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
	events := eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()})
	svc := app.New(events, pool, c, app.WithInstanceID(hubInstance))

	// runner registers a runner for a new person and returns an actor using its token.
	runner := func(email, name string) auth.Actor {
		p, err := svc.SignIn(ctx, dev(email, name))
		if err != nil {
			t.Fatal(err)
		}
		owner := auth.Actor{Kind: auth.KindUser, ID: p.ID, UserID: p.ID, Credential: auth.CredentialPerson}
		pub, priv, _ := ed25519.GenerateKey(nil)
		r, err := svc.RegisterRunner(ctx, owner, "k-"+name, "laptop", base64.RawURLEncoding.EncodeToString(pub))
		if err != nil {
			t.Fatal(err)
		}
		signed, err := runnerauth.Sign(priv, r.Runner.ID, hubInstance, c.Now())
		if err != nil {
			t.Fatal(err)
		}
		issued, err := svc.IssueRunnerToken(ctx, signed)
		if err != nil {
			t.Fatal(err)
		}
		a, err := svc.Authenticate(ctx, issued.Token, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	anna, bob := runner("anna@acme.test", "Anna"), runner("bob@acme.test", "Bob")
	report := func(a auth.Actor, repos ...string) {
		t.Helper()
		if _, err := svc.ReportRunnerStatus(ctx, a, domain.PresenceIdle, domain.Inventory{Repos: repos}); err != nil {
			t.Fatal(err)
		}
	}
	type row struct{ id, remote, agent string }
	repos := func() []row {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT id, remote, discovered_by_agent_id FROM repos ORDER BY remote`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.remote, &r.agent); err != nil {
				t.Fatal(err)
			}
			out = append(out, r)
		}
		return out
	}

	report(anna, "github.com/acme/api", "github.com/acme/web-app")
	report(anna, "github.com/acme/api", "github.com/acme/web-app") // a heartbeat
	report(bob, "github.com/acme/api", "github.com/acme/tools")    // api again: only tools is new
	before := repos()
	if len(before) != 3 || before[0].remote != "github.com/acme/api" || before[0].agent != anna.ID ||
		before[1].remote != "github.com/acme/tools" || before[1].agent != bob.ID || before[2].remote != "github.com/acme/web-app" {
		t.Fatalf("repos = %+v", before)
	}
	var discovered int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'repo.discovered'`).Scan(&discovered); err != nil || discovered != 3 {
		t.Fatalf("repo.discovered events: %d %v", discovered, err)
	}

	if _, err := events.Rebuild(ctx, eventstore.AllProjections); err != nil {
		t.Fatal(err)
	}
	after := repos()
	if len(after) != len(before) {
		t.Fatalf("after a rebuild: %+v, want %+v", after, before)
	}
	for i := range before {
		if after[i] != before[i] {
			t.Fatalf("after a rebuild: %+v, want %+v", after, before)
		}
	}
}
