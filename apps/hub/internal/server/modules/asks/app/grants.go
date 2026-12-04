package app

import (
	"context"
	"errors"
	"math"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// GrantView is a thread grant (#156) with its agent and sender resolved.
type GrantView struct {
	Grant  store.WakeGrant
	Agent  auth.Profile
	Sender auth.Profile
}

// grantEvent gives a thread grant's events the owner's scope: only the owner sees their agent's grants (ADR-0027).
func grantEvent(grantID, ownerID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "wake_grant:" + grantID, Scope: OwnerScope(ownerID), Data: e}
}

// wakeContextOfRow is what the wake ask row is about.
func wakeContextOfRow(row store.Ask) domain.WakeContext {
	return domain.WakeContext{
		AgentID: deref(row.WakeAgentID), Mode: deref(row.WakeMode), ItemID: deref(row.WakeItemID), ThreadID: deref(row.WakeThreadID),
		TriggerAuthorID: deref(row.WakeTriggerAuthorID),
	}
}

// Grants returns the person's thread grants that still count (neither revoked nor expired), newest first. The cursor
// is a seq. Owner-only: the caller checked the person token.
func (s *Service) Grants(ctx context.Context, a auth.Actor, after string, limit int) ([]GrantView, string, error) {
	before := int64(math.MaxInt64)
	if after != "" {
		n, err := strconv.ParseInt(after, 10, 64)
		if err != nil || n <= 0 {
			return nil, "", errInvalidCursor
		}
		before = n
	}
	rows, err := s.q.ActiveGrantsOf(ctx, store.ActiveGrantsOfParams{OwnerID: a.UserID, Now: s.Clock.Now(), BeforeSeq: before, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.AgentID, r.SenderID)
	}
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return nil, "", err
	}
	out := make([]GrantView, len(rows))
	for i, r := range rows {
		out[i] = GrantView{Grant: r, Agent: profiles[r.AgentID], Sender: profiles[r.SenderID]}
	}
	return out, next, nil
}

// RevokeGrant revokes one of the person's thread grants: the sender's next follow-up asks again. Revoking a revoked
// or expired grant changes nothing. Owner-only: the caller checked the person token.
func (s *Service) RevokeGrant(ctx context.Context, a auth.Actor, grantID string) error {
	now := s.Clock.Now()
	_, err := eventstore.Execute(ctx, s.events, a.Command("revoke_wake_grant", "", ""),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			var g domain.Grant
			switch row, err := store.New(tx).LockGrant(ctx, grantID); {
			case err == nil:
				g = toGrant(row)
			case !errors.Is(err, pgx.ErrNoRows):
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.RevokeGrant(g, a.UserID, now)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			out := make([]eventstore.NewEvent, len(events))
			for i, e := range events {
				out[i] = grantEvent(grantID, a.UserID, e)
			}
			return eventstore.Decision[string]{Events: out, Result: grantID}, nil
		})
	return err
}
