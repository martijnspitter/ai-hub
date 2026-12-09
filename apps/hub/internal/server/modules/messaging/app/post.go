package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// repoExtra is a thread's repo as the extra part of its request's hash: nothing without one, so the hash is what it was
// before repos existed.
func repoExtra(repo string) []string {
	if repo == "" {
		return nil
	}
	return []string{"repo:" + repo}
}

// requestHash identifies a message write for idempotency; without cards it is what it was before cards existed.
func requestHash(ref, body string, attached []cards.Card, extra ...string) string {
	switch {
	case len(attached) == 0 && len(extra) == 0:
		return eventstore.HashRequest(ref, body)
	case len(extra) == 0:
		return eventstore.HashRequest(ref, body, attached)
	}
	return eventstore.HashRequest(ref, body, attached, extra)
}

// newMessage is what every message write knows before its transaction: the id the message will have, who it mentions
// (resolved in the transaction) and the writer's unit.
type newMessage struct {
	id       string
	mentions []string
	unit     []string
}

// post is the shape the three message writes share: resolve the unit, then the mentions in the command's transaction,
// run decide, and read the message back. When the write is refused for the loop guard, the actor is told about it
// (notifyLimit) with limitRef, the thread or message the guard counted for. Each write passes the rules that are its
// own as decide.
func (s *Service) post(ctx context.Context, a auth.Actor, cmd eventstore.Command, body, limitRef, trigger string,
	decide func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error),
) (MessageView, error) {
	m := newMessage{id: kernel.NewID("msg")}
	var err error
	if m.unit, err = s.unit(ctx, a); err != nil {
		return MessageView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		var err error
		if m.mentions, err = s.MentionsTx(ctx, tx, body); err != nil {
			return eventstore.Decision[string]{}, err
		}
		d, err := decide(ctx, tx, m)
		if err != nil {
			return d, err
		}
		if d.Events, err = s.takeStatusCards(ctx, tx, a, d.Events); err != nil {
			return eventstore.Decision[string]{}, err
		}
		return d, nil
	})
	if err != nil {
		s.notifyLimit(ctx, a, err, limitRef, trigger)
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// Post starts a thread in a channel, with the cards attached (checked against the catalog). trigger is the message
// an agent reacts to (Hub-Trigger, "" for none): the loop guard counts from it (#95).
func (s *Service) Post(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, repo string) (MessageView, error) {
	cmd := a.Command("post_message", idemKey, requestHash(ref, body, attached, repoExtra(repo)...))
	return s.post(ctx, a, cmd, body, trigger, trigger, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		q := store.New(tx)
		repo, err := s.checkRepo(ctx, tx, repo)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		if sw, ok, err := swarmByRef(ctx, q, ref); err != nil || ok {
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			hop, err := s.guard(ctx, tx, a.ID, m.unit, trigger, "")
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.PostSwarm(sw, m.unit, a.ID, m.id, body, attached, hop)
			if err == nil {
				events, err = domain.StartedIn(events, m.id, repo)
			}
			return decision(swarmScope(sw), events, err, m.id)
		}
		sp, err := resolveChannel(ctx, q, ref)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		c, err := channelState(ctx, q, sp, a.ID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		hop, err := s.guard(ctx, tx, a.ID, m.unit, trigger, "")
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.Post(c, a.ID, m.id, body, attached, m.mentions, hop)
		if err == nil {
			events, err = domain.StartedIn(events, m.id, repo)
		}
		return decision(orgScope, events, err, m.id)
	})
}

// Reply adds a message to the thread that ref (any message in it) belongs to, in a channel or a direct
// conversation the actor can see.
func (s *Service) Reply(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, answersAsk string) (MessageView, error) {
	// Naming an ask to answer is owner-only (ADR-0027): an agent token, session tokens included, never answers one.
	if answersAsk != "" && a.Credential != auth.CredentialPerson {
		return MessageView{}, auth.ErrPersonOnly
	}
	cmd := s.withSession(ctx, a, ref, a.Command("reply_to_thread", idemKey, requestHash(ref, body, attached, answersAskOf(answersAsk)...)))
	return s.post(ctx, a, cmd, body, ref, trigger, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		hop := func(threadID string) (int, error) { return s.guard(ctx, tx, a.ID, m.unit, trigger, threadID) }
		placed, err := replyAs(ctx, store.New(tx), a.ID, m.unit, ref, m.id, body, attached, m.mentions, hop)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events := placed.Events
		if s.askReplies != nil && a.Credential == auth.CredentialPerson {
			// One write: the reply is the answer (a text ask), or it responds to a choice or approve ask (its item is done).
			var more []eventstore.NewEvent
			if answersAsk != "" {
				var ref AnswerRef
				if more, ref, err = s.askReplies.AnswerByReply(ctx, tx, a.ID, answersAsk, placed.ThreadID, body); err == nil {
					placed, err = withAnswers(placed, ref)
					events = placed.Events
				}
			} else {
				more, err = s.askReplies.CompleteByReply(ctx, tx, a.ID, placed.ThreadID)
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events = append(events, more...)
		}
		return eventstore.Decision[string]{Events: events, Result: m.id}, nil
	})
}

// PostDirect starts a thread in a direct conversation the actor can see. Mentioning someone who isn't a
// participant adds them (ADR-0007).
func (s *Service) PostDirect(ctx context.Context, a auth.Actor, idemKey, conversationID, body string, attached []cards.Card, trigger, repo string) (MessageView, error) {
	cmd := a.Command("post_direct_message", idemKey, requestHash(conversationID, body, attached, repoExtra(repo)...))
	return s.post(ctx, a, cmd, body, trigger, trigger, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		q := store.New(tx)
		repo, err := s.checkRepo(ctx, tx, repo)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		sp, err := resolveDirect(ctx, q, conversationID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		d, err := directState(ctx, q, sp)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		hop, err := s.guard(ctx, tx, a.ID, m.unit, trigger, "")
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.PostDirect(d, m.unit, a.ID, m.id, body, attached, m.mentions, hop)
		if err == nil {
			events, err = domain.StartedIn(events, m.id, repo)
		}
		return decision(scopeOf(sp), events, err, m.id)
	})
}

// answersAskOf is the part of a reply's request hash that names the ask it answers: nothing without one, so replies
// without it keep the hash they always had.
func answersAskOf(id string) []string {
	if id == "" {
		return nil
	}
	return []string{id}
}
