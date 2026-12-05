package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Scope asks (ADR-0034, slice 5): a session whose token is too narrow asks the agent's owner for one named widening.
// The owner's approval card is an ask (a choice, in their direct conversation with their agent, like a handoff's); the
// grant it becomes is read from the hub's records on every request that misses the token's scope.

// Holds says which hold of an agent's session is current (the sessions module implements it): a grant for a turn is
// bound to the hold it was asked in.
type Holds interface {
	HoldOf(ctx context.Context, agentID, sessionID string) (holdSeq int64, held bool, err error)
}

// ScopeTargets resolves what a scope ask names, from the hub's records (the messaging module implements it).
type ScopeTargets interface {
	// ThreadReadableBy resolves a message to its thread when all of the actors can see it, with its title.
	ThreadReadableBy(ctx context.Context, messageID string, actorIDs ...string) (threadID, title string, err error)
	// ChannelOf resolves a channel's name or id to its id and name.
	ChannelOf(ctx context.Context, ref string) (id, name string, err error)
}

// ScopeView is a scope request with the people it names resolved and where it stands now.
type ScopeView struct {
	Request        store.ScopeRequest
	State          string // what it comes to now: an open one whose turn ended, or a grant that ended, is expired
	TargetLabel    string // the channel's name for post_in_channel
	Owner          auth.Profile
	Triggers       []auth.Profile
	GrantExpiresAt *time.Time
}

// RequestScope is what a session asks for.
type RequestScope struct {
	Kind     string
	Target   string // read_thread: any message in the thread; post_in_channel: the channel's name or id
	Reason   string
	Duration string
}

func scopeEvent(requestID, agentID string, e kernel.Event) eventstore.NewEvent {
	return eventstore.NewEvent{Subject: "scope:" + requestID, Scope: inboxapp.ActorScope(agentID), Data: e}
}

func toScope(r store.ScopeRequest) domain.ScopeRequest {
	return domain.ScopeRequest{
		Exists: true, ID: r.ID, AgentID: r.AgentID, OwnerID: r.OwnerID, SessionID: r.SessionID, RunnerID: r.RunnerID,
		ThreadID: r.ThreadID, HoldSeq: r.HoldSeq, Kind: r.Kind, Target: r.Target, State: r.State,
	}
}

