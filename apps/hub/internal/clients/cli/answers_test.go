package cli

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A deleted question leaves the answer, shown without the question (#341).
func TestAnswerLineOfADeletedQuestion(t *testing.T) {
	t.Parallel()
	got := answerLine(client.MessageAnswers{AskId: "ask_1", AnswerLabel: "B · Postgres"})
	if want := "↳ answer to (deleted) (ask_1): B · Postgres"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}
