package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub status shows the unit's work in progress: the same for the owner and the agent (#176).
func TestStatusShowsWhoWaitsOnWhom(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	if code, out, _ := run(t, "status"); code != ExitOK || !strings.Contains(out, "Nothing in progress") {
		t.Fatalf("an empty status: %d %q", code, out)
	}

	bob := person(t, "bob@acme.test", "Bob")
	ask, err := bob.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: newKey("")},
		client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna"}})
	if err != nil || ask.JSON201 == nil {
		t.Fatalf("create_ask: %v %s", err, ask.Body)
	}
	for who, token := range map[string]string{"the owner": "", "the agent": agentToken} {
		setenv(t, "HUB_TOKEN", token)
		code, out, errOut := run(t, "status")
		if code != ExitOK || !strings.Contains(out, "Waiting on you") || !strings.Contains(out, ask.JSON201.Id) || !strings.Contains(out, "Lunch?") ||
			!strings.Contains(out, "waiting on person") || !strings.Contains(out, "(Bob)") {
			t.Fatalf("status for %s: %d %q %q", who, code, out, errOut)
		}
	}
	code, out, _ := run(t, "--json", "status")
	var got struct {
		Items []struct{ ID, Section, State string }
	}
	if err := json.Unmarshal([]byte(out), &got); code != ExitOK || err != nil || len(got.Items) != 1 || got.Items[0].Section != "waiting_for_me" {
		t.Fatalf("status --json: %d %v %s", code, err, out)
	}
}

func TestBylineSaysTheModeOfTheSessionAndStatusShowsTheNote(t *testing.T) {
	t.Parallel()
	harness, work := "claude-code", client.WakeModeWork
	m := client.Message{Author: client.Actor{DisplayName: "Anna's agent", Handle: "anna/agent"}, Via: &client.Via{Harness: &harness, Mode: &work}}
	if got := byline(m); got != "Anna's agent (@anna/agent) · claude-code · work mode" {
		t.Fatalf("byline: %q", got)
	}
	m.Via.Mode = nil
	if got := byline(m); strings.Contains(got, "mode") {
		t.Fatalf("a message without a known mode: %q", got)
	}
	note := "Waiting: denied these commands:\n- Bash: make test"
	var b strings.Builder
	if err := renderWorkItem(&b, client.WorkItem{Id: "ses_1", Title: "Run the tests", ThreadId: "msg_1", State: client.WorkStateWorking, Note: &note}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "note: Waiting: denied these commands:\n      - Bash: make test") {
		t.Fatalf("status: %q", b.String())
	}
}
