package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Given an agent in a turn in a thread, when its owner replies there, then the CLI says the agent reads the message
// next (#367), and --json lists it; a reply to an idle agent says nothing of the kind.
func TestReplyToAnAgentInATurnSaysItReadsTheMessageNext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	setenv(t, "HUB_TRIGGER", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("create: %s", errOut)
	}
	code, out, errOut := run(t, "post", "dev", "@anna/agent review #12")
	if code != ExitOK {
		t.Fatalf("post: %s", errOut)
	}
	thread := threadID.FindString(out)

	// The agent is not in a turn yet: its wake waits for a runner, and nothing is queued behind a turn.
	if code, out, errOut := run(t, "reply", thread, "@anna/agent and the docs"); code != ExitOK || strings.Contains(out, "reads your message next") {
		t.Fatalf("reply to an idle agent: %d %q %q", code, out, errOut)
	}

	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	agent := agentClient(t)
	s, err := agent.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: newKey("")},
		client.StartThreadSessionRequest{ThreadId: thread, Harness: "pi", ResumeId: "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", Mode: &[]client.WakeMode{client.WakeModeTalk}[0], Holder: "daemon-1"})
	if err != nil || s.JSON201 == nil {
		t.Fatalf("start_thread_session: %v %s", err, s.Body)
	}
	h := client.HoldThreadSessionStateWorking
	if r, err := agent.HoldThreadSessionWithResponse(ctx, s.JSON201.Id, &client.HoldThreadSessionParams{IdempotencyKey: newKey("")},
		client.HoldThreadSessionRequest{Holder: "daemon-1", State: h}); err != nil || r.JSON200 == nil {
		t.Fatalf("hold_thread_session: %v %s", err, r.Body)
	}
	setenv(t, "HUB_TOKEN", "")

	code, out, errOut = run(t, "reply", thread, "@anna/agent one more thing")
	if code != ExitOK || !strings.Contains(out, "Anna's agent is in a turn in this thread (") || !strings.Contains(out, "); it reads your message next.") {
		t.Fatalf("reply during a turn: %d %q %q", code, out, errOut)
	}
	code, out, errOut = run(t, "reply", thread, "@anna/agent last thing", "--json")
	if code != ExitOK {
		t.Fatalf("reply --json: %d %q", code, errOut)
	}
	var got struct {
		ID     string `json:"id"`
		Agents []struct {
			Agent string    `json:"agent"`
			State string    `json:"state"`
			Since time.Time `json:"since"`
		} `json:"agents"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.ID == "" || len(got.Agents) != 1 ||
		got.Agents[0].Agent != "anna/agent" || got.Agents[0].State != "queued_behind_turn" || got.Agents[0].Since.IsZero() {
		t.Fatalf("reply --json: %v %q", err, out)
	}
}

func TestTurnLength(t *testing.T) {
	t.Parallel()
	for d, want := range map[time.Duration]string{10 * time.Second: "under a minute", 24 * time.Minute: "24 min", 65 * time.Minute: "1 h 5 min"} {
		if got := turnLength(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}
