// Package app implements the messaging use cases: channels, threads and messages.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/internal/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/internal/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/internal/platform/auth"
	"github.com/martijnspitter/ai-hub/internal/platform/db"
	"github.com/martijnspitter/ai-hub/internal/platform/eventstore"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Service is the messaging module's application service.
type Service struct {
	events   *eventstore.Store
	q        *store.Queries
	profiles auth.Profiles
}

// New creates the service. profiles resolves authors (implemented by the identity module).
func New(events *eventstore.Store, pool *pgxpool.Pool, profiles auth.Profiles) *Service {
	return &Service{events: events, q: store.New(pool), profiles: profiles}
}

// ChannelView is a channel as one actor sees it.
type ChannelView struct {
	Space       store.Space
	MemberCount int
	IsMember    bool
	CreatedBy   auth.Profile
}

// MessageView is a message with its author resolved.
type MessageView struct {
	Message store.Message
	Author  auth.Profile
	Via     eventstore.Via
}

// ThreadView is a thread with its root message.
type ThreadView struct {
	Thread      store.Thread
	ChannelName string
	Root        MessageView
}

// ErrThreadNotFound is returned for unknown threads or messages.
var ErrThreadNotFound = kernel.NotFound("thread_not_found", "no thread or message with this id",
	"List a channel's threads with GET /v1/channels/{channel}/threads (hub read <channel>).")

var errInvalidCursor = kernel.Invalid("invalid_cursor", "the cursor is not valid", "Pass next_cursor from the previous page unchanged.")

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
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != "channel") {
		return store.Space{}, domain.ErrChannelNotFound
	}
	return sp, err
}

func channelState(ctx context.Context, q *store.Queries, sp store.Space, actorID string) (domain.Channel, error) {
	member, err := q.IsMember(ctx, store.IsMemberParams{SpaceID: sp.ID, ActorID: actorID})
	return domain.Channel{Exists: true, ID: sp.ID, ActorMember: member}, err
}

// toEvents gives each event its aggregate subject; channels are visible to the whole org (ADR-0007).
func toEvents(events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		var subject string
		switch ev := e.(type) {
		case domain.ChannelCreated:
			subject = "space:" + ev.SpaceID
		case domain.MemberJoined:
			subject = "space:" + ev.SpaceID
		case domain.MemberLeft:
			subject = "space:" + ev.SpaceID
		case domain.MessagePosted:
			subject = "thread:" + ev.ThreadID
		}
		out[i] = eventstore.NewEvent{Subject: subject, Scope: "org", Data: e}
	}
	return out
}

func decision(events []kernel.Event, err error, result string) (eventstore.Decision[string], error) {
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	return eventstore.Decision[string]{Events: toEvents(events), Result: result}, nil
}

// CreateChannel creates a channel and joins the actor to it.
func (s *Service) CreateChannel(ctx context.Context, a auth.Actor, idemKey, name, topic string) (ChannelView, error) {
	id := kernel.NewID("spc")
	cmd := a.Command("create_channel", idemKey, eventstore.HashRequest(name, topic))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		taken := false
		if norm, nerr := domain.NormalizeChannelName(name); nerr == nil {
			_, err := q.ChannelByName(ctx, &norm)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			taken = err == nil
		}
		events, err := domain.CreateChannel(taken, id, name, topic, a.ID)
		return decision(events, err, id)
	})
	if db.IsUniqueViolation(err) {
		return ChannelView{}, kernel.Conflict("channel_name_taken", "a channel with this name was just created", "Join it, or pick another name.")
	}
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
			return decision(events, err, sp.ID)
		})
	if err != nil {
		return ChannelView{}, err
	}
	return s.Channel(ctx, a, out.Result)
}

