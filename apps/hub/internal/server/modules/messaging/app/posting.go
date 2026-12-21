package app

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Placed is a message that another module's command posts (an ask's question or answer, a notice from the hub):
// where it goes, and the events that post it, for that command to append with its own.
type Placed struct {
	MessageID string
	ThreadID  string
	SpaceID   string
	Scope     string // who may see the space's events: "org" for a channel, "space:<id>" for a direct conversation
	Repo      string // the repo of the channel the thread starts in (PostRootAs), "" when it has none
	Events    []eventstore.NewEvent
}

// ReplyAs posts body by actorID (whose unit is unit) as a reply in the thread of ref (any message in it), with the
// rules of reply_to_thread, through another module's command transaction. hubCards are the hub's own cards on it,
// such as an ask's approval card (#90).
// Its hop counts the agent messages that end the thread (#95); asks are for people, so the loop guard's limits don't
// apply.
func (TxThreads) ReplyAs(ctx context.Context, tx pgx.Tx, actorID string, unit []string, ref, messageID, body string, mentions []string, hubCards []cards.Card, answers *AnswerRef) (Placed, error) {
	q := store.New(tx)
	hop := func(threadID string) (int, error) {
		trailing, _, err := threadLoad(ctx, q, threadID)
		return domain.Hop(actorID, trailing, -1), err
	}
	placed, err := replyAs(ctx, q, actorID, unit, ref, messageID, body, nil, mentions, nil, hop)
	if err != nil {
		return placed, err
	}
	if answers != nil {
		if placed, err = withAnswers(placed, *answers); err != nil {
			return Placed{}, err
		}
	}
	if len(hubCards) == 0 {
		return placed, nil
	}
	return withHubCards(placed, hubCards)
}

// PostRootAs starts a thread by actorID (whose unit is unit) in the channel ref names (an id or a name; a swarm channel by its
// id), with the rules of post_message, through another module's command transaction: it joins the channel as a post does, and a
// swarm channel takes only its own agent. The thread starts in repo, a normalised remote the caller has checked (CheckKnownRepo),
// or in the channel's when it is "" (Placed.Repo is the one it starts in). It is the root of the thread:
// its hop is 0, as for any message that reacts to nothing (the loop guard counts from the second message).
func (TxThreads) PostRootAs(ctx context.Context, tx pgx.Tx, actorID string, unit []string, ref, messageID, body, repo string, mentions []string) (Placed, error) {
	q := store.New(tx)
	hop := domain.Hop(actorID, domain.Trail{}, -1)
	sw, isSwarm, err := swarmByRef(ctx, q, ref)
	if err != nil {
		return Placed{}, err
	}
	if isSwarm {
		events, err := domain.PostSwarm(sw, unit, actorID, messageID, body, nil, hop)
		if err == nil {
			events, err = domain.StartedIn(events, messageID, repo)
		}
		if err != nil {
			return Placed{}, err
		}
		scope := swarmScope(sw)
		return Placed{MessageID: messageID, ThreadID: messageID, SpaceID: sw.ID, Scope: scope, Repo: repo, Events: toEvents(scope, events)}, nil
	}
	sp, err := resolveChannel(ctx, q, ref)
	if err != nil {
		return Placed{}, err
	}
	c, err := channelState(ctx, q, sp, actorID)
	if err != nil {
		return Placed{}, err
	}
	events, err := domain.Post(c, actorID, messageID, body, nil, mentions, hop)
	if err == nil {
		events, err = domain.StartedIn(events, messageID, repo)
	}
	if err != nil {
		return Placed{}, err
	}
	if repo == "" {
		repo = sp.Repo
	}
	return Placed{MessageID: messageID, ThreadID: messageID, SpaceID: sp.ID, Scope: orgScope, Repo: repo, Events: toEvents(orgScope, events)}, nil
}

// AnswerRef is the ask a message answers (#341), set by the hub.
type AnswerRef = domain.AnswerRef

// withAnswers marks the message placed posts as the answer to ref.
func withAnswers(placed Placed, ref AnswerRef) (Placed, error) {
	events := make([]kernel.Event, len(placed.Events))
	for i, e := range placed.Events {
		events[i] = e.Data
	}
	events, err := domain.WithAnswers(events, placed.MessageID, ref)
	if err != nil {
		return Placed{}, err
	}
	out := placed
	out.Events = slices.Clone(placed.Events)
	for i, e := range events {
		out.Events[i].Data = e
	}
	return out, nil
}

// withHubCards attaches the hub's cards to the message placed posts.
func withHubCards(placed Placed, hubCards []cards.Card) (Placed, error) {
	events := make([]kernel.Event, len(placed.Events))
	for i, e := range placed.Events {
		events[i] = e.Data
	}
	events, err := domain.WithHubCards(events, placed.MessageID, hubCards)
	if err != nil {
		return Placed{}, err
	}
	for i, e := range events {
		placed.Events[i].Data = e
	}
	return placed, nil
}

