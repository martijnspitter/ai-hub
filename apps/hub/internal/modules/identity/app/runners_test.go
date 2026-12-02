package app_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"log/slog"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runnerauth"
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
