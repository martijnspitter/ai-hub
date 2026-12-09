package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const (
	diagramFence = "```mermaid\ngraph LR; A-->B\n```"
	codeFence    = "```go\nfunc main() {}\n```"
)

// The context of an ask (#609): an agent asking a person must hand over what they need to decide; people, wake asks and
// scope asks need not.
func TestAnAgentsAskForAPersonMustCarryItsContext(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)

	postgresAndSQLite := &[]string{"Postgres", "SQLite"}
	complete := func() client.CreateAskRequest {
		return client.CreateAskRequest{
			Kind: client.CreateAskKindChoice, Question: "Which store?", For: []string{"bob"}, Options: postgresAndSQLite,
			Context:        ptr("Situation.\n\n" + diagramFence + "\n\n" + codeFence),
			Analyses:       &[]client.AskOptionAnalysis{{Option: "Postgres", Analysis: "Already there."}, {Option: "sqlite", Analysis: "A second store."}},
			Recommendation: ptr("Postgres."),
		}
	}
	create := func(c *client.ClientWithResponses, req client.CreateAskRequest) *client.CreateAskResponse {
		t.Helper()
		r, err := c.CreateAskWithResponse(t.Context(), &client.CreateAskParams{IdempotencyKey: key()}, req)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// With everything it is created, and the ask shows all of it.
	ok := create(annasAgent, complete())
	if ok.JSON201 == nil {
		t.Fatalf("a complete ask: %d %s", ok.StatusCode(), ok.Body)
	}
	a := ok.JSON201
	if a.Context == nil || !strings.Contains(*a.Context, "mermaid") || a.Analyses == nil || len(*a.Analyses) != 2 ||
		(*a.Analyses)[1].Option != "SQLite" || a.Recommendation == nil || *a.Recommendation != "Postgres." || a.NoCodeReason != nil {
		t.Fatalf("the ask: %+v", a)
	}
	if got, _ := bob.GetAskWithResponse(t.Context(), a.Id, &client.GetAskParams{}); got.JSON200 == nil || got.JSON200.Context == nil ||
		len(*got.JSON200.Analyses) != 2 || *got.JSON200.Recommendation != "Postgres." {
		t.Fatalf("the person asked reads it: %s", got.Body)
	}

	// Without something, the hint names exactly what is missing.
	for _, tc := range []struct {
		name string
		edit func(*client.CreateAskRequest)
		want string
	}{
		{"context", func(r *client.CreateAskRequest) { r.Context = nil }, "the context"},
		{"an analysis", func(r *client.CreateAskRequest) {
			r.Analyses = &[]client.AskOptionAnalysis{{Option: "Postgres", Analysis: "x"}}
		}, `option "SQLite"`},
		{"the recommendation", func(r *client.CreateAskRequest) { r.Recommendation = nil }, "your recommendation"},
		{"a diagram", func(r *client.CreateAskRequest) { r.Context = ptr(codeFence) }, "a diagram"},
		{"a code block", func(r *client.CreateAskRequest) { r.Context = ptr(diagramFence) }, "a code block"},
	} {
		req := complete()
		tc.edit(&req)
		r := create(annasAgent, req)
		if r.JSON201 != nil || r.StatusCode() != http.StatusUnprocessableEntity || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "ask_context_incomplete" ||
			!hintHas(r, tc.want) {
			t.Errorf("without %s: %d %s", tc.name, r.StatusCode(), r.Body)
		}
	}

	// no_code_reason waives the diagram and the code, and nothing else.
	naming := complete()
	naming.Context, naming.NoCodeReason = ptr("A naming decision."), ptr("Copy for the UI.")
	if r := create(annasAgent, naming); r.JSON201 == nil || r.JSON201.NoCodeReason == nil || *r.JSON201.NoCodeReason != "Copy for the UI." {
		t.Fatalf("a naming ask: %d %s", r.StatusCode(), r.Body)
	}
	naming.Recommendation = nil
	if r := create(annasAgent, naming); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("a naming ask without a recommendation: %d %s", r.StatusCode(), r.Body)
	}

	// An approve ask needs the analysis of approving.
	approve := client.CreateAskRequest{
		Kind: client.CreateAskKindApprove, Question: "Merge #12?", For: []string{"bob"},
		Context: ptr(diagramFence + "\n\n" + codeFence), Recommendation: ptr("Approve."),
	}
	if r := create(annasAgent, approve); problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "ask_context_incomplete" ||
		!hintHas(r, `option "approve"`) {
		t.Fatalf("an approve ask without an analysis: %d %s", r.StatusCode(), r.Body)
	}
	approve.Analyses = &[]client.AskOptionAnalysis{{Option: "approve", Analysis: "Merges it."}}
	if r := create(annasAgent, approve); r.JSON201 == nil {
		t.Fatalf("a complete approve ask: %d %s", r.StatusCode(), r.Body)
	}

	// A person's ask needs none of it.
	if r := create(bob, client.CreateAskRequest{Kind: client.CreateAskKindChoice, Question: "Lunch?", For: []string{"anna"}, Options: &[]string{"Pizza", "Sushi"}}); r.JSON201 == nil ||
		r.JSON201.Context != nil || r.JSON201.Analyses == nil || len(*r.JSON201.Analyses) != 0 {
		t.Fatalf("a person's ask: %d %s", r.StatusCode(), r.Body)
	}
	// An analysis of an option the ask doesn't have is refused, from anyone.
	bad := client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "Lunch?", For: []string{"anna"}, Options: &[]string{"Pizza", "Sushi"},
		Analyses: &[]client.AskOptionAnalysis{{Option: "Burger", Analysis: "x"}},
	}
	if r := create(bob, bad); problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "unknown_analysis_option" {
		t.Fatalf("an unknown option: %d %s", r.StatusCode(), r.Body)
	}
	// The secret guard reads the context too (ADR-0012).
	leaky := complete()
	leaky.Recommendation = ptr("Use the key " + "AKIA" + "Q3MZ7TBLKX4NR2WH" + " for it.")
	if r := create(annasAgent, leaky); problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "secret_detected" {
		t.Fatalf("a secret in the recommendation: %d %s", r.StatusCode(), r.Body)
	}

	// A wake ask, which the hub creates, carries no context and is created all the same.
	fromBob := dmItem(t, bob, "anna/agent", annasAgent, "Can you look at the flaky test?")
	wake := requestWake(t, annasAgent, fromBob.Id, client.WakeModeWork)
	if wake.Ask == nil || wake.Ask.Context != nil {
		t.Fatalf("the wake ask: %+v", wake)
	}
}

// hintHas reports whether the problem's hint contains want.
func hintHas(r *client.CreateAskResponse, want string) bool {
	return r.ApplicationproblemJSONDefault != nil && r.ApplicationproblemJSONDefault.Hint != nil &&
		strings.Contains(*r.ApplicationproblemJSONDefault.Hint, want)
}
