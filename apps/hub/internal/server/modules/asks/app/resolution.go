package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// A resolution is how one kind of approval is decided: a plain ask (text, choice, approve), a wake ask, a handoff's
// approval card or a scope request's. Answer and ExpireDue pick the kind's resolution with resolutionOf and run it;
// they hold no per-kind branches.
//
// The lifecycle of a command is always the same, and the one rule behind it is: everything read through the pool is
// read in Prepare*, before the command (no pool reads while the command holds the append lock); the methods that
// run inside the command only lock rows, ask the domain to decide and build events.
type resolution interface {
	// PrepareAnswer reads what answering the ask needs.
	PrepareAnswer(ctx context.Context) error
	// Answered decides the kind's part of an answer inside the command, after the ask is locked: events that go
	// between the ask's answer and its card update.
	Answered(ctx context.Context, tx pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error)
	// Followed is what the answer says in the conversation, after the card shows it.
	Followed(ctx context.Context, tx pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error)
	// answerMessageID is the message the answer posts in the conversation, or "" when it posts none (#406).
	answerMessageID() string
	// PrepareExpiry reads what expiring the ask needs.
	PrepareExpiry(ctx context.Context) error
	// Expired is the kind's part of an expiry inside the command, after the ask is locked and its card is updated.
	Expired(ctx context.Context, tx pgx.Tx, row store.Ask) ([]eventstore.NewEvent, error)
}

// noResolution is a resolution that decides nothing beyond the ask itself; kinds embed it for the steps they skip.
type noResolution struct{}

func (noResolution) PrepareAnswer(context.Context) error { return nil }
func (noResolution) answerMessageID() string             { return "" }
func (noResolution) PrepareExpiry(context.Context) error { return nil }
func (noResolution) Answered(context.Context, pgx.Tx, store.Ask, domain.AskAnswered) ([]eventstore.NewEvent, error) {
	return nil, nil
}

func (noResolution) Followed(context.Context, pgx.Tx, store.Ask, domain.AskAnswered) ([]eventstore.NewEvent, error) {
	return nil, nil
}

func (noResolution) Expired(context.Context, pgx.Tx, store.Ask) ([]eventstore.NewEvent, error) {
	return nil, nil
}

// answering is who answers, and when.
type answering struct {
	actor auth.Actor
	now   time.Time
}

