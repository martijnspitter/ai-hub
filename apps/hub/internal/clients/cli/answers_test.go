package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// #341: `hub read` shows an answer as one line that names its question (golden), for answers by `hub ask answer`
// and by reply, and whatever the question holds is printed through termsafe.
func TestReadShowsWhichQuestionAnAnswerAnswers(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	bob := person(t, "bob@acme.test", "Bob")
	create := func(key string, req client.CreateAskRequest) client.Ask {
		t.Helper()
		r, err := bob.CreateAskWithResponse(context.Background(), &client.CreateAskParams{IdempotencyKey: key}, req)
		if err != nil || r.JSON201 == nil {
			t.Fatalf("create ask: %v %s", err, r.Body)
		}
		return *r.JSON201
	}
	choice := create("c1", client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: "Which database for the cache?",
		For: []string{"anna"}, Options: &[]string{"B · Postgres", "A · SQLite"},
	})
	if code, _, errOut := runAtTerminal(t, "yes\n", "ask", "answer", choice.Id, "b · postgres"); code != ExitOK {
		t.Fatalf("ask answer: %s", errOut)
	}
	code, out, _ := run(t, "read", choice.ThreadId)
	want := "  ↳ answer to \"Which database for the cache?\" (" + choice.Id + "): B · Postgres\n"
	if code != ExitOK || !strings.Contains(out, want) || strings.Contains(out, "> Which database") {
		t.Fatalf("hub read shows the answer as one line naming its question:\n%s", out)
	}

	text := create("c2", client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "When do we ship?\x1b[31m", For: []string{"anna"}})
	if code, _, errOut := run(t, "reply", text.ThreadId, "Thursday."); code != ExitOK {
		t.Fatalf("reply: %s", errOut)
	}
	_, out, _ = run(t, "read", text.ThreadId)
	want = "  ↳ answer to \"When do we ship?<U+001B>[31m\" (" + text.Id + "): Thursday.\n"
	if !strings.Contains(out, want) {
		t.Fatalf("an answer by reply, question printed through termsafe:\n%s\nwant %q", out, want)
	}
}

// A deleted question leaves the answer, shown without the question (#341).
func TestAnswerLineOfADeletedQuestion(t *testing.T) {
	t.Parallel()
	got := answerLine(client.MessageAnswers{AskId: "ask_1", AnswerLabel: "B · Postgres"})
	if want := "↳ answer to (deleted) (ask_1): B · Postgres"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}
