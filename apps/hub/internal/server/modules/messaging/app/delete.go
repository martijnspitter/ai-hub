package app

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// DeleteMessage deletes a message (#99) and returns its tombstone. What it said is blanked in the read models and,
// through redactions, in the events that hold it (domain.ContentFields) and in other modules' copies of it
// (ContentCopies, e.g. an ask's question). With ifMatch, only that version (#87). See domain.DeleteMessage for who may.
func (s *Service) DeleteMessage(ctx context.Context, a auth.Actor, idemKey, messageID string, ifMatch *int) (MessageView, error) {
	// Who wrote it and whose agent that is never change: look them up before the command's transaction.
	m, err := s.q.MessageByID(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return MessageView{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return MessageView{}, err
	}
	owner, err := s.ownerOf(ctx, m.AuthorID)
	if err != nil {
		return MessageView{}, err
	}
	admin, err := s.admins.IsAdmin(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	by := domain.Deleter{ActorID: a.ID, Person: a.Credential == auth.CredentialPerson, Admin: admin}
	hash := eventstore.HashRequest(messageID)
	if ifMatch != nil {
		hash = eventstore.HashRequest(messageID, *ifMatch)
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("delete_message", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			// Copies first: answering an ask locks it before it posts in the question's thread, so the same order
			// here can't deadlock with it.
			var copies []eventstore.Redaction
			if s.copies != nil {
				var err error
				if copies, err = s.copies.Redactions(ctx, tx, messageID); err != nil {
					return eventstore.Decision[string]{}, err
				}
			}
			locked, sp, state, err := lockMessage(ctx, store.New(tx), messageID, unit)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			state.AuthorOwnerID = owner
			events, err := domain.DeleteMessage(state, by, ifMatch)
			if err != nil || len(events) == 0 {
				return eventstore.Decision[string]{Result: locked.ID}, err
			}
			redactions := append(contentRedactions(locked), copies...)
			// The messages that answer a deleted question are someone else's words and stay (ADR-0027); only their copy
			// of the question goes (#341). The read model clears it when message.deleted is projected.
			redactions = append(redactions, eventstore.Redaction{
				Type: domain.TypeMessagePosted, Subject: "thread:" + locked.ThreadID,
				Match: map[string]any{"answers": map[string]any{"question_message_id": messageID}}, Fields: []string{"answers_question"},
			})
			return eventstore.Decision[string]{Events: toEvents(scopeOf(sp), events), Redactions: redactions, Result: locked.ID}, nil
		})
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// lockMessage locks a message for a change and returns it, its space and what deciding about it needs. In a direct
// conversation the actor's unit can't see, the message doesn't exist for them.
func lockMessage(ctx context.Context, q *store.Queries, messageID string, unit []string) (store.Message, store.Space, domain.Message, error) {
	locked, err := q.LockMessage(ctx, messageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Message{}, store.Space{}, domain.Message{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return store.Message{}, store.Space{}, domain.Message{}, err
	}
	sp, err := q.SpaceByID(ctx, locked.SpaceID)
	if err != nil {
		return store.Message{}, store.Space{}, domain.Message{}, err
	}
	var attached []cards.Card
	if err := json.Unmarshal(locked.Cards, &attached); err != nil {
		return store.Message{}, store.Space{}, domain.Message{}, err
	}
	state := domain.Message{
		Exists: true, ID: locked.ID, ThreadID: locked.ThreadID, SpaceID: locked.SpaceID, AuthorID: locked.AuthorID,
		Deleted: locked.DeletedAt != nil, Version: int(locked.Version), Body: locked.Body, Mentions: locked.Mentions, Cards: attached,
	}
	if sp.Kind == kindDirect {
		d, err := directState(ctx, q, sp)
		if err != nil {
			return store.Message{}, store.Space{}, domain.Message{}, err
		}
		state.Exists = d.VisibleTo(unit)
	}
	if sp.Kind == kindSwarm {
		state.Exists = swarmOf(sp).VisibleTo(unit)
	}
	return locked, sp, state, nil
}

// contentRedactions blank what a message said in every event about it that holds it (domain.ContentFields).
func contentRedactions(m store.Message) []eventstore.Redaction {
	out := make([]eventstore.Redaction, 0, len(domain.ContentFields))
	for typ, fields := range domain.ContentFields {
		out = append(out, eventstore.Redaction{
			Type: typ, Subject: "thread:" + m.ThreadID, Match: map[string]any{"message_id": m.ID}, Fields: fields,
		})
	}
	return out
}

// ownerOf returns the person a personal agent acts for, or "" for anyone else.
func (s *Service) ownerOf(ctx context.Context, actorID string) (string, error) {
	if !kernel.HasPrefix(actorID, "agt") {
		return "", nil
	}
	unit, err := s.directory.Unit(ctx, actorID)
	if err != nil || len(unit) != 2 {
		return "", err
	}
	return unit[0], nil
}
