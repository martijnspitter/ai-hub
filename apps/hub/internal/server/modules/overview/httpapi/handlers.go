// Package httpapi implements the thread-overview operation of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"encoding/json"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Overview serves the thread-overview operation.
type Overview struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Overview { return &Overview{svc: svc} }

// GetThreadOverview implements get_thread_overview.
func (h *Overview) GetThreadOverview(ctx context.Context, req api.GetThreadOverviewRequestObject) (api.GetThreadOverviewResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 0
	if req.Params.ActivityLimit != nil {
		limit = *req.Params.ActivityLimit
	}
	o, err := h.svc.Of(ctx, a, req.ThreadId, limit)
	if err != nil {
		return nil, err
	}
	out := api.GetThreadOverview200JSONResponse{
		ThreadId: o.ThreadID, State: api.ThreadOverviewState(o.State),
		Agents:       make([]api.AgentActivity, len(o.Agents)),
		WaitingOn:    make([]api.ThreadWaitingOn, len(o.WaitingOn)),
		References:   make([]api.ThreadReference, len(o.References)),
		Participants: make([]api.Actor, len(o.Participants)),
	}
	if o.Status != nil {
		var card api.StatusCardV1
		if err := json.Unmarshal(o.Status.Data, &card); err == nil {
			out.Status = &api.ThreadStatus{MessageId: o.Status.MessageID, Card: card, UpdatedAt: o.Status.UpdatedAt}
		}
	}
	out.Topics = api.ThreadTopics{
		Items: make([]api.ThreadTopic, len(o.Topics.Items)),
		Counts: api.ThreadTopicCounts{
			Total: o.Topics.Counts.Total, Done: o.Topics.Counts.Done, InProgress: o.Topics.Counts.InProgress,
			NotStarted: o.Topics.Counts.NotStarted, Stuck: o.Topics.Counts.Stuck, Waiting: o.Topics.Counts.Waiting,
		},
	}
	for i, t := range o.Topics.Items {
		out.Topics.Items[i] = api.ThreadTopic{Kind: api.ThreadTopicKind(t.Kind), Title: t.Title, Bucket: api.ThreadTopicBucket(t.Bucket), State: t.State, Who: actors(t.Who), Id: t.ID}
		if t.MessageID != "" {
			out.Topics.Items[i].MessageId = &t.MessageID
		}
	}
	for i, ag := range o.Agents {
		out.Agents[i] = api.AgentActivity{Agent: toActor(ag.Agent), State: api.AgentActivityState(ag.State), RunnerOffline: ag.RunnerOffline, Since: ag.Since}
		ids := append([]string{}, ag.QueuedIDs...)
		count := len(ids)
		out.Agents[i].QueuedCount, out.Agents[i].QueuedMessageIds = &count, &ids
		if ag.AskID != "" {
			id := ag.AskID
			out.Agents[i].AskId = &id
		}
	}
	for i, w := range o.WaitingOn {
		out.WaitingOn[i] = api.ThreadWaitingOn{Kind: api.ThreadWaitingOnKind(w.Kind), Id: w.ID, Title: w.Title, State: w.State, Who: actors(w.Who), Since: w.Since}
	}
	for i, r := range o.References {
		out.References[i] = api.ThreadReference{Kind: api.ThreadReferenceKind(r.Kind), Repo: r.Repo, Number: r.Number, Url: r.URL, Label: r.Label, State: r.State}
		if r.Title != "" {
			title := r.Title
			out.References[i].Title = &title
		}
	}
	for i, p := range o.Participants {
		out.Participants[i] = toActor(p)
	}
	out.Activity.More = o.MoreActivity
	out.Activity.Items = make([]api.ThreadActivityEntry, len(o.Activity))
	for i, e := range o.Activity {
		it := api.ThreadActivityEntry{Type: api.ThreadActivityEntryType(e.Type), At: e.At, SubjectId: e.SubjectID, Title: e.Title}
		if e.Actor != nil {
			a := toActor(*e.Actor)
			it.Actor = &a
		}
		if e.State != "" {
			st := e.State
			it.State = &st
		}
		out.Activity.Items[i] = it
	}
	return out, nil
}

func actors(ps []auth.Profile) []api.Actor {
	out := make([]api.Actor, len(ps))
	for i, p := range ps {
		out[i] = toActor(p)
	}
	return out
}

func toActor(p auth.Profile) api.Actor {
	out := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		on := toActor(*p.OnBehalfOf)
		out.OnBehalfOf = &on
	}
	return out
}
