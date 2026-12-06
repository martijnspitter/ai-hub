// Package httpapi implements the thread-activity operation of the generated API (ADR-0016).
package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Activity serves the thread-activity operation.
type Activity struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Activity { return &Activity{svc: svc} }

// GetThreadActivity implements get_thread_activity.
func (h *Activity) GetThreadActivity(ctx context.Context, req api.GetThreadActivityRequestObject) (api.GetThreadActivityResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	threadID, list, err := h.svc.OfThread(ctx, a, req.ThreadId)
	if err != nil {
		return nil, err
	}
	out := api.GetThreadActivity200JSONResponse{ThreadId: threadID, Agents: make([]api.AgentActivity, len(list))}
	for i, it := range list {
		out.Agents[i] = api.AgentActivity{
			Agent: toActor(it.Agent), State: api.AgentActivityState(it.State), RunnerOffline: it.RunnerOffline, Since: it.Since,
		}
		ids := append([]string{}, it.QueuedIDs...)
		count := len(ids)
		out.Agents[i].QueuedCount, out.Agents[i].QueuedMessageIds = &count, &ids
		if it.AskID != "" {
			ask := it.AskID
			out.Agents[i].AskId = &ask
		}
	}
	return out, nil
}

func toActor(p auth.Profile) api.Actor {
	out := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		on := toActor(*p.OnBehalfOf)
		out.OnBehalfOf = &on
	}
	return out
}
