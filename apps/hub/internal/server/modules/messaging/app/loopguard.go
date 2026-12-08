package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Limits reads an agent's loop guard limits (#95) through the command's transaction. They are part of the agent's
// policy, so the asks module implements it; without it every agent has the defaults.
type Limits interface {
	AgentLimits(ctx context.Context, tx pgx.Tx, agentID string) (maxAgentHops, agentThreadBudget int, err error)
}

// Option configures the service.
type Option func(*Service)

// WithLimits reads agents' loop guard limits from l.
func WithLimits(l Limits) Option { return func(s *Service) { s.limits = l } }

// budgetWindow is how far back the agent budget counts a thread's agent messages.
const budgetWindow = time.Hour

// trailingWindow is how many of a thread's latest messages the loop guard looks at.
const trailingWindow = 100

func (s *Service) limitsOf(ctx context.Context, tx pgx.Tx, agentID string) (domain.Limits, error) {
	if s.limits == nil {
		return domain.Limits{MaxAgentHops: domain.DefaultMaxAgentHops, AgentThreadBudget: domain.DefaultAgentThreadBudget}, nil
	}
	hops, budget, err := s.limits.AgentLimits(ctx, tx, agentID)
	return domain.Limits{MaxAgentHops: hops, AgentThreadBudget: budget}, err
}

// guard is the loop guard for a write by authorID (whose unit is unit) in threadID, "" for a new thread, reacting to
// trigger ("" for none): it returns the message's hop, or refuses an agent past its limits.
func (s *Service) guard(ctx context.Context, tx pgx.Tx, authorID string, unit []string, trigger, threadID string) (int, error) {
	if !domain.IsAgent(authorID) {
		return 0, nil
	}
	q := store.New(tx)
	triggerHop, err := hopOf(ctx, q, unit, authorID, trigger)
	if err != nil {
		return 0, err
	}
	trailing, recent, err := threadLoad(ctx, q, threadID)
	if err != nil {
		return 0, err
	}
	hop := domain.Hop(authorID, trailing, triggerHop)
	limits, err := s.limitsOf(ctx, tx, authorID)
	if err != nil {
		return 0, err
	}
	return hop, domain.CheckLoopGuard(authorID, hop, domain.BudgetedMessages(authorID, trailing, recent), limits)
}

// hopOf is the hop the trigger message passes on to a message by authorID, -1 without a trigger; a message unit
// can't see is no trigger. Reacting to the author's own message is no change of agent (#375).
func hopOf(ctx context.Context, q *store.Queries, unit []string, authorID, trigger string) (int, error) {
	if trigger == "" {
		return -1, nil
	}
	m, err := q.MessageByID(ctx, trigger)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.ErrInvalidTrigger
	}
	if err != nil {
		return 0, err
	}
	sp, err := q.SpaceByID(ctx, m.SpaceID)
	if err != nil {
		return 0, err
	}
	if sp.Kind == kindDirect {
		d, err := directState(ctx, q, sp)
		if err != nil {
			return 0, err
		}
		if !d.VisibleTo(unit) {
			return 0, domain.ErrInvalidTrigger
		}
	}
	if sp.Kind == kindSwarm && !swarmOf(sp).VisibleTo(unit) {
		return 0, domain.ErrInvalidTrigger
	}
	return domain.TriggerHop(authorID, m.AuthorID, int(m.Hop)), nil
}

// threadLoad is how the thread ends (the agents' turns since its latest person's message), and how many agent
// messages it got within budgetWindow since then; empty and 0 for a new thread.
func threadLoad(ctx context.Context, q *store.Queries, threadID string) (trailing domain.Trail, recent int, err error) {
	if threadID == "" {
		return domain.Trail{}, 0, nil
	}
	authors, err := q.LatestAuthorsInThread(ctx, store.LatestAuthorsInThreadParams{ThreadID: threadID, MaxRows: trailingWindow})
	if err != nil {
		return domain.Trail{}, 0, err
	}
	n, err := q.RecentAgentMessagesInThread(ctx, store.RecentAgentMessagesInThreadParams{ThreadID: threadID, Since: time.Now().Add(-budgetWindow)})
	return domain.TrailingTurns(authors), int(n), err
}

// ReplyLimit tells another module's command (a wake request) whether agentID's reply in threadID to trigger would
// pass the loop guard with these limits: "" when it would, else agent_loop_limit or agent_budget_exceeded.
func (TxThreads) ReplyLimit(ctx context.Context, tx pgx.Tx, agentID, threadID, trigger string, maxAgentHops, agentThreadBudget int) (string, error) {
	q := store.New(tx)
	m, err := q.MessageByID(ctx, trigger)
	if err != nil {
		return "", err
	}
	trailing, recent, err := threadLoad(ctx, q, threadID)
	if err != nil {
		return "", err
	}
	hop := domain.Hop(agentID, trailing, domain.TriggerHop(agentID, m.AuthorID, int(m.Hop)))
	var ke *kernel.Error
	if err := domain.CheckLoopGuard(agentID, hop, domain.BudgetedMessages(agentID, trailing, recent), domain.Limits{MaxAgentHops: maxAgentHops, AgentThreadBudget: agentThreadBudget}); errors.As(err, &ke) {
		return ke.Code, nil
	}
	return "", nil
}