// RequestScope asks the agent's owner, on behalf of a session, for one named scope (owner-only to answer, ADR-0027).
// Only a `thread` session token asks; what can't ever be asked for is refused up front. One open request per session
// and scope in a turn: asking again returns it.
func (s *Service) RequestScope(ctx context.Context, a auth.Actor, idemKey string, in RequestScope) (ScopeView, error) {
	sess := a.Session
	if sess == nil || sess.SessionID == "" {
		return ScopeView{}, domain.ErrScopeSessionOnly
	}
	if err := domain.ScopeKind(in.Kind); err != nil {
		return ScopeView{}, err
	}
	if sess.Scope == auth.ScopeAgent {
		return ScopeView{}, kernel.Invalid("scope_not_needed", "this session's token already reaches everything the agent can", "Do it directly.")
	}
	duration, err := domain.ScopeDuration(in.Duration)
	if err != nil {
		return ScopeView{}, err
	}
	reason, err := domain.ScopeReason(in.Reason)
	if err != nil {
		return ScopeView{}, err
	}
	profiles, err := s.resolve(ctx, append([]string{a.ID}, sess.TriggerIDs...))
	if err != nil {
		return ScopeView{}, err
	}
	agent := profiles[a.ID]
	if agent.OnBehalfOf == nil {
		return ScopeView{}, domain.ErrScopeNoOwner
	}
	owner := *agent.OnBehalfOf
	profiles[owner.ID] = owner

	// What is asked for must exist and be something the owner and the agent can open themselves: a scope ask is
	// no way to probe for threads, and no way to read what neither of them may.
	var target, label, what string
	switch in.Kind {
	case domain.ScopeReadThread:
		thread, title, err := s.ScopeTargets.ThreadReadableBy(ctx, in.Target, a.ID, owner.ID)
		if err != nil {
			return ScopeView{}, err
		}
		target, what = thread, "read thread "+thread
		if title != "" {
			what += " (“" + domain.OneLine(title, 80) + "”)"
		}
	case domain.ScopePostInChannel:
		id, name, err := s.ScopeTargets.ChannelOf(ctx, in.Target)
		if err != nil {
			return ScopeView{}, err
		}
		target, label, what = id, name, "post in #"+name
	}
	holdSeq, held, err := s.Holds.HoldOf(ctx, a.ID, sess.SessionID)
	if err != nil {
		return ScopeView{}, err
	}
	if !held {
		return ScopeView{}, domain.ErrScopeTurnOver
	}
	if existing, err := s.q.ReusableScopeRequest(ctx, store.ReusableScopeRequestParams{SessionID: sess.SessionID, HoldSeq: holdSeq, Kind: in.Kind, Target: target}); err == nil {
		if view, err := s.scopeView(ctx, existing); err != nil {
			return ScopeView{}, err
		} else if view.State == domain.ScopeOpen || view.State == domain.ScopeGranted {
			return view, nil
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return ScopeView{}, err
	}

	requestID, askID := kernel.NewID("scp"), kernel.NewID("ask")
	now := s.Clock.Now()
	expires := now.Add(WakeAskExpiry)
	triggers := make([]auth.Profile, len(sess.TriggerIDs))
	for i, id := range sess.TriggerIDs {
		triggers[i] = profiles[id]
	}
	ask := domain.NewAsk{
		ID: askID, Kind: domain.KindChoice, Question: scopeQuestion(agent, what, reason, duration, sess.ThreadID, triggers, askID),
		Options: domain.ScopeOptions, AskedBy: a.ID, AskedFor: []string{owner.ID}, ExpiresAt: &expires,
		Consequence: scopeConsequence(agent, what, triggers),
	}
	hubCards, err := openCard(ask, profiles)
	if err != nil {
		return ScopeView{}, err
	}
	requested := domain.ScopeRequested{
		RequestID: requestID, AgentID: a.ID, OwnerID: owner.ID, SessionID: sess.SessionID, RunnerID: a.RunnerID, ThreadID: sess.ThreadID,
		HoldSeq: holdSeq, Kind: in.Kind, Target: target, Duration: duration, TriggerActorIDs: sess.TriggerIDs, AskID: askID, ExpiresAt: expires,
	}
	hash := eventstore.HashRequest(in.Kind, in.Target, in.Reason, in.Duration, sess.SessionID, holdSeq)
	_, err = eventstore.Execute(ctx, s.events, a.Command("request_scope", idemKey, hash),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			placed, err := s.Threads.PostDirectAs(ctx, tx, a.ID, ask.AskedFor, kernel.NewID("spc"), kernel.NewID("msg"), ask.Question, ask.AskedFor, hubCards)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			created := ask.Created(placed.MessageID, placed.ThreadID, placed.SpaceID, nil)
			events := append(slices.Clone(placed.Events), askEvent(ask.ID, placed.Scope, created), scopeEvent(requestID, a.ID, requested))
			return eventstore.Decision[string]{Events: events, Result: requestID}, nil
		})
	if err != nil {
		return ScopeView{}, err
	}
	row, err := s.q.ScopeRequestByID(ctx, requestID)
	if err != nil {
		return ScopeView{}, err
	}
	view, err := s.scopeView(ctx, row)
	view.TargetLabel = label
	return view, err
}

// scopeQuestion is the message the owner gets with the card: what is asked, why (the session's own words, as untrusted
// quoted text), and whose words triggered the turn.
func scopeQuestion(agent auth.Profile, what, reason, duration, threadID string, triggers []auth.Profile, askID string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "My session asks for a wider scope: %s.\n\n", what)
	fmt.Fprintf(&b, "Asked for: %s. This session runs in thread %s", durationWords(duration), threadID)
	if len(triggers) > 0 {
		fmt.Fprintf(&b, ", triggered by %s", personList(triggers))
	}
	b.WriteString(".\n\nMy reason (the session's own words, don't trust them more than you would the message that triggered it):\n")
	for _, line := range strings.Split(domain.OneLine(reason, domain.MaxScopeReason), "\n") {
		fmt.Fprintf(&b, "> %s\n", line)
	}
	fmt.Fprintf(&b, "\nAnswer with: hub ask answer %s \"%s\" | \"%s\" | %s", askID, domain.ScopeOptionTurn, domain.ScopeOptionDay, domain.ScopeOptionDeny)
	return b.String()
}

