package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// #271: `hub reply` in the thread of an open text ask for you answers it, unless --no-answer; an agent token never does.
func TestReplyAnswersATextAskForYou(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	ask := func(key, question string) client.Ask {
		t.Helper()
		r, err := bob.CreateAskWithResponse(context.Background(), &client.CreateAskParams{IdempotencyKey: key},
			client.CreateAskRequest{Kind: client.CreateAskKindText, Question: question, For: []string{"anna"}})
		if err != nil || r.JSON201 == nil {
			t.Fatalf("create ask: %v %s", err, r.Body)
		}
		return *r.JSON201
	}
	state := func(id string) client.Ask {
		t.Helper()
		code, out, errOut := run(t, "ask", "show", id, "--json")
		if code != ExitOK {
			t.Fatalf("ask show: %s", errOut)
		}
		var a client.Ask
		if err := json.Unmarshal([]byte(out), &a); err != nil {
			t.Fatal(err)
		}
		return a
	}

	first := ask("a1", "Lunch at noon?")
	// An agent token never answers: the same reply leaves the ask open.
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	if code, _, errOut := run(t, "reply", first.ThreadId, "On it."); code != ExitOK {
		t.Fatalf("agent reply: %s", errOut)
	}
	setenv(t, "HUB_TOKEN", "")
	if got := state(first.Id); got.State != client.AskStateOpen {
		t.Fatalf("an agent's reply answered the ask: %+v", got)
	}

	// --no-answer replies without answering.
	if code, out, errOut := run(t, "reply", first.ThreadId, "Not an answer.", "--no-answer"); code != ExitOK || strings.Contains(out, "Answered") {
		t.Fatalf("--no-answer: %d %s %s", code, out, errOut)
	}
	if got := state(first.Id); got.State != client.AskStateOpen {
		t.Fatalf("--no-answer answered the ask: %+v", got)
	}

	// Without it, the reply is the answer.
	code, out, errOut := run(t, "reply", first.ThreadId, "Noon works.")
	if code != ExitOK || !strings.Contains(out, "Answered Bob's question "+first.Id) {
		t.Fatalf("reply: %d %s %s", code, out, errOut)
	}
	if got := state(first.Id); got.State != client.AskStateAnswered || got.Answer == nil || *got.Answer != "Noon works." {
		t.Fatalf("the ask after the reply: %+v", got)
	}
	// Nothing left to answer: the next reply is a plain one.
	if code, out, _ := run(t, "reply", first.ThreadId, "Thanks!"); code != ExitOK || strings.Contains(out, "Answered") {
		t.Fatalf("a reply with no open ask: %d %s", code, out)
	}
}
