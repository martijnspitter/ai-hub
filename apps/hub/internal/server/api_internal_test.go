package server

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
)

// The auth middleware's operation lists are read from the spec, never kept by hand.
func TestOperationRulesComeFromTheSpec(t *testing.T) {
	t.Parallel()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	rules := operationRulesOf(doc)
	want := []string{
		"AddPushSubscription", "AddRepo", "AnswerAsk", "AnswerScopeRequest", "AskAgentAbout", "CreateAgentToken", "CreateConnection", "DeactivateUser", "DismissOnboarding", "GetAgentPolicy", "GetConnection", "GetOnboarding", "GetOnboardingProof", "GetOrgSettings", "GoAheadHandoff", "ListAuditLog", "ListConnections", "ListHubExtensions", "ListTokens", "ListUserTokens", "ListWakeGrants",
		"OfferExtension", "OpenSessionView", "ReactivateUser", "RebuildProjections", "RegisterExtension", "RegisterRunner", "RemovePushSubscription", "RemoveRepo", "RevokeConnection", "RevokeRunner", "RevokeToken", "RevokeUserToken", "RevokeUserTokens",
		"RevokeWakeGrant", "SetAgentPolicy", "SetAgentProfile", "SetChannelStar", "SetCommandEnabled", "SetDirectConversationStar", "SetMe", "SetOrg", "SetRunnerRepoPlacement", "SetRunnerSettings", "SetSwarmSettings", "SetUserRole", "StopThreadSession", "UnlinkExtension",
		"WithdrawExtension",
	}
	if got := slices.Sorted(maps.Keys(rules.personOnly)); !slices.Equal(got, want) {
		t.Fatalf("person-only operations: %v, want %v", got, want)
	}
	// The audit log (#294) is for admins' person tokens: no session token reaches it.
	if scope, ok := rules.sessionScope["ListAuditLog"]; ok {
		t.Fatalf("list_audit_log declares x-session-scope %v", scope)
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

// `x-runner-only` is enforced by the same middleware as `x-person-only`: only a runner's agent token passes, never a
// person's, an unscoped agent token without a runner, or a session token (ADR-0034 decision 2). No operation carries the
// marker yet (create_session_token comes with slice 2), so the middleware is tried with a synthetic one.
func TestRunnerOnlyMarkerRefusesEveryOtherToken(t *testing.T) {
	t.Parallel()
	rules := operationRules{runnerOnly: map[string]bool{"Daemon": true}}
	called := false
	handler := requireAuth(rules, nil)(func(context.Context, http.ResponseWriter, *http.Request, any) (any, error) {
		called = true
		return nil, nil
	}, "Daemon")
	cases := map[string]struct {
		actor auth.Actor
		ok    bool
	}{
		"runner token":          {auth.Actor{ID: "agt_1", Credential: auth.CredentialAgent, RunnerID: "rnr_1"}, true},
		"person token":          {auth.Actor{ID: "usr_1", Credential: auth.CredentialPerson}, false},
		"agent token no runner": {auth.Actor{ID: "agt_1", Credential: auth.CredentialAgent}, false},
		"session token":         {auth.Actor{ID: "agt_1", Credential: auth.CredentialAgent, RunnerID: "rnr_1", Session: &auth.Session{Scope: auth.ScopeAgent}}, false},
	}
	for name, c := range cases {
		called = false
		_, err := handler(auth.WithActor(context.Background(), c.actor), nil, nil, nil)
		if c.ok && (err != nil || !called) {
			t.Errorf("%s: %v", name, err)
		}
		if !c.ok && (!errors.Is(err, auth.ErrRunnerOnly) || called) {
			t.Errorf("%s: want runner_only, got %v", name, err)
		}
	}
}
