// Package app implements what the readers of a thread are told about the agents answering in it (#279): a policy
// that announces every change of the read model to the thread's own scope, and the read of the current state.
package app

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/store"
	messagingdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// TxThreads is what the policy asks messaging, through the command's transaction.
type TxThreads interface {
	ScopeOfThread(ctx context.Context, tx pgx.Tx, threadID string) (scope string, ok bool, err error)
}

// TxActors reads profiles through the command's transaction (identity implements it).
type TxActors interface {
	Profiles(ctx context.Context, tx pgx.Tx, ids []string) (map[string]auth.Profile, error)
}

// Policy announces each change of an agent's activity in a thread as an event scoped like the thread itself, so
// exactly the people who can read the thread are told, and nobody learns anything about the agent's other threads
// (ADR-0007). It runs after the projector, which says which rows the event changed.
type Policy struct {
	threads TxThreads
	actors  TxActors
}

// NewPolicy creates the policy.
func NewPolicy(threads TxThreads, actors TxActors) Policy {
	return Policy{threads: threads, actors: actors}
}

var _ eventstore.Policy = Policy{}

// Name implements eventstore.Policy.
func (Policy) Name() string { return "activity" }

// React implements eventstore.Policy.
func (p Policy) React(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) ([]eventstore.NewEvent, error) {
	if e.Type == domain.TypeChanged {
		return nil, nil
	}
	rows, err := store.New(tx).ActivityChangedBy(ctx, e.ID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, r := range rows {
		scope, ok, err := p.threads.ScopeOfThread(ctx, tx, r.ThreadID)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		profiles, err := p.actors.Profiles(ctx, tx, []string{r.AgentID})
		if err != nil {
			return nil, err
		}
		out = append(out, eventstore.NewEvent{Subject: "thread:" + r.ThreadID, Scope: scope, Data: changed(r, profiles[r.AgentID])})
	}
	return out, nil
}

func changed(r store.ThreadAgentActivity, agent auth.Profile) domain.Changed {
	c := domain.Changed{
		ThreadID: r.ThreadID, AgentID: r.AgentID, AgentHandle: agent.Handle, AgentName: agent.DisplayName,
		State: r.State, RunnerOffline: r.RunnerOffline, Since: r.Since,
		QueuedCount: len(r.QueuedMessageIds), QueuedMessageIDs: r.QueuedMessageIds,
	}
	if agent.OnBehalfOf != nil {
		c.OwnerName = agent.OnBehalfOf.DisplayName
	}
	if r.AskID != nil {
		c.AskID = *r.AskID
	}
	return c
}

// Threads is what the service asks messaging.
type Threads interface {
	// ThreadScope resolves a message id to its thread and the scope of the thread's events (ErrThreadNotFound for none).
	ThreadScope(ctx context.Context, messageID string) (threadID, scope string, err error)
	CanSeeScope(ctx context.Context, a auth.Actor, scope string) (bool, error)
}

// Profiles resolves actor ids (identity implements it).
type Profiles interface {
	Profiles(ctx context.Context, ids []string) (map[string]auth.Profile, error)
}

// Service reads the activity.
type Service struct {
	q        *store.Queries
	threads  Threads
	profiles Profiles
}

// New creates the service.
func New(pool *pgxpool.Pool, threads Threads, profiles Profiles) *Service {
	return &Service{q: store.New(pool), threads: threads, profiles: profiles}
}

// Activity is what one agent is doing in a thread.
type Activity struct {
	Agent         auth.Profile
	State         string
	RunnerOffline bool
	AskID         string
	Since         time.Time
	QueuedIDs     []string // messages waiting for the agent's next turn (#367), oldest first
}

// OfThread returns what agents are doing in the thread of ref (any message in it) now, for a reader who can read
// the thread: a thread the reader can't see is as unknown as one that doesn't exist.
func (s *Service) OfThread(ctx context.Context, a auth.Actor, ref string) (threadID string, out []Activity, err error) {
	threadID, scope, err := s.threads.ThreadScope(ctx, ref)
	if err != nil {
		return "", nil, err
	}
	ok, err := s.threads.CanSeeScope(ctx, a, scope)
	if err != nil {
		return "", nil, err
	}
	if !ok {
		return "", nil, messagingdomain.ErrThreadNotFound
	}
	rows, err := s.q.ActivityOfThread(ctx, threadID)
	if err != nil {
		return "", nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.AgentID
	}
	profiles, err := s.profiles.Profiles(ctx, ids)
	if err != nil {
		return "", nil, err
	}
	out = make([]Activity, len(rows))
	for i, r := range rows {
		out[i] = Activity{Agent: profiles[r.AgentID], State: r.State, RunnerOffline: r.RunnerOffline, Since: r.Since, QueuedIDs: r.QueuedMessageIds}
		if r.AskID != nil {
			out[i].AskID = *r.AskID
		}
	}
	return threadID, out, nil
}
