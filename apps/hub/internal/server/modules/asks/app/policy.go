package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	identityevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/events"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	inboxevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/events"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Policy reacts to other modules' events in the same transaction:
//   - it cancels an open ask when its question is deleted (#117): nobody can answer a question that is gone, and
//     for a wake ask the waiting runner reads cancelled as deny;
//   - it cancels the open asks for the person who closed a thread anyway (#545): reason thread_closed, so the asker
//     sees it closed without an answer (the inbox policy dismisses their items);
//   - it ends every live scope grant of an agent whose runner is revoked (#277): a lost or compromised machine must not
//     leave a grant, not even a 24-hour one, that a later session of the agent could use;
//   - it decides whether an agent may wake up in talk mode as an item lands in the agent's inbox (#155), so the
//     owner's wake ask is there at once, even while the agent's runner is offline (ADR-0008).
type Policy struct {
	waker waker
}

// TxDeps are what the Policy reads and writes through the command's transaction. They have no state, so the
// Policy can be wired before the event store exists.
type TxDeps struct {
	Threads Threads
	Items   Items
	Actors  Actors
}

// NewPolicy creates the policy.
func NewPolicy(deps TxDeps) Policy {
	return Policy{waker: waker{threads: deps.Threads, items: deps.Items, actors: deps.Actors}}
}

var _ eventstore.Policy = Policy{}

// Name implements eventstore.Policy.
func (Policy) Name() string { return "asks" }

// React implements eventstore.Policy.
func (p Policy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	switch e.Type {
	case messagingevents.TypeMessageDeleted:
		return cancelDeleted(ctx, tx, e)
	case messagingevents.TypeThreadClosed:
		return p.cancelForClosedThread(ctx, tx, e)
	case inboxevents.TypeItemCreated:
		return p.decideWake(ctx, tx, e)
	case identityevents.TypeRunnerRevoked:
		return endGrantsOfRevokedRunner(ctx, tx, e)
	}
	return nil, nil
}

// decideWake decides the talk-mode wake-up for a new item in an agent's inbox (#155). The command that made the
// item doesn't wait for anyone: an ask_owner decision posts the wake ask, which the owner answers later.
func (p Policy) decideWake(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var it inboxevents.ItemCreated
	if err := e.Decode(&it); err != nil {
		return nil, err
	}
	// A scheduled message that wasn't posted (#309) has no message to wake the agent for: it only tells it.
	if !kernel.HasPrefix(it.RecipientID, "agt") || it.Kind == inboxevents.KindScheduledMessageFailed {
		return nil, nil
	}
	events, _, err := p.waker.decide(ctx, tx, it.RecipientID, it.ItemID, domain.ModeTalk, e.OccurredAt, true)
	return events, err
}

