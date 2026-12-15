package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// ListScheduledMessages implements list_scheduled_messages.
func (h *Messaging) ListScheduledMessages(ctx context.Context, req api.ListScheduledMessagesRequestObject) (api.ListScheduledMessagesResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	views, next, err := h.svc.ListScheduled(ctx, a, str(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListScheduledMessages200JSONResponse{Data: make([]api.ScheduledMessage, len(views))}
	for i, v := range views {
		out.Data[i] = toScheduledMessage(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// EditScheduledMessage implements edit_scheduled_message.
func (h *Messaging) EditScheduledMessage(ctx context.Context, req api.EditScheduledMessageRequestObject) (api.EditScheduledMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	version, err := versionOf(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.EditScheduled(ctx, a, req.Params.IdempotencyKey, req.ScheduledId, version, req.Body.Body, req.Body.SendAt)
	if err != nil {
		return nil, err
	}
	return api.EditScheduledMessage200JSONResponse(toScheduledMessage(v)), nil
}

// CancelScheduledMessage implements cancel_scheduled_message.
func (h *Messaging) CancelScheduledMessage(ctx context.Context, req api.CancelScheduledMessageRequestObject) (api.CancelScheduledMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.CancelScheduled(ctx, a, req.ScheduledId)
	if err != nil {
		return nil, err
	}
	return api.CancelScheduledMessage200JSONResponse(toScheduledMessage(v)), nil
}

// SendScheduledMessageNow implements send_scheduled_message_now.
func (h *Messaging) SendScheduledMessageNow(ctx context.Context, req api.SendScheduledMessageNowRequestObject) (api.SendScheduledMessageNowResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	m, err := h.svc.SendScheduledNow(ctx, a, req.Params.IdempotencyKey, req.ScheduledId)
	if err != nil {
		return nil, err
	}
	return api.SendScheduledMessageNow201JSONResponse(toMessage(m)), nil
}

func toScheduledMessage(v app.ScheduledView) api.ScheduledMessage {
	r := v.Row
	out := api.ScheduledMessage{
		Id: r.ID, MessageId: r.MessageID, Kind: api.ScheduledMessageKindReply, State: api.ScheduledMessageState(r.State), ChannelId: r.SpaceID,
		ThreadId: r.ThreadID, Body: r.Body, Repo: optional(r.Repo), SendAt: r.SendAt, Version: int(r.Version), CreatedAt: r.CreatedAt,
	}
	if v.NewThread() {
		out.Kind = api.ScheduledMessageKindNewThread
	}
	if len(v.Cards) > 0 {
		attached := toCards(v.Cards)
		out.Cards = &attached
	}
	if r.FailureCode != "" {
		out.Failure = &api.ScheduledMessageFailure{Code: r.FailureCode, Message: r.FailureMessage}
	}
	return out
}
