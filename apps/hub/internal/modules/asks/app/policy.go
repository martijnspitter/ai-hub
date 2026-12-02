package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/modules/asks/store"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/eventstore"
)

// typeMessageDeleted is the messaging module's event; the message_id of its payload is the contract read here.
const typeMessageDeleted = "message.deleted"

// Policy cancels an open ask when its question is deleted (#117), in the same transaction: nobody can answer a
// question that is gone, and for a wake ask the waiting runner reads cancelled as deny.
type Policy struct{}

var _ eventstore.Policy = Policy{}

// Name implements eventstore.Policy.
func (Policy) Name() string { return "asks" }

// React implements eventstore.Policy.
func (Policy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	if e.Type != typeMessageDeleted {
		return nil, nil
	}
	var m struct {
		MessageID string `json:"message_id"`
	}
	if err := e.Decode(&m); err != nil {
		return nil, err
	}
	// The deleting command locked the ask (TxAsks.Redactions), so an answer racing it has to wait.
	row, err := store.New(tx).AskOfQuestion(ctx, m.MessageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, ev := range domain.Cancel(toAsk(row)) {
		out = append(out, askEvent(row.ID, row.Scope, ev))
	}
	return out, nil
}

var _ messagingapp.ContentCopies = TxAsks{}

// CheckEdit implements messagingapp.ContentCopies: the question of an open ask can't be edited (#128), or the
// people asked would answer something else than what ask.created recorded. Once the ask is closed, its record of
// the question stays what was asked, and the message may change. It locks the ask first, like Redactions.
func (TxAsks) CheckEdit(ctx context.Context, tx pgx.Tx, messageID string) (refused, err error) {
	row, err := store.New(tx).LockAskOfQuestion(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return domain.CheckQuestionEdit(toAsk(row)), nil
}

// Redactions implements messagingapp.ContentCopies: an ask copies its question message's text (and a choice ask
// its options) into ask.created, so deleting the message blanks them there too. It locks the ask first, so an
// answer and the deletion queue up instead of deadlocking or answering a question that is gone.
func (TxAsks) Redactions(ctx context.Context, tx pgx.Tx, messageID string) ([]eventstore.Redaction, error) {
	row, err := store.New(tx).LockAskOfQuestion(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []eventstore.Redaction{{
		Type: domain.TypeAskCreated, Subject: "ask:" + row.ID, Match: map[string]string{"message_id": messageID},
		Fields: domain.QuestionFields,
	}}, nil
}
