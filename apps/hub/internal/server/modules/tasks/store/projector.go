package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Projector keeps tasks in step with the log (in the command's transaction).
type Projector struct{}

var _ eventstore.Projector = Projector{}

// Name implements eventstore.Projector.
func (Projector) Name() string { return "tasks" }

// Project implements eventstore.Projector.
func (Projector) Project(ctx context.Context, tx pgx.Tx, e eventstore.Recorded) error {
	q := New(tx)
	switch e.Type {
	case domain.TypeTaskCreated:
		var ev domain.TaskCreated
		if err := e.Decode(&ev); err != nil {
			return err
		}
		labels, err := json.Marshal(nonNilMap(ev.Labels))
		if err != nil {
			return err
		}
		var hint *string
		if ev.AssigneeHint != "" {
			hint = &ev.AssigneeHint
		}
		return q.InsertTask(ctx, InsertTaskParams{
			ID: ev.TaskID, ThreadID: ev.ThreadID, SpaceID: ev.SpaceID, Channel: ev.Channel, Title: ev.Title, Labels: labels,
			DependsOn: nonNil(ev.DependsOn), AssigneeHint: hint, Refs: nonNil(ev.Refs), CreatedBy: e.ActorID, CreatedAt: e.OccurredAt,
		})
	case domain.TypeTaskClaimed:
		var ev domain.TaskClaimed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskClaimed(ctx, SetTaskClaimedParams{ID: ev.TaskID, ClaimedBy: &ev.AgentID, LeaseExpiresAt: &ev.LeaseExpiresAt, ClaimedAt: &e.OccurredAt})
	case domain.TypeTaskRenewed:
		var ev domain.TaskRenewed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskLease(ctx, SetTaskLeaseParams{ID: ev.TaskID, LeaseExpiresAt: &ev.LeaseExpiresAt, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskReleased:
		var ev domain.TaskReleased
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskOpen(ctx, SetTaskOpenParams{ID: ev.TaskID, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskLeaseExpired:
		var ev domain.TaskLeaseExpired
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskOpen(ctx, SetTaskOpenParams{ID: ev.TaskID, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskCompleted:
		var ev domain.TaskCompleted
		if err := e.Decode(&ev); err != nil {
			return err
		}
		evidence := ev.Evidence
		if evidence == nil {
			evidence = []domain.Evidence{}
		}
		raw, err := json.Marshal(evidence)
		if err != nil {
			return err
		}
		return q.SetTaskDone(ctx, SetTaskDoneParams{ID: ev.TaskID, Result: ev.Result, Evidence: raw, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskFailed:
		var ev domain.TaskFailed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskFailed(ctx, SetTaskFailedParams{ID: ev.TaskID, Result: ev.Reason, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskCancelled:
		var ev domain.TaskCancelled
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskCancelled(ctx, SetTaskCancelledParams{ID: ev.TaskID, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskHeld:
		var ev domain.TaskHeld
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskHeld(ctx, SetTaskHeldParams{ID: ev.TaskID, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskResumed:
		var ev domain.TaskResumed
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return q.SetTaskResumed(ctx, SetTaskResumedParams{ID: ev.TaskID, UpdatedAt: e.OccurredAt})
	case domain.TypeTaskMoved:
		var ev domain.TaskMoved
		if err := e.Decode(&ev); err != nil {
			return err
		}
		return move(ctx, q, ev, e.OccurredAt)
	}
	return nil
}

// queueGap is the distance between two keys when they are spread out.
const queueGap = 1024

// move gives the task a key between its new neighbours; when moves left no room between two keys the keys are spread
// out first. Replaying the log gives the same order: this only depends on the events before.
func move(ctx context.Context, q *Queries, ev domain.TaskMoved, at time.Time) error {
	for attempt := 0; attempt < 2; attempt++ {
		key, ok, err := newKey(ctx, q, ev)
		if err != nil {
			return err
		}
		if ok {
			return q.SetTaskSortKey(ctx, SetTaskSortKeyParams{ID: ev.TaskID, SortKey: key, UpdatedAt: at})
		}
		if err := q.RenumberTasks(ctx); err != nil {
			return err
		}
	}
	return fmt.Errorf("no room in the task queue to move %s", ev.TaskID)
}

func newKey(ctx context.Context, q *Queries, ev domain.TaskMoved) (key float64, ok bool, err error) {
	anchor := ev.BeforeID
	if anchor == "" {
		anchor = ev.AfterID
	}
	at, err := q.TaskSortKey(ctx, anchor)
	if err != nil {
		return 0, false, err
	}
	var lo, hi float64
	if ev.BeforeID != "" {
		below, err := q.SortKeyBelow(ctx, SortKeyBelowParams{Key: at, Moving: ev.TaskID})
		if err != nil {
			return 0, false, err
		}
		if below.N == 0 {
			return at - queueGap, true, nil
		}
		lo, hi = below.Key, at
	} else {
		above, err := q.SortKeyAbove(ctx, SortKeyAboveParams{Key: at, Moving: ev.TaskID})
		if err != nil {
			return 0, false, err
		}
		if above.N == 0 {
			return at + queueGap, true, nil
		}
		lo, hi = at, above.Key
	}
	mid := lo + (hi-lo)/2
	return mid, mid > lo && mid < hi, nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilMap(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// Reset implements eventstore.Projector.
func (Projector) Reset(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `DELETE FROM tasks`)
	return err
}

// Projectors is everything this module projects.
func Projectors() []eventstore.Projector { return []eventstore.Projector{Projector{}} }
