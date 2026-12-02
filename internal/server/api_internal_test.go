package server

import (
	"maps"
	"slices"
	"testing"

	apispec "github.com/martijnspitter/ai-hub/api"
)

// The auth middleware's operation lists are read from the spec, never kept by hand.
func TestOperationRulesComeFromTheSpec(t *testing.T) {
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	rules := operationRulesOf(doc)
	if got, want := slices.Sorted(maps.Keys(rules.personOnly)), []string{"CreateAgentToken", "ListTokens", "RebuildProjections", "RevokeToken"}; !slices.Equal(got, want) {
		t.Fatalf("person-only operations: %v, want %v", got, want)
	}
	for _, op := range []string{"GetServerInfo", "CreateDevToken", "PollDeviceLogin"} {
		if !rules.public[op] {
			t.Errorf("%s should be public", op)
		}
	}
	for op := range rules.personOnly {
		if rules.public[op] {
			t.Errorf("%s is both public and person-only", op)
		}
	}
}
