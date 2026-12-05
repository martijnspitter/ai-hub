// Package app implements the task use cases (ADR-0010, #174): creating a task from a thread, claiming it with a lease,
// renewing, releasing, completing, failing and cancelling it, and listing tasks.
package app

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Thread is a thread a task can be made of, as the messaging module knows it.
type Thread struct {
	ID      string // its root message's id
	SpaceID string
	Channel string // the channel's name
	Direct  bool   // a direct conversation: no tasks there
}

// ThreadOf resolves any message in a thread the actor can see to the thread, or fails with the messaging module's
// not-found error. The messaging module implements it.
type ThreadOf func(ctx context.Context, a auth.Actor, ref string) (Thread, error)

// Service is the tasks module's application service.
type Service struct {
	events    *eventstore.Store
	q         *store.Queries
	directory auth.Directory
	threadOf  ThreadOf
	clock     kernel.Clock
}

// New creates the service. directory resolves handles, profiles and units (identity), threadOf threads (messaging);
// clock says when leases end (nil: the system clock).
func New(events *eventstore.Store, pool *pgxpool.Pool, directory auth.Directory, threadOf ThreadOf, clock kernel.Clock) *Service {
	if clock == nil {
		clock = kernel.SystemClock{}
	}
	return &Service{events: events, q: store.New(pool), directory: directory, threadOf: threadOf, clock: clock}
}

// Errors of the use cases (the rules are in domain).
var (
	ErrNotInChannel = kernel.Invalid("task_not_in_channel", "tasks live in channel threads, not in direct conversations",
		"Make a task of a thread in a channel.")
	ErrTaskExists = kernel.Conflict("task_exists", "this thread is a task already",
		"Find it with hub tasks --thread <id>.")
	ErrUnknownDependency = kernel.Invalid("unknown_task_dependency", "a task this one depends on doesn't exist",
		"Depend on tasks by id (tsk_…) from hub tasks.")
	ErrUnknownAssignee = kernel.Invalid("unknown_assignee", "no person or agent has this handle",
		"Use a handle like bob or bob/agent.")
	ErrInvalidFilter = kernel.Invalid("invalid_task_filter", "a label filter is key=value and states are open, claimed, held, done, failed or cancelled",
		"For example label=area=api.")
	ErrUnknownAnchor = kernel.Invalid("unknown_task_anchor", "the task to move this one before or after doesn't exist",
		"Name a task by id (tsk_…) from hub tasks.")
	ErrNoAgentFor = kernel.Invalid("unknown_assignee", "this person has no agent", "Every person gets one when they first sign in.")
)

// View is a task with the people and agents in it resolved.
type View struct {
	Task    store.TasksWithReady
	Creator auth.Profile
	Claimer *auth.Profile
	Hint    *auth.Profile
}

// Create makes a task of the thread ref points into.
type Create struct {
	ThreadRef      string
	Title          string
	Labels         map[string]string
	DependsOn      []string
	AssigneeHandle string // "" for none
	Refs           []string
}

// Create creates a task.
func (s *Service) Create(ctx context.Context, a auth.Actor, idemKey string, in Create) (View, error) {
	thread, err := s.threadOf(ctx, a, in.ThreadRef)
	if err != nil {
		return View{}, err
	}
	if thread.Direct {
		return View{}, ErrNotInChannel
	}
	hint, err := s.assignee(ctx, in.AssigneeHandle)
	if err != nil {
		return View{}, err
	}
	id := kernel.NewID("tsk")
	cmd := a.Command("create_task", idemKey, eventstore.HashRequest(in))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		if _, err := q.TaskIDOfThread(ctx, thread.ID); err == nil {
			return eventstore.Decision[string]{}, ErrTaskExists
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return eventstore.Decision[string]{}, err
		}
		if len(in.DependsOn) > 0 {
			found, err := q.ExistingTaskIDs(ctx, in.DependsOn)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			for _, dep := range in.DependsOn {
				if !slices.Contains(found, dep) {
					return eventstore.Decision[string]{}, ErrUnknownDependency
				}
			}
		}
		events, err := domain.Create(domain.NewTask{
			TaskID: id, ThreadID: thread.ID, SpaceID: thread.SpaceID, Channel: thread.Channel, Title: in.Title, Labels: in.Labels,
			DependsOn: in.DependsOn, AssigneeHint: hint, Refs: in.Refs,
		})
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: toEvents(events), Result: id}, nil
	})
	if db.IsUniqueViolation(err) {
		return View{}, ErrTaskExists
	}
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, out.Result)
}