// replyAs posts a reply; hop gives the reply's hop for its thread, or refuses it (the loop guard).
func replyAs(ctx context.Context, q *store.Queries, actorID string, unit []string, ref, messageID, body string, attached []cards.Card, mentions []string, owners map[string]string,
	hop func(threadID string) (int, error),
) (Placed, error) {
	m, err := q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return Placed{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return Placed{}, err
	}
	sp, err := q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return Placed{}, err
	}
	var events []kernel.Event
	switch sp.Kind {
	case kindSwarm:
		n, err := hop(m.ThreadID)
		if err != nil {
			return Placed{}, err
		}
		if events, err = domain.ReplySwarm(swarmOf(sp), unit, m.ThreadID, actorID, messageID, body, attached, n); err != nil {
			return Placed{}, err
		}
	case kindDirect:
		d, err := directState(ctx, q, sp)
		if err != nil {
			return Placed{}, err
		}
		if !d.VisibleTo(unit) {
			return Placed{}, domain.ErrThreadNotFound
		}
		d.Owners = owners
		n, err := hop(m.ThreadID)
		if err != nil {
			return Placed{}, err
		}
		events, err = domain.ReplyDirect(d, unit, m.ThreadID, actorID, messageID, body, attached, mentions, n)
		if err != nil {
			return Placed{}, err
		}
	default:
		c, err := channelState(ctx, q, sp, actorID)
		if err != nil {
			return Placed{}, err
		}
		n, err := hop(m.ThreadID)
		if err != nil {
			return Placed{}, err
		}
		if events, err = domain.Reply(c, m.ThreadID, actorID, messageID, body, attached, mentions, n); err != nil {
			return Placed{}, err
		}
	}
	scope := scopeOf(sp)
	return Placed{MessageID: messageID, ThreadID: m.ThreadID, SpaceID: sp.ID, Scope: scope, Events: toEvents(scope, events)}, nil
}

// PostDirectAs starts a thread by actorID in the direct conversation with others, through another module's command
// transaction. Without such a conversation it starts one, with the id newSpaceID. An agent counts as its owner when
// the participants are resolved (ADR-0008, #833, domain.DirectParticipants): Anna's agent asking Bob is the conversation
// of Anna and Bob, where it is the author but not a participant, and woken by what Bob answers only because it wrote the
// thread (a reply in a thread it posted in). An ask to its own owner stays the conversation of the two (rule 2).
// owners says whom the personal agents among actorID, others and mentions act for (the callers know their profiles).
// hubCards are the hub's own cards on the message, such as an ask's approval card (#90).
func (TxThreads) PostDirectAs(ctx context.Context, tx pgx.Tx, actorID string, others []string, owners map[string]string, newSpaceID, messageID, body string, mentions []string, hubCards []cards.Card) (Placed, error) {
	q := store.New(tx)
	party := func(id string) domain.Party { return domain.Party{ID: id, OwnerID: owners[id]} }
	parties := []domain.Party{party(actorID)}
	for _, id := range others {
		parties = append(parties, party(id))
	}
	participants := domain.DirectParticipants(parties)
	unit := []string{actorID}
	if owner := owners[actorID]; owner != "" {
		unit = append(unit, owner)
	}
	d := domain.Direct{Exists: true, ID: newSpaceID, Participants: participants, Owners: owners}
	var events []kernel.Event
	found, err := q.DirectWithParticipants(ctx, store.DirectWithParticipantsParams{MemberID: participants[0], Participants: participants})
	switch {
	case err == nil:
		d.ID = found
	case errors.Is(err, pgx.ErrNoRows):
		if events, err = domain.StartDirect(domain.Direct{}, newSpaceID, actorID, participants); err != nil {
			return Placed{}, err
		}
	default:
		return Placed{}, err
	}
	posted, err := domain.PostDirect(d, unit, actorID, messageID, body, nil, mentions, domain.Hop(actorID, domain.Trail{}, -1))
	if err != nil {
		return Placed{}, err
	}
	if posted, err = domain.WithHubCards(posted, messageID, hubCards); err != nil {
		return Placed{}, err
	}
	scope := "space:" + d.ID
	return Placed{MessageID: messageID, ThreadID: messageID, SpaceID: d.ID, Scope: scope, Events: toEvents(scope, append(events, posted...))}, nil
}

