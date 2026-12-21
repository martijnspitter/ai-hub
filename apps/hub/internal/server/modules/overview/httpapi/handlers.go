// Package httpapi implements the thread-overview operation of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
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
	out.Overview = content(o.Summary)
	out.Status = legacyStatus(o)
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
	subs := make([]api.ThreadSubAgent, len(o.SubAgents)) // always sent, empty when there are none
	out.SubAgents = &subs
	for i, sub := range o.SubAgents {
		subs[i] = api.ThreadSubAgent{
			Agent: toActor(sub.Agent), SwarmId: sub.SwarmID, Number: sub.Number, State: api.SubAgentState(sub.State), Since: sub.Since,
			Label: sub.Agent.DisplayName + " › sub-agent " + strconv.Itoa(sub.Number),
		}
	}
	for i, w := range o.WaitingOn {
		out.WaitingOn[i] = api.ThreadWaitingOn{Kind: api.ThreadWaitingOnKind(w.Kind), Id: w.ID, Title: w.Title, State: w.State, Who: actors(w.Who), Since: w.Since}
	}
	for i, r := range o.References {
		out.References[i] = toReference(r)
	}
	out.LiveEvents = o.LiveEvents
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

// UpdateThreadOverview implements update_thread_overview.
func (h *Overview) UpdateThreadOverview(ctx context.Context, req api.UpdateThreadOverviewRequestObject) (api.UpdateThreadOverviewResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	version, err := versionOf(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	b := req.Body
	var c domain.Change
	if b.Status != nil {
		st := string(*b.Status)
		c.Status = &st
	}
	c.Goal = b.Goal
	if b.Decisions != nil {
		l := make([]domain.Decision, len(*b.Decisions))
		for i, d := range *b.Decisions {
			l[i] = domain.Decision{Text: d.Text}
			if d.MessageId != nil {
				l[i].MessageID = *d.MessageId
			}
		}
		c.Decisions = &l
	}
	if b.OpenPoints != nil {
		l := make([]domain.OpenPoint, len(*b.OpenPoints))
		for i, p := range *b.OpenPoints {
			l[i] = domain.OpenPoint{Text: p.Text, State: string(p.State)}
			if p.OwnerId != nil {
				l[i].OwnerID = *p.OwnerId
			}
		}
		c.OpenPoints = &l
	}
	if b.Steps != nil {
		l := make([]domain.Step, len(*b.Steps))
		for i, s := range *b.Steps {
			l[i] = domain.Step{Title: s.Title, State: string(s.State)}
		}
		c.Steps = &l
	}
	o, err := h.svc.Update(ctx, a, req.Params.IdempotencyKey, app.UpdateOverview{Ref: req.ThreadId, IfMatch: version, Change: c})
	if err != nil {
		return nil, err
	}
	return api.UpdateThreadOverview200JSONResponse(content(o.Summary)), nil
}

var errInvalidIfMatch = kernel.Invalid("invalid_if_match", `If-Match must be the Overview's version as an entity tag, e.g. "2" ("0" when none was ever set)`,
	"Read the Overview (GET /v1/threads/{thread_id}/overview) and send its version.")

// versionOf reads an Overview version from If-Match: an entity tag ("3"), or the bare number.
func versionOf(ifMatch string) (int, error) {
	raw := strings.TrimSpace(ifMatch)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	version, err := strconv.Atoi(raw)
	if err != nil || version < 0 {
		return 0, errInvalidIfMatch
	}
	return version, nil
}

func content(s app.Summary) api.OverviewContent {
	out := api.OverviewContent{
		Version: s.Version, Status: api.OverviewStatus(s.Status), AgentStatus: api.OverviewStatus(s.AgentStatus), Goal: s.Goal,
		Decisions: make([]api.OverviewDecision, len(s.Decisions)), OpenPoints: make([]api.OverviewOpenPoint, len(s.OpenPoints)),
		Steps: make([]api.OverviewStep, len(s.Steps)), UpdatedAt: s.UpdatedAt,
	}
	for i, d := range s.Decisions {
		out.Decisions[i] = api.OverviewDecision{Text: d.Text}
		if d.MessageID != "" {
			id := d.MessageID
			out.Decisions[i].MessageId = &id
		}
	}
	for i, p := range s.OpenPoints {
		out.OpenPoints[i] = api.OverviewOpenPoint{Text: p.Text, State: api.OverviewOpenPointState(p.State)}
		if p.Owner != nil {
			owner := toActor(*p.Owner)
			out.OpenPoints[i].Owner = &owner
		}
	}
	for i, st := range s.Steps {
		out.Steps[i] = api.OverviewStep{Title: st.Title, State: api.OverviewStepState(st.State)}
	}
	if s.UpdatedBy != nil {
		by := toActor(*s.UpdatedBy)
		out.UpdatedBy = &by
	}
	return out
}

// legacyStatus is the Overview as a status@1 card, for clients that read `status` (deprecated); nil while nothing was set.
//
//nolint:staticcheck // the deprecated `status` field, kept for clients that haven't moved to `overview` (#548)
func legacyStatus(o app.Overview) *api.ThreadStatus {
	s := o.Summary
	if s.Version == 0 || s.UpdatedAt == nil {
		return nil
	}
	card := s.StatusCard()
	raw, err := json.Marshal(card)
	if err != nil {
		return nil
	}
	var out api.StatusCardV1 //nolint:staticcheck // as above
	if json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return &api.ThreadStatus{ //nolint:staticcheck // as above
		MessageId: o.ThreadID, Card: out, UpdatedAt: *s.UpdatedAt}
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

func orEmpty(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// optional is a pointer to s, or nil for "": a field the reference only has with live state.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// toReference is a pull request or an issue of the thread, with the live state the org's connection knows of it.
func toReference(r app.LinkedItem) api.ThreadReference {
	out := api.ThreadReference{Kind: api.ThreadReferenceKind(r.Kind), Repo: r.Repo, Number: r.Number, Url: r.URL, Label: r.Label, State: r.State}
	if r.Title != "" {
		title := r.Title
		out.Title = &title
	}
	if r.Source != "" {
		src := api.ThreadReferenceSource(r.Source)
		out.Source = &src
	}
	if r.LinkedBy != "" {
		by := api.ThreadReferenceLinkedBy(r.LinkedBy)
		out.LinkedBy = &by
	}
	if r.Source == app.SourceWebhook || r.Source == app.SourceFetch {
		author, reviewers, withheld := r.Author, orEmpty(r.Reviewers), orEmpty(r.Withheld)
		out.Author, out.Reviewers, out.Withheld = &author, &reviewers, &withheld
		if r.Provider == "linear" {
			out.Author, out.Reviewers = nil, nil // an issue has neither
		}
	}
	if r.Kind == app.KindCommit { // no number, no state; the sha says which one, and the diff the thread holds (#850)
		out.Sha, out.DiffArtifactId = optional(r.SHA), optional(r.DiffArtifactID)
	}
	out.Provider = optional(r.Provider)
	out.Status, out.StateType, out.Assignee, out.Priority = optional(r.Status), optional(r.StateType), optional(r.Assignee), optional(r.Priority)
	if r.CI.State != "" {
		out.Ci = &api.ThreadReferenceCI{State: r.CI.State, Done: r.CI.Done, Total: r.CI.Total, Failed: r.CI.Failed}
	}
	return out
}