// assignee resolves a handle to the actor id a task is hinted at: a person's hint is their agent, the one that claims.
func (s *Service) assignee(ctx context.Context, handle string) (string, error) {
	handle = strings.TrimPrefix(strings.TrimSpace(handle), "@")
	if handle == "" {
		return "", nil
	}
	found, err := s.directory.ProfilesByHandle(ctx, []string{handle})
	if err != nil {
		return "", err
	}
	p, ok := found[handle]
	if !ok {
		return "", ErrUnknownAssignee
	}
	if p.Kind != "user" {
		return p.ID, nil
	}
	unit, err := s.directory.Unit(ctx, p.ID)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(unit, func(id string) bool { return id != p.ID })
	if i < 0 {
		return "", ErrNoAgentFor
	}
	return unit[i], nil
}

// Get returns a task.
func (s *Service) Get(ctx context.Context, id string) (View, error) {
	row, err := s.q.TaskByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return View{}, domain.ErrTaskNotFound
	}
	if err != nil {
		return View{}, err
	}
	views, err := s.views(ctx, []store.TasksWithReady{row})
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}

// Filter narrows List; empty fields match every task.
type Filter struct {
	Channel  string
	States   []string
	Ready    bool
	Label    string // key=value
	ThreadID string
}

var allStates = []string{domain.StateOpen, domain.StateClaimed, domain.StateHeld, domain.StateDone, domain.StateFailed, domain.StateCancelled}

func splitLabel(label string) (key, value string, err error) {
	if label == "" {
		return "", "", nil
	}
	key, value, ok := strings.Cut(label, "=")
	if !ok || key == "" {
		return "", "", ErrInvalidFilter
	}
	return key, value, nil
}

// List returns tasks matching the filter, oldest first.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]View, string, error) {
	key, value, err := splitLabel(f.Label)
	if err != nil {
		return nil, "", err
	}
	for _, st := range f.States {
		if !slices.Contains(allStates, st) {
			return nil, "", ErrInvalidFilter
		}
	}
	states := f.States
	if states == nil {
		states = []string{}
	}
	rows, err := s.q.ListTasks(ctx, store.ListTasksParams{
		After: after, Channel: f.Channel, States: states, ReadyOnly: f.Ready, LabelKey: key, LabelValue: value, ThreadID: f.ThreadID, MaxRows: int32(limit + 1),
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	views, err := s.views(ctx, rows)
	return views, next, err
}

// ClaimFilter says which ready task claim-ready takes.
type ClaimFilter struct {
	Channel string
	Label   string // key=value
}

// ClaimReady claims the oldest task the agent may take next. It returns false when there is none.
func (s *Service) ClaimReady(ctx context.Context, a auth.Actor, idemKey string, f ClaimFilter, lease time.Duration) (View, bool, error) {
	key, value, err := splitLabel(f.Label)
	if err != nil {
		return View{}, false, err
	}
	if a.Kind != auth.KindAgent {
		return View{}, false, domain.ErrAgentsOnly
	}
	now := s.clock.Now()
	out, err := eventstore.Execute(ctx, s.events, a.Command("claim_ready_task", idemKey, eventstore.HashRequest(f, lease)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			id, err := q.LockReadyTask(ctx, store.LockReadyTaskParams{Now: now, AgentID: a.ID, Channel: f.Channel, LabelKey: key, LabelValue: value})
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, nil
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			t, err := loadTask(ctx, q, id)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Claim(t, domain.Claimer{ID: a.ID, Agent: true}, lease, now)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(events), Result: id}, nil
		})
	if err != nil || out.Result == "" {
		return View{}, false, err
	}
	v, err := s.Get(ctx, out.Result)
	return v, err == nil, err
}

// Claim claims a task with a lease.
func (s *Service) Claim(ctx context.Context, a auth.Actor, idemKey, taskID string, lease time.Duration) (View, error) {
	now := s.clock.Now()
	return s.change(ctx, a, "claim_task", idemKey, taskID, eventstore.HashRequest(taskID, lease), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Claim(t, domain.Claimer{ID: a.ID, Agent: a.Kind == auth.KindAgent}, lease, now)
	})
}

// Renew extends the lease of the agent's own claim.
func (s *Service) Renew(ctx context.Context, a auth.Actor, idemKey, taskID string, lease time.Duration) (View, error) {
	now := s.clock.Now()
	return s.change(ctx, a, "renew_task", idemKey, taskID, eventstore.HashRequest(taskID, lease), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Renew(t, a.ID, lease, now)
	})
}