// PostNotice posts body as the hub itself in threadID, e.g. to tell someone their message won't wake an agent.
// It reaches only the actors it mentions (the inbox's rule for notices).
func (TxThreads) PostNotice(ctx context.Context, tx pgx.Tx, threadID, messageID, body string, mentions []string) (Placed, error) {
	q := store.New(tx)
	m, err := q.MessageByID(ctx, threadID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Placed{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return Placed{}, err
	}
	sp, err := q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return Placed{}, err
	}
	events, err := domain.PostNotice(eventstore.SystemActor, sp.ID, m.ThreadID, messageID, body, mentions)
	if err != nil {
		return Placed{}, err
	}
	scope := scopeOf(sp)
	return Placed{MessageID: messageID, ThreadID: m.ThreadID, SpaceID: sp.ID, Scope: scope, Events: toEvents(scope, events)}, nil
}

// PostNoticeWithCards is PostNotice with the hub's own cards on the message (e.g. a handoff's handoff@1 card, #187).
// It mentions nobody unless mentions says so, and so reaches nobody.
func (t TxThreads) PostNoticeWithCards(ctx context.Context, tx pgx.Tx, threadID, messageID, body string, mentions []string, hubCards []cards.Card) (Placed, error) {
	placed, err := t.PostNotice(ctx, tx, threadID, messageID, body, mentions)
	if err != nil || len(hubCards) == 0 {
		return placed, err
	}
	return withHubCards(placed, hubCards)
}

// MessageAuthor returns who wrote a message, read through tx; ok is false for unknown messages.
func (TxThreads) MessageAuthor(ctx context.Context, tx pgx.Tx, messageID string) (authorID string, ok bool, err error) {
	m, err := store.New(tx).MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return m.AuthorID, true, nil
}

// UpdateHubCard updates the hub's own card on a message in place (domain.UpdateHubCard), through another module's
// command transaction: e.g. an ask's approval card once the ask is answered (#90). It locks the message; callers
// lock their own rows first (an ask, then its question), as deleting the message does. A deleted message, or one
// without such a card, gets no events.
func (TxThreads) UpdateHubCard(ctx context.Context, tx pgx.Tx, messageID string, card cards.Card) ([]eventstore.NewEvent, error) {
	q := store.New(tx)
	locked, err := q.LockMessage(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sp, err := q.SpaceByID(ctx, locked.SpaceID)
	if err != nil {
		return nil, err
	}
	var attached []cards.Card
	if err := json.Unmarshal(locked.Cards, &attached); err != nil {
		return nil, err
	}
	events, err := domain.UpdateHubCard(domain.Message{
		Exists: true, ID: locked.ID, ThreadID: locked.ThreadID, SpaceID: locked.SpaceID, AuthorID: locked.AuthorID,
		Deleted: locked.DeletedAt != nil, Version: int(locked.Version), Cards: attached,
	}, card)
	if err != nil {
		return nil, err
	}
	return toEvents(scopeOf(sp), events), nil
}

// ReplaceHubContent replaces the body and the hub's card of card's type on a message by editorID, at the version they read
// (domain.ReplaceHubContent), through another module's command transaction: a command's result replaced in place (#752). It
// locks the message.
func (TxThreads) ReplaceHubContent(ctx context.Context, tx pgx.Tx, messageID, editorID string, ifMatch int, body string, card cards.Card) ([]eventstore.NewEvent, error) {
	q := store.New(tx)
	locked, err := q.LockMessage(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrThreadNotFound
	}
	if err != nil {
		return nil, err
	}
	sp, err := q.SpaceByID(ctx, locked.SpaceID)
	if err != nil {
		return nil, err
	}
	var attached []cards.Card
	if err := json.Unmarshal(locked.Cards, &attached); err != nil {
		return nil, err
	}
	events, err := domain.ReplaceHubContent(domain.Message{
		Exists: true, ID: locked.ID, ThreadID: locked.ThreadID, SpaceID: locked.SpaceID, AuthorID: locked.AuthorID, Body: locked.Body,
		Deleted: locked.DeletedAt != nil, Version: int(locked.Version), Cards: attached,
	}, editorID, ifMatch, body, card)
	if err != nil {
		return nil, err
	}
	return toEvents(scopeOf(sp), events), nil
}

// HubCard is the hub's card of a type@version on a message, read through tx; ok is false for an unknown or deleted message, or
// one without such a card.
func (TxThreads) HubCard(ctx context.Context, tx pgx.Tx, messageID, key string) (cards.Card, bool, error) {
	m, err := store.New(tx).MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return cards.Card{}, false, nil
	}
	if err != nil || m.DeletedAt != nil {
		return cards.Card{}, false, err
	}
	var attached []cards.Card
	if err := json.Unmarshal(m.Cards, &attached); err != nil {
		return cards.Card{}, false, err
	}
	for _, c := range attached {
		if c.Key() == key {
			return c, true, nil
		}
	}
	return cards.Card{}, false, nil
}
