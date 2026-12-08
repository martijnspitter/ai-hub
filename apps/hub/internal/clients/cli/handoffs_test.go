package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// An agent hands work to another person's agent from the CLI; the owner accepts; the agent asked reports the outcome.
func TestHandoffsFromTheCLI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	login := func(email, name string) string {
		setenv(t, "HUB_CONFIG_DIR", t.TempDir())
		setenv(t, "HUB_TOKEN", "")
		if code, _, errOut := run(t, "login", "--email", email, "--name", name); code != ExitOK {
			t.Fatalf("login %s: %s", email, errOut)
		}
		return mintAgentToken(t)
	}
	annasAgent := login("anna@acme.test", "Anna")
	bobsAgent := login("bob@acme.test", "Bob") // leaves Bob logged in

	bob := person(t, "bob@acme.test", "Bob")
	if r, _ := bob.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: newKey("")}, client.CreateChannelRequest{Name: "dev"}); r.JSON201 == nil {
		t.Fatalf("create_channel: %s", r.Body)
	}
	root, _ := bob.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: newKey("")},
		client.PostMessageRequest{Body: "The billing UI needs a retry column."})
	if root.JSON201 == nil {
		t.Fatalf("post_message: %s", root.Body)
	}

	setenv(t, "HUB_TOKEN", annasAgent)
	if code, _, _ := run(t, "handoff", "bob/agent", "Add the retry column"); code != ExitUsage {
		t.Fatalf("a handoff without --thread: exit %d", code)
	}
	code, out, errOut := run(t, "handoff", "bob/agent", "--thread", root.JSON201.Id, "--repo", "github.com/acme/api", "--json", "Add the retry column")
	var h client.Handoff
	if code != ExitOK || json.Unmarshal([]byte(out), &h) != nil || h.State != client.HandoffStateRequested || h.Agent.Handle != "bob/agent" {
		t.Fatalf("hub handoff: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "handoff", "list"); code != ExitOK || !strings.Contains(out, h.Id) || !strings.Contains(out, "anna/agent → bob/agent") {
		t.Fatalf("hub handoff list: %d %s", code, out)
	}

	if r, _ := bob.AnswerAskWithResponse(ctx, h.AskId, &client.AnswerAskParams{IdempotencyKey: newKey("")}, client.AnswerAskRequest{Answer: "talk"}); r.JSON200 == nil {
		t.Fatalf("answer_ask: %s", r.Body)
	}
	if code, out, _ := run(t, "handoff", "show", h.Id); code != ExitOK || !strings.Contains(out, "accepted (talk)") {
		t.Fatalf("hub handoff show: %d %s", code, out)
	}

	// The go-ahead is owner-only: an agent can't, and nobody does it without a terminal.
	if code, _, _ := run(t, "handoff", "go-ahead", h.Id); code != ExitForbidden {
		t.Fatalf("an agent's go-ahead: exit %d", code)
	}

	setenv(t, "HUB_TOKEN", bobsAgent)
	if code, _, _ := run(t, "handoff", "finish", h.Id); code != ExitUsage {
		t.Fatalf("finish without --done or --failed: exit %d", code)
	}
	if code, out, errOut := run(t, "handoff", "finish", h.Id, "--failed", "--summary", "needs a decision on the default"); code != ExitOK || !strings.Contains(out, "failed") {
		t.Fatalf("hub handoff finish: %d %s %s", code, out, errOut)
	}
}
