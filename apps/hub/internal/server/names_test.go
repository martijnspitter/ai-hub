package server_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestAPersonRenamesThemselvesAndTheirAgentFollows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	if annaMe.User.Version == nil || *annaMe.User.Version != 1 {
		t.Fatalf("a new person's version: %v", annaMe.User.Version)
	}
	setMe := func(c *client.ClientWithResponses, ifMatch, name string) *client.SetMeResponse {
		t.Helper()
		r, err := c.SetMeWithResponse(ctx, &client.SetMeParams{IfMatch: ifMatch, IdempotencyKey: key()}, client.SetMeRequest{DisplayName: name})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// An agent can't rename its owner (ADR-0027).
	if r := setMe(annasAgent, `"1"`, "Boss"); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("agent token: %d %s", r.StatusCode(), r.Body)
	}
	r := setMe(anna, `"1"`, "  Anna de Vries ")
	if r.JSON200 == nil || r.JSON200.User.DisplayName != "Anna de Vries" || r.JSON200.User.Handle != "anna" || r.JSON200.User.Version == nil || *r.JSON200.User.Version != 2 ||
		r.JSON200.Agent.DisplayName != "Anna de Vries' agent" || r.JSON200.Agent.Handle != "anna/agent" || r.JSON200.Seq == 0 {
		t.Fatalf("set_me: %d %s", r.StatusCode(), r.Body)
	}
	// The same name records nothing; a stale version and bad names are refused.
	if r := setMe(anna, `"2"`, "Anna de Vries"); r.JSON200 == nil || r.JSON200.Seq != 0 || r.JSON200.User.Version == nil || *r.JSON200.User.Version != 2 {
		t.Fatalf("same name: %s", r.Body)
	}
	if r := setMe(anna, `"1"`, "Other"); r.StatusCode() != http.StatusPreconditionFailed || r.ApplicationproblemJSONDefault.Code != "user_version_mismatch" {
		t.Fatalf("stale version: %d %s", r.StatusCode(), r.Body)
	}
	for _, name := range []string{"", "   ", string(make([]byte, 81)), "bad\x1bname"} {
		if r := setMe(anna, `"2"`, name); r.StatusCode() < 400 {
			t.Fatalf("name %q accepted: %s", name, r.Body)
		}
	}
	if r := setMe(anna, "nope", "X"); r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
		t.Fatalf("bad If-Match: %d %s", r.StatusCode(), r.Body)
	}

	// A later sign-in (Google's name would differ) doesn't overwrite it.
	again, againMe := signIn(t, base, "anna@acme.test", "Anna Smith", false)
	if againMe.User.DisplayName != "Anna de Vries" {
		t.Fatalf("sign-in overwrote the name: %q", againMe.User.DisplayName)
	}
	_ = again
}

func TestAnAgentWithAnOwnNameKeepsOnBehalfOfEverywhere(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, bobMe := signIn(t, base, "bob@acme.test", "Bob", false)
	_, _ = signIn(t, base, "bob@acme.test", "Bob", true)
	set := func(c *client.ClientWithResponses, name string) *client.SetAgentProfileResponse {
		t.Helper()
		r, err := c.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, client.SetAgentProfileRequest{Name: &name})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	if r := set(annasAgent, "Ziggy"); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("an agent names itself: %d %s", r.StatusCode(), r.Body)
	}
	// Nobody can pass for a person (display name or handle, any case or accent) or for another agent.
	for _, name := range []string{"bob", "BOB", "Bob", "bob/agent", "Bob's agent"} {
		if r := set(anna, name); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "name_taken" || r.ApplicationproblemJSONDefault.Hint == nil {
			t.Fatalf("name %q: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := set(bob, "Anna"); r.StatusCode() != http.StatusConflict {
		t.Fatalf("bob takes anna's name: %d %s", r.StatusCode(), r.Body)
	}

	r := set(anna, "Ziggy")
	if r.JSON200 == nil || r.JSON200.Agent.DisplayName != "Ziggy" || r.JSON200.Agent.CustomName == nil || *r.JSON200.Agent.CustomName != "Ziggy" ||
		r.JSON200.Agent.Handle != "anna/agent" || r.JSON200.OnBehalfOf == nil || r.JSON200.OnBehalfOf.Handle != "anna" {
		t.Fatalf("name the agent: %d %s", r.StatusCode(), r.Body)
	}
	// Another agent can't take it, even in another case.
	if r := set(bob, "zIGGY"); r.StatusCode() != http.StatusConflict {
		t.Fatalf("bob's agent takes Ziggy: %d %s", r.StatusCode(), r.Body)
	}
	// Keeping the name is no collision with itself.
	if r := set(anna, "Ziggy"); r.JSON200 == nil {
		t.Fatalf("same name again: %d %s", r.StatusCode(), r.Body)
	}

	// An author line shows the name, with the owner it acts for.
	createChannel(t, annasAgent, "dev")
	root := post(t, annasAgent, "dev", "Starting on #402.")
	if root.Author.DisplayName != "Ziggy" || root.Author.Handle != "anna/agent" || root.Author.OnBehalfOf == nil || root.Author.OnBehalfOf.Id != annaMe.User.Id {
		t.Fatalf("author line: %+v", root.Author)
	}
	if me, _ := annasAgent.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.Agent.DisplayName != "Ziggy" || me.JSON200.ActingAs.DisplayName != "Ziggy" ||
		me.JSON200.ActingAs.OnBehalfOf == nil {
		t.Fatalf("whoami: %s", me.Body)
	}
	if list, _ := bob.ListAgentsWithResponse(ctx, &client.ListAgentsParams{}); list.JSON200 == nil || !hasAgentNamed(list.JSON200.Data, "Ziggy") {
		t.Fatalf("directory: %s", list.Body)
	}
	_ = bobMe

	// The person's rename doesn't touch a named agent; emptying the name restores the derived one, built from the current name.
	setMe, _ := anna.SetMeWithResponse(ctx, &client.SetMeParams{IfMatch: `"1"`, IdempotencyKey: key()}, client.SetMeRequest{DisplayName: "Anna de Vries"})
	if setMe.JSON200 == nil || setMe.JSON200.Agent.DisplayName != "Ziggy" {
		t.Fatalf("rename with a named agent: %s", setMe.Body)
	}
	if r := set(anna, ""); r.JSON200 == nil || r.JSON200.Agent.DisplayName != "Anna de Vries' agent" || r.JSON200.Agent.CustomName != nil {
		t.Fatalf("restore: %d %s", r.StatusCode(), r.Body)
	}
	// And Ziggy is free again.
	if r := set(bob, "Ziggy"); r.JSON200 == nil {
		t.Fatalf("bob takes the freed name: %d %s", r.StatusCode(), r.Body)
	}
}

func hasAgentNamed(profiles []client.AgentProfile, name string) bool {
	for _, p := range profiles {
		if p.Agent.DisplayName == name && p.OnBehalfOf != nil {
			return true
		}
	}
	return false
}