// Release gives the agent's claim back.
func (s *Service) Release(ctx context.Context, a auth.Actor, idemKey, taskID string) (View, error) {
	return s.change(ctx, a, "release_task", idemKey, taskID, eventstore.HashRequest(taskID), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Release(t, a.ID)
	})
}

// Complete records the result of the agent's claimed task.
func (s *Service) Complete(ctx context.Context, a auth.Actor, idemKey, taskID, result string, evidence []domain.Evidence) (View, error) {
	return s.change(ctx, a, "complete_task", idemKey, taskID, eventstore.HashRequest(taskID, result, evidence), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Complete(t, a.ID, result, evidence)
	})
}

// Fail records that the agent could not finish its claimed task.
func (s *Service) Fail(ctx context.Context, a auth.Actor, idemKey, taskID, reason string) (View, error) {
	return s.change(ctx, a, "fail_task", idemKey, taskID, eventstore.HashRequest(taskID, reason), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Fail(t, a.ID, reason)
	})
}

// Cancel cancels a task; only its creator's unit may.
func (s *Service) Cancel(ctx context.Context, a auth.Actor, idemKey, taskID string) (View, error) {
	unit, err := s.creatorsUnit(ctx, taskID)
	if err != nil {
		return View{}, err
	}
	return s.change(ctx, a, "cancel_task", idemKey, taskID, eventstore.HashRequest(taskID), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Cancel(t, domain.Canceller{ActorID: a.ID, Unit: unit})
	})
}

// creatorsUnit is who forms the unit of the task's creator (it never changes), or the not-found error.
func (s *Service) creatorsUnit(ctx context.Context, taskID string) ([]string, error) {
	existing, err := s.q.TaskByID(ctx, taskID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.directory.Unit(ctx, existing.CreatedBy)
}

// Hold puts an open task on hold: claim-ready skips it until it is resumed. Its creator's unit may.
func (s *Service) Hold(ctx context.Context, a auth.Actor, idemKey, taskID string) (View, error) {
	unit, err := s.creatorsUnit(ctx, taskID)
	if err != nil {
		return View{}, err
	}
	return s.change(ctx, a, "hold_task", idemKey, taskID, eventstore.HashRequest(taskID), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Hold(t, domain.Manager{ActorID: a.ID, Unit: unit})
	})
}

// Resume opens a held task again. Its creator's unit may.
func (s *Service) Resume(ctx context.Context, a auth.Actor, idemKey, taskID string) (View, error) {
	unit, err := s.creatorsUnit(ctx, taskID)
	if err != nil {
		return View{}, err
	}
	return s.change(ctx, a, "resume_task", idemKey, taskID, eventstore.HashRequest(taskID), func(t domain.Task) ([]kernel.Event, error) {
		return domain.Resume(t, domain.Manager{ActorID: a.ID, Unit: unit})
	})
}

// Move puts a task right before or after another one in the queue. Its creator's unit may.
func (s *Service) Move(ctx context.Context, a auth.Actor, idemKey, taskID, beforeID, afterID string) (View, error) {
	unit, err := s.creatorsUnit(ctx, taskID)
	if err != nil {
		return View{}, err
	}
	return s.changeChecked(ctx, a, "move_task", idemKey, taskID, eventstore.HashRequest(taskID, beforeID, afterID), func(ctx context.Context, q *store.Queries, t domain.Task) ([]kernel.Event, error) {
		events, err := domain.Move(t, domain.Manager{ActorID: a.ID, Unit: unit}, beforeID, afterID)
		if err != nil {
			return nil, err
		}
		if _, err := q.TaskByID(ctx, cmp.Or(beforeID, afterID)); errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnknownAnchor
		} else if err != nil {
			return nil, err
		}
		return events, nil
	})
}

// change locks the task, lets the domain decide and returns the task as it is afterwards.
func (s *Service) change(ctx context.Context, a auth.Actor, operation, idemKey, taskID, hash string, decide func(domain.Task) ([]kernel.Event, error)) (View, error) {
	return s.changeChecked(ctx, a, operation, idemKey, taskID, hash, func(_ context.Context, _ *store.Queries, t domain.Task) ([]kernel.Event, error) { return decide(t) })
}

