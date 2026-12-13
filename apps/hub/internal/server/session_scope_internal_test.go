package server

import (
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
)

// deniedToSessions are the operations that no session token may call: not public, not owner-only, and without an
// `x-session-scope`. A new operation must be classified (the marker) or listed here: TestEveryOperationDeclaresSessionScopeOrIsDenied.
var deniedToSessions = []string{
	"revoke_current_token", "stream_events",
	"list_thread_sessions", "start_thread_session", "hold_thread_session", "release_thread_session", "report_thread_session_usage", "report_thread_session_acted_before_saying",
	"get_thread_activity", "list_runners", "report_runner_status", "create_session_token", "revoke_session_token",
	"get_push_config", "list_runner_repo_placements", "report_runner_repo_placements",
	"list_command_invocations", "start_command_invocation", "finish_command_invocation",
	"list_runner_view_requests", "answer_runner_view_request",
}

// The classification is the spec's: an operation that is neither public, owner-only, classified nor on the denied list
// fails here, so that a new operation is a conscious choice (like `x-person-only`).
func TestEveryOperationDeclaresSessionScopeOrIsDenied(t *testing.T) {
	t.Parallel()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var thread []string
	paths, _ := doc["paths"].(map[string]any)
	for _, item := range paths {
		ops, _ := item.(map[string]any)
		for _, raw := range ops {
			op, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			id, _ := op["operationId"].(string)
			if id == "" {
				continue
			}
			seen[id] = true
			public := false
			if sec, declared := op["security"].([]any); declared && len(sec) == 0 {
				public = true
			}
			personOnly, _ := op["x-person-only"].(bool)
			scope, marked := op["x-session-scope"].(string)
			denied := slices.Contains(deniedToSessions, id)
			switch {
			case public || personOnly:
				if marked || denied {
					t.Errorf("%s is public or owner-only: session tokens never reach it, drop its marker or its entry in the denied list", id)
				}
			case marked && denied:
				t.Errorf("%s has an x-session-scope and is in the denied list", id)
			case marked:
				if !slices.Contains([]string{"brief", "thread", "agent"}, scope) {
					t.Errorf("%s: x-session-scope %q must be brief, thread or agent", id, scope)
				}
				if scope != "agent" {
					thread = append(thread, id)
				}
			case !denied:
				t.Errorf("%s declares no x-session-scope and isn't in deniedToSessions: classify it (ADR-0034 decision 4)", id)
			}
		}
	}
	for _, id := range deniedToSessions {
		if !seen[id] {
			t.Errorf("deniedToSessions names %s, which is no operation", id)
		}
	}
	// Every operation a brief or thread token may call also says which thread it touches (or that none): see sessionTargets.
	for _, id := range thread {
		if !hasSessionTarget(id) {
			t.Errorf("%s may be called by brief or thread tokens but has no entry in sessionTargets: say which thread it touches", id)
		}
	}
}
