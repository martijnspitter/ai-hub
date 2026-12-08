// Package app implements the messaging use cases: channels, direct conversations, threads and messages.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Service is the messaging module's application service.
type Service struct {
	events     *eventstore.Store
	q          *store.Queries
	db         store.DBTX
	directory  auth.Directory
	admins     Admins
	limits     Limits // agents' loop guard limits; nil: the defaults
	copies     ContentCopies
	sessions   SessionModes // nil: no write has a known session mode
	repos      KnownRepos
	txHandles  TxHandles
	logger     *slog.Logger
	askReplies AskReplies         // nil: replies never touch asks
	seenOf     func() SeenSeqs    // nil: `since=me` only counts the actor's own replies
	notifyOf   func() NotifyModes // nil: views carry no notification mode
	openWork   []OpenWork         // nil: nothing is ever open in a thread but its messages
	clock      kernel.Clock
}

// SeenSeqs tells how far an actor has taken in a thread through their inbox (#285). The inbox module implements it.
type SeenSeqs interface {
	// SeenSeq is the seq of the last message in the thread the actor acknowledged or completed an inbox item for; 0 for none.
	SeenSeq(ctx context.Context, actorID, threadID string) (int64, error)
}

// WithSeenSeqs lets `since=me` count a message the actor acknowledged, not only the ones they replied with.
func WithSeenSeqs(f func() SeenSeqs) Option {
	return func(s *Service) { s.seenOf = f }
}

// NotifyModes tells an actor's own mute or follow setting for channels and threads (#295). The inbox module implements it.
type NotifyModes interface {
	// NotifyModes returns the mode of each id (a channel's space id or a thread's id) the actor set; ids without a setting are normal.
	NotifyModes(ctx context.Context, actorID string, ids []string) (map[string]string, error)
}

// WithNotifyModes lets channel and thread views carry the caller's own notification mode.
func WithNotifyModes(f func() NotifyModes) Option {
	return func(s *Service) { s.notifyOf = f }
}

// notifyModes returns the actor's mode for each id; empty when views carry none.
func (s *Service) notifyModes(ctx context.Context, a auth.Actor, ids []string) (map[string]string, error) {
	if s.notifyOf == nil || len(ids) == 0 {
		return nil, nil
	}
	return s.notifyOf().NotifyModes(ctx, a.ID, ids)
}

func (s *Service) notifyChannels(ctx context.Context, a auth.Actor, views []ChannelView) error {
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.Space.ID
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

func (s *Service) notifyThreads(ctx context.Context, a auth.Actor, views []ThreadView) error {
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.Thread.ID
	}
	modes, err := s.notifyModes(ctx, a, ids)
	if err != nil || modes == nil {
		return err
	}
	for i := range views {
		views[i].Notify = modes[views[i].Thread.ID]
	}
	return nil
}

// ContentCopies are other modules' copies of what a message said, such as an ask's question (#117). Deleting the
// message redacts them too, and they may forbid editing it (#128). The asks module implements it (asksapp.TxAsks).
type ContentCopies interface {
	// Redactions locks the copies of messageID's content through the command's transaction (before the append
	// lock) and returns the redactions that blank them in the log.
	Redactions(ctx context.Context, tx pgx.Tx, messageID string) ([]eventstore.Redaction, error)
	// CheckEdit locks the copies of messageID's content like Redactions and says whether they forbid editing it:
	// refused is the domain error to return, e.g. while it is the question of an open ask.
	CheckEdit(ctx context.Context, tx pgx.Tx, messageID string) (refused, err error)
}

// AskReplies are what a person's reply in a thread does to the asks in it (#271). The asks module implements it
// (asksapp.TxAsks); both run in the reply's transaction and return the events to append with it.
type AskReplies interface {
	// AnswerByReply makes the reply (messageID, body) the answer of the open text ask askID, which must be for
	// actorID and asked in threadID. It returns the reference the reply carries to the ask it answers (#341).
	AnswerByReply(ctx context.Context, tx pgx.Tx, actorID, askID, threadID, body string) ([]eventstore.NewEvent, AnswerRef, error)
	// CompleteByReply marks actorID's inbox item of the newest open choice or approve ask for them in threadID done
	// (the ask stays open); it does nothing when there is none.
	CompleteByReply(ctx context.Context, tx pgx.Tx, actorID, threadID string) ([]eventstore.NewEvent, error)
}

