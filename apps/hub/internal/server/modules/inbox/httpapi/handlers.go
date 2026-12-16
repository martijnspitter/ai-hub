// Package httpapi implements the inbox operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"fmt"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
)

// MessagesByID returns messages by id as the API shows them; the messaging module implements it.
// Items embed their message so a client needn't fetch it.
type MessagesByID func(ctx context.Context, ids []string) (map[string]api.Message, error)

// AsksByMessage returns the asks whose questions are these messages, keyed by message id, as the API shows them;
// the asks module implements it. Items of kind ask embed their ask.
type AsksByMessage func(ctx context.Context, messageIDs []string) (map[string]api.Ask, error)

// WakesByItem returns the hub's wake decisions about these items, keyed by item id, as the API shows them; the asks
// module implements it. Items in an agent's inbox show theirs (#155).
type WakesByItem func(ctx context.Context, itemIDs []string) (map[string]api.InboxItemWake, error)

// ScheduledByID returns scheduled messages by id as the API shows them (#309); the messaging module implements it. Items of kind
// scheduled_message_failed embed theirs.
type ScheduledByID func(ctx context.Context, ids []string) (map[string]api.ScheduledMessage, error)

// Inbox serves the inbox operations.
type Inbox struct {
	svc       *app.Service
	messages  MessagesByID
	asks      AsksByMessage
	wakes     WakesByItem
	scheduled ScheduledByID
}

// New creates the handlers.
func New(svc *app.Service, messages MessagesByID, asks AsksByMessage, wakes WakesByItem, scheduled ScheduledByID) *Inbox {
	return &Inbox{svc: svc, messages: messages, asks: asks, wakes: wakes, scheduled: scheduled}
}

// ListInbox implements list_inbox.
func (h *Inbox) ListInbox(ctx context.Context, req api.ListInboxRequestObject) (api.ListInboxResponseObject, error) {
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
	items, err := h.toItems(ctx, views)
	if err != nil {
		return nil, err
	}
	out := api.ListInbox200JSONResponse{Data: items}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// NextInboxItem implements next_inbox_item. It returns early when the server shuts down.
func (h *Inbox) NextInboxItem(ctx context.Context, req api.NextInboxItemRequestObject) (api.NextInboxItemResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var f app.Filter
	if req.Params.Kind != nil {
		f.Kind = string(*req.Params.Kind)
	}
	if req.Params.ThreadId != nil {
		f.ThreadID = *req.Params.ThreadId
	}
	var wait time.Duration
	if req.Params.Wait != nil {
		wait = time.Duration(*req.Params.Wait) * time.Second
	}
	v, ok, err := h.svc.Next(ctx, a, f, wait, httpserver.Stopping(ctx))
	if err != nil {
		return nil, err
	}
	if !ok {
		return api.NextInboxItem204Response{}, nil
	}
	item, err := h.toItem(ctx, v)
	if err != nil {
		return nil, err
	}
	return api.NextInboxItem200JSONResponse(item), nil
}

// AckInboxItem implements ack_inbox_item.
func (h *Inbox) AckInboxItem(ctx context.Context, req api.AckInboxItemRequestObject) (api.AckInboxItemResponseObject, error) {
	item, err := h.transition(ctx, req.Params.IdempotencyKey, req.ItemId, h.svc.Ack)
	if err != nil {
		return nil, err
	}
	return api.AckInboxItem200JSONResponse(item), nil
}

// CompleteInboxItem implements complete_inbox_item.
func (h *Inbox) CompleteInboxItem(ctx context.Context, req api.CompleteInboxItemRequestObject) (api.CompleteInboxItemResponseObject, error) {
	item, err := h.transition(ctx, req.Params.IdempotencyKey, req.ItemId, h.svc.Complete)
	if err != nil {
		return nil, err
	}
	return api.CompleteInboxItem200JSONResponse(item), nil
}

// DismissInboxItem implements dismiss_inbox_item.
func (h *Inbox) DismissInboxItem(ctx context.Context, req api.DismissInboxItemRequestObject) (api.DismissInboxItemResponseObject, error) {
	item, err := h.transition(ctx, req.Params.IdempotencyKey, req.ItemId, h.svc.Dismiss)
	if err != nil {
		return nil, err
	}
	return api.DismissInboxItem200JSONResponse(item), nil
}

// MarkThreadRead implements mark_thread_read.
func (h *Inbox) MarkThreadRead(ctx context.Context, req api.MarkThreadReadRequestObject) (api.MarkThreadReadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	completed, seq, err := h.svc.MarkThreadRead(ctx, a, req.Params.IdempotencyKey, req.ThreadId, req.Body.UpToSeq)
	if err != nil {
		return nil, err
	}
	return api.MarkThreadRead200JSONResponse{Completed: completed, Seq: seq}, nil
}

func (h *Inbox) transition(ctx context.Context, idemKey, id string, do func(context.Context, auth.Actor, string, string) (app.ItemView, error)) (api.InboxItem, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return api.InboxItem{}, err
	}
	v, err := do(ctx, a, idemKey, id)
	if err != nil {
		return api.InboxItem{}, err
	}
	return h.toItem(ctx, v)
}

