package cli

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestScopeAskNeedsOneThingAndAReason(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"nothing named": {"scope", "ask", "--reason", "why"},
		"two things":    {"scope", "ask", "--read-thread", "msg_1", "--post-channel", "ops", "--reason", "why"},
		"no reason":     {"scope", "ask", "--read-thread", "msg_1"},
		"blank reason":  {"scope", "ask", "--post-channel", "ops", "--reason", "  "},
	} {
		if code, _, errOut := run(t, args...); code != ExitUsage {
			t.Errorf("%s: exit %d (%s)", name, code, errOut)
		}
	}
}

// Without a session token there is nothing to widen: the hub says so, and a person has no requests to list.
func TestScopeCommandsAgainstAHub(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agent := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agent)
	if code, _, errOut := run(t, "scope", "ask", "--read-thread", "msg_1", "--reason", "why"); code != ExitForbidden || !strings.Contains(errOut, "session_token_only") && !strings.Contains(errOut, "session token") {
		t.Errorf("an agent token asking: exit %d %s", code, errOut)
	}
	if code, out, errOut := run(t, "scope", "status"); code != ExitOK || !strings.Contains(out, "No scope requests") {
		t.Errorf("status: %d %s %s", code, out, errOut)
	}
	if code, _, _ := run(t, "scope", "answer", "scp_1", "forever"); code != ExitUsage {
		t.Errorf("an answer the hub doesn't know: exit %d", code)
	}
}

func TestDescribeScope(t *testing.T) {
	t.Parallel()
	label := "ops"
	for _, tc := range []struct {
		r    client.ScopeRequest
		want string
	}{
		{client.ScopeRequest{Kind: client.ScopeKindReadThread, Target: "msg_1", Duration: client.ScopeDurationTurn}, "read thread msg_1, this turn"},
		{client.ScopeRequest{Kind: client.ScopeKindPostInChannel, Target: "spc_1", TargetLabel: &label, Duration: client.ScopeDurationThread24h}, "post in #ops, this thread for 24 hours"},
	} {
		if got := describeScope(tc.r); got != tc.want {
			t.Errorf("describeScope = %q, want %q", got, tc.want)
		}
	}
}