// LimitOwners are the people to tell when the loop guard stops agents in threadID: the owners of the agents that
// end the thread and of the agents named (the one refused, the trigger's author). It returns those agents too, for
// the notice to name. Read outside a command.
func (s *Service) LimitOwners(ctx context.Context, threadID string, agentIDs ...string) (owners, agents []auth.Profile, err error) {
	ids, err := limitAgents(ctx, s.q, threadID, agentIDs)
	if err != nil {
		return nil, nil, err
	}
	agents, err = s.profilesOf(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	owners, err = s.ownersOf(ctx, ids)
	return owners, agents, err
}

func (s *Service) profilesOf(ctx context.Context, ids []string) ([]auth.Profile, error) {
	profiles, err := s.directory.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]auth.Profile, 0, len(ids))
	for _, id := range ids {
		if p, ok := profiles[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *Service) ownersOf(ctx context.Context, agents []string) ([]auth.Profile, error) {
	var owners []string
	for _, id := range agents {
		unit, err := s.directory.Unit(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, member := range unit {
			if member != id && !slices.Contains(owners, member) {
				owners = append(owners, member)
			}
		}
	}
	profiles, err := s.directory.Profiles(ctx, owners)
	if err != nil {
		return nil, err
	}
	out := make([]auth.Profile, 0, len(owners))
	for _, id := range owners {
		if p, ok := profiles[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// LimitAgents are the agents whose owners hear when the loop guard stops agents in threadID, read through another
// module's command transaction: the agents that end the thread and the agents named (the one refused, the
// trigger's author).
func (TxThreads) LimitAgents(ctx context.Context, tx pgx.Tx, threadID string, agentIDs ...string) ([]string, error) {
	return limitAgents(ctx, store.New(tx), threadID, agentIDs)
}

func limitAgents(ctx context.Context, q *store.Queries, threadID string, named []string) ([]string, error) {
	authors, err := q.LatestAuthorsInThread(ctx, store.LatestAuthorsInThreadParams{ThreadID: threadID, MaxRows: trailingWindow})
	if err != nil {
		return nil, err
	}
	agents := slices.DeleteFunc(slices.Clone(named), func(id string) bool { return !domain.IsAgent(id) })
	for _, id := range authors {
		if domain.IsPerson(id) {
			break
		}
		if domain.IsAgent(id) && !slices.Contains(agents, id) {
			agents = append(agents, id)
		}
	}
	return agents, nil
}

// PostLimitNotice posts the hub's notice to the owners that the loop guard stopped their agents in threadID (code:
// agent_loop_limit or agent_budget_exceeded), through another module's command. It posts nothing while the thread's
// latest message already is a notice from the hub, so a refused agent retrying doesn't repeat it.
func (TxThreads) PostLimitNotice(ctx context.Context, tx pgx.Tx, threadID, noticeID, code string, owners, agents []auth.Profile, maxAgentHops, agentThreadBudget int) (Placed, error) {
	q := store.New(tx)
	latest, err := q.LatestAuthorsInThread(ctx, store.LatestAuthorsInThreadParams{ThreadID: threadID, MaxRows: 1})
	if err != nil {
		return Placed{}, err
	}
	if len(owners) == 0 || (len(latest) == 1 && latest[0] == eventstore.SystemActor) {
		return Placed{}, nil
	}
	handles, ids := make([]string, len(owners)), make([]string, len(owners))
	for i, o := range owners {
		handles[i], ids[i] = o.Handle, o.ID
	}
	agentHandles := make([]string, len(agents))
	for i, a := range agents {
		agentHandles[i] = a.Handle
	}
	body := domain.LimitNotice(code, handles, agentHandles, domain.Limits{MaxAgentHops: maxAgentHops, AgentThreadBudget: agentThreadBudget})
	return TxThreads{}.PostNotice(ctx, tx, threadID, noticeID, body, ids)
}

// notifyLimit tells the owners when the loop guard refused a's write (err) in the thread of threadRef (any message
// in it, the trigger's for a new thread). Failing to tell them doesn't change the refusal.
func (s *Service) notifyLimit(ctx context.Context, a auth.Actor, err error, threadRef, trigger string) {
	var ke *kernel.Error
	if !errors.As(err, &ke) || (ke.Code != domain.ErrAgentLoopLimit.Code && ke.Code != domain.ErrAgentBudgetExceeded.Code) || threadRef == "" {
		return
	}
	m, lookupErr := s.q.MessageByID(ctx, threadRef)
	if lookupErr != nil {
		return
	}
	agents := []string{a.ID}
	if trigger != "" {
		if t, err := s.q.MessageByID(ctx, trigger); err == nil {
			agents = append(agents, t.AuthorID)
		}
	}
	owners, limitAgents, lookupErr := s.LimitOwners(ctx, m.ThreadID, agents...)
	if lookupErr != nil {
		return
	}
	noticeID := kernel.NewID("msg")
	_, noticeErr := eventstore.Execute(ctx, s.events, a.Command("loop_guard_notice", "", ""),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			limits, err := s.limitsOf(ctx, tx, a.ID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			placed, err := TxThreads{}.PostLimitNotice(ctx, tx, m.ThreadID, noticeID, ke.Code, owners, limitAgents, limits.MaxAgentHops, limits.AgentThreadBudget)
			return eventstore.Decision[string]{Events: placed.Events, Result: noticeID}, err
		})
	if noticeErr != nil {
		// The refusal stands; the owners just weren't told. Say so (ids and codes only, never content).
		s.logger.ErrorContext(ctx, "loop guard notice not posted",
			"thread", m.ThreadID, "actor", a.ID, "code", ke.Code, "error", noticeErr)
	}
}
