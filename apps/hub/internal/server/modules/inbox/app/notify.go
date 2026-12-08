package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Notification settings (#295): muting and following channels and threads. The settings are the actor's own: a
// person's and their agent's are separate (ADR-0027), and only the actor's unit sees their events (ADR-0005). They
// change which items the policy creates, never what is visible. A thread's ref resolves through messaging, so a
// thread the actor can't see is not found (ADR-0007).

// Notify is one actor's setting for a channel or a thread.
type Notify struct {
	TargetID string // the channel's space id or the thread's id
	Kind     string // "space" or "thread"
	Mode     string // one of domain.Modes
}

// SetChannelNotify sets the actor's mode for the channel (id or name).
func (s *Service) SetChannelNotify(ctx context.Context, a auth.Actor, idemKey, ref, mode string) (Notify, error) {
	if s.threads.ChannelID == nil {
		return Notify{}, errors.New("inbox: notification settings need WithThreadReads")
	}
	id, err := s.threads.ChannelID(ctx, a, ref)
	if err != nil {
		return Notify{}, err
	}
	return s.setNotify(ctx, a, "set_channel_notify", idemKey, id, "space", mode, domain.SetSpaceMode)
}

// SetThreadNotify sets the actor's mode for the thread that ref (any message in it) belongs to.
func (s *Service) SetThreadNotify(ctx context.Context, a auth.Actor, idemKey, ref, mode string) (Notify, error) {
	if s.threads.ThreadID == nil {
		return Notify{}, errors.New("inbox: notification settings need WithThreadReads")
	}
	id, err := s.threads.ThreadID(ctx, a, ref)
	if err != nil {
		return Notify{}, err
	}
	return s.setNotify(ctx, a, "set_thread_notify", idemKey, id, "thread", mode, domain.SetThreadMode)
}

func (s *Service) setNotify(ctx context.Context, a auth.Actor, op, idemKey, id, kind, mode string,
	decide func(actorID, targetID, current, mode string) ([]kernel.Event, error),
) (Notify, error) {
	_, err := eventstore.Execute(ctx, s.events, a.Command(op, idemKey, eventstore.HashRequest(id, mode)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			current, err := store.New(tx).NotifyModeOf(ctx, store.NotifyModeOfParams{ActorID: a.ID, TargetID: id})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := decide(a.ID, id, current, mode)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				out[i] = eventstore.NewEvent{Subject: "notify:" + a.ID, Scope: auth.ActorScope(a.ID), Data: e}
			}
			return eventstore.Decision[string]{Events: out, Result: id}, nil
		})
	if err != nil {
		return Notify{}, err
	}
	return Notify{TargetID: id, Kind: kind, Mode: mode}, nil
}

// NotifyModes returns the actor's own mode for each of the channels or threads (ids), normal for those without a
// setting. The views of channels and threads carry it.
func (s *Service) NotifyModes(ctx context.Context, actorID string, ids []string) (map[string]string, error) {
	out := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.NotifyModesOf(ctx, store.NotifyModesOfParams{ActorID: actorID, TargetIds: ids})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.TargetID] = r.Mode
	}
	return out, nil
}
