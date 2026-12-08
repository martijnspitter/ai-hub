package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestAgentProfilesAreWrittenByOwnersAndFoundByEveryone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, bobMe := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)

	// A new agent has an empty profile that says who it acts for.
	p, _ := anna.GetAgentProfileWithResponse(ctx, bobMe.Agent.Id)
	if p.JSON200 == nil || p.JSON200.Description != "" || len(p.JSON200.Tags) != 0 || p.JSON200.OnBehalfOf == nil || p.JSON200.OnBehalfOf.Handle != "bob" {
		t.Fatalf("empty profile: %s", p.Body)
	}
	if r, _ := anna.GetAgentProfileWithResponse(ctx, "agt_01h455vb4pex5vsknk084sn02q"); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("unknown agent: %d", r.StatusCode())
	}

	// The owner writes it; their agent can't write its own (ADR-0027).
	set := func(c *client.ClientWithResponses, b client.SetAgentProfileRequest) *client.SetAgentProfileResponse {
		r, err := c.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, b)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := set(bobsAgent, client.SetAgentProfileRequest{Description: ptr("self-promotion")}); r.StatusCode() != http.StatusForbidden ||
		r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("agent writes profile: %d %s", r.StatusCode(), r.Body)
	}
	r := set(bob, client.SetAgentProfileRequest{Description: ptr("Backend and payments"), Tags: &[]string{"Payments", "api"}})
	if r.JSON200 == nil || r.JSON200.Agent.Id != bobMe.Agent.Id || !slices.Equal(r.JSON200.Tags, []string{"api", "payments"}) {
		t.Fatalf("set_agent_profile: %d %s", r.StatusCode(), r.Body)
	}
	if r := set(bob, client.SetAgentProfileRequest{Expertise: ptr("Knows the billing service")}); r.JSON200 == nil || r.JSON200.Description != "Backend and payments" {
		t.Fatalf("a change keeps the other fields: %s", r.Body)
	}
	if r := set(bob, client.SetAgentProfileRequest{Tags: &[]string{"not valid"}}); r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
		t.Fatalf("bad tag: %d %s", r.StatusCode(), r.Body)
	}

	// Bob's runner reports its repos: derived expertise.
	runner, priv := registerRunner(t, bob, "bob-mbp")
	rc := runnerClient(t, base, runner.Id, priv)
	if r := reportStatus(rc, client.RunnerPresenceIdle, nil, &[]string{"github.com/acme/api", "github.com/acme/web-app"}); r.StatusCode() != http.StatusOK && r.StatusCode() != http.StatusNoContent {
		t.Fatalf("report status: %d %s", r.StatusCode(), r.Body)
	}

	find := func(c *client.ClientWithResponses, expertise, repo string) []client.AgentProfile {
		t.Helper()
		params := &client.ListAgentsParams{}
		if expertise != "" {
			params.Expertise = &expertise
		}
		if repo != "" {
			params.Repo = &repo
		}
		l, err := c.ListAgentsWithResponse(ctx, params)
		if err != nil || l.JSON200 == nil {
			t.Fatalf("list_agents: %v %s", err, l.Body)
		}
		return l.JSON200.Data
	}
	if got := find(annasAgent, "", ""); len(got) != 2 {
		t.Fatalf("every agent: %d", len(got))
	}
	for _, c := range []struct{ expertise, repo string }{
		{"payments", ""}, {"PAYMENTS", ""}, {"billing", ""}, {"", "github.com/acme/api"}, {"", "acme/api"}, {"", "api"}, {"api", "api"},
	} {
		got := find(annasAgent, c.expertise, c.repo)
		if len(got) != 1 || got[0].Agent.Id != bobMe.Agent.Id || !slices.Equal(got[0].Repos, []string{"github.com/acme/api", "github.com/acme/web-app"}) {
			t.Fatalf("find %+v: %+v", c, got)
		}
	}
	for _, c := range []struct{ expertise, repo string }{{"design", ""}, {"", "acme/pi"}, {"", "pi"}, {"payments", "acme/other"}} {
		if got := find(annasAgent, c.expertise, c.repo); len(got) != 0 {
			t.Fatalf("find %+v should match nobody: %+v", c, got)
		}
	}

	// A revoked runner no longer counts, and a rebuild brings the profile back.
	if r, _ := bob.RevokeRunnerWithResponse(ctx, runner.Id); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke runner: %d", r.StatusCode())
	}
	if got := find(anna, "", "acme/api"); len(got) != 0 {
		t.Fatalf("revoked runner's repos: %+v", got)
	}
	if r := rebuild(t, anna, "identity"); r.StatusCode() != http.StatusOK && r.StatusCode() != http.StatusNoContent {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if got := find(anna, "payments", ""); len(got) != 1 || got[0].Expertise != "Knows the billing service" || got[0].Description != "Backend and payments" {
		t.Fatalf("profile after rebuild: %+v", got)
	}
}