// WithAskReplies lets a person's reply in a thread answer or respond to an ask in it.
func WithAskReplies(r AskReplies) Option { return func(s *Service) { s.askReplies = r } }

// SessionModes tells which session of the agent runs a turn in a thread, and in which mode (#184). The sessions module
// implements it. The mode comes from the hub's record of the session, so no client can claim one.
type SessionModes interface {
	HeldMode(ctx context.Context, a auth.Actor, ref string) (sessionID, mode string)
}

// WithSessionModes records the mode of the session an agent replies from in the message's provenance (via.mode).
func WithSessionModes(m SessionModes) Option { return func(s *Service) { s.sessions = m } }

// KnownRepos tells whether the hub knows a repo (a normalised remote some runner reported, ADR-0013). The identity
// module implements it (identityapp.TxRepos); it is read in the command's transaction.
type KnownRepos interface {
	KnownRepo(ctx context.Context, tx pgx.Tx, repo string) (bool, error)
}

// TxHandles resolves handles to profiles in the command's transaction, so a mention sees the same snapshot as the
// decision that carries it. The identity module implements it (identityapp.TxActors).
type TxHandles interface {
	ProfilesByHandle(ctx context.Context, tx pgx.Tx, handles []string) (map[string]auth.Profile, error)
}

// WithTxHandles resolves mentions through the command's transaction; without it they resolve through the directory,
// outside the transaction.
func WithTxHandles(h TxHandles) Option { return func(s *Service) { s.txHandles = h } }

// WithLogger sets where the service reports what it can't return to its caller (default: nowhere).
func WithLogger(l *slog.Logger) Option { return func(s *Service) { s.logger = l } }

// WithKnownRepos makes channels and threads accept only repos the hub knows; without it only the form is checked.
func WithKnownRepos(r KnownRepos) Option { return func(s *Service) { s.repos = r } }

// checkRepo is domain.CheckRepo, and the repo must be one the hub knows (#291): 422 unknown_repo otherwise.
func (s *Service) checkRepo(ctx context.Context, tx pgx.Tx, repo string) (string, error) {
	repo, err := domain.CheckRepo(repo)
	if err != nil || repo == "" || s.repos == nil {
		return repo, err
	}
	known, err := s.repos.KnownRepo(ctx, tx, repo)
	if err != nil {
		return "", err
	}
	if !known {
		return "", domain.ErrUnknownRepo
	}
	return repo, nil
}

// withSession adds the agent's session and its mode to a command's provenance, when the hub knows one for ref's thread.
func (s *Service) withSession(ctx context.Context, a auth.Actor, ref string, cmd eventstore.Command) eventstore.Command {
	if s.sessions == nil || a.Session != nil { // a session token already carries its session's provenance
		return cmd
	}
	cmd.Via.SessionID, cmd.Via.Mode = s.sessions.HeldMode(ctx, a, ref)
	return cmd
}

// Admins tells whether an actor is an admin of the hub, acting as themselves. The identity module implements it.
type Admins interface {
	IsAdmin(ctx context.Context, a auth.Actor) (bool, error)
}

