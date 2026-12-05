// Package httpapi implements the task operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"encoding/json"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Tasks serves the task operations.
type Tasks struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Tasks { return &Tasks{svc: svc} }

// ListTasks implements list_tasks.
func (h *Tasks) ListTasks(ctx context.Context, req api.ListTasksRequestObject) (api.ListTasksResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	p := req.Params
	f := app.Filter{Channel: deref(p.Channel), Label: deref(p.Label), ThreadID: deref(p.ThreadId), Ready: p.Ready != nil && *p.Ready}
	if p.State != nil {
		for _, st := range *p.State {
			f.States = append(f.States, string(st))
		}
	}
	limit := 50
	if p.Limit != nil {
		limit = *p.Limit
	}
	views, next, err := h.svc.List(ctx, f, deref(p.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListTasks200JSONResponse{Data: make([]api.Task, len(views))}
	for i, v := range views {
		out.Data[i] = toTask(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// CreateTask implements create_task.
func (h *Tasks) CreateTask(ctx context.Context, req api.CreateTaskRequestObject) (api.CreateTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	in := app.Create{ThreadRef: b.ThreadId, Title: b.Title, AssigneeHandle: deref(b.AssigneeHint)}
	if b.Labels != nil {
		in.Labels = *b.Labels
	}
	if b.DependsOn != nil {
		in.DependsOn = *b.DependsOn
	}
	if b.Refs != nil {
		in.Refs = *b.Refs
	}
	v, err := h.svc.Create(ctx, a, req.Params.IdempotencyKey, in)
	if err != nil {
		return nil, err
	}
	return api.CreateTask201JSONResponse(toTask(v)), nil
}

// ClaimReadyTask implements claim_ready_task.
func (h *Tasks) ClaimReadyTask(ctx context.Context, req api.ClaimReadyTaskRequestObject) (api.ClaimReadyTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, ok, err := h.svc.ClaimReady(ctx, a, req.Params.IdempotencyKey, app.ClaimFilter{Channel: deref(b.Channel), Label: deref(b.Label)}, seconds(b.LeaseSeconds))
	if err != nil {
		return nil, err
	}
	if !ok {
		return api.ClaimReadyTask204Response{}, nil
	}
	return api.ClaimReadyTask200JSONResponse(toTask(v)), nil
}

// GetTask implements get_task.
func (h *Tasks) GetTask(ctx context.Context, req api.GetTaskRequestObject) (api.GetTaskResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	v, err := h.svc.Get(ctx, req.TaskId)
	if err != nil {
		return nil, err
	}
	return api.GetTask200JSONResponse(toTask(v)), nil
}

// ClaimTask implements claim_task.
func (h *Tasks) ClaimTask(ctx context.Context, req api.ClaimTaskRequestObject) (api.ClaimTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var lease *int
	if req.Body != nil {
		lease = req.Body.LeaseSeconds
	}
	v, err := h.svc.Claim(ctx, a, req.Params.IdempotencyKey, req.TaskId, seconds(lease))
	if err != nil {
		return nil, err
	}
	return api.ClaimTask200JSONResponse(toTask(v)), nil
}

// RenewTask implements renew_task.
func (h *Tasks) RenewTask(ctx context.Context, req api.RenewTaskRequestObject) (api.RenewTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var lease *int
	if req.Body != nil {
		lease = req.Body.LeaseSeconds
	}
	v, err := h.svc.Renew(ctx, a, req.Params.IdempotencyKey, req.TaskId, seconds(lease))
	if err != nil {
		return nil, err
	}
	return api.RenewTask200JSONResponse(toTask(v)), nil
}

// ReleaseTask implements release_task.
func (h *Tasks) ReleaseTask(ctx context.Context, req api.ReleaseTaskRequestObject) (api.ReleaseTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Release(ctx, a, req.Params.IdempotencyKey, req.TaskId)
	if err != nil {
		return nil, err
	}
	return api.ReleaseTask200JSONResponse(toTask(v)), nil
}

// CompleteTask implements complete_task.
func (h *Tasks) CompleteTask(ctx context.Context, req api.CompleteTaskRequestObject) (api.CompleteTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var evidence []domain.Evidence
	if req.Body.Evidence != nil {
		for _, e := range *req.Body.Evidence {
			evidence = append(evidence, domain.Evidence{Kind: string(e.Kind), Ref: e.Ref})
		}
	}
	v, err := h.svc.Complete(ctx, a, req.Params.IdempotencyKey, req.TaskId, req.Body.Result, evidence)
	if err != nil {
		return nil, err
	}
	return api.CompleteTask200JSONResponse(toTask(v)), nil
}

// FailTask implements fail_task.
func (h *Tasks) FailTask(ctx context.Context, req api.FailTaskRequestObject) (api.FailTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Fail(ctx, a, req.Params.IdempotencyKey, req.TaskId, req.Body.Reason)
	if err != nil {
		return nil, err
	}
	return api.FailTask200JSONResponse(toTask(v)), nil
}

// CancelTask implements cancel_task.
func (h *Tasks) CancelTask(ctx context.Context, req api.CancelTaskRequestObject) (api.CancelTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Cancel(ctx, a, req.Params.IdempotencyKey, req.TaskId)
	if err != nil {
		return nil, err
	}
	return api.CancelTask200JSONResponse(toTask(v)), nil
}

// HoldTask implements hold_task.
func (h *Tasks) HoldTask(ctx context.Context, req api.HoldTaskRequestObject) (api.HoldTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Hold(ctx, a, req.Params.IdempotencyKey, req.TaskId)
	if err != nil {
		return nil, err
	}
	return api.HoldTask200JSONResponse(toTask(v)), nil
}

// ResumeTask implements resume_task.
func (h *Tasks) ResumeTask(ctx context.Context, req api.ResumeTaskRequestObject) (api.ResumeTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Resume(ctx, a, req.Params.IdempotencyKey, req.TaskId)
	if err != nil {
		return nil, err
	}
	return api.ResumeTask200JSONResponse(toTask(v)), nil
}

// MoveTask implements move_task.
func (h *Tasks) MoveTask(ctx context.Context, req api.MoveTaskRequestObject) (api.MoveTaskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Move(ctx, a, req.Params.IdempotencyKey, req.TaskId, deref(req.Body.Before), deref(req.Body.After))
	if err != nil {
		return nil, err
	}
	return api.MoveTask200JSONResponse(toTask(v)), nil
}

func toTask(v app.View) api.Task {
	t := v.Task
	labels := map[string]string{}
	_ = json.Unmarshal(t.Labels, &labels)
	var evidence []domain.Evidence
	_ = json.Unmarshal(t.Evidence, &evidence)
	out := api.Task{
		Id: t.ID, ThreadId: t.ThreadID, Channel: t.Channel, Title: t.Title, State: api.TaskState(t.State), Ready: t.Ready != nil && *t.Ready,
		Labels: labels, DependsOn: nonNil(t.DependsOn), Refs: nonNil(t.Refs), CreatedBy: toActor(v.Creator),
		Evidence: make([]api.TaskEvidence, len(evidence)), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
	for i, e := range evidence {
		out.Evidence[i] = api.TaskEvidence{Kind: api.TaskEvidenceKind(e.Kind), Ref: e.Ref}
	}
	if t.QueuePosition > 0 {
		pos := int(t.QueuePosition)
		out.QueuePosition = &pos
	}
	if t.Result != "" {
		out.Result = &t.Result
	}
	if v.Hint != nil {
		hint := toActor(*v.Hint)
		out.AssigneeHint = &hint
	}
	if v.Claimer != nil && t.ClaimedAt != nil && t.LeaseExpiresAt != nil {
		out.Claim = &api.TaskClaim{Agent: toActor(*v.Claimer), ClaimedAt: *t.ClaimedAt, LeaseExpiresAt: *t.LeaseExpiresAt}
	}
	return out
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func deref[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}

func seconds(p *int) time.Duration {
	if p == nil {
		return 0
	}
	return time.Duration(*p) * time.Second
}
