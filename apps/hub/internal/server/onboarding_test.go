package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func onboarding(t *testing.T, c *client.ClientWithResponses) client.Onboarding {
	t.Helper()
	r, err := c.GetOnboardingWithResponse(context.Background())
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_onboarding: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return *r.JSON200
}

// doneItems are the keys of the items that are done, in order.
func doneItems(o client.Onboarding) []string {
	var out []string
	for _, it := range o.Items {
		if it.Done {
			out = append(out, it.Key)
		}
	}
	return out
}

func itemKeys(o client.Onboarding) []string {
	out := make([]string, len(o.Items))
	for i, it := range o.Items {
		out[i] = it.Key
	}
	return out
}

func item(t *testing.T, o client.Onboarding, key string) client.OnboardingItem {
	t.Helper()
	for _, it := range o.Items {
		if it.Key == key {
			return it
		}
	}
	t.Fatalf("no item %q in %v", key, itemKeys(o))
	return client.OnboardingItem{}
}

// cliSignIn signs in the way `hub login` does: a person token named "hub CLI on <host>".
func cliSignIn(t *testing.T, base, email string) {
	t.Helper()
	r, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(context.Background(),
		client.DevTokenRequest{Email: openapi_types.Email(email), TokenName: ptr("hub CLI on anna-mbp")})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("cli sign in: %v %s", err, r.Body)
	}
}

func TestTheChecklistTicksItselfFromWhatHappens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	const hubURL = "https://hub.acme.test"
	base, _ := startServerWith(t, true, databaseURL, func(c *config.Config) { c.HTTP.PublicURL = hubURL })
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)

	// Day one: only signing in is done. The commands come from the hub (dev build: no install command).
	o := onboarding(t, anna)
	if got := doneItems(o); !slices.Equal(got, []string{"signed_in"}) || !o.Visible || o.Done || o.Dismissed {
		t.Fatalf("day one: %+v", o)
	}
	if want := []string{"signed_in", "hub_login", "runner", "first_message", "first_answer", "profile", "channel", "invite"}; !slices.Equal(itemKeys(o), want) {
		t.Fatalf("an admin's items: %v, want %v", itemKeys(o), want)
	}
	if o.HubUrl != hubURL || o.ClientVersion == "" {
		t.Fatalf("hub url %q (want %q), version %q", o.HubUrl, hubURL, o.ClientVersion)
	}
	if cmds := item(t, o, "hub_login").Commands; len(cmds) != 1 || cmds[0].Key != "login" || cmds[0].Command != "hub login --server "+hubURL {
		t.Fatalf("hub_login commands: %+v", cmds)
	}
	if cmds := item(t, o, "runner").Commands; len(cmds) != 2 || cmds[0].Command != "hub daemon login --server "+hubURL {
		t.Fatalf("runner commands: %+v", cmds)
	}
	if it := item(t, o, "signed_in"); it.DoneAt == nil || !it.Required {
		t.Fatalf("signed_in: %+v", it)
	}
	// Bob joins as a member: no admin item, and his own progress.
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	if got := itemKeys(onboarding(t, bob)); slices.Contains(got, "invite") {
		t.Fatalf("a member sees the admin item: %v", got)
	}
	// Bob joining ticked Anna's "invite your team".
	if o := onboarding(t, anna); !item(t, o, "invite").Done {
		t.Fatalf("a second person joined, invite is still open: %+v", item(t, o, "invite"))
	}

	// Each item ticks from its own event.
	cliSignIn(t, base, "anna@acme.test") // hub login: a CLI token (a credential, not an event)
	if got := doneItems(onboarding(t, anna)); !slices.Contains(got, "hub_login") {
		t.Fatalf("hub login didn't tick: %v", got)
	}
	registerRunner(t, anna, "laptop")
	if got := doneItems(onboarding(t, anna)); !slices.Contains(got, "runner") || slices.Contains(got, "first_message") {
		t.Fatalf("a runner: %v", got)
	}
	// A message to Bob, or in a channel, isn't a message to her agent.
	createChannel(t, anna, "dev")
	if r, _ := anna.SetAgentProfileWithResponse(ctx, &client.SetAgentProfileParams{IdempotencyKey: key()}, client.SetAgentProfileRequest{Description: ptr("Backend")}); r.JSON200 == nil {
		t.Fatalf("set_agent_profile: %s", r.Body)
	}
	got := doneItems(onboarding(t, anna))
	for _, k := range []string{"channel", "profile"} {
		if !slices.Contains(got, k) {
			t.Fatalf("%s didn't tick: %v", k, got)
		}
	}
	for _, k := range []string{"first_message", "first_answer"} {
		if slices.Contains(got, k) {
			t.Fatalf("%s ticked too early: %v", k, got)
		}
	}
	dmItem(t, anna, "bob", bob, "Lunch?")
	if got := doneItems(onboarding(t, anna)); slices.Contains(got, "first_message") {
		t.Fatalf("a message to Bob ticked first_message: %v", got)
	}

	hello := dmItem(t, anna, "anna/agent", annasAgent, "Hello agent, what does this repo do?")
	if got := doneItems(onboarding(t, anna)); !slices.Contains(got, "first_message") || slices.Contains(got, "first_answer") {
		t.Fatalf("the first message: %v", got)
	}
	if o := onboarding(t, anna); !o.Visible || o.Done {
		t.Fatalf("one required item is still open: %+v", o)
	}
	reply(t, annasAgent, hello.ThreadId, "It's the billing service.")

	// Items 1-5 done: the checklist is gone (done), though its items stay readable, and nothing was dismissed.
	o = onboarding(t, anna)
	if !o.Done || o.Visible || o.Dismissed || len(o.Items) != 8 {
		t.Fatalf("all required items done: %+v", o)
	}
}