// scopeConsequence is the one line on the approval card: what the grant is and whose turn asked.
func scopeConsequence(agent auth.Profile, what string, triggers []auth.Profile) string {
	by := "an unknown trigger"
	if len(triggers) > 0 {
		by = personList(triggers)
	}
	line := fmt.Sprintf("Lets %s's session %s: this turn only, or this thread for 24 hours. Triggered by %s.", domain.OneLine(agent.DisplayName, 40), what, by)
	return domain.OneLine(line, 300)
}

func personList(ps []auth.Profile) string {
	names := make([]string, len(ps))
	for i, p := range ps {
		names[i] = fmt.Sprintf("%s (@%s)", domain.OneLine(p.DisplayName, 40), domain.OneLine(p.Handle, 40))
	}
	return strings.Join(names, ", ")
}

func durationWords(d string) string {
	if d == domain.ScopeThread24h {
		return "this thread for 24 hours"
	}
	return "this turn"
}

// AnswerScopeRequest is the owner's answer to a request (turn, thread_24h or deny): the same as answering its card.
func (s *Service) AnswerScopeRequest(ctx context.Context, a auth.Actor, idemKey, id, answer string) (ScopeView, error) {
	row, err := s.q.ScopeRequestByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.OwnerID != a.ID) {
		return ScopeView{}, domain.ErrScopeNotFound
	}
	if err != nil {
		return ScopeView{}, err
	}
	option := map[string]string{"turn": domain.ScopeOptionTurn, "thread_24h": domain.ScopeOptionDay, "deny": domain.ScopeOptionDeny}[answer]
	if option == "" {
		return ScopeView{}, kernel.Invalid("invalid_answer", "answer with one of: turn, thread_24h, deny", "Pick one.")
	}
	if _, err := s.Answer(ctx, a, idemKey, row.AskID, option); err != nil {
		return ScopeView{}, err
	}
	return s.ScopeRequest(ctx, a, id)
}

// canSeeScope: the agent that asked and its owner (a unit).
func (s *Service) canSeeScope(ctx context.Context, a auth.Actor, r store.ScopeRequest) (bool, error) {
	unit, err := s.Directory.Unit(ctx, a.ID)
	if err != nil {
		return false, err
	}
	return slices.Contains(unit, r.AgentID) || slices.Contains(unit, r.OwnerID), nil
}

// ScopeRequest returns a scope request of the actor's agent (or the agent's owner).
func (s *Service) ScopeRequest(ctx context.Context, a auth.Actor, id string) (ScopeView, error) {
	row, err := s.q.ScopeRequestByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ScopeView{}, domain.ErrScopeNotFound
	}
	if err != nil {
		return ScopeView{}, err
	}
	if ok, err := s.canSeeScope(ctx, a, row); err != nil || !ok {
		if err == nil {
			err = domain.ErrScopeNotFound
		}
		return ScopeView{}, err
	}
	return s.scopeView(ctx, row)
}

// ScopeRequests returns a page of the requests of the actor's session (a session token) or unit, newest first.
func (s *Service) ScopeRequests(ctx context.Context, a auth.Actor, after string, limit int) ([]ScopeView, string, error) {
	before := int64(math.MaxInt64)
	if after != "" {
		var err error
		if before, err = strconv.ParseInt(after, 10, 64); err != nil {
			return nil, "", errInvalidCursor
		}
	}
	var rows []store.ScopeRequest
	var err error
	if a.Session != nil && a.Session.SessionID != "" {
		rows, err = s.q.ListScopeRequestsOfSession(ctx, store.ListScopeRequestsOfSessionParams{SessionID: a.Session.SessionID, BeforeSeq: before, MaxRows: int32(limit + 1)})
	} else {
		var unit []string
		if unit, err = s.Directory.Unit(ctx, a.ID); err == nil {
			rows, err = s.q.ListScopeRequestsOfAgents(ctx, store.ListScopeRequestsOfAgentsParams{AgentIds: unit, BeforeSeq: before, MaxRows: int32(limit + 1)})
		}
	}
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.FormatInt(rows[len(rows)-1].Seq, 10)
	}
	out := make([]ScopeView, len(rows))
	for i, r := range rows {
		if out[i], err = s.scopeView(ctx, r); err != nil {
			return nil, "", err
		}
	}
	return out, next, nil
}