// resolutionOf is the resolution of the ask in view: what the ask is tied to says its kind (a handoff or a scope
// request is tied at creation and never changes), else its own kind does. It reads through the pool, so call it
// before the command.
func (s *Service) resolutionOf(ctx context.Context, view AskView, who answering) (resolution, error) {
	id := view.Ask.ID
	if h, err := s.q.HandoffOfAsk(ctx, id); err == nil {
		return &handoffResolution{s: s, who: who, handoff: h}, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if sr, err := s.q.ScopeRequestOfAsk(ctx, id); err == nil {
		return &scopeResolution{s: s, who: who, request: sr}, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if view.Ask.Kind == domain.KindWake {
		return &wakeResolution{s: s, who: who, view: view, noticeID: kernel.NewID("msg")}, nil
	}
	return &plainResolution{s: s, who: who, replyID: kernel.NewID("msg")}, nil
}

// askView is an ask with the people its approval card names, read before a command.
func (s *Service) askView(ctx context.Context, id string) (AskView, error) {
	row, err := s.q.AskByID(ctx, id)
	if err != nil {
		return AskView{}, err
	}
	views, err := s.views(ctx, []store.Ask{row})
	if err != nil {
		return AskView{}, err
	}
	return views[0], nil
}

// plainResolution: a text, choice or approve ask. The answer is posted as the person's reply in the ask's thread,
// so the asker gets it in their inbox.
type plainResolution struct {
	noResolution
	s       *Service
	who     answering
	unit    []string
	replyID string
}

func (r *plainResolution) answerMessageID() string { return r.replyID }

func (r *plainResolution) PrepareAnswer(ctx context.Context) (err error) {
	r.unit, err = r.s.Directory.Unit(ctx, r.who.actor.ID)
	return err
}

func (r *plainResolution) Followed(ctx context.Context, tx pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error) {
	placed, err := r.s.Threads.ReplyAs(ctx, tx, r.who.actor.ID, r.unit, row.MessageID, r.replyID,
		domain.AnswerBody(row.ID, row.Kind, answered.Answer, answered.Note), nil, nil, answerRef(row, answered.Answer, answered.Note))
	if err != nil {
		return nil, err
	}
	return placed.Events, nil
}

// wakeResolution: the owner's decision on waking their agent (ADR-0029). Approving for the thread grants the
// sender's follow-ups; a denied wake-up is reported in the thread that would have woken the agent.
type wakeResolution struct {
	noResolution
	s        *Service
	who      answering
	view     AskView
	notice   string
	noticeID string
}

func (r *wakeResolution) PrepareAnswer(context.Context) error {
	v := r.view
	if v.WakeAgent != nil && v.WakeTriggerAuthor != nil && v.WakeTriggerAuthor.ID != eventstore.SystemActor {
		r.notice = deniedNotice(*v.WakeTriggerAuthor, *v.WakeAgent, ownerDeclined(*v.WakeAgent, *v.Ask.WakeMode))
	}
	return nil
}

func (r *wakeResolution) Answered(_ context.Context, _ pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error) {
	// Approve for this thread (#156): the sender's follow-ups in the thread wake the agent without an ask.
	a := r.who.actor
	if grant, ok := domain.GrantThread(answered, wakeContextOfRow(row), kernel.NewID("wgr"), a.UserID, r.who.now); ok {
		return []eventstore.NewEvent{grantEvent(grant.GrantID, a.UserID, grant)}, nil
	}
	return nil, nil
}

func (r *wakeResolution) Followed(ctx context.Context, tx pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error) {
	if !domain.DeniesWake(row.Kind, answered.Answer) || r.notice == "" {
		return nil, nil
	}
	placed, err := r.s.Threads.PostNotice(ctx, tx, *row.WakeThreadID, r.noticeID, r.notice, []string{*row.WakeTriggerAuthorID})
	if err != nil {
		return nil, err
	}
	return placed.Events, nil
}

// handoffResolution: a handoff's approval card (#173): the answer decides the handoff, and an expired card
// declines it (#187).
type handoffResolution struct {
	noResolution
	s                *Service
	who              answering
	handoff          store.Handoff
	requester, agent auth.Profile
}

func (r *handoffResolution) PrepareExpiry(ctx context.Context) (err error) {
	r.requester, r.agent, _, err = r.s.handoffPeople(ctx, r.handoff)
	return err
}

func (r *handoffResolution) Answered(ctx context.Context, tx pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error) {
	locked, err := store.New(tx).LockHandoffOfAsk(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	return r.s.answerHandoff(ctx, tx, locked, r.who.actor.ID, answered.Answer)
}

func (r *handoffResolution) Expired(ctx context.Context, tx pgx.Tx, row store.Ask) ([]eventstore.NewEvent, error) {
	locked, err := store.New(tx).LockHandoffOfAsk(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	if locked.State != domain.HandoffRequested {
		return nil, nil
	}
	return r.s.updateHandoffCard(ctx, tx, locked, r.requester, r.agent, domain.HandoffDeclined, "", "", "")
}

// scopeResolution: a scope request's approval card (#277): the answer decides it. Nothing is posted in the
// conversation, so the owner's answer doesn't wake the agent. An expired card leaves the request to the sweep
// (expireScopes).
type scopeResolution struct {
	noResolution
	s        *Service
	who      answering
	request  store.ScopeRequest
	turnOver bool
}

// PrepareAnswer reads whether the turn the request was made in is over, for its card.
func (r *scopeResolution) PrepareAnswer(ctx context.Context) (err error) {
	r.turnOver, err = r.s.turnOver(ctx, r.request)
	return err
}

func (r *scopeResolution) Answered(ctx context.Context, tx pgx.Tx, row store.Ask, answered domain.AskAnswered) ([]eventstore.NewEvent, error) {
	locked, err := store.New(tx).LockScopeRequestOfAsk(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	decided, err := domain.DecideScope(toScope(locked), r.who.actor.ID, answered.Answer, kernel.NewID("sgr"), r.turnOver, r.who.now)
	if err != nil {
		return nil, err
	}
	return []eventstore.NewEvent{scopeEvent(locked.ID, locked.AgentID, decided)}, nil
}
