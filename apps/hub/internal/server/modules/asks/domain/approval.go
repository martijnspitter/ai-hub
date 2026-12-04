package domain

import (
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// Approval cards (#90, ADR-0026): approve asks, wake asks and choice asks with a few options show as an approval@1
// card on their question message. The hub attaches it when the ask is created and updates it in place when the
// ask is answered or expires; its buttons call answer_ask, where the hub decides who may answer.

// HasApprovalCard reports whether an ask of kind with options shows as an approval card.
func HasApprovalCard(kind string, options []string) bool {
	switch kind {
	case KindApprove, KindWake:
		return true
	case KindChoice:
		return len(options) <= cards.ApprovalMaxOptions
	}
	return false
}

// ApprovalFacts are what an ask's approval card shows: the ask, and the people it names.
type ApprovalFacts struct {
	AskID        string
	Kind         string
	State        string
	Consequence  string
	Irreversible bool
	Options      []string
	AskedBy      cards.ApprovalV1Actor
	AskedFor     []cards.ApprovalV1Actor
	ExpiresAt    *time.Time
	Answer       string
	AnsweredBy   *cards.ApprovalV1Actor
	AnsweredAt   *time.Time
}

// ApprovalCard is the ask's approval card as it stands; ok is false for asks without one (HasApprovalCard) and
// for cancelled asks (their question, and the card with it, is deleted).
func ApprovalCard(f ApprovalFacts) (card cards.Card, ok bool, err error) {
	if !HasApprovalCard(f.Kind, f.Options) || f.State == StateCancelled {
		return cards.Card{}, false, nil
	}
	options := make([]cards.ApprovalV1Option, len(f.Options))
	for i, o := range f.Options {
		options[i] = cards.ApprovalV1Option{Answer: o, Confirm: f.Irreversible && o != AnswerDeny}
	}
	data := cards.ApprovalV1{
		AskID: f.AskID, Kind: f.Kind, State: f.State, Consequence: f.Consequence, AskedBy: f.AskedBy, AskedFor: f.AskedFor,
		Options: options, ExpiresAt: utc(f.ExpiresAt),
	}
	if f.State == StateAnswered {
		data.Answer, data.AnsweredBy, data.AnsweredAt = f.Answer, f.AnsweredBy, utc(f.AnsweredAt)
	}
	card, err = data.Card()
	return card, err == nil, err
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
