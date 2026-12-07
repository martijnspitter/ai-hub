package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ErrUserVersionMismatch is a set_me whose If-Match is stale.
var ErrUserVersionMismatch = kernel.PreconditionFailed("user_version_mismatch", "your profile changed since you read it",
	"Read it again (GET /v1/me) and send the current user version as If-Match.")

// SetMe changes the actor's own display name (#402); ifMatch is the version the caller read. The handler refuses
// anything but a person token (x-person-only): an agent never renames its owner. It returns the identity as it is now
// and the seq of the last event written (0 when nothing changed). The handle never changes.
func (s *Service) SetMe(ctx context.Context, a auth.Actor, idemKey string, ifMatch int, displayName string) (Me, int64, error) {
	out, err := eventstore.Execute(ctx, s.events, a.Command("set_me", idemKey, eventstore.HashRequest(ifMatch, displayName)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			// If-Match is checked against the version as it will be at the append: two renames can't both pass.
			if err := eventstore.LockAppends(ctx, tx); err != nil {
				return eventstore.Decision[string]{}, err
			}
			u, err := store.New(tx).UserByID(ctx, a.UserID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if int(u.Version) != ifMatch {
				return eventstore.Decision[string]{}, ErrUserVersionMismatch
			}
			events, err := domain.SetUserName(u.ID, u.DisplayName, displayName)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: identityEvents(events)}, nil
		})
	if err != nil {
		return Me{}, 0, err
	}
	me, err := s.Me(ctx, a)
	return me, out.LastSeq, err
}
