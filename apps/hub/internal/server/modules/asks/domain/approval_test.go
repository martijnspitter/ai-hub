package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

func facts(kind string, options ...string) ApprovalFacts {
	return ApprovalFacts{
		AskID: askID, Kind: kind, State: StateOpen, Options: options,
		AskedBy:  cards.ApprovalV1Actor{ID: annaAgent, Handle: "anna/agent", DisplayName: "Anna's agent"},
		AskedFor: []cards.ApprovalV1Actor{{ID: anna, Handle: "anna", DisplayName: "Anna"}},
	}
}

func decode(t *testing.T, c cards.Card) cards.ApprovalV1 {
	t.Helper()
	var a cards.ApprovalV1
	if err := json.Unmarshal(c.Data, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// Approve, wake and choice asks with up to 4 options get an approval card (#90); text asks, longer choices and
// cancelled asks don't.
func TestWhichAsksHaveAnApprovalCard(t *testing.T) {
	for _, f := range []ApprovalFacts{
		facts(KindApprove, AnswerApprove, AnswerDeny),
		facts(KindWake, AnswerApprove, AnswerApproveTalk, AnswerDeny),
		facts(KindChoice, "a", "b", "c", "d"),
	} {
		if c, ok, err := ApprovalCard(f); err != nil || !ok || c.Key() != "approval@1" {
			t.Errorf("%s: %v %v", f.Kind, ok, err)
		}
	}
	cancelled := facts(KindApprove, AnswerApprove, AnswerDeny)
	cancelled.State = StateCancelled
	for _, f := range []ApprovalFacts{facts(KindText), facts(KindChoice, "a", "b", "c", "d", "e"), cancelled} {
		if _, ok, err := ApprovalCard(f); err != nil || ok {
			t.Errorf("%s %v: want no card, got %v %v", f.Kind, f.Options, ok, err)
		}
	}
}

// An irreversible ask's card asks to confirm every answer but deny; an answered card says who answered and when.
func TestApprovalCardConfirmsAndAnswers(t *testing.T) {
	f := facts(KindApprove, AnswerApprove, AnswerDeny)
	f.Irreversible, f.Consequence = true, "Deploys it."
	c, _, err := ApprovalCard(f)
	if err != nil {
		t.Fatal(err)
	}
	a := decode(t, c)
	if !a.Options[0].Confirm || a.Options[1].Confirm || a.Consequence != "Deploys it." || a.State != "open" || a.AnsweredBy != nil {
		t.Fatalf("open: %+v", a)
	}
	at := time.Date(2026, 12, 1, 11, 0, 0, 0, time.FixedZone("CET", 3600))
	f.State, f.Answer, f.AnsweredAt, f.AnsweredBy = StateAnswered, AnswerDeny, &at, &f.AskedFor[0]
	c, _, err = ApprovalCard(f)
	if err != nil {
		t.Fatal(err)
	}
	a = decode(t, c)
	if a.State != "answered" || a.Answer != AnswerDeny || a.AnsweredBy.ID != anna || !a.AnsweredAt.Equal(at) || a.AnsweredAt.Location() != time.UTC {
		t.Fatalf("answered: %+v", a)
	}
}