func TestDismissingHidesTheChecklistForGood(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	dismiss := func(c *client.ClientWithResponses, k string) *client.DismissOnboardingResponse {
		r, err := c.DismissOnboardingWithResponse(ctx, &client.DismissOnboardingParams{IdempotencyKey: k})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := dismiss(bob, "dismiss-once")
	if r.JSON200 == nil || !r.JSON200.Dismissed || r.JSON200.Visible || r.JSON200.Done || len(r.JSON200.Items) == 0 {
		t.Fatalf("dismiss: %d %s", r.StatusCode(), r.Body)
	}
	// Twice records nothing and says the same; the same key replays.
	if r := dismiss(bob, key()); r.JSON200 == nil || !r.JSON200.Dismissed {
		t.Fatalf("dismiss again: %d %s", r.StatusCode(), r.Body)
	}
	if r := dismiss(bob, "dismiss-once"); r.JSON200 == nil || !r.JSON200.Dismissed {
		t.Fatalf("replay: %d %s", r.StatusCode(), r.Body)
	}
	// Dismissal is Bob's alone.
	if o := onboarding(t, anna); o.Dismissed || !o.Visible {
		t.Fatalf("Anna's checklist after Bob dismissed his: %+v", o)
	}
	if o := onboarding(t, bob); !o.Dismissed || o.Visible {
		t.Fatalf("Bob's: %+v", o)
	}
}

func TestOnlyYourOwnChecklistAndAgentsHaveNone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)

	// Agents have no onboarding (ADR-0027): an agent token isn't an owner, so it can neither read nor dismiss.
	for name, c := range map[string]*client.ClientWithResponses{"anna's agent": annasAgent, "bob's agent": bobsAgent} {
		g, _ := c.GetOnboardingWithResponse(ctx)
		if g.StatusCode() != http.StatusForbidden || g.ApplicationproblemJSONDefault.Code != "person_only" {
			t.Fatalf("%s get_onboarding: %d %s", name, g.StatusCode(), g.Body)
		}
		d, _ := c.DismissOnboardingWithResponse(ctx, &client.DismissOnboardingParams{IdempotencyKey: key()})
		if d.StatusCode() != http.StatusForbidden || d.ApplicationproblemJSONDefault.Code != "person_only" {
			t.Fatalf("%s dismiss_onboarding: %d %s", name, d.StatusCode(), d.Body)
		}
	}
	// Signed out: nothing.
	if r, _ := api(t, base, client.Credentials{}).GetOnboardingWithResponse(ctx); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("anonymous get_onboarding: %d", r.StatusCode())
	}

	// There is no way to name someone else's: Bob's checklist moves with Bob's events only, never Anna's.
	if r, _ := anna.DismissOnboardingWithResponse(ctx, &client.DismissOnboardingParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("anna dismisses: %s", r.Body)
	}
	registerRunner(t, anna, "laptop")
	dmItem(t, anna, "anna/agent", annasAgent, "Hello agent")
	if o := onboarding(t, bob); o.Dismissed || !o.Visible || !slices.Equal(doneItems(o), []string{"signed_in"}) {
		t.Fatalf("Bob's checklist moved with Anna's events: %+v", o)
	}

	// Her dismissal is an event only her unit may see: it never reaches Bob's event stream.
	events := follow(t, bob, 0)
	if r, _ := bob.DismissOnboardingWithResponse(ctx, &client.DismissOnboardingParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("bob dismisses: %s", r.Body)
	}
	bobs, annas := 0, 0
	for e := next(t, events); ; e = next(t, events) {
		if e.Type == "onboarding.dismissed" {
			if e.Payload["user_id"] == nil {
				t.Fatalf("payload: %+v", e)
			}
			if e.Actor.Handle == "bob" {
				bobs++
			} else {
				annas++
			}
		}
		if bobs == 1 {
			break
		}
	}
	if annas != 0 {
		t.Fatalf("Bob's stream carried Anna's dismissal")
	}
}

func TestAnExistingHubGetsItsChecklistsFromTheLog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, stop := startServerOn(t, true, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	hello := dmItem(t, anna, "anna/agent", annasAgent, "Hello agent")
	reply(t, annasAgent, hello.ThreadId, "Hi!")
	stop()

	// A hub from before the read model existed: people and events, no rows. The next start replays the log.
	pool := openPool(t, databaseURL)
	if _, err := pool.Exec(ctx, `DELETE FROM onboarding_progress`); err != nil {
		t.Fatal(err)
	}
	base, _ = startServerOn(t, true, databaseURL)
	anna, _ = signIn(t, base, "anna@acme.test", "Anna", false)
	if got := doneItems(onboarding(t, anna)); !slices.Equal(got, []string{"signed_in", "first_message", "first_answer"}) {
		t.Fatalf("after the backfill: %v", got)
	}
}
