package app

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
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
// (resolved in the transaction), the writer's unit, and for a direct conversation whom the message is addressed to (#833).
type newMessage struct {
	id       string
	mentions []string
	owners   map[string]string // the personal agents among the mentions, and whom they act for
	unit     []string
	// addressed is who the writer says the message is for (post_direct_message's addressed), resolved before the transaction.
	addressed []domain.Party
}

// post is the shape the three message writes share: resolve the unit, then the mentions in the command's transaction,
// run decide, and read the message back. When the write is refused for the loop guard, the actor is told about it
// (notifyLimit) with limitRef, the thread or message the guard counted for. Each write passes the rules that are its
// own as decide.
func (s *Service) post(ctx context.Context, a auth.Actor, cmd eventstore.Command, body, limitRef, trigger string, addressed []string,
	decide func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error),
) (MessageView, error) {
	m := newMessage{id: kernel.NewID("msg")}
	var err error
	if m.unit, err = s.unit(ctx, a); err != nil {
		return MessageView{}, err
	}
	if m.addressed, err = s.addressedParties(ctx, addressed); err != nil {
		return MessageView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		return s.decideWrite(ctx, tx, a, &m, body, decide)
	})
	if err != nil {
		s.notifyLimit(ctx, a, err, limitRef, trigger)
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// decideWrite is what a message write does inside its transaction: resolve the mentions, decide with the rules that are the
// write's own, and let an agent's status card become an update of the Overview. A scheduled message's send does the same.
func (s *Service) decideWrite(ctx context.Context, tx pgx.Tx, a auth.Actor, m *newMessage, body string,
	decide func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error),
) (eventstore.Decision[string], error) {
	var err error
	if m.mentions, m.owners, err = s.mentionsTx(ctx, tx, body); err != nil {
		return eventstore.Decision[string]{}, err
	}
	d, err := decide(ctx, tx, *m)
	if err != nil {
		return d, err
	}
	if err := s.checkArtifactCards(ctx, tx, d.Events); err != nil {
		return eventstore.Decision[string]{}, err
	}
	if d.Events, err = s.takeStatusCards(ctx, tx, a, d.Events); err != nil {
		return eventstore.Decision[string]{}, err
	}
	return d, nil
}

// guardFunc is the loop guard of one write: the hop of its message in threadID ("" for a new thread), or a refusal.
type guardFunc func(threadID string) (int, error)

// guardFor is the loop guard for a write by a, reacting to trigger.
func (s *Service) guardFor(ctx context.Context, tx pgx.Tx, a auth.Actor, m newMessage, trigger string) guardFunc {
	return func(threadID string) (int, error) { return s.guard(ctx, tx, a.ID, m.unit, trigger, threadID) }
}

// noGuard is for deciding a write that isn't made now: scheduling one only checks that it could be posted, and the loop
// guard counts when it is.
func noGuard(string) (int, error) { return 0, nil }

// Post starts a thread in a channel, with the cards attached (checked against the catalog). trigger is the message
// an agent reacts to (Hub-Trigger, "" for none): the loop guard counts from it (#95).
func (s *Service) Post(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, repo string) (MessageView, error) {
	return s.PostAnchored(ctx, a, idemKey, ref, body, attached, trigger, repo, nil)
}

// PostAnchored is Post for a message about a place in a diff (#444): the anchor is checked against the stored diff, and the quote the
// message carries is derived from it.
func (s *Service) PostAnchored(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, repo string, anchor *diffanchor.Anchor) (MessageView, error) {
	return s.postRoot(ctx, a, "post_message", idemKey, ref, body, attached, trigger, repo, anchor, nil, s.decidePost)
}

// rootDecider decides the post that starts a thread in ref (a channel, or a direct conversation): decidePost, decidePostDirect.
type rootDecider func(ctx context.Context, tx pgx.Tx, actorID string, m newMessage, ref, body string, attached []cards.Card, repo string, guard guardFunc) (eventstore.Decision[string], error)

