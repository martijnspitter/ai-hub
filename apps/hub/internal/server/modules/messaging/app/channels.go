package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func (s *Service) notifyChannels(ctx context.Context, a auth.Actor, views []ChannelView) error {
	if err := s.markRemovedChannelRepos(ctx, views); err != nil {
		return err
	}
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.Space.ID
	}
	starred, err := s.starred(ctx, a, ids)
	if err != nil {
		return err
	}
	for i := range views {
		views[i].Starred = starred[views[i].Space.ID]
	}
	modes, err := s.notifyModes(ctx, a, ids)
	if err != nil || modes == nil {
		return err
	}
	for i := range views {
		views[i].Notify = modes[views[i].Space.ID]
	}
	return nil
}

func (s *Service) markRemovedChannelRepos(ctx context.Context, views []ChannelView) error {
	repos := make([]string, len(views))
	for i, v := range views {
		repos[i] = v.Space.Repo
	}
	gone, err := s.removedOrgRepos(ctx, repos)
	for i := range views {
		views[i].RepoRemoved = gone[views[i].Space.Repo]
	}
	return err
}

// resolveChannel finds a channel by id (spc_…) or name.
func resolveChannel(ctx context.Context, q *store.Queries, ref string) (store.Space, error) {
	var (
		sp  store.Space
		err error
	)
	if kernel.HasPrefix(ref, "spc") {
		sp, err = q.SpaceByID(ctx, ref)
	} else {
		name, nerr := domain.NormalizeChannelName(ref)
		if nerr != nil {
			return store.Space{}, domain.ErrChannelNotFound
		}
		sp, err = q.ChannelByName(ctx, &name)
	}
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindChannel) {
		return store.Space{}, domain.ErrChannelNotFound
	}
	return sp, err
}

func channelState(ctx context.Context, q *store.Queries, sp store.Space, actorID string) (domain.Channel, error) {
	member, err := q.IsMember(ctx, store.IsMemberParams{SpaceID: sp.ID, ActorID: actorID})
	return domain.Channel{Exists: true, ID: sp.ID, ActorMember: member, Repo: sp.Repo}, err
}

// CreateChannel creates a channel and joins the actor to it.
func (s *Service) CreateChannel(ctx context.Context, a auth.Actor, idemKey, name, topic, repo string) (ChannelView, error) {
	id := kernel.NewID("spc")
	cmd := a.Command("create_channel", idemKey, eventstore.HashRequest(name, topic, repo))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		repo, err := s.checkRepo(ctx, tx, repo)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		taken := false
		if norm, nerr := domain.NormalizeChannelName(name); nerr == nil {
			_, err := q.ChannelByName(ctx, &norm)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			taken = err == nil
		}
		events, err := domain.CreateChannel(taken, id, name, topic, repo, a.ID)
		return decision(orgScope, events, err, id)
	})
	if db.IsUniqueViolation(err) {
		return ChannelView{}, kernel.Conflict("channel_name_taken", "a channel with this name was just created", "Join it, or pick another name.")
	}
	if err != nil {
		return ChannelView{}, err
	}
	return s.Channel(ctx, a, out.Result)
}

// SetRepo sets the repo of a channel (or with "" clears it, #291). Any member may.
func (s *Service) SetRepo(ctx context.Context, a auth.Actor, idemKey, ref, repo string) (ChannelView, error) {
	out, err := eventstore.Execute(ctx, s.events, a.Command("set_channel_repo", idemKey, eventstore.HashRequest(ref, repo)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			sp, err := resolveChannel(ctx, q, ref)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			c, err := channelState(ctx, q, sp, a.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if c.ActorMember { // a non-member is refused by the domain before the repo is looked at
				if repo, err = s.checkRepo(ctx, tx, repo); err != nil {
					return eventstore.Decision[string]{}, err
				}
			}
			events, err := domain.SetChannelRepo(c, a.ID, repo)
			return decision(orgScope, events, err, sp.ID)
		})
	if err != nil {
		return ChannelView{}, err
	}
	return s.Channel(ctx, a, out.Result)
}

// Join adds the actor to the channel.
func (s *Service) Join(ctx context.Context, a auth.Actor, idemKey, ref string) (ChannelView, error) {
	return s.membership(ctx, a, "join_channel", idemKey, ref, domain.Join)
}

// Leave removes the actor from the channel.
func (s *Service) Leave(ctx context.Context, a auth.Actor, idemKey, ref string) (ChannelView, error) {
	return s.membership(ctx, a, "leave_channel", idemKey, ref, domain.Leave)
}

func (s *Service) membership(ctx context.Context, a auth.Actor, op, idemKey, ref string, decide func(domain.Channel, string) ([]kernel.Event, error)) (ChannelView, error) {
	out, err := eventstore.Execute(ctx, s.events, a.Command(op, idemKey, eventstore.HashRequest(ref)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			sp, err := resolveChannel(ctx, q, ref)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			c, err := channelState(ctx, q, sp, a.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := decide(c, a.ID)
			return decision(orgScope, events, err, sp.ID)
		})
	if err != nil {
		return ChannelView{}, err
	}
	return s.Channel(ctx, a, out.Result)
}

// Channel returns a channel as the actor sees it.
func (s *Service) Channel(ctx context.Context, a auth.Actor, ref string) (ChannelView, error) {
	sp, err := resolveChannel(ctx, s.q, ref)
	if err != nil {
		return ChannelView{}, err
	}
	row, err := s.q.ChannelView(ctx, store.ChannelViewParams{ActorID: a.ID, ID: sp.ID})
	if err != nil {
		return ChannelView{}, err
	}
	views, err := s.channelViews(ctx, []store.ListChannelsRow{{Space: row.Space, MemberCount: row.MemberCount, IsMember: row.IsMember}})
	if err != nil {
		return ChannelView{}, err
	}
	if err := s.notifyChannels(ctx, a, views); err != nil {
		return ChannelView{}, err
	}
	return views[0], nil
}

// ListChannels returns channels by name, after the cursor (a channel name).
func (s *Service) ListChannels(ctx context.Context, a auth.Actor, after string, limit int) ([]ChannelView, string, error) {
	rows, err := s.q.ListChannels(ctx, store.ListChannelsParams{ActorID: a.ID, After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = deref(rows[len(rows)-1].Space.Name)
	}
	views, err := s.channelViews(ctx, rows)
	if err != nil {
		return nil, "", err
	}
	return views, next, s.notifyChannels(ctx, a, views)
}

// MemberChannels returns the channels the actor is a member of, by name.
func (s *Service) MemberChannels(ctx context.Context, a auth.Actor) ([]ChannelView, error) {
	rows, err := s.q.ListMemberChannels(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	channels := make([]store.ListChannelsRow, len(rows))
	for i, r := range rows {
		channels[i] = store.ListChannelsRow{Space: r.Space, MemberCount: r.MemberCount, IsMember: true}
	}
	views, err := s.channelViews(ctx, channels)
	if err != nil {
		return nil, err
	}
	return views, s.notifyChannels(ctx, a, views)
}

func (s *Service) channelViews(ctx context.Context, rows []store.ListChannelsRow) ([]ChannelView, error) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.Space.CreatedBy
	}
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]ChannelView, len(rows))
	for i, r := range rows {
		out[i] = ChannelView{Space: r.Space, MemberCount: int(r.MemberCount), IsMember: r.IsMember, CreatedBy: profiles[r.Space.CreatedBy]}
	}
	return out, nil
}