// New creates the service. directory resolves authors, mentions and units, admins tells admins apart (both
// implemented by the identity module); copies are other modules' copies of message content (nil: none).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, admins Admins, copies ContentCopies, opts ...Option) *Service {
	s := &Service{
		events: events, q: store.New(pool), db: pool, directory: directory, admins: admins, copies: copies,
		clock: kernel.SystemClock{}, logger: slog.New(slog.DiscardHandler),
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// ChannelView is a channel as one actor sees it.
type ChannelView struct {
	Space       store.Space
	MemberCount int
	IsMember    bool
	CreatedBy   auth.Profile
	Notify      string // the caller's own mute or follow setting (#295); empty when views carry none
}

// MessageView is a message with its author and mentions resolved.
type MessageView struct {
	Message   store.Message
	Author    auth.Profile
	Mentions  []auth.Profile
	Cards     []cards.Card
	Answers   *AnswerRef // the ask this message answers (#341)
	Via       eventstore.Via
	DeletedBy *auth.Profile // a tombstone: who deleted the message (#99)
	Reactions []ReactionView
}

// ReactionView is one emoji on a message and who reacted with it (#300).
type ReactionView struct {
	Emoji  string
	Actors []auth.Profile
}

// ThreadView is a thread with its root message.
type ThreadView struct {
	Thread       store.Thread
	Kind         string // "channel" or "direct"
	ChannelName  string
	Participants []auth.Profile // direct conversations only
	Root         MessageView
	// NothingOpen is the derived suggestion to close (#287): the thread is open and nothing is open in it (domain.NothingOpen).
	NothingOpen bool
	Notify      string // the caller's own setting for the thread (#295); empty when views carry none
}

// DirectView is a direct conversation with its participants resolved.
type DirectView struct {
	Space        store.Space
	Participants []auth.Profile
	CreatedBy    auth.Profile
}

const (
	kindChannel = "channel"
	kindDirect  = "direct"
	kindSwarm   = "swarm" // a swarm channel (#175): the unit of the agent that leads the swarm reads, only the agent writes
	// orgScope marks events everyone in the org may see: channels (ADR-0007).
	orgScope = "org"
)

var errMessageNotInThread = kernel.NotFound("message_not_in_thread", "that message is not in this thread", "Read around a message of the thread: take message_id from a search hit, or a message id from the thread itself.")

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
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindChannel) {
		return store.Space{}, domain.ErrChannelNotFound
	}
	return sp, err
}

func channelState(ctx context.Context, q *store.Queries, sp store.Space, actorID string) (domain.Channel, error) {
	member, err := q.IsMember(ctx, store.IsMemberParams{SpaceID: sp.ID, ActorID: actorID})
	return domain.Channel{Exists: true, ID: sp.ID, ActorMember: member, Repo: sp.Repo}, err
}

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

// scopeOf is who may see a space's events: channels the whole org, direct conversations only those who can
// see the conversation (ADR-0007), answered by CanSeeScope.
func scopeOf(sp store.Space) string {
	if sp.Kind != kindChannel {
		return "space:" + sp.ID
	}
	return orgScope
}

// toEvents gives each event its aggregate subject and the scope of the space it happens in.
func toEvents(scope string, events []kernel.Event) []eventstore.NewEvent {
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
		case domain.ChannelRepoSet:
			subject = "space:" + ev.SpaceID
		case domain.DirectConversationCreated:
			subject = "space:" + ev.SpaceID
		case domain.ParticipantAdded:
			subject = "space:" + ev.SpaceID
		case domain.SwarmChannelOpened:
			subject = "space:" + ev.SpaceID
		case domain.SwarmChannelArchived:
			subject = "space:" + ev.SpaceID
		case domain.ThreadClosed:
			subject = "thread:" + ev.ThreadID
		case domain.ThreadReopened:
			subject = "thread:" + ev.ThreadID
		case domain.ThreadArchived:
			subject = "thread:" + ev.ThreadID
		case domain.ThreadUnarchived:
			subject = "thread:" + ev.ThreadID
		case domain.MessagePosted:
			subject = "thread:" + ev.ThreadID
		case domain.MessageDeleted:
			subject = "thread:" + ev.ThreadID
		case domain.MessageEdited:
			subject = "thread:" + ev.ThreadID
		case domain.MessageCardUpdated:
			subject = "thread:" + ev.ThreadID
		case domain.ReactionAdded:
			subject = "thread:" + ev.ThreadID
		case domain.ReactionRemoved:
			subject = "thread:" + ev.ThreadID
		}
		out[i] = eventstore.NewEvent{Subject: subject, Scope: scope, Data: e}
	}
	return out
}

func decision(scope string, events []kernel.Event, err error, result string) (eventstore.Decision[string], error) {
	if err != nil {
		return eventstore.Decision[string]{}, err
	}
	return eventstore.Decision[string]{Events: toEvents(scope, events), Result: result}, nil
}

// unit is the acting actor's unit: they and their personal agent (ADR-0005).
func (s *Service) unit(ctx context.Context, a auth.Actor) ([]string, error) {
	return s.directory.Unit(ctx, a.ID)
}

