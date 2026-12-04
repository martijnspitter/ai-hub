package server

import (
	"maps"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
)

// The auth middleware's operation lists are read from the spec, never kept by hand.
func TestOperationRulesComeFromTheSpec(t *testing.T) {
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	rules := operationRulesOf(doc)
	want := []string{
		"AnswerAsk", "CreateAgentToken", "DeactivateUser", "DismissOnboarding", "GetAgentPolicy", "GetOnboarding", "GoAheadHandoff", "ListTokens", "ListUserTokens", "ListWakeGrants",
		"ReactivateUser", "RebuildProjections", "RegisterRunner", "RevokeRunner", "RevokeToken", "RevokeUserToken", "RevokeUserTokens",
		"RevokeWakeGrant", "SetAgentPolicy", "SetAgentProfile", "SetSwarmSettings", "SetUserRole", "StopThreadSession",
	}
	if got := slices.Sorted(maps.Keys(rules.personOnly)); !slices.Equal(got, want) {
		t.Fatalf("person-only operations: %v, want %v", got, want)
	}
	for _, op := range []string{"GetServerInfo", "CreateDevToken", "PollDeviceLogin", "CreateRunnerToken"} {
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
