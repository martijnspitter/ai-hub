package server_test

import (
	"context"
	"testing"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func ptr[T any](v T) *T { return &v }

func api(t *testing.T, base string, c client.Credentials) *client.ClientWithResponses {
	t.Helper()
	cl, err := client.NewClientWithResponses(base+"/v1", client.WithCredentials(c))
	if err != nil {
		t.Fatal(err)
	}
	return cl
}

func TestIdentityAPI(t *testing.T) {
	ctx := context.Background()
	base := startServer(t, true)
	anon := api(t, base, client.Credentials{})

	providers, err := anon.ListLoginProvidersWithResponse(ctx)
	if err != nil || providers.JSON200 == nil || len(providers.JSON200.Data) != 1 || providers.JSON200.Data[0].Id != "dev" {
		t.Fatalf("providers: %v %s", err, providers.Body)
	}

	unauth, _ := anon.GetMeWithResponse(ctx, &client.GetMeParams{})
	if p := unauth.ApplicationproblemJSONDefault; unauth.StatusCode() != 401 || p == nil || p.Code != "unauthenticated" || p.Hint == nil {
		t.Fatalf("unauthenticated get_me: %d %s", unauth.StatusCode(), unauth.Body)
	}

	signIn := func(email, name string) client.TokenResponse {
		resp, err := anon.CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: ptr(name)})
		if err != nil || resp.JSON201 == nil {
			t.Fatalf("sign in %s: %v %s", email, err, resp.Body)
		}
		return *resp.JSON201
	}
	anna, bob := signIn("anna@acme.test", "Anna"), signIn("bob@acme.test", "Bob")
	if anna.Me.User.Role != client.Admin || bob.Me.User.Role != client.Member || bob.Me.Agent.Handle != "bob/agent" {
		t.Fatalf("sign-ins: %+v %+v", anna.Me, bob.Me)
	}

	asAnna := api(t, base, client.Credentials{Token: anna.Token})
	me, _ := asAnna.GetMeWithResponse(ctx, &client.GetMeParams{})
	if me.JSON200 == nil || me.JSON200.ActingAs.Type != client.ActorTypeUser || me.JSON200.ActingAs.Id != anna.Me.User.Id {
		t.Fatalf("get_me: %s", me.Body)
	}
	asAgent := api(t, base, client.Credentials{Token: agentToken(t, base, anna.Token), Harness: "claude-code", Label: "fix flaky test"})
	me, _ = asAgent.GetMeWithResponse(ctx, &client.GetMeParams{})
	if me.JSON200 == nil || me.JSON200.ActingAs.Id != anna.Me.Agent.Id || me.JSON200.Via == nil || *me.JSON200.Via.Harness != "claude-code" ||
		*me.JSON200.Via.Credential != client.ViaCredentialAgent || me.JSON200.ActingAs.OnBehalfOf == nil ||
		me.JSON200.ActingAs.OnBehalfOf.Id != anna.Me.User.Id || me.JSON200.User.Id != anna.Me.User.Id {
		t.Fatalf("get_me as agent: %s", me.Body)
	}

	users, _ := asAnna.ListUsersWithResponse(ctx, &client.ListUsersParams{Limit: ptr(1)})
	if users.JSON200 == nil || len(users.JSON200.Data) != 1 || users.JSON200.NextCursor == nil {
		t.Fatalf("list_users page 1: %s", users.Body)
	}
	agent, _ := asAnna.GetAgentWithResponse(ctx, bob.Me.Agent.Id)
	if agent.JSON200 == nil || agent.JSON200.DisplayName != "Bob's agent" {
		t.Fatalf("get_agent: %s", agent.Body)
	}
	missing, _ := asAnna.GetAgentWithResponse(ctx, "agt_01h455vb4pex5vsknk084sn02q")
	if missing.StatusCode() != 404 || missing.ApplicationproblemJSONDefault.Code != "agent_not_found" {
		t.Fatalf("missing agent: %d %s", missing.StatusCode(), missing.Body)
	}

	bad := api(t, base, client.Credentials{Token: "hubt_not-a-real-token"})
	if r, _ := bad.GetServerInfoWithResponse(ctx); r.StatusCode() != 401 {
		t.Fatalf("a bad token must fail even on public operations: %d", r.StatusCode())
	}

	if r, _ := asAnna.RevokeCurrentTokenWithResponse(ctx); r.StatusCode() != 204 {
		t.Fatalf("revoke: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := asAnna.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != 401 {
		t.Fatalf("revoked token still works: %d", r.StatusCode())
	}
}

func TestDevLoginIsOffOutsideDevMode(t *testing.T) {
	ctx := context.Background()
	anon := api(t, startServer(t, false), client.Credentials{})
	providers, _ := anon.ListLoginProvidersWithResponse(ctx)
	if providers.JSON200 == nil || len(providers.JSON200.Data) != 0 {
		t.Fatalf("providers: %s", providers.Body)
	}
	resp, _ := anon.CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "anna@acme.test"})
	if resp.StatusCode() != 404 || resp.ApplicationproblemJSONDefault.Code != "dev_login_disabled" {
		t.Fatalf("dev token outside dev mode: %d %s", resp.StatusCode(), resp.Body)
	}
}