func (h *Inbox) toItem(ctx context.Context, v app.ItemView) (api.InboxItem, error) {
	items, err := h.toItems(ctx, []app.ItemView{v})
	if err != nil {
		return api.InboxItem{}, err
	}
	return items[0], nil
}

func (h *Inbox) toItems(ctx context.Context, views []app.ItemView) ([]api.InboxItem, error) {
	var ids, askIDs, agentItems, scheduledIDs []string
	for _, v := range views {
		switch v.Item.Kind {
		case domain.KindScheduledMessageFailed:
			scheduledIDs = append(scheduledIDs, v.Item.ScheduledID) // no message to embed: the scheduled one stands in for it
		case domain.KindAsk:
			askIDs = append(askIDs, v.Item.MessageID)
			ids = append(ids, v.Item.MessageID)
		default:
			ids = append(ids, v.Item.MessageID)
		}
		if v.Recipient.Kind == string(auth.KindAgent) {
			agentItems = append(agentItems, v.Item.ID)
		}
	}
	messages, err := h.messages(ctx, ids)
	if err != nil {
		return nil, err
	}
	scheduled, err := h.scheduled(ctx, scheduledIDs)
	if err != nil {
		return nil, err
	}
	asks, err := h.asks(ctx, askIDs)
	if err != nil {
		return nil, err
	}
	wakes, err := h.wakes(ctx, agentItems)
	if err != nil {
		return nil, err
	}
	out := make([]api.InboxItem, len(views))
	for i, v := range views {
		var sch *api.ScheduledMessage
		m, ok := messages[v.Item.MessageID]
		if v.Item.Kind == domain.KindScheduledMessageFailed {
			found, there := scheduled[v.Item.ScheduledID]
			if !there {
				return nil, fmt.Errorf("inbox item %s: scheduled message %s not found", v.Item.ID, v.Item.ScheduledID)
			}
			sch, m, ok = &found, standIn(found, v.Recipient), true
		}
		if !ok {
			return nil, fmt.Errorf("inbox item %s: message %s not found", v.Item.ID, v.Item.MessageID)
		}
		out[i] = api.InboxItem{
			Id: v.Item.ID, Kind: api.InboxItemKind(v.Item.Kind), State: api.InboxItemState(v.Item.State),
			Recipient: toActor(v.Recipient),
			MessageId: v.Item.MessageID, ThreadId: v.Item.ThreadID, ChannelId: v.Item.SpaceID, Message: m,
			CreatedAt: v.Item.CreatedAt, UpdatedAt: v.Item.UpdatedAt, LeaseExpiresAt: v.Item.LeaseExpiresAt,
		}
		out[i].ScheduledMessage = sch
		if ask, ok := asks[v.Item.MessageID]; ok && v.Item.Kind == domain.KindAsk {
			out[i].Ask = &ask
		}
		if wake, ok := wakes[v.Item.ID]; ok {
			out[i].Wake = &wake
		}
	}
	return out, nil
}

// standIn is the message an item of kind scheduled_message_failed shows in `message`, which every item has: the text the scheduled
// message would have posted, by its author (the recipient). It was never posted; clients that know the kind read `scheduled_message`.
func standIn(s api.ScheduledMessage, author auth.Profile) api.Message {
	m := api.Message{
		Id: s.MessageId, ThreadId: s.ThreadId, ChannelId: s.ChannelId, Author: toActor(author), Body: s.Body, Version: 1, CreatedAt: s.CreatedAt,
	}
	if s.Cards != nil {
		m.Cards = s.Cards
	}
	return m
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}

// SetChannelNotify implements set_channel_notify.
func (h *Inbox) SetChannelNotify(ctx context.Context, req api.SetChannelNotifyRequestObject) (api.SetChannelNotifyResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	n, err := h.svc.SetChannelNotify(ctx, a, req.Params.IdempotencyKey, req.Channel, string(req.Body.Mode))
	if err != nil {
		return nil, err
	}
	return api.SetChannelNotify200JSONResponse(toNotify(n)), nil
}

// SetThreadNotify implements set_thread_notify.
func (h *Inbox) SetThreadNotify(ctx context.Context, req api.SetThreadNotifyRequestObject) (api.SetThreadNotifyResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	n, err := h.svc.SetThreadNotify(ctx, a, req.Params.IdempotencyKey, req.ThreadId, string(req.Body.Mode))
	if err != nil {
		return nil, err
	}
	return api.SetThreadNotify200JSONResponse(toNotify(n)), nil
}

func toNotify(n app.Notify) api.Notify {
	kind := api.NotifyKindThread
	if n.Kind == "space" {
		kind = api.NotifyKindChannel
	}
	return api.Notify{TargetId: n.TargetID, Kind: kind, Mode: api.NotifyMode(n.Mode)}
}
