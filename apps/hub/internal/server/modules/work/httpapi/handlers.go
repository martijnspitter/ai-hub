// Package httpapi implements the work-in-progress operation of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"encoding/json"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// Work serves the work-in-progress operation.
type Work struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Work { return &Work{svc: svc} }

// GetWorkStatus implements get_work_status.
func (h *Work) GetWorkStatus(ctx context.Context, _ api.GetWorkStatusRequestObject) (api.GetWorkStatusResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	o, err := h.svc.Status(ctx, a)
	if err != nil {
		return nil, err
	}
	out := api.GetWorkStatus200JSONResponse{Agent: toActor(o.Agent), Items: make([]api.WorkItem, len(o.Items))}
	for i, it := range o.Items {
		out.Items[i] = toItem(it)
	}
	return out, nil
}

func toItem(it app.Item) api.WorkItem {
	out := api.WorkItem{
		Id: it.ID, Kind: api.WorkItemKind(it.Kind), Section: api.WorkSection(it.Section), State: api.WorkState(it.State), Title: it.Title,
		ThreadId: it.ThreadID, ChannelId: it.ChannelID, ChannelName: it.ChannelName, Repo: optional(it.Repo), Harness: optional(it.Harness),
		Since: it.Since, Who: make([]api.Actor, len(it.Who)), AskId: optional(it.AskID), SessionId: optional(it.SessionID),
		Stoppable: it.Stoppable, StopRequested: it.StopRequested, Note: optional(it.Note), Status: toCard(it.Status),
	}
	if it.Mode != "" {
		mode := api.WakeMode(it.Mode)
		out.Mode = &mode
	}
	if it.EndReason != "" {
		reason := api.ThreadSessionEndReason(it.EndReason)
		out.EndReason = &reason
	}
	for i, p := range it.Who {
		out.Who[i] = toActor(p)
	}
	return out
}

func toCard(c *cards.Card) *api.Card {
	if c == nil {
		return nil
	}
	out := api.Card{Type: c.Type, Version: c.Version, Text: cards.Text(*c)}
	_ = json.Unmarshal(c.Data, &out.Data) // keeps the raw JSON; it can't fail
	return &out
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}
