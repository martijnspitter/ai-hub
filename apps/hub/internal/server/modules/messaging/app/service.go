// Package app implements the messaging use cases: channels, direct conversations, threads and messages.
package app

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Service is the messaging module's application service.
type Service struct {
	events        *eventstore.Store
	q             *store.Queries
	db            store.DBTX
	directory     auth.Directory
	admins        Admins
	limits        Limits // agents' loop guard limits; nil: the defaults
	copies        ContentCopies
	sessions      SessionModes // nil: no write has a known session mode
	repos         KnownRepos
	removedRepos  RemovedRepos
	txHandles     TxHandles
	logger        *slog.Logger
	askReplies    AskReplies         // nil: replies never touch asks
	statusCards   StatusCards        // nil: a status@1 card stays a card (#548)
	artifactCards ArtifactCards      // nil: a design@1 card's artifacts are not checked (ADR-0039)
	diffAnchors   DiffAnchors        // nil: an anchor on a diff is refused (#444)
	openAsks      OpenAsksFor        // nil: closing never asks about asks
	seenOf        func() SeenSeqs    // nil: `since=me` only counts the actor's own replies
	notifyOf      func() NotifyModes // nil: views carry no notification mode
	openWork      []OpenWork         // nil: nothing is ever open in a thread but its messages
	deactivated   Deactivated        // nil: a scheduled message is posted whoever its author is now
	clock         kernel.Clock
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

// OpenAsk is an ask still open for someone in a thread, as closing the thread names it (#545).
type OpenAsk struct {
	ID       string
	Question string // on one line
}

// OpenAsksFor tells which asks are still open for an actor in a thread, locked in the command's transaction (before the
// append lock, so an answer and the close queue up). The asks module implements it (asksapp.TxAsks).
type OpenAsksFor interface {
	OpenAsksFor(ctx context.Context, tx pgx.Tx, threadID, actorID string) ([]OpenAsk, error)
}

// WithOpenAsks makes closing a thread know about the asks open for the closer: it can refuse, or cancel them (#545).
func WithOpenAsks(o OpenAsksFor) Option { return func(s *Service) { s.openAsks = o } }

// WithAskReplies lets a person's reply in a thread answer or respond to an ask in it.
func WithAskReplies(r AskReplies) Option { return func(s *Service) { s.askReplies = r } }

// SessionModes tells which session of the agent runs a turn in a thread, and in which mode (#184). The sessions module
// implements it. The mode comes from the hub's record of the session, so no client can claim one.
type SessionModes interface {
	HeldMode(ctx context.Context, a auth.Actor, ref string) (sessionID, mode string)
}

// WithSessionModes records the mode of the session an agent replies from in the message's provenance (via.mode).
func WithSessionModes(m SessionModes) Option { return func(s *Service) { s.sessions = m } }

// KnownRepos tells whether a repo (a normalised remote) is on the org's list (ADR-0013, #603). The identity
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

// RemovedRepos tells which repos a channel or thread points at the org added and then removed (#603): they keep the
// reference and read as removed. A repo the org never added is not removed. The identity module implements it.
type RemovedRepos interface {
	// RemovedOrgRepos returns the repos among these (normalised remotes) that were on the org's list and were taken off.
	RemovedOrgRepos(ctx context.Context, repos []string) (map[string]bool, error)
}

// WithRemovedRepos makes channel and thread views say when their repo was removed from the org's list.
func WithRemovedRepos(r RemovedRepos) Option { return func(s *Service) { s.removedRepos = r } }

// removedOrgRepos is RemovedRepos.RemovedOrgRepos for the non-empty repos of a view page; nil without a RemovedRepos.
func (s *Service) removedOrgRepos(ctx context.Context, repos []string) (map[string]bool, error) {
	var set []string
	for _, r := range repos {
		if r != "" {
			set = append(set, r)
		}
	}
	if s.removedRepos == nil || len(set) == 0 {
		return nil, nil
	}
	return s.removedRepos.RemovedOrgRepos(ctx, set)
}

// WithKnownRepos makes channels and threads accept only repos on the org's list; without it only the form is checked.
func WithKnownRepos(r KnownRepos) Option { return func(s *Service) { s.repos = r } }

// checkRepo is domain.CheckRepo, and the repo must be on the org's list (#291, #603): 422 unknown_repo otherwise.
func (s *Service) checkRepo(ctx context.Context, tx pgx.Tx, repo string) (string, error) {
	return CheckKnownRepo(ctx, tx, s.repos, repo)
}

// CheckKnownRepo is checkRepo for another module's command (a command that starts a thread, #769): the repo as a normalised
// remote ("" for none), which known (nil: any) must hold on the org's list.
func CheckKnownRepo(ctx context.Context, tx pgx.Tx, known KnownRepos, repo string) (string, error) {
	repo, err := domain.CheckRepo(repo)
	if err != nil || repo == "" || known == nil {
		return repo, err
	}
	ok, err := known.KnownRepo(ctx, tx, repo)
	if err != nil {
		return "", err
	}
	if !ok {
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
	Starred     bool   // the caller's own star (#654)
	Notify      string // the caller's own mute or follow setting (#295); empty when views carry none
	// RepoRemoved: the channel's repo was removed from the org's list (#603); the channel keeps it.
	RepoRemoved bool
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
	// RepoRemoved: the thread's repo was removed from the org's list (#603); the thread keeps it.
	RepoRemoved bool
}

// DirectView is a direct conversation with its participants resolved.
type DirectView struct {
	Space        store.Space
	Participants []auth.Profile
	CreatedBy    auth.Profile
	Starred      bool // the caller's own star (#654)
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
		subject, _ := e.(interface{ Subject() string }) // an event without one is refused by the store
		var name string
		if subject != nil {
			name = subject.Subject()
		}
		out[i] = eventstore.NewEvent{Subject: name, Scope: scope, Data: e}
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
	ids, _, err := s.resolveMentions(body, func(handles []string) (map[string]auth.Profile, error) {
		return s.directory.ProfilesByHandle(ctx, handles)
	})
	return ids, err
}

// MentionsTx is Mentions read through the command's transaction: call it inside the decide function.
func (s *Service) MentionsTx(ctx context.Context, tx pgx.Tx, body string) ([]string, error) {
	ids, _, err := s.mentionsTx(ctx, tx, body)
	return ids, err
}

// mentionsTx is MentionsTx that also says whom the personal agents among them act for (domain.Direct.Owners).
func (s *Service) mentionsTx(ctx context.Context, tx pgx.Tx, body string) ([]string, map[string]string, error) {
	if s.txHandles == nil {
		return s.resolveMentions(body, func(handles []string) (map[string]auth.Profile, error) {
			return s.directory.ProfilesByHandle(ctx, handles)
		})
	}
	return s.resolveMentions(body, func(handles []string) (map[string]auth.Profile, error) {
		return s.txHandles.ProfilesByHandle(ctx, tx, handles)
	})
}

func (s *Service) resolveMentions(body string, lookup func([]string) (map[string]auth.Profile, error)) ([]string, map[string]string, error) {
	handles := domain.MentionedHandles(body)
	if len(handles) == 0 {
		return nil, nil, nil
	}
	found, err := lookup(handles)
	if err != nil {
		return nil, nil, err
	}
	resolved := make(map[string]string, len(found))
	owners := make(map[string]string)
	for h, p := range found {
		resolved[h] = p.ID
		if p.OnBehalfOf != nil {
			owners[p.ID] = p.OnBehalfOf.ID
		}
	}
	return domain.ResolveMentions(handles, resolved), owners, nil
}
