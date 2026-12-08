package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// People management (#97): an admin deactivates Bob, and Bob's CLI, web session and agent stop working at once.
func TestDeactivatingAPersonEndsTheirAccessAtOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	signedIn, _ := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "bob@acme.test", DisplayName: ptr("Bob")})
	bobToken, bobMe := signedIn.JSON201.Token, signedIn.JSON201.Me
	bob := api(t, base, client.Credentials{Token: bobToken})
	bobsAgentToken := agentToken(t, base, bobToken)
	bobsAgent := api(t, base, client.Credentials{Token: bobsAgentToken})
	web := newBrowser(t, base)
	if r, _ := web.api(t, true).CreateDevSessionWithResponse(ctx, client.CreateDevSessionJSONRequestBody{Email: "bob@acme.test"}); r.JSON201 == nil {
		t.Fatalf("bob's web session: %s", r.Body)
	}
	bobsBrowser := web.api(t, true)

	createChannel(t, anna, "dev")
	bobsMessage := post(t, bob, "dev", "I'll take the migration.")
	reply(t, anna, bobsMessage.Id, "@bob/agent thanks, go ahead.")
	unitItems := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM inbox_items WHERE recipient_id = ANY($1)`,
			[]string{bobMe.User.Id, bobMe.Agent.Id}).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	itemsBefore := unitItems()

	// The admin view of Bob's tokens: his CLI, his web session and his agent's token.
	tokens, _ := anna.ListUserTokensWithResponse(ctx, "bob", &client.ListUserTokensParams{})
	if tokens.JSON200 == nil || len(tokens.JSON200.Data) != 3 {
		t.Fatalf("list_user_tokens: %d %s", tokens.StatusCode(), tokens.Body)
	}
	if kinds := []client.ApiTokenKind{tokens.JSON200.Data[0].Kind, tokens.JSON200.Data[1].Kind, tokens.JSON200.Data[2].Kind}; !slices.Contains(kinds, client.ApiTokenKindAgent) {
		t.Fatalf("bob's tokens: %v", kinds)
	}

	// Bob's agent follows the event stream; deactivation ends it.
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, frames := openStream(t, streamCtx, base, bobsAgentToken, "", "")
	defer func() { _ = stream.Body.Close() }()

	// A member can't deactivate anyone.
	if r, _ := bob.DeactivateUserWithResponse(ctx, "anna", &client.DeactivateUserParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusForbidden ||
		r.ApplicationproblemJSONDefault.Code != "admin_required" {
		t.Fatalf("a member deactivating: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.DeactivateUserWithResponse(ctx, "nobody", &client.DeactivateUserParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNotFound ||
		r.ApplicationproblemJSONDefault.Code != "user_not_found" {
		t.Fatalf("deactivating nobody: %d %s", r.StatusCode(), r.Body)
	}

	deactivated, _ := anna.DeactivateUserWithResponse(ctx, "bob", &client.DeactivateUserParams{IdempotencyKey: key()})
	if deactivated.JSON200 == nil || deactivated.JSON200.Handle != "bob" || deactivated.JSON200.DeactivatedAt == nil {
		t.Fatalf("deactivate_user: %d %s", deactivated.StatusCode(), deactivated.Body)
	}
	bobID := deactivated.JSON200.Id

	// Every credential stops working: the CLI token, the agent token and the web session (signed out).
	for name, c := range map[string]*client.ClientWithResponses{"cli": bob, "agent": bobsAgent, "web": bobsBrowser} {
		if r, _ := c.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != http.StatusUnauthorized {
			t.Fatalf("bob's %s credential after deactivation: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// The open stream ends.
	deadline := time.After(10 * time.Second)
	for open := true; open; {
		select {
		case _, open = <-frames:
		case <-deadline:
			t.Fatal("bob's agent's event stream is still open after deactivation")
		}
	}
	// He can't sign in again, with a token or a web session.
	anon := api(t, base, client.Credentials{})
	if r, _ := anon.CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "bob@acme.test"}); r.StatusCode() != http.StatusForbidden ||
		r.ApplicationproblemJSONDefault.Code != "user_deactivated" {
		t.Fatalf("dev sign-in while deactivated: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anon.CreateDevSessionWithResponse(ctx, client.CreateDevSessionJSONRequestBody{Email: "bob@acme.test"}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("web sign-in while deactivated: %d %s", r.StatusCode(), r.Body)
	}
	// His agent is inactive too, and gets nothing: not a mention, not a direct message.
	if !agentDeactivated(t, pool, bobMe.Agent.Id) {
		t.Fatal("bob's agent after deactivation: still active")
	}
	reply(t, anna, bobsMessage.Id, "@bob/agent @bob are you there?")
	dm, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob", "bob/agent"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	if r, _ := anna.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "ping"}); r.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", r.Body)
	}
	if n := unitItems(); n != itemsBefore {
		t.Fatalf("bob and his agent got %d inbox items while deactivated", n-itemsBefore)
	}
	// His messages stay, and people list him as deactivated.
	thread, _ := anna.GetThreadWithResponse(ctx, bobsMessage.Id, &client.GetThreadParams{})
	if thread.JSON200 == nil || thread.JSON200.Messages[0].Body != "I'll take the migration." {
		t.Fatalf("bob's message after deactivation: %s", thread.Body)
	}
	if again, _ := anna.DeactivateUserWithResponse(ctx, bobID, &client.DeactivateUserParams{IdempotencyKey: key()}); again.JSON200 == nil ||
		!again.JSON200.DeactivatedAt.Equal(*deactivated.JSON200.DeactivatedAt) {
		t.Fatalf("deactivating again must change nothing: %s", again.Body)
	}

	// Reactivated, Bob signs in again; his old tokens stay revoked.
	if r, _ := anna.ReactivateUserWithResponse(ctx, "bob", &client.ReactivateUserParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.DeactivatedAt != nil {
		t.Fatalf("reactivate_user: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bob.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("a revoked token after reactivation: %d", r.StatusCode())
	}
	bobAgain, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	got := summary(withoutWakeAsks(inbox(t, bobAgain)))
	if !slices.Equal(got, []string{"reply:@bob/agent thanks, go ahead."}) {
		t.Fatalf("bob's inbox after reactivation: %v", got)
	}
	if agentDeactivated(t, pool, bobMe.Agent.Id) {
		t.Fatal("bob's agent after reactivation: still deactivated")
	}

	// The audit trail: who did what, with which credential.
	rows, err := pool.Query(ctx, `SELECT type FROM events WHERE subject = $1 AND actor_id = $2 AND via->>'credential' = 'person' ORDER BY seq`,
		"user:"+bobID, annaMe.User.Id)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for rows.Next() {
		var typ string
		if err := rows.Scan(&typ); err != nil {
			t.Fatal(err)
		}
		types = append(types, typ)
	}
	if want := []string{"user.deactivated", "user.tokens_revoked", "user.reactivated"}; !slices.Equal(types, want) {
		t.Fatalf("audit trail: %v, want %v", types, want)
	}
}

func TestAdminsRevokeAPersonsTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	cli := devToken(t, base, "bob@acme.test", "Bob")
	laptop := devToken(t, base, "bob@acme.test", "Bob")
	agent := agentToken(t, base, cli)

	tokens, _ := anna.ListUserTokensWithResponse(ctx, "bob", &client.ListUserTokensParams{})
	if tokens.JSON200 == nil || len(tokens.JSON200.Data) != 3 || tokens.JSON200.Data[0].Current {
		t.Fatalf("list_user_tokens: %s", tokens.Body)
	}
	first := tokens.JSON200.Data[0].Id
	if r, _ := anna.RevokeUserTokenWithResponse(ctx, "bob", first); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_user_token: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := api(t, base, client.Credentials{Token: cli}).GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("the revoked token still works: %d", r.StatusCode())
	}
	if r, _ := api(t, base, client.Credentials{Token: laptop}).GetMeWithResponse(ctx, &client.GetMeParams{}); r.JSON200 == nil {
		t.Fatalf("revoking one token must leave the others: %d", r.StatusCode())
	}
	// Revoking it again is a no-op; a token Bob doesn't have isn't found.
	if r, _ := anna.RevokeUserTokenWithResponse(ctx, "bob", first); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoking a revoked token: %d %s", r.StatusCode(), r.Body)
	}
	annasTokens, _ := anna.ListTokensWithResponse(ctx, &client.ListTokensParams{})
	if r, _ := anna.RevokeUserTokenWithResponse(ctx, "bob", annasTokens.JSON200.Data[0].Id); r.StatusCode() != http.StatusNotFound ||
		r.ApplicationproblemJSONDefault.Code != "token_not_found" {
		t.Fatalf("revoking someone else's token through bob: %d %s", r.StatusCode(), r.Body)
	}

	if r, _ := anna.RevokeUserTokensWithResponse(ctx, "bob"); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_user_tokens: %d %s", r.StatusCode(), r.Body)
	}
	for _, token := range []string{laptop, agent} {
		if r, _ := api(t, base, client.Credentials{Token: token}).GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != http.StatusUnauthorized {
			t.Fatalf("a token still works after revoke_user_tokens: %d", r.StatusCode())
		}
	}
	if r, _ := anna.ListUserTokensWithResponse(ctx, "bob", &client.ListUserTokensParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
		t.Fatalf("bob's tokens after revoking all: %s", r.Body)
	}
	// Bob isn't deactivated: he signs in again.
	if r, _ := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: openapi_types.Email("bob@acme.test")}); r.JSON201 == nil {
		t.Fatalf("signing in after revoke_user_tokens: %s", r.Body)
	}
}

func TestTheHubKeepsAnActiveAdmin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	role := func(c *client.ClientWithResponses, who string, r client.SetUserRoleRequestRole) *client.SetUserRoleResponse {
		t.Helper()
		resp, err := c.SetUserRoleWithResponse(ctx, who, &client.SetUserRoleParams{IdempotencyKey: key()}, client.SetUserRoleRequest{Role: r})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Anna is the only admin: she can't step down or deactivate herself.
	if r := role(anna, "anna", client.SetRoleMember); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "last_admin" {
		t.Fatalf("the last admin stepping down: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.DeactivateUserWithResponse(ctx, annaMe.User.Id, &client.DeactivateUserParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusConflict ||
		r.ApplicationproblemJSONDefault.Code != "last_admin" {
		t.Fatalf("the last admin deactivating herself: %d %s", r.StatusCode(), r.Body)
	}
	if r := role(bob, "bob", client.SetRoleAdmin); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "admin_required" {
		t.Fatalf("a member making himself admin: %d %s", r.StatusCode(), r.Body)
	}

	// With Bob as a second admin, Anna can step down; then Bob is the last one.
	if r := role(anna, "bob", client.SetRoleAdmin); r.JSON200 == nil || r.JSON200.Role != client.Admin {
		t.Fatalf("make bob admin: %d %s", r.StatusCode(), r.Body)
	}
	if r := role(anna, "anna", client.SetRoleMember); r.JSON200 == nil || r.JSON200.Role != client.Member {
		t.Fatalf("anna stepping down: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.RebuildProjectionsWithResponse(ctx, &client.RebuildProjectionsParams{IdempotencyKey: key()},
		client.RebuildProjectionsRequest{Projection: "identity"}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("a former admin rebuilding: %d %s", r.StatusCode(), r.Body)
	}
	if r := role(bob, "bob", client.SetRoleMember); r.StatusCode() != http.StatusConflict {
		t.Fatalf("the new last admin stepping down: %d %s", r.StatusCode(), r.Body)
	}
	if me, _ := bob.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.User.Role != client.Admin {
		t.Fatalf("bob after the changes: %s", me.Body)
	}
}

// agentDeactivated reads the agents read model: get_agent is gone (0.4.0), and the directory lists active agents only.
func agentDeactivated(t *testing.T, pool *pgxpool.Pool, id string) bool {
	t.Helper()
	var off bool
	if err := pool.QueryRow(context.Background(), "SELECT deactivated_at IS NOT NULL FROM agents WHERE id = $1", id).Scan(&off); err != nil {
		t.Fatal(err)
	}
	return off
}