// postRoot is the write that starts a thread: operation, the request's hash, and the rules of decide.
func (s *Service) postRoot(ctx context.Context, a auth.Actor, operation, idemKey, ref, body string, attached []cards.Card, trigger, repo string,
	anchor *diffanchor.Anchor, addressed []string, decide rootDecider,
) (MessageView, error) {
	at, err := s.resolveAnchor(ctx, a, anchor)
	if err != nil {
		return MessageView{}, err
	}
	extra := append(append(repoExtra(repo), anchorExtra(anchor)...), addressedExtra(addressed)...)
	cmd := a.Command(operation, idemKey, requestHash(ref, body, attached, extra...))
	return s.post(ctx, a, cmd, body, trigger, trigger, addressed, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		d, err := decide(ctx, tx, a.ID, m, ref, body, attached, repo, s.guardFor(ctx, tx, a, m, trigger))
		if err != nil {
			return d, err
		}
		d.Events, err = anchorEvents(d.Events, m.id, at)
		return d, err
	})
}

// decidePost is what post_message decides: where the thread starts, and the events that post its root.
func (s *Service) decidePost(ctx context.Context, tx pgx.Tx, actorID string, m newMessage, ref, body string, attached []cards.Card, repo string,
	guard guardFunc,
) (eventstore.Decision[string], error) {
	q := store.New(tx)
	repo, err := s.checkRepo(ctx, tx, repo)
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	if sw, ok, err := swarmByRef(ctx, q, ref); err != nil || ok {
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		hop, err := guard("")
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := domain.PostSwarm(sw, m.unit, actorID, m.id, body, attached, hop)
		if err == nil {
			events, err = domain.StartedIn(events, m.id, repo)
		}
		return decision(swarmScope(sw), events, err, m.id)
	}
	sp, err := resolveChannel(ctx, q, ref)
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	c, err := channelState(ctx, q, sp, actorID)
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	hop, err := guard("")
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	events, err := domain.Post(c, actorID, m.id, body, attached, m.mentions, hop)
	if err == nil {
		events, err = domain.StartedIn(events, m.id, repo)
	}
	return decision(orgScope, events, err, m.id)
}

// Reply adds a message to the thread that ref (any message in it) belongs to, in a channel or a direct
// conversation the actor can see.
func (s *Service) Reply(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, answersAsk string) (MessageView, error) {
	return s.ReplyAnchored(ctx, a, idemKey, ref, body, attached, trigger, answersAsk, nil)
}

// ReplyAnchored is Reply for a message about a place in a diff (#444): the anchor is checked against the stored diff, and the quote the
// message carries is derived from it.
func (s *Service) ReplyAnchored(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, answersAsk string, anchor *diffanchor.Anchor) (MessageView, error) {
	// Naming an ask to answer is owner-only (ADR-0027): an agent token, session tokens included, never answers one.
	if answersAsk != "" && a.Credential != auth.CredentialPerson {
		return MessageView{}, auth.ErrPersonOnly
	}
	at, err := s.resolveAnchor(ctx, a, anchor)
	if err != nil {
		return MessageView{}, err
	}
	return s.reply(ctx, a, "reply_to_thread", idemKey, ref, body, attached, trigger, answersAsk, at, append(answersAskOf(answersAsk), anchorExtra(anchor)...))
}

// reply is the write behind reply_to_thread and ask_agent_about: operation is the one the idempotency key belongs to, at the anchor
// that is already checked (nil for none), extra what the request's hash holds besides its text.
func (s *Service) reply(ctx context.Context, a auth.Actor, operation, idemKey, ref, body string, attached []cards.Card, trigger, answersAsk string,
	at *Anchored, extra []string,
) (MessageView, error) {
	cmd := s.withSession(ctx, a, ref, a.Command(operation, idemKey, requestHash(ref, body, attached, extra...)))
	return s.post(ctx, a, cmd, body, ref, trigger, nil, func(ctx context.Context, tx pgx.Tx, m newMessage) (eventstore.Decision[string], error) {
		d, err := s.decideReply(ctx, tx, a, m, ref, body, attached, answersAsk, s.guardFor(ctx, tx, a, m, trigger))
		if err != nil {
			return d, err
		}
		d.Events, err = anchorEvents(d.Events, m.id, at)
		return d, err
	})
}

