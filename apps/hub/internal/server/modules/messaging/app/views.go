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
)

// Message returns one message.
func (s *Service) Message(ctx context.Context, id string) (MessageView, error) {
	m, err := s.q.MessageByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return MessageView{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return MessageView{}, err
	}
	views, err := s.messageViews(ctx, []store.Message{m})
	if err != nil {
		return MessageView{}, err
	}
	return views[0], nil
}

func (s *Service) messageViews(ctx context.Context, msgs []store.Message) ([]MessageView, error) {
	var ids []string
	for _, m := range msgs {
		ids = append(append(ids, m.AuthorID), m.Mentions...)
		if m.DeletedBy != nil {
			ids = append(ids, *m.DeletedBy)
		}
	}
	reactions, err := s.q.ReactionsOfMessages(ctx, messageIDs(msgs))
	if err != nil {
		return nil, err
	}
	for _, r := range reactions {
		ids = append(ids, r.ActorID)
	}
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]MessageView, len(msgs))
	byMessage := map[string][]ReactionView{}
	for _, r := range reactions {
		list := byMessage[r.MessageID]
		if n := len(list); n == 0 || list[n-1].Emoji != r.Emoji {
			list = append(list, ReactionView{Emoji: r.Emoji})
		}
		list[len(list)-1].Actors = append(list[len(list)-1].Actors, profiles[r.ActorID])
		byMessage[r.MessageID] = list
	}
	for i, m := range msgs {
		var via eventstore.Via
		_ = json.Unmarshal(m.Via, &via)
		var attached []cards.Card
		if err := json.Unmarshal(m.Cards, &attached); err != nil {
			return nil, err
		}
		var answers *AnswerRef
		if len(m.Answers) > 0 {
			answers = &AnswerRef{}
			if err := json.Unmarshal(m.Answers, answers); err != nil || answers.AskID == "" {
				answers = nil
			}
		}
		out[i] = MessageView{
			Answers: answers, Message: m, Author: profiles[m.AuthorID], Mentions: pick(profiles, m.Mentions), Cards: attached, Via: via,
			Reactions: byMessage[m.ID],
		}
		if m.DeletedBy != nil {
			by := profiles[*m.DeletedBy]
			out[i].DeletedBy = &by
		}
	}
	return out, nil
}

// Messages returns messages by id, skipping unknown ids. It doesn't check visibility: callers (the inbox) only ask
// for messages the actor was addressed in.
func (s *Service) Messages(ctx context.Context, ids []string) ([]MessageView, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	msgs, err := s.q.MessagesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	return s.messageViews(ctx, msgs)
}

func pick(profiles map[string]auth.Profile, ids []string) []auth.Profile {
	if len(ids) == 0 {
		return nil
	}
	out := make([]auth.Profile, len(ids))
	for i, id := range ids {
		out[i] = profiles[id]
	}
	return out
}

// resolve looks profiles up and fills gaps (e.g. a deleted actor) with the bare id.
func (s *Service) resolve(ctx context.Context, ids []string) (map[string]auth.Profile, error) {
	profiles, err := s.directory.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, ok := profiles[id]; !ok {
			profiles[id] = auth.Profile{Kind: "system", ID: id, Handle: id, DisplayName: id}
		}
	}
	return profiles, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func messageIDs(msgs []store.Message) []string {
	ids := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = m.ID
	}
	return ids
}
