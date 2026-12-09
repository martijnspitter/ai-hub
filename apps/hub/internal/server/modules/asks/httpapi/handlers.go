// Package httpapi implements the asks operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"encoding/json"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
)

// Asks serves the asks, wake request and agent policy operations.
type Asks struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Asks { return &Asks{svc: svc} }

// ListAsks implements list_asks.
func (h *Asks) ListAsks(ctx context.Context, req api.ListAsksRequestObject) (api.ListAsksResponseObject, error) {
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
	after := ""
	if req.Params.After != nil {
		after = *req.Params.After
	}
	views, next, err := h.svc.List(ctx, a, states, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListAsks200JSONResponse{Data: make([]api.Ask, len(views))}
	for i, v := range views {
		out.Data[i] = ToAsk(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// CreateAsk implements create_ask.
func (h *Asks) CreateAsk(ctx context.Context, req api.CreateAskRequestObject) (api.CreateAskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	in := app.CreateAsk{Kind: string(req.Body.Kind), Question: req.Body.Question, For: req.Body.For}
	if req.Body.ThreadId != nil {
		in.ThreadRef = *req.Body.ThreadId
	}
	if req.Body.Options != nil {
		in.Options = *req.Body.Options
	}
	if req.Body.ExpiresIn != nil {
		in.ExpiresIn = time.Duration(*req.Body.ExpiresIn) * time.Second
	}
	if req.Body.Consequence != nil {
		in.Consequence = *req.Body.Consequence
	}
	if req.Body.Irreversible != nil {
		in.Irreversible = *req.Body.Irreversible
	}
	in.Context, in.Recommendation, in.NoCodeReason = deref(req.Body.Context), deref(req.Body.Recommendation), deref(req.Body.NoCodeReason)
	if req.Body.Analyses != nil {
		for _, an := range *req.Body.Analyses {
			in.Analyses = append(in.Analyses, domain.OptionAnalysis{Option: an.Option, Analysis: an.Analysis})
		}
	}
	v, err := h.svc.Create(ctx, a, req.Params.IdempotencyKey, in)
	if err != nil {
		return nil, err
	}
	return api.CreateAsk201JSONResponse(ToAsk(v)), nil
}

// GetAsk implements get_ask. It returns early when the server shuts down.
func (h *Asks) GetAsk(ctx context.Context, req api.GetAskRequestObject) (api.GetAskResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var wait time.Duration
	if req.Params.Wait != nil {
		wait = time.Duration(*req.Params.Wait) * time.Second
	}
	v, err := h.svc.Wait(ctx, a, req.AskId, wait, httpserver.Stopping(ctx))
	if err != nil {
		return nil, err
	}
	return api.GetAsk200JSONResponse(ToAsk(v)), nil
}

// AnswerAsk implements answer_ask (x-person-only: the middleware refused agent tokens).
func (h *Asks) AnswerAsk(ctx context.Context, req api.AnswerAskRequestObject) (api.AnswerAskResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.AnswerWithNote(ctx, a, req.Params.IdempotencyKey, req.AskId, req.Body.Answer, deref(req.Body.Note))
	if err != nil {
		return nil, err
	}
	return api.AnswerAsk200JSONResponse(ToAsk(v)), nil
}

// RequestWake implements request_wake.
func (h *Asks) RequestWake(ctx context.Context, req api.RequestWakeRequestObject) (api.RequestWakeResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.RequestWake(ctx, a, req.Params.IdempotencyKey, req.Body.ItemId, string(req.Body.Mode))
	if err != nil {
		return nil, err
	}
	r := v.Request
	out := api.RequestWake200JSONResponse{
		Id: r.ID, Agent: toActor(v.Agent), ItemId: r.ItemID, ThreadId: r.ThreadID, Mode: api.WakeMode(r.Mode),
		Decision: api.WakeRule(r.Decision), Reason: api.WakeRequestReason(r.Reason), CreatedAt: r.CreatedAt,
	}
	if v.Ask != nil {
		ask := ToAsk(*v.Ask)
		out.Ask = &ask
	}
	return out, nil
}

// GetAgentPolicy implements get_agent_policy (x-person-only).
func (h *Asks) GetAgentPolicy(ctx context.Context, _ api.GetAgentPolicyRequestObject) (api.GetAgentPolicyResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Policy(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.GetAgentPolicy200JSONResponse(toPolicy(v)), nil
}

// SetAgentPolicy implements set_agent_policy (x-person-only).
func (h *Asks) SetAgentPolicy(ctx context.Context, req api.SetAgentPolicyRequestObject) (api.SetAgentPolicyResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	in := app.SetPolicy{
		AnyoneMayWake: req.Body.AnyoneMayWake, AwayCover: req.Body.AwayCover,
		MaxAgentHops: req.Body.MaxAgentHops, AgentThreadBudget: req.Body.AgentThreadBudget,
	}
	if req.Body.AllowedSenders != nil {
		in.Senders = *req.Body.AllowedSenders
	}
	if req.Body.WakeTalk != nil {
		rule := string(*req.Body.WakeTalk)
		in.WakeTalk = &rule
	}
	if req.Body.WakeWork != nil {
		rule := string(*req.Body.WakeWork)
		in.WakeWork = &rule
	}
	v, err := h.svc.SetPolicy(ctx, a, req.Params.IdempotencyKey, in)
	if err != nil {
		return nil, err
	}
	return api.SetAgentPolicy200JSONResponse(toPolicy(v)), nil
}

// ListWakeGrants implements list_wake_grants. Owner-only: the spec marks it x-person-only.
func (h *Asks) ListWakeGrants(ctx context.Context, req api.ListWakeGrantsRequestObject) (api.ListWakeGrantsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	after := ""
	if req.Params.After != nil {
		after = *req.Params.After
	}
	views, next, err := h.svc.Grants(ctx, a, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListWakeGrants200JSONResponse{Data: make([]api.WakeGrant, len(views))}
	for i, v := range views {
		out.Data[i] = api.WakeGrant{
			Id: v.Grant.ID, Agent: toActor(v.Agent), ThreadId: v.Grant.ThreadID, Sender: toActor(v.Sender), AskId: v.Grant.AskID,
			CreatedAt: v.Grant.CreatedAt, ExpiresAt: v.Grant.ExpiresAt,
		}
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// RevokeWakeGrant implements revoke_wake_grant. Owner-only: the spec marks it x-person-only.
func (h *Asks) RevokeWakeGrant(ctx context.Context, req api.RevokeWakeGrantRequestObject) (api.RevokeWakeGrantResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeGrant(ctx, a, req.GrantId); err != nil {
		return nil, err
	}
	return api.RevokeWakeGrant204Response{}, nil
}

func toPolicy(v app.PolicyView) api.AgentPolicy {
	out := api.AgentPolicy{
		Agent: toActor(v.Agent), AnyoneMayWake: v.Policy.AnyoneMayWake, AllowedSenders: make([]api.Actor, len(v.AllowedSenders)),
		WakeTalk: api.WakeRule(v.Policy.WakeTalk), WakeWork: api.WakeRule(v.Policy.WakeWork), AwayCover: v.Policy.AwayCover,
		MaxAgentHops: v.Policy.MaxAgentHops, AgentThreadBudget: v.Policy.AgentThreadBudget,
		UpdatedAt: v.UpdatedAt,
	}
	for i, p := range v.AllowedSenders {
		out.AllowedSenders[i] = toActor(p)
	}
	return out
}

// ToAsk is an ask as the API shows it; the inbox embeds it in items of kind ask.
func ToAsk(v app.AskView) api.Ask {
	r := v.Ask
	out := api.Ask{
		Id: r.ID, Kind: api.AskKind(r.Kind), State: api.AskState(r.State), Question: r.Question, Options: r.Options,
		AskedBy: toActor(v.AskedBy), AskedFor: make([]api.Actor, len(v.AskedFor)), MessageId: r.MessageID,
		ThreadId: r.ThreadID, ChannelId: r.SpaceID, ExpiresAt: r.ExpiresAt, Answer: r.Answer, AnswerNote: r.AnswerNote, AnsweredAt: r.AnsweredAt,
		CreatedAt: r.CreatedAt, Irreversible: &r.Irreversible,
	}
	if r.Consequence != "" {
		out.Consequence = &r.Consequence
	}
	out.Analyses = toAnalyses(r.Analyses)
	for _, c := range []struct {
		text string
		into **string
	}{{r.Context, &out.Context}, {r.Recommendation, &out.Recommendation}, {r.NoCodeReason, &out.NoCodeReason}} {
		if c.text != "" {
			*c.into = &c.text
		}
	}
	if r.State == domain.StateCancelled {
		reason := domain.CancelQuestionDeleted
		if r.CancelReason != nil {
			reason = *r.CancelReason
		}
		out.CancelReason = &reason
	}
	if out.Options == nil {
		out.Options = []string{}
	}
	for i, p := range v.AskedFor {
		out.AskedFor[i] = toActor(p)
	}
	if v.AnsweredBy != nil {
		by := toActor(*v.AnsweredBy)
		out.AnsweredBy = &by
	}
	if v.WakeAgent != nil && v.WakeTriggerAuthor != nil && r.WakeMode != nil && r.WakeItemID != nil && r.WakeThreadID != nil {
		out.Wake = &api.AskWakeContext{
			Agent: toActor(*v.WakeAgent), Mode: api.WakeMode(*r.WakeMode), ItemId: *r.WakeItemID, ThreadId: *r.WakeThreadID,
			TriggerAuthor: toActor(*v.WakeTriggerAuthor),
		}
	}
	return out
}

// toAnalyses decodes the stored analyses (a JSON array, see store.analysesJSON); an unreadable one is none.
func toAnalyses(raw []byte) *[]api.AskOptionAnalysis {
	out := []api.AskOptionAnalysis{}
	var stored []domain.OptionAnalysis
	if json.Unmarshal(raw, &stored) == nil {
		for _, a := range stored {
			out = append(out, api.AskOptionAnalysis{Option: a.Option, Analysis: a.Analysis})
		}
	}
	return &out
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}

// WakesByItem returns the hub's talk-mode wake decisions about these inbox items, as the API shows them, keyed by
// item id (#155). The inbox shows them on the items in an agent's inbox.
func (h *Asks) WakesByItem(ctx context.Context, itemIDs []string) (map[string]api.InboxItemWake, error) {
	wakes, err := h.svc.WakesOfItems(ctx, itemIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.InboxItemWake, len(wakes))
	for id, w := range wakes {
		wake := api.InboxItemWake{State: api.InboxItemWakeState(w.State), AskId: w.AskID}
		if w.Reason == "no_runner" { // domain.ReasonNoRunner: a stable API value
			wake.Reason = new(api.InboxItemWakeReasonNoRunner)
		}
		out[id] = wake
	}
	return out, nil
}

// AsksByMessage returns the asks whose questions are these messages, as the API shows them, keyed by message id.
// The inbox embeds them in its items of kind ask.
func (h *Asks) AsksByMessage(ctx context.Context, messageIDs []string) (map[string]api.Ask, error) {
	views, err := h.svc.ByMessage(ctx, messageIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.Ask, len(views))
	for id, v := range views {
		out[id] = ToAsk(v)
	}
	return out, nil
}

// deref is the value of an optional field, "" when absent.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