// decideReply is what reply_to_thread decides: the thread's place, and the events that post the reply.
func (s *Service) decideReply(ctx context.Context, tx pgx.Tx, a auth.Actor, m newMessage, ref, body string, attached []cards.Card, answersAsk string,
	guard guardFunc,
) (eventstore.Decision[string], error) {
	placed, err := replyAs(ctx, store.New(tx), a.ID, m.unit, ref, m.id, body, attached, m.mentions, m.owners, guard)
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
}

// PostDirect starts a thread in a direct conversation the actor can see. Mentioning someone who isn't a
// participant adds them (ADR-0007), except a personal agent whose owner is one: it is part of its owner's unit and is
// only woken by the mention (ADR-0008, #833). addressed are the handles the writer says the message is for: those
// among them that are such agents are mentioned too, though the text doesn't say so (domain.AddressedMentions).
func (s *Service) PostDirect(ctx context.Context, a auth.Actor, idemKey, conversationID, body string, attached []cards.Card, trigger, repo string, addressed []string) (MessageView, error) {
	return s.postRoot(ctx, a, "post_direct_message", idemKey, conversationID, body, attached, trigger, repo, nil, addressed, s.decidePostDirect)
}

// addressedExtra is the part of a request's hash that names who it is addressed to: nothing without, so the hash is what
// it was before addressed existed.
func addressedExtra(addressed []string) []string {
	if len(addressed) == 0 {
		return nil
	}
	norm := make([]string, len(addressed))
	for i, h := range addressed {
		norm[i] = domain.NormalizeHandle(h)
	}
	return []string{"addressed:" + strings.Join(norm, ",")}
}

// addressedParties resolves the handles a message is addressed to. Handles that match nobody are left out.
func (s *Service) addressedParties(ctx context.Context, handles []string) ([]domain.Party, error) {
	if len(handles) == 0 {
		return nil, nil
	}
	norm := make([]string, len(handles))
	for i, h := range handles {
		norm[i] = domain.NormalizeHandle(h)
	}
	found, err := s.directory.ProfilesByHandle(ctx, norm)
	if err != nil {
		return nil, err
	}
	var out []domain.Party
	for _, h := range norm {
		if p, ok := found[h]; ok {
			out = append(out, partyOf(p, h))
		}
	}
	return out, nil
}

// decidePostDirect is what post_direct_message decides: the conversation, and the events that post the root of the thread.
func (s *Service) decidePostDirect(ctx context.Context, tx pgx.Tx, actorID string, m newMessage, conversationID, body string, attached []cards.Card, repo string,
	guard guardFunc,
) (eventstore.Decision[string], error) {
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
	hop, err := guard("")
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	mentions, owners := withAddressed(d, actorID, m)
	d.Owners = owners
	events, err := domain.PostDirect(d, m.unit, actorID, m.id, body, attached, mentions, hop)
	if err == nil {
		events, err = domain.StartedIn(events, m.id, repo)
	}
	return decision(scopeOf(sp), events, err, m.id)
}

// withAddressed is the mentions of a message in the direct conversation d, and whom its mentioned agents act for: the
// ones its text makes, and the agents it is addressed to that took part only as their owner (#833).
func withAddressed(d domain.Direct, actorID string, m newMessage) ([]string, map[string]string) {
	mentions, owners := slices.Clone(m.mentions), maps.Clone(m.owners)
	if owners == nil {
		owners = map[string]string{}
	}
	for _, p := range domain.AddressedMentions(d.Participants, actorID, m.addressed) {
		if !slices.Contains(mentions, p.ID) {
			mentions = append(mentions, p.ID)
		}
		owners[p.ID] = p.OwnerID
	}
	return mentions, owners
}

// answersAskOf is the part of a reply's request hash that names the ask it answers: nothing without one, so replies
// without it keep the hash they always had.
func answersAskOf(id string) []string {
	if id == "" {
		return nil
	}
	return []string{id}
}
