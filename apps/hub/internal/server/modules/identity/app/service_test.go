package app_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func setup(t *testing.T) (*app.Service, *pgxpool.Pool) {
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
	events := eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()})
	return app.New(events, pool, nil), pool
}

func dev(email, name string) domain.ProviderIdentity {
	return domain.ProviderIdentity{Provider: "dev", Subject: email, Email: email, EmailVerified: true, DisplayName: name}
}

func code(err error) string {
	var ke *kernel.Error
	if errors.As(err, &ke) {
		return ke.Code
	}
	return ""
}

func TestSignInCreatesEachPersonOnceWithExactlyOneAgent(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)

	anna, err := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	if err != nil {
		t.Fatal(err)
	}
	again, err := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	if err != nil || again.ID != anna.ID {
		t.Fatalf("second sign-in: %v, %s vs %s", err, again.ID, anna.ID)
	}
	bob, err := svc.SignIn(ctx, dev("bob@acme.test", ""))
	if err != nil {
		t.Fatal(err)
	}
	if anna.Role != domain.RoleAdmin || bob.Role != domain.RoleMember || bob.DisplayName != "bob" {
		t.Fatalf("roles/names: %+v %+v", anna, bob)
	}
	other, err := svc.SignIn(ctx, dev("anna@other.test", ""))
	if err != nil || other.Handle != "anna-2" {
		t.Fatalf("handle collision: %v %q", err, other.Handle)
	}

	for _, u := range []store.User{anna, bob, other} {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM agents WHERE owner_user_id = $1 AND kind = 'personal'", u.ID).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s has %d personal agents (%v), want 1", u.Handle, n, err)
		}
	}
	var events int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&events)
	if events != 6 {
		t.Fatalf("events = %d, want 6 (3 × user.joined + agent.registered)", events)
	}

	_, err = svc.SignIn(ctx, domain.ProviderIdentity{Provider: "google", Subject: "g-1", Email: "anna@acme.test"})
	if code(err) != "email_not_verified" {
		t.Fatalf("same email via another provider, unverified: %v", err)
	}
}

func TestPeopleWithTheSameFirstNameGetLastNameLettersInTheirHandle(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)

	want := []struct{ email, name, handle string }{
		{"anna.adams@acme.test", "Anna Adams", "anna"},
		{"anna.berg@acme.test", "Anna Berg", "anna-b"},
		{"anna.bakker@acme.test", "Anna Bakker", "anna-ba"},
	}
	for _, w := range want {
		u, err := svc.SignIn(ctx, dev(w.email, w.name))
		if err != nil || u.Handle != w.handle {
			t.Fatalf("%s: handle %q (%v), want %q", w.name, u.Handle, err, w.handle)
		}
		var agent string
		if err := pool.QueryRow(ctx, "SELECT handle FROM agents WHERE owner_user_id = $1 AND kind = 'personal'", u.ID).Scan(&agent); err != nil || agent != w.handle+"/agent" {
			t.Fatalf("%s: agent handle %q (%v)", w.name, agent, err)
		}
	}
}

func TestTokenDecidesTheActor(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	anna, _ := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	token, _, err := svc.IssueToken(ctx, anna.ID, "test")
	if err != nil {
		t.Fatal(err)
	}

	a, err := svc.Authenticate(ctx, token, "", "", "")
	if err != nil || a.Kind != auth.KindUser || a.ID != anna.ID || a.Credential != auth.CredentialPerson {
		t.Fatalf("person token: %v %+v", err, a)
	}
	issued, err := svc.IssueAgentToken(ctx, a, "pi")
	if err != nil || issued.Name != "pi" || issued.Agent.OwnerUserID == nil || *issued.Agent.OwnerUserID != anna.ID {
		t.Fatalf("issue agent token: %v %+v", err, issued)
	}
	ag, err := svc.Authenticate(ctx, issued.Token, "claude-code", "fix flaky test", "")
	if err != nil || ag.Kind != auth.KindAgent || ag.ID != issued.Agent.ID || ag.UserID != anna.ID ||
		ag.Credential != auth.CredentialAgent || ag.Harness != "claude-code" || ag.TokenID != issued.ID {
		t.Fatalf("agent token: %v %+v", err, ag)
	}
	if cmd := ag.Command("post_message", "k", "h"); cmd.ActorID != issued.Agent.ID || cmd.Via.Credential != "agent" {
		t.Fatalf("agent command: %+v", cmd)
	}
	for _, bad := range []string{"", "nope", app.TokenPrefix + "unknown"} {
		if _, err := svc.Authenticate(ctx, bad, "", "", ""); code(err) != "invalid_token" {
			t.Fatalf("token %q: %v", bad, err)
		}
	}
	if err := svc.RevokeToken(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, token, "", "", ""); code(err) != "invalid_token" {
		t.Fatalf("revoked token still works: %v", err)
	}
}

