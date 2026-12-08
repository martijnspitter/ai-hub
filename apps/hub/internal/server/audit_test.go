package server_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// #294: the admin audit log is a view over the events people management already writes, newest first, readable by an
// admin with a person token only.
func TestAdminAuditLog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)

	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	bob, bobMe := signIn(t, base, "bob@acme.test", "Bob", false)

	if r, _ := anna.SetUserRoleWithResponse(ctx, "bob", &client.SetUserRoleParams{IdempotencyKey: key()}, client.SetUserRoleRequest{Role: client.SetRoleAdmin}); r.JSON200 == nil {
		t.Fatalf("set_user_role: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.SetUserRoleWithResponse(ctx, "bob", &client.SetUserRoleParams{IdempotencyKey: key()}, client.SetUserRoleRequest{Role: client.SetRoleMember}); r.JSON200 == nil {
		t.Fatalf("set_user_role (back to member): %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.DeactivateUserWithResponse(ctx, "bob", &client.DeactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("deactivate_user: %d %s", r.StatusCode(), r.Body)
	}
	createChannel(t, anna, "dev") // not an audited kind

	page, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{})
	if page.JSON200 == nil {
		t.Fatalf("list_audit_log: %d %s", page.StatusCode(), page.Body)
	}
	var types []string
	for _, e := range page.JSON200.Data {
		if !strings.HasPrefix(e.Type, "token.") { // signing in mints tokens: see TestTokenEventsAreInTheAuditLog
			types = append(types, e.Type)
		}
	}
	// Newest first; role changes, the deactivation and the tokens it revoked; no channel.created, no message.
	if want := []string{"user.tokens_revoked", "user.deactivated", "user.role_changed", "user.role_changed"}; !slices.Equal(types, want) {
		t.Fatalf("audit types: %v, want %v", types, want)
	}
	newest := page.JSON200.Data[0]
	if newest.Actor.Id != annaMe.User.Id || newest.Actor.Handle != "anna" || newest.Via == nil || newest.Via.Credential == nil || *newest.Via.Credential != client.ViaCredentialPerson {
		t.Fatalf("who and how: %+v via %+v", newest.Actor, newest.Via)
	}
	if newest.Payload["user_id"] != bobMe.User.Id {
		t.Fatalf("payload: %v", newest.Payload)
	}

	// A type filter and paging (newest first, by cursor).
	roles, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("user.role_changed")})
	if roles.JSON200 == nil || len(roles.JSON200.Data) != 2 || roles.JSON200.NextCursor != nil {
		t.Fatalf("type filter: %s", roles.Body)
	}
	one, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Limit: ptr(1)})
	if one.JSON200 == nil || len(one.JSON200.Data) != 1 || one.JSON200.NextCursor == nil || one.JSON200.Data[0].Type != "user.tokens_revoked" {
		t.Fatalf("first page: %s", one.Body)
	}
	two, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Limit: ptr(1), After: one.JSON200.NextCursor})
	if two.JSON200 == nil || len(two.JSON200.Data) != 1 || two.JSON200.Data[0].Type != "user.deactivated" {
		t.Fatalf("second page: %s", two.Body)
	}
	if r, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("message.posted")}); r.StatusCode() != http.StatusUnprocessableEntity ||
		r.ApplicationproblemJSONDefault.Code != "invalid_audit_type" {
		t.Fatalf("an unaudited type: %d %s", r.StatusCode(), r.Body)
	}
}

func TestAuditLogIsForAdminsWithAPersonToken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	annaSignIn, _ := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "anna@acme.test"})
	annasAgent := api(t, base, client.Credentials{Token: agentToken(t, base, annaSignIn.JSON201.Token)})
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	anon := api(t, base, client.Credentials{})

	for name, c := range map[string]*client.ClientWithResponses{"a member": bob} {
		if r, _ := c.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "admin_required" {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// The admin's own agent: person_only (ADR-0027).
	if r, _ := annasAgent.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("an admin's agent: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anon.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d %s", r.StatusCode(), r.Body)
	}
}

// #334: minting and revoking tokens is in the audit log, for admins, filterable by type, and carries no secret.
func TestTokenEventsAreInTheAuditLog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	made, _ := bob.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{Name: ptr("bob's agent")})
	if made.JSON201 == nil {
		t.Fatalf("create_agent_token: %s", made.Body)
	}
	if r, _ := bob.RevokeTokenWithResponse(ctx, made.JSON201.Id); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_token: %d %s", r.StatusCode(), r.Body)
	}

	issued, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("token.issued")})
	if issued.JSON200 == nil || len(issued.JSON200.Data) != 3 { // two sign-ins and bob's agent token
		t.Fatalf("token.issued: %s", issued.Body)
	}
	newest := issued.JSON200.Data[0]
	if newest.Payload["token_id"] != made.JSON201.Id || newest.Payload["kind"] != "agent" || newest.Payload["name"] != "bob's agent" {
		t.Fatalf("newest token.issued: %v", newest.Payload)
	}
	revoked, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("token.revoked")})
	if revoked.JSON200 == nil || len(revoked.JSON200.Data) != 1 || revoked.JSON200.Data[0].Payload["token_id"] != made.JSON201.Id ||
		revoked.JSON200.Data[0].Payload["reason"] != "owner" {
		t.Fatalf("token.revoked: %s", revoked.Body)
	}
	for _, body := range [][]byte{issued.Body, revoked.Body} {
		if strings.Contains(string(body), "hubt_") || strings.Contains(string(body), made.JSON201.Token) {
			t.Fatalf("the audit log carries a token: %s", body)
		}
	}
	if r, _ := bob.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("token.issued")}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("a member reads the audit log: %d", r.StatusCode())
	}
}

// #334: token events are scoped to their owner's unit, so another member's stream never carries them (an admin
// reads them through the audit log, which the test above covers).
func TestTokenEventsReachOnlyTheirOwnersStream(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bobToken := devToken(t, base, "bob@acme.test", "Bob")
	made, _ := anna.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{Name: ptr("anna's agent")})
	if made.JSON201 == nil {
		t.Fatalf("create_agent_token: %s", made.Body)
	}
	if r, _ := anna.RevokeTokenWithResponse(ctx, made.JSON201.Id); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_token: %d %s", r.StatusCode(), r.Body)
	}
	sentinel, _ := anna.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{Name: ptr("marker")})
	if sentinel.JSON201 == nil {
		t.Fatalf("create_agent_token: %s", sentinel.Body)
	}

	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	resp, frames := openStream(t, streamCtx, base, bobToken, "?after=0", "")
	defer func() { _ = resp.Body.Close() }()
	// Bob's own sign-in is his. His stream skips what he can't see, so read until it has been quiet a while.
	var sawOwn bool
	for done := false; !done; {
		select {
		case f, ok := <-frames:
			if !ok {
				done = true
				break
			}
			if strings.HasPrefix(f.data.Type, "token.") {
				if f.data.Payload["token_id"] == made.JSON201.Id || f.data.Payload["token_id"] == sentinel.JSON201.Id {
					t.Fatalf("bob's stream carries anna's %s", f.data.Type)
				}
				sawOwn = true
			}
		case <-time.After(2 * time.Second):
			done = true
		}
	}
	if !sawOwn {
		t.Fatal("bob's stream lost his own token.issued")
	}
}