// cancelDeleted cancels the open ask whose question was deleted.
func cancelDeleted(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var m messagingevents.MessageDeleted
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

// cancelForClosedThread settles the open asks for the closer when they chose to close anyway (thread.closed with
// cancel_open_asks). The closing command locked those asks (OpenAsksFor), so an answer racing it has to wait. An ask
// that is for the closer alone is cancelled (the inbox policy dismisses its items). An ask that is also for someone
// else stays open, and so do the others' items: only the closer's own items for it are dismissed, so it leaves their
// inbox and nobody can withdraw a question meant for another person.
func (p Policy) cancelForClosedThread(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var c messagingevents.ThreadClosed
	if err := e.Decode(&c); err != nil {
		return nil, err
	}
	if !c.CancelOpenAsks || c.ClosedBy == "" {
		return nil, nil
	}
	closer := []string{c.ClosedBy}
	if !kernel.HasPrefix(c.ClosedBy, "agt") { // a person closes for their unit; an agent only for itself (ADR-0027)
		unit, err := p.waker.actors.Unit(ctx, tx, c.ClosedBy)
		if err != nil {
			return nil, err
		}
		closer = unit
	}
	rows, err := store.New(tx).OpenAsksForInThread(ctx, store.OpenAsksForInThreadParams{ThreadID: c.ThreadID, ActorID: c.ClosedBy})
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, row := range rows {
		ask := toAsk(row)
		if domain.ForOthersToo(ask, closer) {
			dismissed, err := inboxapp.DismissAskItems(ctx, tx, row.MessageID, closer)
			if err != nil {
				return nil, err
			}
			out = append(out, dismissed...)
			continue
		}
		for _, ev := range domain.CancelForClosedThread(ask, closer) {
			out = append(out, askEvent(row.ID, row.Scope, ev))
		}
	}
	return out, nil
}

var _ messagingapp.OpenAsksFor = TxAsks{}

// OpenAsksFor implements messagingapp.OpenAsksFor: the open asks for actorID in the thread, locked until the closing
// command commits (#545).
func (TxAsks) OpenAsksFor(ctx context.Context, tx pgx.Tx, threadID, actorID string) ([]messagingapp.OpenAsk, error) {
	rows, err := store.New(tx).OpenAsksForInThread(ctx, store.OpenAsksForInThreadParams{ThreadID: threadID, ActorID: actorID})
	if err != nil {
		return nil, err
	}
	out := make([]messagingapp.OpenAsk, len(rows))
	for i, r := range rows {
		out[i] = messagingapp.OpenAsk{ID: r.ID, Question: domain.OneLine(r.Question, 200)}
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
	q := store.New(tx)
	var out []eventstore.Redaction
	// The message is the answer of an ask (#406): the note it showed is blanked in ask.answered too.
	answered, err := q.LockAskOfAnswer(ctx, &messageID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		out = append(out, eventstore.Redaction{
			Type: domain.TypeAskAnswered, Subject: "ask:" + answered.ID, Match: map[string]any{"answer_message_id": messageID},
			Fields: domain.NoteFields,
		})
	}
	row, err := q.LockAskOfQuestion(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return append(out, eventstore.Redaction{
		Type: domain.TypeAskCreated, Subject: "ask:" + row.ID, Match: map[string]any{"message_id": messageID},
		Fields: domain.QuestionFields,
	}), nil
}

var _ messagingapp.AskReplies = TxAsks{}

// AnswerByReply implements messagingapp.AskReplies: the person's reply is the answer of the open text ask askID
// (#271). It locks the ask before the append lock, like Answer, so a reply and an answer queue up. The domain
// decides; a text ask has no approval card, so there is nothing else to update.
func (t TxAsks) AnswerByReply(ctx context.Context, tx pgx.Tx, actorID, askID, threadID, body string) ([]eventstore.NewEvent, messagingapp.AnswerRef, error) {
	row, err := store.New(tx).LockAsk(ctx, askID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, messagingapp.AnswerRef{}, domain.ErrAskNotFound
	}
	if err != nil {
		return nil, messagingapp.AnswerRef{}, err
	}
	clock := t.Clock
	if clock == nil {
		clock = kernel.SystemClock{}
	}
	answered, err := domain.AnswerByReply(toAsk(row), actorID, threadID, body, clock.Now())
	if err != nil {
		return nil, messagingapp.AnswerRef{}, err
	}
	return []eventstore.NewEvent{askEvent(row.ID, row.Scope, answered)}, *answerRef(row, answered.Answer, ""), nil
}

// CompleteByReply implements messagingapp.AskReplies: a reply in the thread of an open choice or approve ask for
// the person completes their inbox item (they responded), and the ask stays open, because free text isn't one of
// its options. Wake asks never (ADR-0029): the query leaves them out.
func (TxAsks) CompleteByReply(ctx context.Context, tx pgx.Tx, actorID, threadID string) ([]eventstore.NewEvent, error) {
	row, err := store.New(tx).NewestOpenChoiceAsk(ctx, store.NewestOpenChoiceAskParams{ThreadID: threadID, ActorID: actorID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return inboxapp.CompleteAskItems(ctx, tx, row.MessageID, actorID)
}

// endGrantsOfRevokedRunner writes scope.expired for every live grant of the agent whose runner was revoked.
func endGrantsOfRevokedRunner(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	var r identityevents.RunnerRevoked
	if err := e.Decode(&r); err != nil {
		return nil, err
	}
	grants, err := store.New(tx).LiveScopeGrantsOfAgent(ctx, r.AgentID)
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, g := range grants {
		out = append(out, scopeEvent(g.RequestID, g.AgentID, domain.ScopeExpiredEvent{RequestID: g.RequestID, GrantID: g.ID}))
	}
	return out, nil
}