func TestListAndRevokeTokensOfAPerson(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	anna, _ := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	bob, _ := svc.SignIn(ctx, dev("bob@acme.test", "Bob"))
	annaToken, _, _ := svc.IssueToken(ctx, anna.ID, "cli")
	bobToken, _, _ := svc.IssueToken(ctx, bob.ID, "cli")
	asAnna, _ := svc.Authenticate(ctx, annaToken, "", "", "")
	asBob, _ := svc.Authenticate(ctx, bobToken, "", "", "")
	agentToken, err := svc.IssueAgentToken(ctx, asAnna, "")
	if err != nil || agentToken.Name != "agent token" {
		t.Fatalf("default name: %v %+v", err, agentToken)
	}

	page, next, err := svc.ListTokens(ctx, asAnna, "", 1)
	if err != nil || len(page) != 1 || next == "" || page[0].Kind != "person" {
		t.Fatalf("first page: %v %+v %q", err, page, next)
	}
	page, next, err = svc.ListTokens(ctx, asAnna, next, 1)
	if err != nil || len(page) != 1 || next != "" || page[0].ID != agentToken.ID || page[0].Kind != "agent" {
		t.Fatalf("second page: %v %+v %q", err, page, next)
	}
	if err := svc.RevokeTokenOf(ctx, asBob, agentToken.ID); code(err) != "token_not_found" {
		t.Fatalf("Bob revokes Anna's token: %v", err)
	}
	if err := svc.RevokeTokenOf(ctx, asAnna, agentToken.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeTokenOf(ctx, asAnna, agentToken.ID); err != nil {
		t.Fatalf("revoking twice: %v", err)
	}
	if _, err := svc.Authenticate(ctx, agentToken.Token, "", "", ""); code(err) != "invalid_token" {
		t.Fatalf("revoked agent token still works: %v", err)
	}
	if page, _, _ := svc.ListTokens(ctx, asAnna, "", 10); len(page) != 1 {
		t.Fatalf("revoked tokens are listed: %+v", page)
	}
}

func TestListUsersPaginates(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	for _, e := range []string{"a@acme.test", "b@acme.test", "c@acme.test"} {
		if _, err := svc.SignIn(ctx, dev(e, "")); err != nil {
			t.Fatal(err)
		}
	}
	page1, next, err := svc.ListUsers(ctx, "", 2)
	if err != nil || len(page1) != 2 || next == "" {
		t.Fatalf("page 1: %v %d %q", err, len(page1), next)
	}
	page2, next2, err := svc.ListUsers(ctx, next, 2)
	if err != nil || len(page2) != 1 || next2 != "" || page2[0].Handle != "c" {
		t.Fatalf("page 2: %v %+v %q", err, page2, next2)
	}
}

func TestDirectoryResolvesHandlesAndUnits(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	anna, _ := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	bob, _ := svc.SignIn(ctx, dev("bob@acme.test", "Bob"))

	found, err := svc.ProfilesByHandle(ctx, []string{"anna", "bob/agent", "nobody", "nobody/agent"})
	if err != nil || len(found) != 2 || found["anna"].ID != anna.ID || found["bob/agent"].Kind != string(auth.KindAgent) ||
		found["bob/agent"].DisplayName != "Bob's agent" {
		t.Fatalf("profiles by handle: %v %+v", err, found)
	}
	agent := found["bob/agent"].ID

	// A person and their personal agent are one unit (ADR-0005), whichever of them asks.
	for _, id := range []string{bob.ID, agent} {
		unit, err := svc.Unit(ctx, id)
		if err != nil || len(unit) != 2 || unit[0] != bob.ID || unit[1] != agent {
			t.Fatalf("unit of %s: %v %v", id, unit, err)
		}
	}
	if unit, err := svc.Unit(ctx, "agt_unknown"); err != nil || len(unit) != 1 {
		t.Fatalf("unknown actors are a unit of one: %v %v", unit, err)
	}
}

func TestADeactivatedAgentsMentionNameDoesntResolveNorBlockALiveAgent(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	anna, _ := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	bob, _ := svc.SignIn(ctx, dev("bob@acme.test", "Bob"))
	ziggy := "Ziggy"
	if _, err := svc.UpdateAgentProfile(ctx, person(bob), "k1", app.ProfileChange{Name: &ziggy}); err != nil {
		t.Fatal(err)
	}
	if found, err := svc.ProfilesByHandle(ctx, []string{"ziggy"}); err != nil || len(found) != 1 {
		t.Fatalf("live mention name: %v %+v", err, found)
	}
	if _, err := svc.DeactivateUser(ctx, person(anna), "", "bob"); err != nil {
		t.Fatal(err)
	}
	if found, err := svc.ProfilesByHandle(ctx, []string{"ziggy"}); err != nil || len(found) != 0 {
		t.Fatalf("a deactivated agent's mention name resolves: %v %+v", err, found)
	}
	if _, err := svc.UpdateAgentProfile(ctx, person(anna), "k2", app.ProfileChange{Name: &ziggy}); err != nil {
		t.Fatalf("a deactivated agent's mention name blocks a live one: %v", err)
	}
	found, err := svc.ProfilesByHandle(ctx, []string{"ziggy"})
	if err != nil || len(found) != 1 || found["ziggy"].Kind != string(auth.KindAgent) {
		t.Fatalf("the live agent is unreachable: %v %+v", err, found)
	}
}