// Post starts a thread in a channel.
func (s *Service) Post(ctx context.Context, a auth.Actor, idemKey, ref, body string) (MessageView, error) {
	id := kernel.NewID("msg")
	out, err := eventstore.Execute(ctx, s.events, a.Command("post_message", idemKey, eventstore.HashRequest(ref, body)),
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
			events, err := domain.Post(c, a.ID, id, body)
			return decision(events, err, id)
		})
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// Reply adds a message to the thread that ref (any message in it) belongs to.
func (s *Service) Reply(ctx context.Context, a auth.Actor, idemKey, ref, body string) (MessageView, error) {
	id := kernel.NewID("msg")
	out, err := eventstore.Execute(ctx, s.events, a.Command("reply_to_thread", idemKey, eventstore.HashRequest(ref, body)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			m, err := q.MessageByID(ctx, ref)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, ErrThreadNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			sp, err := q.SpaceByID(ctx, m.SpaceID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			c, err := channelState(ctx, q, sp, a.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Reply(c, m.ThreadID, a.ID, id, body)
			return decision(events, err, id)
		})
	if err != nil {
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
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
	return views, next, err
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
	return s.channelViews(ctx, channels)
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

// ListThreads returns a channel's threads, most recent activity first. The cursor is an activity seq.
func (s *Service) ListThreads(ctx context.Context, ref, after string, limit int) ([]ThreadView, string, error) {
	sp, err := resolveChannel(ctx, s.q, ref)
	if err != nil {
		return nil, "", err
	}
	before := int64(math.MaxInt64)
	if after != "" {
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	rows, err := s.q.ListThreads(ctx, store.ListThreadsParams{SpaceID: sp.ID, BeforeSeq: before, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Thread.LastSeq, 10)
	}
	msgs := make([]store.Message, len(rows))
	for i, r := range rows {
		msgs[i] = r.Message
	}
	roots, err := s.messageViews(ctx, msgs)
	if err != nil {
		return nil, "", err
	}
	out := make([]ThreadView, len(rows))
	for i, r := range rows {
		out[i] = ThreadView{Thread: r.Thread, ChannelName: deref(r.ChannelName), Root: roots[i]}
	}
	return out, next, nil
}

// Thread returns the thread ref (any message in it) belongs to, and its messages after the cursor (a seq).
func (s *Service) Thread(ctx context.Context, ref, after string, limit int) (ThreadView, []MessageView, string, error) {
	m, err := s.q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return ThreadView{}, nil, "", ErrThreadNotFound
	}
	if err != nil {
		return ThreadView{}, nil, "", err
	}
	var afterSeq int64
	if after != "" {
		if afterSeq, err = strconv.ParseInt(after, 10, 64); err != nil {
			return ThreadView{}, nil, "", errInvalidCursor
		}
	}
	row, err := s.q.ThreadView(ctx, m.ThreadID)
	if err != nil {
		return ThreadView{}, nil, "", err
	}
	rows, err := s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: m.ThreadID, AfterSeq: afterSeq, MaxRows: int32(limit + 1)})
	if err != nil {
		return ThreadView{}, nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	views, err := s.messageViews(ctx, append([]store.Message{row.Message}, rows...))
	if err != nil {
		return ThreadView{}, nil, "", err
	}
	return ThreadView{Thread: row.Thread, ChannelName: deref(row.ChannelName), Root: views[0]}, views[1:], next, nil
}

// Message returns one message.
func (s *Service) Message(ctx context.Context, id string) (MessageView, error) {
	m, err := s.q.MessageByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return MessageView{}, ErrThreadNotFound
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
	ids := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = m.AuthorID
	}
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]MessageView, len(msgs))
	for i, m := range msgs {
		var via eventstore.Via
		_ = json.Unmarshal(m.Via, &via)
		out[i] = MessageView{Message: m, Author: profiles[m.AuthorID], Via: via}
	}
	return out, nil
}

// resolve looks profiles up and fills gaps (e.g. a deleted actor) with the bare id.
func (s *Service) resolve(ctx context.Context, ids []string) (map[string]auth.Profile, error) {
	profiles, err := s.profiles.Profiles(ctx, ids)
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
