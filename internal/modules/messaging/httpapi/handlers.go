// Package httpapi implements the messaging operations of the generated API (ADR-0016).
package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/internal/api"
	"github.com/martijnspitter/ai-hub/internal/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/internal/platform/auth"
)

// Messaging serves the channel, thread and message operations.
type Messaging struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Messaging { return &Messaging{svc: svc} }

func limitOf(p *int) int {
	if p == nil {
		return 50
	}
	return *p
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ListChannels implements list_channels.
func (h *Messaging) ListChannels(ctx context.Context, req api.ListChannelsRequestObject) (api.ListChannelsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	views, next, err := h.svc.ListChannels(ctx, a, str(req.Params.After), limitOf(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	out := api.ListChannels200JSONResponse{Data: make([]api.Channel, len(views))}
	for i, v := range views {
		out.Data[i] = toChannel(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// CreateChannel implements create_channel.
func (h *Messaging) CreateChannel(ctx context.Context, req api.CreateChannelRequestObject) (api.CreateChannelResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.CreateChannel(ctx, a, req.Params.IdempotencyKey, req.Body.Name, str(req.Body.Topic))
	if err != nil {
		return nil, err
	}
	return api.CreateChannel201JSONResponse(toChannel(v)), nil
}

// GetChannel implements get_channel.
func (h *Messaging) GetChannel(ctx context.Context, req api.GetChannelRequestObject) (api.GetChannelResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Channel(ctx, a, req.Channel)
	if err != nil {
		return nil, err
	}
	return api.GetChannel200JSONResponse(toChannel(v)), nil
}

// JoinChannel implements join_channel.
func (h *Messaging) JoinChannel(ctx context.Context, req api.JoinChannelRequestObject) (api.JoinChannelResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Join(ctx, a, req.Params.IdempotencyKey, req.Channel)
	if err != nil {
		return nil, err
	}
	return api.JoinChannel200JSONResponse(toChannel(v)), nil
}

// LeaveChannel implements leave_channel.
func (h *Messaging) LeaveChannel(ctx context.Context, req api.LeaveChannelRequestObject) (api.LeaveChannelResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Leave(ctx, a, req.Params.IdempotencyKey, req.Channel)
	if err != nil {
		return nil, err
	}
	return api.LeaveChannel200JSONResponse(toChannel(v)), nil
}

// ListThreads implements list_threads.
func (h *Messaging) ListThreads(ctx context.Context, req api.ListThreadsRequestObject) (api.ListThreadsResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	views, next, err := h.svc.ListThreads(ctx, req.Channel, str(req.Params.After), limitOf(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	out := api.ListThreads200JSONResponse{Data: make([]api.Thread, len(views))}
	for i, v := range views {
		out.Data[i] = toThread(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// PostMessage implements post_message.
func (h *Messaging) PostMessage(ctx context.Context, req api.PostMessageRequestObject) (api.PostMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	m, err := h.svc.Post(ctx, a, req.Params.IdempotencyKey, req.Channel, req.Body.Body)
	if err != nil {
		return nil, err
	}
	return api.PostMessage201JSONResponse(toMessage(m)), nil
}

// GetThread implements get_thread.
func (h *Messaging) GetThread(ctx context.Context, req api.GetThreadRequestObject) (api.GetThreadResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	t, msgs, next, err := h.svc.Thread(ctx, req.ThreadId, str(req.Params.After), limitOf(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	out := api.GetThread200JSONResponse{Thread: toThread(t), Messages: make([]api.Message, len(msgs))}
	for i, m := range msgs {
		out.Messages[i] = toMessage(m)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// ReplyToThread implements reply_to_thread.
func (h *Messaging) ReplyToThread(ctx context.Context, req api.ReplyToThreadRequestObject) (api.ReplyToThreadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	m, err := h.svc.Reply(ctx, a, req.Params.IdempotencyKey, req.ThreadId, req.Body.Body)
	if err != nil {
		return nil, err
	}
	return api.ReplyToThread201JSONResponse(toMessage(m)), nil
}

func toActor(p auth.Profile) api.Actor {
	return api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
}

// ToChannel maps a channel view to the API's Channel; get_bootstrap embeds channels too.
func ToChannel(v app.ChannelView) api.Channel { return toChannel(v) }

func toChannel(v app.ChannelView) api.Channel {
	return api.Channel{
		Id: v.Space.ID, Name: str(v.Space.Name), Topic: v.Space.Topic, CreatedBy: toActor(v.CreatedBy),
		CreatedAt: v.Space.CreatedAt, LastActivityAt: v.Space.LastActivityAt, MemberCount: v.MemberCount, IsMember: v.IsMember,
	}
}

func toMessage(v app.MessageView) api.Message {
	m := api.Message{
		Id: v.Message.ID, ThreadId: v.Message.ThreadID, ChannelId: v.Message.SpaceID, Author: toActor(v.Author),
		Body: v.Message.Body, CreatedAt: v.Message.CreatedAt,
	}
	if v.Via.Harness != "" || v.Via.Label != "" {
		m.Via = &api.Via{}
		if v.Via.Harness != "" {
			m.Via.Harness = &v.Via.Harness
		}
		if v.Via.Label != "" {
			m.Via.Label = &v.Via.Label
		}
	}
	return m
}

func toThread(v app.ThreadView) api.Thread {
	return api.Thread{
		Id: v.Thread.ID, ChannelId: v.Thread.SpaceID, ChannelName: v.ChannelName, Root: toMessage(v.Root),
		ReplyCount: int(v.Thread.ReplyCount), LastActivityAt: v.Thread.LastActivityAt,
	}
}