// changeChecked is change for a decision that needs to read more of the read models.
func (s *Service) changeChecked(ctx context.Context, a auth.Actor, operation, idemKey, taskID, hash string, decide func(context.Context, *store.Queries, domain.Task) ([]kernel.Event, error)) (View, error) {
	_, err := eventstore.Execute(ctx, s.events, a.Command(operation, idemKey, hash), func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		if _, err := q.LockTask(ctx, taskID); errors.Is(err, pgx.ErrNoRows) {
			return eventstore.Decision[string]{}, domain.ErrTaskNotFound
		} else if err != nil {
			return eventstore.Decision[string]{}, err
		}
		t, err := loadTask(ctx, q, taskID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		events, err := decide(ctx, q, t)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: toEvents(events), Result: taskID}, nil
	})
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, taskID)
}

// ExpireLeases records the expiry of every claim whose lease ended, so the tasks are open again, and returns how many.
func (s *Service) ExpireLeases(ctx context.Context) (int, error) {
	ids, err := s.q.ExpiredTaskLeases(ctx, new(s.clock.Now()))
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		cmd := eventstore.Command{ActorID: eventstore.SystemActor, Operation: "expire_task_lease"}
		out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[int], error) {
			q := store.New(tx)
			if _, err := q.LockTask(ctx, id); err != nil {
				return eventstore.Decision[int]{}, err
			}
			t, err := loadTask(ctx, q, id) // again, in the transaction: it may have been renewed since
			if err != nil {
				return eventstore.Decision[int]{}, err
			}
			events := domain.Expire(t, s.clock.Now())
			return eventstore.Decision[int]{Events: toEvents(events), Result: len(events)}, nil
		})
		if err != nil {
			return n, err
		}
		n += out.Result
	}
	return n, nil
}

// RunLeaseSweep opens tasks whose lease ended every interval until ctx is cancelled.
func (s *Service) RunLeaseSweep(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		if _, err := s.ExpireLeases(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "expiring task leases failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func loadTask(ctx context.Context, q *store.Queries, id string) (domain.Task, error) {
	row, err := q.TaskByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, nil
	}
	if err != nil {
		return domain.Task{}, err
	}
	t := domain.Task{Exists: true, ID: row.ID, State: row.State, CreatedBy: row.CreatedBy, DependenciesDone: row.DependenciesDone}
	if row.AssigneeHint != nil {
		t.AssigneeHint = *row.AssigneeHint
	}
	if row.ClaimedBy != nil {
		t.ClaimedBy = *row.ClaimedBy
	}
	if row.LeaseExpiresAt != nil {
		t.LeaseExpiresAt = *row.LeaseExpiresAt
	}
	return t, nil
}

func toEvents(events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: "task:" + taskIDOf(e), Scope: "org", Data: e}
	}
	return out
}

func taskIDOf(e kernel.Event) string {
	switch ev := e.(type) {
	case domain.TaskCreated:
		return ev.TaskID
	case domain.TaskClaimed:
		return ev.TaskID
	case domain.TaskRenewed:
		return ev.TaskID
	case domain.TaskReleased:
		return ev.TaskID
	case domain.TaskLeaseExpired:
		return ev.TaskID
	case domain.TaskCompleted:
		return ev.TaskID
	case domain.TaskFailed:
		return ev.TaskID
	case domain.TaskCancelled:
		return ev.TaskID
	case domain.TaskHeld:
		return ev.TaskID
	case domain.TaskResumed:
		return ev.TaskID
	case domain.TaskMoved:
		return ev.TaskID
	}
	return ""
}

func (s *Service) views(ctx context.Context, rows []store.TasksWithReady) ([]View, error) {
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.CreatedBy)
		if r.ClaimedBy != nil {
			ids = append(ids, *r.ClaimedBy)
		}
		if r.AssigneeHint != nil {
			ids = append(ids, *r.AssigneeHint)
		}
	}
	profiles, err := s.directory.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	profile := func(id string) auth.Profile {
		if p, ok := profiles[id]; ok {
			return p
		}
		return auth.Profile{Kind: "user", ID: id, Handle: id, DisplayName: id}
	}
	out := make([]View, len(rows))
	for i, r := range rows {
		v := View{Task: r, Creator: profile(r.CreatedBy)}
		if r.ClaimedBy != nil {
			p := profile(*r.ClaimedBy)
			v.Claimer = &p
		}
		if r.AssigneeHint != nil {
			p := profile(*r.AssigneeHint)
			v.Hint = &p
		}
		out[i] = v
	}
	return out, nil
}
