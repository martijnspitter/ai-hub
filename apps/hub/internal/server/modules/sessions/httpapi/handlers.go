// Package httpapi implements the thread session operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Sessions serves the thread session operations.
type Sessions struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Sessions { return &Sessions{svc: svc} }

// ListThreadSessions implements list_thread_sessions.
func (h *Sessions) ListThreadSessions(ctx context.Context, req api.ListThreadSessionsRequestObject) (api.ListThreadSessionsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var states []string
	if req.Params.State != nil {
		for _, s := range *req.Params.State {
			states = append(states, string(s))
		}
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	after, threadID := "", ""
	if req.Params.After != nil {
		after = *req.Params.After
	}
	if req.Params.ThreadId != nil {
		threadID = *req.Params.ThreadId
	}
	views, next, err := h.svc.List(ctx, a, threadID, states, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListThreadSessions200JSONResponse{Data: make([]api.ThreadSession, len(views))}
	for i, v := range views {
		out.Data[i] = toSession(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// StartThreadSession implements start_thread_session.
func (h *Sessions) StartThreadSession(ctx context.Context, req api.StartThreadSessionRequestObject) (api.StartThreadSessionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	mode := ""
	if b.Mode != nil {
		mode = string(*b.Mode)
	}
	v, err := h.svc.Start(ctx, a, req.Params.IdempotencyKey, app.Start{
		ThreadRef: b.ThreadId, Harness: b.Harness, ResumeID: b.ResumeId, Mode: mode, Holder: b.Holder, Hold: seconds(b.HoldSeconds),
		Repo: deref(b.Repo),
	})
	if err != nil {
		return nil, err
	}
	return api.StartThreadSession201JSONResponse(toSession(v)), nil
}

// HoldThreadSession implements hold_thread_session.
func (h *Sessions) HoldThreadSession(ctx context.Context, req api.HoldThreadSessionRequestObject) (api.HoldThreadSessionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, err := h.svc.Hold(ctx, a, req.Params.IdempotencyKey, req.SessionId, b.Holder, string(b.State), deref(b.Note), seconds(b.HoldSeconds))
	if err != nil {
		return nil, err
	}
	return api.HoldThreadSession200JSONResponse(toSession(v)), nil
}

// ReleaseThreadSession implements release_thread_session.
func (h *Sessions) ReleaseThreadSession(ctx context.Context, req api.ReleaseThreadSessionRequestObject) (api.ReleaseThreadSessionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	holder := ""
	if req.Body.Holder != nil {
		holder = *req.Body.Holder
	}
	reason := ""
	if req.Body.Reason != nil {
		reason = string(*req.Body.Reason)
	}
	v, err := h.svc.Release(ctx, a, req.Params.IdempotencyKey, req.SessionId, holder, string(req.Body.State), reason)
	if err != nil {
		return nil, err
	}
	return api.ReleaseThreadSession200JSONResponse(toSession(v)), nil
}

// StopThreadSession implements stop_thread_session (x-person-only).
func (h *Sessions) StopThreadSession(ctx context.Context, req api.StopThreadSessionRequestObject) (api.StopThreadSessionResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Stop(ctx, a, req.Params.IdempotencyKey, req.SessionId)
	if err != nil {
		return nil, err
	}
	return api.StopThreadSession200JSONResponse(toSession(v)), nil
}

// CreateSessionToken implements create_session_token (x-runner-only: the middleware refuses every token but a runner's).
func (h *Sessions) CreateSessionToken(ctx context.Context, req api.CreateSessionTokenRequestObject) (api.CreateSessionTokenResponseObject, error) {
	a, err := auth.RequireRunner(ctx)
	if err != nil {
		return nil, err
	}
	mint := app.MintRequest{SessionID: req.Body.SessionId, SwarmID: deref(req.Body.SwarmId)}
	if req.Body.ItemIds != nil {
		mint.ItemIDs = *req.Body.ItemIds
	}
	m, err := h.svc.MintSessionToken(ctx, a, mint)
	if err != nil {
		return nil, err
	}
	out := api.CreateSessionToken201JSONResponse{
		Token: m.Token.Token, TokenType: api.Bearer, Id: m.Token.ID, ExpiresAt: m.Token.ExpiresAt,
		Scope: api.SessionTokenResponseScope(m.Scope), Mode: api.WakeMode(m.Mode), ThreadId: m.ThreadID,
	}
	out.SessionId = m.SessionID
	if len(m.TriggerIDs) > 0 && m.Scope == auth.ScopeThread {
		out.TriggerActorId, out.TriggerActorIds = &m.TriggerIDs[0], &m.TriggerIDs
	}
	return out, nil
}

// RevokeSessionToken implements revoke_session_token (x-runner-only).
func (h *Sessions) RevokeSessionToken(ctx context.Context, req api.RevokeSessionTokenRequestObject) (api.RevokeSessionTokenResponseObject, error) {
	a, err := auth.RequireRunner(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeSessionToken(ctx, a, req.TokenId); err != nil {
		return nil, err
	}
	return api.RevokeSessionToken204Response{}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func seconds(n *int) time.Duration {
	if n == nil {
		return 0
	}
	return time.Duration(*n) * time.Second
}

// toSession shows a hold that has expired as nobody's.
func toSession(v app.SessionView) api.ThreadSession {
	s := v.Session
	out := api.ThreadSession{
		Id: s.ID, Agent: toActor(v.Agent), ThreadId: s.ThreadID, Harness: s.Harness, ResumeId: s.ResumeID,
		Mode: api.WakeMode(s.Mode), State: api.ThreadSessionState(s.State), CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
	if holder := v.HeldBy(); holder != "" {
		out.Holder, out.HeldUntil = &holder, s.HeldUntil
	}
	out.Repo, out.RunnerId = s.Repo, s.RunnerID
	out.Note = s.Note
	if s.EndReason != nil {
		reason := api.ThreadSessionEndReason(*s.EndReason)
		out.EndReason = &reason
	}
	// A stop request matters while someone holds the session; a hold that expired took it with it.
	out.StopRequested = s.StopRequestedAt != nil && v.HeldBy() != ""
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