// Mentions resolves the handles mentioned in body to actor ids; unknown handles stay plain text. Other modules that
// post messages (an ask's question) use it too.
func (s *Service) Mentions(ctx context.Context, body string) ([]string, error) {
	return s.resolveMentions(body, func(handles []string) (map[string]auth.Profile, error) {
		return s.directory.ProfilesByHandle(ctx, handles)
	})
}

// MentionsTx is Mentions read through the command's transaction: call it inside the decide function.
func (s *Service) MentionsTx(ctx context.Context, tx pgx.Tx, body string) ([]string, error) {
	if s.txHandles == nil {
		return s.Mentions(ctx, body)
	}
	return s.resolveMentions(body, func(handles []string) (map[string]auth.Profile, error) {
		return s.txHandles.ProfilesByHandle(ctx, tx, handles)
	})
}

func (s *Service) resolveMentions(body string, lookup func([]string) (map[string]auth.Profile, error)) ([]string, error) {
	handles := domain.MentionedHandles(body)
	if len(handles) == 0 {
		return nil, nil
	}
	found, err := lookup(handles)
	if err != nil {
		return nil, err
	}
	resolved := make(map[string]string, len(found))
	for h, p := range found {
		resolved[h] = p.ID
	}
	return domain.ResolveMentions(handles, resolved), nil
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

// ThreadRepos gives, for each of the threads, the repo the thread or else its channel has (#291), a normalised remote;
// a thread with neither is left out. It reads no more than the repos: who may see the threads is the caller's to check
// (the sessions routing asks for the threads in the agent's own inbox).
func (s *Service) ThreadRepos(ctx context.Context, threadIDs []string) (map[string]string, error) {
	rows, err := s.q.ThreadRepos(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		switch {
		case r.ThreadRepo != "":
			out[r.ThreadID] = r.ThreadRepo
		case r.ChannelRepo != "":
			out[r.ThreadID] = r.ChannelRepo
		}
	}
	return out, nil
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

// repoExtra is a thread's repo as the extra part of its request's hash: nothing without one, so the hash is what it was
// before repos existed.
func repoExtra(repo string) []string {
	if repo == "" {
		return nil
	}
	return []string{"repo:" + repo}
}

// requestHash identifies a message write for idempotency; without cards it is what it was before cards existed.
func requestHash(ref, body string, attached []cards.Card, extra ...string) string {
	switch {
	case len(attached) == 0 && len(extra) == 0:
		return eventstore.HashRequest(ref, body)
	case len(extra) == 0:
		return eventstore.HashRequest(ref, body, attached)
	}
	return eventstore.HashRequest(ref, body, attached, extra)
}

// Post starts a thread in a channel, with the cards attached (checked against the catalog). trigger is the message
// an agent reacts to (Hub-Trigger, "" for none): the loop guard counts from it (#95).
func (s *Service) Post(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, repo string) (MessageView, error) {
	id := kernel.NewID("msg")
	unit, err := s.unit(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("post_message", idemKey, requestHash(ref, body, attached, repoExtra(repo)...)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			repo, err := s.checkRepo(ctx, tx, repo)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if sw, ok, err := swarmByRef(ctx, q, ref); err != nil || ok {
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				hop, err := s.guard(ctx, tx, a.ID, unit, trigger, "")
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				events, err := domain.PostSwarm(sw, unit, a.ID, id, body, attached, hop)
				if err == nil {
					events, err = domain.StartedIn(events, id, repo)
				}
				return decision(swarmScope(sw), events, err, id)
			}
			sp, err := resolveChannel(ctx, q, ref)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			c, err := channelState(ctx, q, sp, a.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			hop, err := s.guard(ctx, tx, a.ID, unit, trigger, "")
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			mentions, err := s.MentionsTx(ctx, tx, body)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Post(c, a.ID, id, body, attached, mentions, hop)
			if err == nil {
				events, err = domain.StartedIn(events, id, repo)
			}
			return decision(orgScope, events, err, id)
		})
	if err != nil {
		s.notifyLimit(ctx, a, err, trigger, trigger)
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
}

// Reply adds a message to the thread that ref (any message in it) belongs to, in a channel or a direct
// conversation the actor can see.
func (s *Service) Reply(ctx context.Context, a auth.Actor, idemKey, ref, body string, attached []cards.Card, trigger, answersAsk string) (MessageView, error) {
	// Naming an ask to answer is owner-only (ADR-0027): an agent token, session tokens included, never answers one.
	if answersAsk != "" && a.Credential != auth.CredentialPerson {
		return MessageView{}, auth.ErrPersonOnly
	}
	id := kernel.NewID("msg")
	unit, err := s.unit(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, s.withSession(ctx, a, ref, a.Command("reply_to_thread", idemKey, requestHash(ref, body, attached, answersAskOf(answersAsk)...))),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			hop := func(threadID string) (int, error) { return s.guard(ctx, tx, a.ID, unit, trigger, threadID) }
			mentions, err := s.MentionsTx(ctx, tx, body)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			placed, err := replyAs(ctx, store.New(tx), a.ID, unit, ref, id, body, attached, mentions, hop)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events := placed.Events
			if s.askReplies != nil && a.Credential == auth.CredentialPerson {
				// One write: the reply is the answer (a text ask), or it responds to a choice or approve ask (its item is done).
				var more []eventstore.NewEvent
				if answersAsk != "" {
					var ref AnswerRef
					if more, ref, err = s.askReplies.AnswerByReply(ctx, tx, a.ID, answersAsk, placed.ThreadID, body); err == nil {
						placed, err = withAnswers(placed, ref)
						events = placed.Events
					}
				} else {
					more, err = s.askReplies.CompleteByReply(ctx, tx, a.ID, placed.ThreadID)
				}
				if err != nil {
					return eventstore.Decision[string]{}, err
				}
				events = append(events, more...)
			}
			return eventstore.Decision[string]{Events: events, Result: id}, nil
		})
	if err != nil {
		s.notifyLimit(ctx, a, err, ref, trigger)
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
	return views[0], s.notifyChannels(ctx, a, views)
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

// ListThreads returns a channel's threads, most recent activity first. The cursor is an activity seq. Archived threads
// are left out (#287); with archived, only they are listed.
func (s *Service) ListThreads(ctx context.Context, a auth.Actor, ref, after string, limit int, archived bool) ([]ThreadView, string, error) {
	sp, err := resolveChannel(ctx, s.q, ref)
	if err != nil {
		return nil, "", err
	}
	return s.threads(ctx, a, sp, nil, after, limit, archived)
}

// ListDirectThreads returns a direct conversation's threads, like ListThreads, if the actor can see it.
func (s *Service) ListDirectThreads(ctx context.Context, a auth.Actor, id, after string, limit int, archived bool) ([]ThreadView, string, error) {
	v, err := s.Direct(ctx, a, id)
	if err != nil {
		return nil, "", err
	}
	return s.threads(ctx, a, v.Space, v.Participants, after, limit, archived)
}

func (s *Service) threads(ctx context.Context, a auth.Actor, sp store.Space, participants []auth.Profile, after string, limit int, archived bool) ([]ThreadView, string, error) {
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	rows, err := s.q.ListThreads(ctx, store.ListThreadsParams{SpaceID: sp.ID, BeforeSeq: before, Archived: archived, MaxRows: int32(limit + 1)})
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
		out[i] = ThreadView{Thread: r.Thread, Kind: sp.Kind, ChannelName: deref(r.ChannelName), Participants: participants, Root: roots[i]}
	}
	if err := s.markNothingOpen(ctx, out); err != nil {
		return nil, "", err
	}
	if err := s.notifyThreads(ctx, a, out); err != nil {
		return nil, "", err
	}
	return out, next, nil
}

// ThreadRead is how a thread is read. Zero Tail and false SinceMe is the plain page: Limit messages after After.
type ThreadRead struct {
	After   string
	Limit   int
	Tail    int    // the root and the last Tail replies (#285)
	SinceMe bool   // only replies after the actor's own last reply or acknowledgement (#285)
	Around  string // a message of the thread: the root and a window of Context messages around it (#288); the other options are ignored
	Context int
}

// ThreadPage is a read thread: its messages, the cursor of the next page, and for a tail or since read how many
// replies were left out and the cursor that reads them.
type ThreadPage struct {
	Thread       ThreadView
	Messages     []MessageView
	Next         string
	Skipped      int
	SkippedAfter string
}

// Thread returns the thread ref (any message in it) belongs to, and its messages after the cursor (a seq).
// Threads in direct conversations the actor can't see don't exist for them.
func (s *Service) Thread(ctx context.Context, a auth.Actor, ref, after string, limit int) (ThreadView, []MessageView, string, error) {
	p, err := s.ReadThread(ctx, a, ref, ThreadRead{After: after, Limit: limit})
	return p.Thread, p.Messages, p.Next, err
}

// ReadThread is Thread with the catch-up reads (#285). Visibility is checked once, the same way for every read.
func (s *Service) ReadThread(ctx context.Context, a auth.Actor, ref string, rd ThreadRead) (ThreadPage, error) {
	limit := rd.Limit
	m, err := s.q.MessageByID(ctx, ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return ThreadPage{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return ThreadPage{}, err
	}
	sp, err := s.q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return ThreadPage{}, err
	}
	var participants []auth.Profile
	if sp.Kind == kindSwarm {
		unit, err := s.unit(ctx, a)
		if err != nil {
			return ThreadPage{}, err
		}
		if !swarmOf(sp).VisibleTo(unit) {
			return ThreadPage{}, domain.ErrThreadNotFound
		}
	}
	if sp.Kind == kindDirect {
		v, err := s.Direct(ctx, a, sp.ID)
		if errors.Is(err, domain.ErrConversationNotFound) {
			return ThreadPage{}, domain.ErrThreadNotFound
		}
		if err != nil {
			return ThreadPage{}, err
		}
		participants = v.Participants
	}
	var around store.Message
	if rd.Around != "" {
		if around, err = s.q.MessageByID(ctx, rd.Around); errors.Is(err, pgx.ErrNoRows) || (err == nil && around.ThreadID != m.ThreadID) {
			return ThreadPage{}, errMessageNotInThread
		} else if err != nil {
			return ThreadPage{}, err
		}
		rd.After, rd.Tail, rd.SinceMe = "", 0, false
	}
	var afterSeq int64
	if rd.After != "" {
		if afterSeq, err = strconv.ParseInt(rd.After, 10, 64); err != nil {
			return ThreadPage{}, errInvalidCursor
		}
	}
	row, err := s.q.ThreadView(ctx, m.ThreadID)
	if err != nil {
		return ThreadPage{}, err
	}
	if rd.SinceMe { // the actor is the token's actor: an agent for an agent token (#285)
		seen, err := s.seenSeq(ctx, a.ID, m.ThreadID)
		if err != nil {
			return ThreadPage{}, err
		}
		afterSeq = max(afterSeq, seen)
	}
	page := ThreadPage{}
	var rows []store.Message
	switch {
	case rd.Around != "":
		// The root, then the window: Context replies before the message, the message, Context replies after it. What lies
		// between the root and the window is `skipped`, read with the cursor after the root; the cursor of the next page
		// starts after the window.
		before, err := s.q.RepliesInThreadBefore(ctx, store.RepliesInThreadBeforeParams{ThreadID: m.ThreadID, BeforeSeq: around.Seq, MaxRows: int32(rd.Context)})
		if err != nil {
			return ThreadPage{}, err
		}
		slices.Reverse(before)
		after, err := s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: m.ThreadID, AfterSeq: around.Seq, MaxRows: int32(rd.Context + 1)})
		if err != nil {
			return ThreadPage{}, err
		}
		more := len(after) > rd.Context
		after = after[:min(len(after), rd.Context)]
		window := before
		if around.ID != m.ThreadID {
			window = append(window, around)
		}
		window = append(window, after...)
		rows = append(rows, row.Message)
		if len(window) > 0 {
			total, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: m.ThreadID, AfterSeq: row.Message.Seq})
			if err != nil {
				return ThreadPage{}, err
			}
			rest, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: m.ThreadID, AfterSeq: window[0].Seq - 1})
			if err != nil {
				return ThreadPage{}, err
			}
			if gap := int(total - rest); gap > 0 {
				page.Skipped = gap
				page.SkippedAfter = strconv.FormatInt(row.Message.Seq, 10)
			}
		}
		rows = append(rows, window...)
		if more {
			page.Next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
		}
	case rd.Tail > 0:
		// The last Tail replies after the start of the read; the root comes first unless a since read leaves it out.
		newest, err := s.q.RepliesInThreadTail(ctx, store.RepliesInThreadTailParams{ThreadID: m.ThreadID, AfterSeq: afterSeq, MaxRows: int32(rd.Tail)})
		if err != nil {
			return ThreadPage{}, err
		}
		total, err := s.q.CountRepliesInThread(ctx, store.CountRepliesInThreadParams{ThreadID: m.ThreadID, AfterSeq: afterSeq})
		if err != nil {
			return ThreadPage{}, err
		}
		slices.Reverse(newest)
		if !rd.SinceMe {
			rows = append(rows, row.Message)
		}
		rows = append(rows, newest...)
		if gap := int(total) - len(newest); gap > 0 {
			page.Skipped = gap
			from := afterSeq
			if !rd.SinceMe && afterSeq == 0 {
				from = row.Message.Seq // the gap starts after the root
			}
			page.SkippedAfter = strconv.FormatInt(from, 10)
		}
	default:
		rows, err = s.q.MessagesInThread(ctx, store.MessagesInThreadParams{ThreadID: m.ThreadID, AfterSeq: afterSeq, MaxRows: int32(limit + 1)})
		if err != nil {
			return ThreadPage{}, err
		}
		if rd.SinceMe { // the root is thread.root, not repeated
			rows = slices.DeleteFunc(rows, func(r store.Message) bool { return r.ID == m.ThreadID })
		}
		if len(rows) > limit {
			rows = rows[:limit]
			page.Next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
		}
	}
	views, err := s.messageViews(ctx, append([]store.Message{row.Message}, rows...))
	if err != nil {
		return ThreadPage{}, err
	}
	page.Thread = ThreadView{Thread: row.Thread, Kind: sp.Kind, ChannelName: deref(row.ChannelName), Participants: participants, Root: views[0]}
	page.Messages = views[1:]
	one := []ThreadView{page.Thread}
	if err := s.markNothingOpen(ctx, one); err != nil {
		return ThreadPage{}, err
	}
	if err := s.notifyThreads(ctx, a, one); err != nil {
		return ThreadPage{}, err
	}
	page.Thread = one[0]
	return page, nil
}