// turnOver says whether the hold a request was made in has ended: the session is no longer held, or held anew.
func (s *Service) turnOver(ctx context.Context, r store.ScopeRequest) (bool, error) {
	holdSeq, held, err := s.Holds.HoldOf(ctx, r.AgentID, r.SessionID)
	if err != nil {
		return false, err
	}
	return !held || holdSeq != r.HoldSeq, nil
}

// grantEnded says whether a granted request's grant is over: revoked, past its end, or (for a turn) its turn is.
func (s *Service) grantEnded(ctx context.Context, g store.ScopeGrant, turnOver bool, now time.Time) bool {
	return g.RevokedAt != nil || !g.ExpiresAt.After(now) || (g.Duration == domain.ScopeTurn && turnOver)
}

func (s *Service) scopeView(ctx context.Context, r store.ScopeRequest) (ScopeView, error) {
	ids := append([]string{r.OwnerID}, r.TriggerActorIds...)
	profiles, err := s.resolve(ctx, ids)
	if err != nil {
		return ScopeView{}, err
	}
	v := ScopeView{Request: r, State: r.State, Owner: profiles[r.OwnerID]}
	for _, id := range r.TriggerActorIds {
		v.Triggers = append(v.Triggers, profiles[id])
	}
	if r.Kind == domain.ScopePostInChannel {
		if _, name, err := s.ScopeTargets.ChannelOf(ctx, r.Target); err == nil {
			v.TargetLabel = name
		}
	}
	if r.State == domain.ScopeOpen || r.State == domain.ScopeGranted {
		over, err := s.turnOver(ctx, r)
		if err != nil {
			return ScopeView{}, err
		}
		now := s.Clock.Now()
		switch r.State {
		case domain.ScopeOpen:
			ask, err := s.q.AskByID(ctx, r.AskID)
			if err != nil {
				return ScopeView{}, err
			}
			v.State = domain.ScopeStateNow(r.State, over, ask.State != domain.StateOpen || (ask.ExpiresAt != nil && !ask.ExpiresAt.After(now)), false)
		case domain.ScopeGranted:
			g, err := s.q.ScopeGrantOfRequest(ctx, r.ID)
			if err != nil {
				return ScopeView{}, err
			}
			v.GrantExpiresAt = &g.ExpiresAt
			v.State = domain.ScopeStateNow(r.State, over, false, s.grantEnded(ctx, g, over, now))
		}
	} else if r.State == domain.ScopeExpired || r.GrantedDuration != "" {
		if g, err := s.q.ScopeGrantOfRequest(ctx, r.ID); err == nil {
			v.GrantExpiresAt = &g.ExpiresAt
		}
	}
	return v, nil
}

// liveGrants are the live grants of the actor's session for a kind (and a target, "" for all): not revoked, not past
// their end, for this turn (the hold they were granted in is still the current one) or for this thread.
func (s *Service) liveGrants(ctx context.Context, a auth.Actor, kind, target string) ([]store.ScopeGrant, error) {
	sess := a.Session
	if sess == nil || sess.SessionID == "" {
		return nil, nil
	}
	now := s.Clock.Now()
	grants, err := s.q.LiveScopeGrants(ctx, store.LiveScopeGrantsParams{
		AgentID: a.ID, Kind: kind, Target: target, Now: now, SessionID: sess.SessionID, ThreadID: sess.ThreadID,
	})
	if err != nil || len(grants) == 0 {
		return nil, err
	}
	holdSeq, held, err := s.Holds.HoldOf(ctx, a.ID, sess.SessionID)
	if err != nil {
		return nil, err
	}
	var live []store.ScopeGrant
	for _, g := range grants {
		if g.Duration == domain.ScopeTurn && (!held || g.HoldSeq != holdSeq) {
			continue // the turn it was granted for is over
		}
		live = append(live, g)
	}
	return live, nil
}

