package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/internal/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/internal/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/internal/platform/auth"
	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// DeleteMessage deletes a message (#99) and returns its tombstone. What it said is blanked in the read models and,
// through redactions, in the events that hold it (domain.ContentFields) and in other modules' copies of it
// (ContentCopies, e.g. an ask's question). See domain.DeleteMessage for who may.
func (s *Service) DeleteMessage(ctx context.Context, a auth.Actor, idemKey, messageID string) (MessageView, error) {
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
	out, err := eventstore.Execute(ctx, s.events, a.Command("delete_message", idemKey, eventstore.HashRequest(messageID)),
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
			q := store.New(tx)
			locked, err := q.LockMessage(ctx, messageID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			sp, err := q.SpaceByID(ctx, locked.SpaceID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			state := domain.Message{
				Exists: true, ID: locked.ID, ThreadID: locked.ThreadID, SpaceID: locked.SpaceID, AuthorID: locked.AuthorID,
				AuthorOwnerID: owner, Deleted: locked.DeletedAt != nil,
			}
			if sp.Kind == kindDirect {
				d, err := directState(ctx, q, sp)
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				state.Exists = d.VisibleTo(unit)
			}
			events, err := domain.DeleteMessage(state, by)
			if err != nil || len(events) == 0 {
				return eventstore.Decision[string]{Result: locked.ID}, err
			}
			return eventstore.Decision[string]{
				Events: toEvents(scopeOf(sp), events), Redactions: append(contentRedactions(locked), copies...), Result: locked.ID,
			}, nil
		})
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// contentRedactions blank what a message said in every event about it that holds it (domain.ContentFields).
func contentRedactions(m store.Message) []eventstore.Redaction {
	out := make([]eventstore.Redaction, 0, len(domain.ContentFields))
	for typ, fields := range domain.ContentFields {
		out = append(out, eventstore.Redaction{
			Type: typ, Subject: "thread:" + m.ThreadID, Match: map[string]string{"message_id": m.ID}, Fields: fields,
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