// seenSeq is how far the actor has taken in a thread: the later of their own last reply and the last message they
// acknowledged or completed an inbox item for (#285).
func (s *Service) seenSeq(ctx context.Context, actorID, threadID string) (int64, error) {
	own, err := s.q.LastReplySeqOf(ctx, store.LastReplySeqOfParams{ThreadID: threadID, AuthorID: actorID})
	if err != nil || s.seenOf == nil {
		return own, err
	}
	acked, err := s.seenOf().SeenSeq(ctx, actorID, threadID)
	return max(own, acked), err
}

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

// StartDirect starts a direct conversation between the actor and the people and agents named by handles,
// or returns the one with exactly these participants (created is then false).
func (s *Service) StartDirect(ctx context.Context, a auth.Actor, idemKey string, handles []string) (view DirectView, created bool, err error) {
	normalized := make([]string, len(handles))
	for i, h := range handles {
		normalized[i] = domain.NormalizeHandle(h)
	}
	found, err := s.directory.ProfilesByHandle(ctx, normalized)
	if err != nil {
		return DirectView{}, false, err
	}
	resolved := make(map[string]string, len(found))
	for h, p := range found {
		resolved[h] = p.ID
	}
	participants, err := domain.Participants(a.ID, normalized, resolved)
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
		found, err := store.New(tx).DirectWithParticipants(ctx, store.DirectWithParticipantsParams{MemberID: a.ID, Participants: participants})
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

// PostDirect starts a thread in a direct conversation the actor can see. Mentioning someone who isn't a
// participant adds them (ADR-0007).
func (s *Service) PostDirect(ctx context.Context, a auth.Actor, idemKey, conversationID, body string, attached []cards.Card, trigger, repo string) (MessageView, error) {
	id := kernel.NewID("msg")
	unit, err := s.unit(ctx, a)
	if err != nil {
		return MessageView{}, err
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("post_direct_message", idemKey, requestHash(conversationID, body, attached, repoExtra(repo)...)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			repo, err := s.checkRepo(ctx, tx, repo)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			sp, err := resolveDirect(ctx, q, conversationID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			d, err := directState(ctx, q, sp)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			hop, err := s.guard(ctx, tx, a.ID, unit, trigger, "")
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			mentions, err := s.MentionsTx(ctx, tx, body)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.PostDirect(d, unit, a.ID, id, body, attached, mentions, hop)
			if err == nil {
				events, err = domain.StartedIn(events, id, repo)
			}
			return decision(scopeOf(sp), events, err, id)
		})
	if err != nil {
		s.notifyLimit(ctx, a, err, trigger, trigger)
		return MessageView{}, err
	}
	return s.Message(ctx, out.Result)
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
	views, err := s.directViews(ctx, []store.Space{sp})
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
	views, err := s.directViews(ctx, rows)
	return views, next, err
}

func (s *Service) directViews(ctx context.Context, spaces []store.Space) ([]DirectView, error) {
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
	out := make([]DirectView, len(spaces))
	for i, sp := range spaces {
		out[i] = DirectView{Space: sp, Participants: pick(profiles, bySpace[sp.ID]), CreatedBy: profiles[sp.CreatedBy]}
	}
	return out, nil
}

// CanSeeScope reports whether a may see events with this scope; the event stream (#9) filters with it.
// "org" events are for everyone; "space:<id>" events for whoever can see that space: everyone for a
// channel, the participants' units for a direct conversation (ADR-0005, ADR-0007). Other scopes are not visible.
func (s *Service) CanSeeScope(ctx context.Context, a auth.Actor, scope string) (bool, error) {
	if scope == orgScope {
		return true, nil
	}
	id, ok := strings.CutPrefix(scope, "space:")
	if !ok {
		return false, nil
	}
	sp, err := s.q.SpaceByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return s.visibleTo(ctx, sp, a.ID)
}

// visibleTo is the one visibility predicate (ADR-0007): whether the actor (and so their unit) may see a space. A
// channel is visible to everyone, a swarm channel to its agent's unit, a direct conversation to its participants'
// units. Reads, listings, the event stream and a session token's read intersection (ADR-0034 Amendment 1) all ask it.
func (s *Service) visibleTo(ctx context.Context, sp store.Space, actorID string) (bool, error) {
	if sp.Kind == kindChannel {
		return true, nil
	}
	unit, err := s.directory.Unit(ctx, actorID)
	if err != nil {
		return false, err
	}
	if sp.Kind == kindSwarm {
		return swarmOf(sp).VisibleTo(unit), nil
	}
	d, err := directState(ctx, s.q, sp)
	if err != nil {
		return false, err
	}
	return d.VisibleTo(unit), nil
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

// TxThreads answers questions about spaces and threads through a transaction, for in-transaction policies (the
// inbox's). It has no state, so it can be wired before the event store exists.
type TxThreads struct{}

// DirectParticipants returns the participants of a direct conversation, or nil for a channel, read through tx.
func (TxThreads) DirectParticipants(ctx context.Context, tx pgx.Tx, spaceID string) ([]string, error) {
	q := store.New(tx)
	sp, err := q.SpaceByID(ctx, spaceID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && sp.Kind != kindDirect) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d, err := directState(ctx, q, sp)
	return d.Participants, err
}

// ThreadAuthors returns everyone who has posted in the thread, in order of their first message, read through tx.
func (TxThreads) ThreadAuthors(ctx context.Context, tx pgx.Tx, threadID string) ([]string, error) {
	return store.New(tx).ThreadAuthors(ctx, threadID)
}

// MessageSeqs returns where in the event log each message of the thread was posted, by message id, read through tx.
func (TxThreads) MessageSeqs(ctx context.Context, tx pgx.Tx, threadID string) (map[string]int64, error) {
	rows, err := store.New(tx).MessageSeqsInThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Seq
	}
	return out, nil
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

// answersAskOf is the part of a reply's request hash that names the ask it answers: nothing without one, so replies
// without it keep the hash they always had.
func answersAskOf(id string) []string {
	if id == "" {
		return nil
	}
	return []string{id}
}

func messageIDs(msgs []store.Message) []string {
	ids := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = m.ID
	}
	return ids
}