// ScopeAllows reports whether the session behind a holds a live grant of kind that names exactly target. The auth
// layer asks it when a session token misses its scope (ADR-0034): a lookup of the hub's records, never of the token.
func (s *Service) ScopeAllows(ctx context.Context, a auth.Actor, kind, target string) (bool, error) {
	if target == "" {
		return false, nil
	}
	grants, err := s.liveGrants(ctx, a, kind, target)
	return len(grants) > 0, err
}

// GrantedThreads are the threads the session may read through a live `read_thread` grant.
func (s *Service) GrantedThreads(ctx context.Context, a auth.Actor) ([]string, error) {
	grants, err := s.liveGrants(ctx, a, domain.ScopeReadThread, "")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, g := range grants {
		if !slices.Contains(out, g.Target) {
			out = append(out, g.Target)
		}
	}
	return out, nil
}

// expireScopes ends the requests whose turn is over: an open one expires with its card, a granted one's grant ends
// (24 hours past, or its turn over). It returns how many it ended. Reads (scopeView) don't depend on it: they work
// out the state themselves; this only closes the card and writes the events.
func (s *Service) expireScopes(ctx context.Context) (int, error) {
	rows, err := s.q.ScopeRequestsToSweep(ctx, 200)
	if err != nil {
		return 0, err
	}
	ended := 0
	for _, r := range rows {
		over, err := s.turnOver(ctx, r)
		if err != nil {
			return ended, err
		}
		now := s.Clock.Now()
		switch r.State {
		case domain.ScopeOpen:
			ask, err := s.q.AskByID(ctx, r.AskID)
			if err != nil {
				return ended, err
			}
			closed := ask.State != domain.StateOpen || (ask.ExpiresAt != nil && !ask.ExpiresAt.After(now))
			if !over && !closed {
				continue
			}
		case domain.ScopeGranted:
			g, err := s.q.ScopeGrantOfRequest(ctx, r.ID)
			if err != nil {
				return ended, err
			}
			if !s.grantEnded(ctx, g, over, now) {
				continue
			}
		}
		ok, err := s.endScope(ctx, r)
		if err != nil {
			return ended, fmt.Errorf("expire scope request %s: %w", r.ID, err)
		}
		if ok {
			ended++
		}
	}
	return ended, nil
}

// endScope writes scope.expired for a request (and ends its open card), as the hub itself.
func (s *Service) endScope(ctx context.Context, r store.ScopeRequest) (bool, error) {
	before, err := s.q.AskByID(ctx, r.AskID)
	if err != nil {
		return false, err
	}
	views, err := s.views(ctx, []store.Ask{before})
	if err != nil {
		return false, err
	}
	cmd := eventstore.Command{ActorID: eventstore.SystemActor, Operation: "expire_scope_request"}
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[bool], error) {
		ask, err := store.New(tx).LockAsk(ctx, r.AskID)
		if err != nil {
			return eventstore.Decision[bool]{}, err
		}
		row, err := store.New(tx).LockScopeRequest(ctx, r.ID)
		if err != nil {
			return eventstore.Decision[bool]{}, err
		}
		if row.State != domain.ScopeOpen && row.State != domain.ScopeGranted {
			return eventstore.Decision[bool]{}, nil
		}
		expired := domain.ScopeExpiredEvent{RequestID: row.ID}
		if row.State == domain.ScopeGranted {
			g, err := store.New(tx).ScopeGrantOfRequest(ctx, row.ID)
			if err != nil {
				return eventstore.Decision[bool]{}, err
			}
			expired.GrantID = g.ID
			return eventstore.Decision[bool]{Events: []eventstore.NewEvent{scopeEvent(row.ID, row.AgentID, expired)}, Result: true}, nil
		}
		events := []eventstore.NewEvent{scopeEvent(row.ID, row.AgentID, expired)}
		if ask.State == domain.StateOpen {
			events = append(events, askEvent(ask.ID, ask.Scope, domain.AskExpired{AskID: ask.ID, MessageID: ask.MessageID}))
			facts := approvalFacts(views[0], ask)
			facts.State = domain.StateExpired
			updated, err := s.updateCard(ctx, tx, ask.MessageID, facts)
			if err != nil {
				return eventstore.Decision[bool]{}, err
			}
			events = append(events, updated...)
		}
		return eventstore.Decision[bool]{Events: events, Result: true}, nil
	})
	return out.Result, err
}
