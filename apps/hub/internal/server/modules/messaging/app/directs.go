package app

import (
	"context"
	"errors"
	"math"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// resolveDirect finds a direct conversation by id.
func resolveDirect(ctx context.Context, q *store.Queries, id string) (store.Space, error) {
	sp, err := q.SpaceByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindDirect) {
		return store.Space{}, domain.ErrConversationNotFound
	}
	return sp, err
}

func directState(ctx context.Context, q *store.Queries, sp store.Space) (domain.Direct, error) {
	rows, err := q.Participants(ctx, []string{sp.ID})
	if err != nil {
		return domain.Direct{}, err
	}
	d := domain.Direct{Exists: true, ID: sp.ID, Participants: make([]string, len(rows))}
	for i, r := range rows {
		d.Participants[i] = r.ActorID
	}
	return d, nil
}

// partyOf is p as domain.ResolveDirect knows it: a personal agent with the person it acts for. A profile that isn't
// found is a party without an owner, with the id it has (none), which the caller never gets to use.
func partyOf(p auth.Profile, handle string) domain.Party {
	party := domain.Party{ID: p.ID, Handle: handle}
	if p.OnBehalfOf != nil {
		party.OwnerID = p.OnBehalfOf.ID
	}
	return party
}

// StartDirect starts a direct conversation between the actor and the people and agents named by handles,
// or returns the one with exactly these participants (created is then false). An agent counts as its owner
// (ADR-0008, #833): Anna's agent writing to Bob gets the conversation of Anna and Bob.
func (s *Service) StartDirect(ctx context.Context, a auth.Actor, idemKey string, handles []string) (view DirectView, created bool, err error) {
	normalized := make([]string, len(handles))
	for i, h := range handles {
		normalized[i] = domain.NormalizeHandle(h)
	}
	found, err := s.directory.ProfilesByHandle(ctx, normalized)
	if err != nil {
		return DirectView{}, false, err
	}
	resolved := make(map[string]domain.Party, len(found))
	for h, p := range found {
		resolved[h] = partyOf(p, h)
	}
	creator, err := s.directory.Profiles(ctx, []string{a.ID})
	if err != nil {
		return DirectView{}, false, err
	}
	participants, err := domain.ResolveDirect(partyOf(creator[a.ID], ""), normalized, resolved)
	if err != nil {
		return DirectView{}, false, err
	}
	type started struct {
		ID      string `json:"id"`
		Created bool   `json:"created"`
	}
	id := kernel.NewID("spc")
	cmd := a.Command("create_direct_conversation", idemKey, eventstore.HashRequest(normalized))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[started], error) {
		existing := domain.Direct{}
		found, err := store.New(tx).DirectWithParticipants(ctx, store.DirectWithParticipantsParams{MemberID: participants[0], Participants: participants})
		switch {
		case err == nil:
			existing = domain.Direct{Exists: true, ID: found, Participants: participants}
		case !errors.Is(err, pgx.ErrNoRows):
			return eventstore.Decision[started]{}, err
		}
		events, err := domain.StartDirect(existing, id, a.ID, participants)
		if err != nil {
			return eventstore.Decision[started]{}, err
		}
		if existing.Exists {
			return eventstore.Decision[started]{Result: started{ID: existing.ID}}, nil
		}
		return eventstore.Decision[started]{Events: toEvents("space:"+id, events), Result: started{ID: id, Created: true}}, nil
	})
	if err != nil {
		return DirectView{}, false, err
	}
	view, err = s.Direct(ctx, a, out.Result.ID)
	return view, out.Result.Created, err
}

// Direct returns a direct conversation if the actor can see it, and conversation_not_found otherwise.
func (s *Service) Direct(ctx context.Context, a auth.Actor, id string) (DirectView, error) {
	sp, err := resolveDirect(ctx, s.q, id)
	if err != nil {
		return DirectView{}, err
	}
	d, err := directState(ctx, s.q, sp)
	if err != nil {
		return DirectView{}, err
	}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return DirectView{}, err
	}
	if !d.VisibleTo(unit) {
		return DirectView{}, domain.ErrConversationNotFound
	}
	views, err := s.directViews(ctx, a, []store.Space{sp})
	if err != nil {
		return DirectView{}, err
	}
	return views[0], nil
}

// ListDirect returns the direct conversations the actor can see, most recent activity first.
// The cursor is an activity seq.
func (s *Service) ListDirect(ctx context.Context, a auth.Actor, after string, limit int) ([]DirectView, string, error) {
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	unit, err := s.unit(ctx, a)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListDirect(ctx, store.ListDirectParams{BeforeSeq: before, Unit: unit, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].LastSeq, 10)
	}
	if a.Session.Filtered() { // a session token lists what the trigger sees too (ADR-0034 Amendment 1); a short page is fine
		var kept []store.Space
		for _, sp := range rows {
			ok, err := s.visibleToAgentAndTrigger(ctx, sp, a)
			if err != nil {
				return nil, "", err
			}
			if ok {
				kept = append(kept, sp)
			}
		}
		rows = kept
	}
	views, err := s.directViews(ctx, a, rows)
	return views, next, err
}

func (s *Service) directViews(ctx context.Context, a auth.Actor, spaces []store.Space) ([]DirectView, error) {
	spaceIDs := make([]string, len(spaces))
	actorIDs := make([]string, 0, len(spaces))
	for i, sp := range spaces {
		spaceIDs[i] = sp.ID
		actorIDs = append(actorIDs, sp.CreatedBy)
	}
	rows, err := s.q.Participants(ctx, spaceIDs)
	if err != nil {
		return nil, err
	}
	bySpace := make(map[string][]string, len(spaces))
	for _, r := range rows {
		bySpace[r.SpaceID] = append(bySpace[r.SpaceID], r.ActorID)
		actorIDs = append(actorIDs, r.ActorID)
	}
	profiles, err := s.resolve(ctx, actorIDs)
	if err != nil {
		return nil, err
	}
	starred, err := s.starred(ctx, a, spaceIDs)
	if err != nil {
		return nil, err
	}
	out := make([]DirectView, len(spaces))
	for i, sp := range spaces {
		out[i] = DirectView{Space: sp, Participants: pick(profiles, bySpace[sp.ID]), CreatedBy: profiles[sp.CreatedBy], Starred: starred[sp.ID]}
	}
	return out, nil
}
