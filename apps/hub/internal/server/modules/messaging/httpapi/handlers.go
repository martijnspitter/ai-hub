// Package httpapi implements the messaging operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Messaging serves the channel, direct conversation, thread and message operations.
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
	v, err := h.svc.CreateChannel(ctx, a, req.Params.IdempotencyKey, req.Body.Name, str(req.Body.Topic), str(req.Body.Repo))
	if err != nil {
		return nil, err
	}
	return api.CreateChannel201JSONResponse(toChannel(v)), nil
}

// SetChannelRepo implements set_channel_repo.
func (h *Messaging) SetChannelRepo(ctx context.Context, req api.SetChannelRepoRequestObject) (api.SetChannelRepoResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.SetRepo(ctx, a, req.Params.IdempotencyKey, req.Channel, req.Body.Repo)
	if err != nil {
		return nil, err
	}
	return api.SetChannelRepo200JSONResponse(toChannel(v)), nil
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

// SetChannelStar implements set_channel_star.
func (h *Messaging) SetChannelStar(ctx context.Context, req api.SetChannelStarRequestObject) (api.SetChannelStarResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.SetChannelStar(ctx, a, req.Params.IdempotencyKey, req.Channel, req.Body.Starred)
	if err != nil {
		return nil, err
	}
	return api.SetChannelStar200JSONResponse(toChannel(v)), nil
}

// SetDirectConversationStar implements set_direct_conversation_star.
func (h *Messaging) SetDirectConversationStar(ctx context.Context, req api.SetDirectConversationStarRequestObject) (api.SetDirectConversationStarResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.SetDirectConversationStar(ctx, a, req.Params.IdempotencyKey, req.ConversationId, req.Body.Starred)
	if err != nil {
		return nil, err
	}
	return api.SetDirectConversationStar200JSONResponse(toDirectConversation(v)), nil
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
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var (
		views []app.ThreadView
		next  string
	)
	if req.Params.Participant != nil {
		views, next, err = h.svc.ListMyThreads(ctx, a, req.Channel, str(req.Params.After), limitOf(req.Params.Limit))
	} else {
		views, next, err = h.svc.ListThreads(ctx, a, req.Channel, str(req.Params.After), limitOf(req.Params.Limit), req.Params.Archived != nil && *req.Params.Archived)
	}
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
	attached, err := cardsOf(req.Body.Cards)
	if err != nil {
		return nil, err
	}
	if req.Body.SendAt != nil {
		if req.Body.Anchor != nil {
			return nil, domain.ErrScheduleCannotAnchor
		}
		v, err := h.svc.SchedulePost(ctx, a, req.Params.IdempotencyKey, req.Channel, req.Body.Body, attached, str(req.Body.Repo), *req.Body.SendAt)
		if err != nil {
			return nil, err
		}
		return api.PostMessage202JSONResponse(toScheduledMessage(v)), nil
	}
	m, err := h.svc.PostAnchored(ctx, a, req.Params.IdempotencyKey, req.Channel, req.Body.Body, attached, deref(req.Params.HubTrigger), str(req.Body.Repo), anchorOf(req.Body.Anchor))
	if err != nil {
		return nil, err
	}
	return api.PostMessage201JSONResponse(toMessage(m)), nil
}

// GetThread implements get_thread.
func (h *Messaging) GetThread(ctx context.Context, req api.GetThreadRequestObject) (api.GetThreadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	rd := app.ThreadRead{After: str(req.Params.After), Limit: limitOf(req.Params.Limit)}
	if req.Params.Tail != nil {
		rd.Tail = *req.Params.Tail
	}
	rd.SinceMe = req.Params.Since != nil && *req.Params.Since == api.GetThreadParamsSinceMe
	if req.Params.Around != nil {
		rd.Around, rd.Context = *req.Params.Around, 3
		if req.Params.Context != nil {
			rd.Context = *req.Params.Context
		}
	}
	p, err := h.svc.ReadThread(ctx, a, req.ThreadId, rd)
	if err != nil {
		return nil, err
	}
	out := api.GetThread200JSONResponse{Thread: toThread(p.Thread), Messages: make([]api.Message, len(p.Messages))}
	for i, m := range p.Messages {
		out.Messages[i] = toMessage(m)
	}
	if p.Next != "" {
		out.NextCursor = &p.Next
	}
	if p.Skipped > 0 {
		out.Skipped = &p.Skipped
		out.SkippedAfter = &p.SkippedAfter
	}
	return out, nil
}

// Search implements search.
func (h *Messaging) Search(ctx context.Context, req api.SearchRequestObject) (api.SearchResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 0
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := h.svc.Search(ctx, a, req.Params.Q, str(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.Search200JSONResponse{Data: make([]api.SearchHit, len(page.Hits))}
	for i, hit := range page.Hits {
		out.Data[i] = api.SearchHit{
			ThreadId: hit.ThreadID, Title: hit.Title, State: api.SearchHitState(hit.State), LastActivityAt: hit.LastActivityAt,
			ReplyCount: hit.ReplyCount, MatchCount: hit.MatchCount, MessageId: hit.MessageID, Snippet: hit.Snippet,
		}
		out.Data[i].Space.Id, out.Data[i].Space.Kind = hit.SpaceID, hit.SpaceKind
		if hit.SpaceName != "" {
			name := hit.SpaceName
			out.Data[i].Space.Name = &name
		}
	}
	if page.Next != "" {
		out.NextCursor = &page.Next
	}
	return out, nil
}

// ReplyToThread implements reply_to_thread.
func (h *Messaging) ReplyToThread(ctx context.Context, req api.ReplyToThreadRequestObject) (api.ReplyToThreadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	attached, err := cardsOf(req.Body.Cards)
	if err != nil {
		return nil, err
	}
	if req.Body.SendAt != nil {
		if req.Body.Anchor != nil {
			return nil, domain.ErrScheduleCannotAnchor
		}
		v, err := h.svc.ScheduleReply(ctx, a, req.Params.IdempotencyKey, req.ThreadId, req.Body.Body, attached, deref(req.Body.AnswersAskId), *req.Body.SendAt)
		if err != nil {
			return nil, err
		}
		return api.ReplyToThread202JSONResponse(toScheduledMessage(v)), nil
	}
	m, err := h.svc.ReplyAnchored(ctx, a, req.Params.IdempotencyKey, req.ThreadId, req.Body.Body, attached, deref(req.Params.HubTrigger), deref(req.Body.AnswersAskId), anchorOf(req.Body.Anchor))
	if err != nil {
		return nil, err
	}
	return api.ReplyToThread201JSONResponse(toMessage(m)), nil
}

// ListDirectConversations implements list_direct_conversations.
func (h *Messaging) ListDirectConversations(ctx context.Context, req api.ListDirectConversationsRequestObject) (api.ListDirectConversationsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	views, next, err := h.svc.ListDirect(ctx, a, str(req.Params.After), limitOf(req.Params.Limit))
	if err != nil {
		return nil, err
	}
	out := api.ListDirectConversations200JSONResponse{Data: make([]api.DirectConversation, len(views))}
	for i, v := range views {
		out.Data[i] = toDirectConversation(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// CreateDirectConversation implements create_direct_conversation.
func (h *Messaging) CreateDirectConversation(ctx context.Context, req api.CreateDirectConversationRequestObject) (api.CreateDirectConversationResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, created, err := h.svc.StartDirect(ctx, a, req.Params.IdempotencyKey, req.Body.Participants)
	if err != nil {
		return nil, err
	}
	if created {
		return api.CreateDirectConversation201JSONResponse(toDirectConversation(v)), nil
	}
	return api.CreateDirectConversation200JSONResponse(toDirectConversation(v)), nil
}

// GetDirectConversation implements get_direct_conversation.
func (h *Messaging) GetDirectConversation(ctx context.Context, req api.GetDirectConversationRequestObject) (api.GetDirectConversationResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Direct(ctx, a, req.ConversationId)
	if err != nil {
		return nil, err
	}
	return api.GetDirectConversation200JSONResponse(toDirectConversation(v)), nil
}

// ListDirectConversationThreads implements list_direct_conversation_threads.
func (h *Messaging) ListDirectConversationThreads(ctx context.Context, req api.ListDirectConversationThreadsRequestObject) (api.ListDirectConversationThreadsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	views, next, err := h.svc.ListDirectThreads(ctx, a, req.ConversationId, str(req.Params.After), limitOf(req.Params.Limit), req.Params.Archived != nil && *req.Params.Archived)
	if err != nil {
		return nil, err
	}
	out := api.ListDirectConversationThreads200JSONResponse{Data: make([]api.Thread, len(views))}
	for i, v := range views {
		out.Data[i] = toThread(v)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// PostDirectMessage implements post_direct_message.
func (h *Messaging) PostDirectMessage(ctx context.Context, req api.PostDirectMessageRequestObject) (api.PostDirectMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	attached, err := cardsOf(req.Body.Cards)
	if err != nil {
		return nil, err
	}
	if req.Body.SendAt != nil {
		v, err := h.svc.SchedulePostDirect(ctx, a, req.Params.IdempotencyKey, req.ConversationId, req.Body.Body, attached, str(req.Body.Repo), list(req.Body.Addressed), *req.Body.SendAt)
		if err != nil {
			return nil, err
		}
		return api.PostDirectMessage202JSONResponse(toScheduledMessage(v)), nil
	}
	m, err := h.svc.PostDirect(ctx, a, req.Params.IdempotencyKey, req.ConversationId, req.Body.Body, attached, deref(req.Params.HubTrigger), str(req.Body.Repo), list(req.Body.Addressed))
	if err != nil {
		return nil, err
	}
	return api.PostDirectMessage201JSONResponse(toMessage(m)), nil
}

// MessagesByID returns messages by id as the API shows them, for other modules' responses that embed a message
// (inbox items). Unknown ids are left out.
func (h *Messaging) MessagesByID(ctx context.Context, ids []string) (map[string]api.Message, error) {
	views, err := h.svc.Messages(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]api.Message, len(views))
	for _, v := range views {
		out[v.Message.ID] = toMessage(v)
	}
	return out, nil
}

// ScheduledMessagesByID returns scheduled messages by id as the API shows them, for the inbox items that tell their author one was
// not posted (#309). It does not check who may see them: the inbox only asks for the items of its own recipient. Unknown ids are left out.
func (h *Messaging) ScheduledMessagesByID(ctx context.Context, ids []string) (map[string]api.ScheduledMessage, error) {
	out := make(map[string]api.ScheduledMessage, len(ids))
	for _, id := range ids {
		v, err := h.svc.Scheduled(ctx, id)
		if errors.Is(err, domain.ErrScheduledNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[id] = toScheduledMessage(v)
	}
	return out, nil
}

// cardsOf takes the cards of a post as sent; the domain checks them against the catalog.
func cardsOf(in *[]api.CardInput) ([]cards.Card, error) {
	if in == nil {
		return nil, nil
	}
	out := make([]cards.Card, len(*in))
	for i, c := range *in {
		data, err := c.Data.MarshalJSON()
		if err != nil {
			return nil, err
		}
		out[i] = cards.Card{Type: c.Type, Version: c.Version, Data: data}
	}
	return out, nil
}

// toCards shows a message's cards with their text version.
func toCards(cs []cards.Card) []api.Card {
	out := make([]api.Card, len(cs))
	for i, c := range cs {
		out[i] = api.Card{Type: c.Type, Version: c.Version, Text: cards.Text(c)}
		_ = out[i].Data.UnmarshalJSON(c.Data) // keeps the raw JSON; it can't fail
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

func toActors(ps []auth.Profile) []api.Actor {
	out := make([]api.Actor, len(ps))
	for i, p := range ps {
		out[i] = toActor(p)
	}
	return out
}

func toDirectConversation(v app.DirectView) api.DirectConversation {
	return api.DirectConversation{
		Id: v.Space.ID, Participants: toActors(v.Participants), CreatedBy: toActor(v.CreatedBy),
		CreatedAt: v.Space.CreatedAt, LastActivityAt: v.Space.LastActivityAt, Starred: &v.Starred,
	}
}

// ToChannel maps a channel view to the API's Channel; get_bootstrap embeds channels too.
func ToChannel(v app.ChannelView) api.Channel { return toChannel(v) }

func toChannel(v app.ChannelView) api.Channel {
	c := api.Channel{
		Id: v.Space.ID, Name: str(v.Space.Name), Topic: v.Space.Topic, CreatedBy: toActor(v.CreatedBy),
		CreatedAt: v.Space.CreatedAt, LastActivityAt: v.Space.LastActivityAt, MemberCount: v.MemberCount, IsMember: v.IsMember,
		Repo: optional(v.Space.Repo), RepoRemoved: removedFlag(v.RepoRemoved), Starred: &v.Starred,
	}
	if v.Notify != "" {
		mode := api.ChannelNotify(v.Notify)
		c.Notify = &mode
	}
	return c
}

// removedFlag is the `repo_removed` field: present only when true.
func removedFlag(removed bool) *bool {
	if !removed {
		return nil
	}
	return &removed
}

// optional is a pointer to s, or nil when it is empty: the API omits what isn't set.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toMessage(v app.MessageView) api.Message {
	m := api.Message{
		Id: v.Message.ID, ThreadId: v.Message.ThreadID, ChannelId: v.Message.SpaceID, Author: toActor(v.Author),
		Body: v.Message.Body, CreatedAt: v.Message.CreatedAt,
	}
	hop := int(v.Message.Hop)
	m.Hop = &hop
	if len(v.Mentions) > 0 {
		mentions := toActors(v.Mentions)
		m.Mentions = &mentions
	}
	if len(v.Cards) > 0 {
		attached := toCards(v.Cards)
		m.Cards = &attached
	}
	withAnchor(&m, v)
	if a := v.Answers; a != nil {
		m.Answers = &api.MessageAnswers{
			AskId: a.AskID, QuestionMessageId: a.QuestionMessageID, Question: a.Question, Kind: api.MessageAnswersKind(a.Kind),
			Answer: a.Answer, AnswerLabel: a.AnswerLabel,
		}
		if a.Note != "" {
			m.Answers.Note = &a.Note
		}
	}
	if v.Via.Credential != "" || v.Via.Harness != "" || v.Via.Label != "" || v.Via.Repo != "" || v.Via.RunnerID != "" || v.Via.Mode != "" || v.Via.SessionID != "" {
		m.Via = &api.Via{}
		if v.Via.Credential != "" {
			credential := api.ViaCredential(v.Via.Credential)
			m.Via.Credential = &credential
		}
		if v.Via.Harness != "" {
			m.Via.Harness = &v.Via.Harness
		}
		if v.Via.Label != "" {
			m.Via.Label = &v.Via.Label
		}
		if v.Via.Repo != "" {
			m.Via.Repo = &v.Via.Repo
		}
		if v.Via.Mode != "" {
			mode := api.WakeMode(v.Via.Mode)
			m.Via.Mode = &mode
		}
		if v.Via.SessionID != "" {
			m.Via.SessionId = &v.Via.SessionID
		}
		if v.Via.RunnerID != "" {
			m.Via.RunnerId = &v.Via.RunnerID
		}
	}
	if v.DeletedBy != nil {
		by := toActor(*v.DeletedBy)
		m.DeletedAt, m.DeletedBy = v.Message.DeletedAt, &by
	}
	m.Version, m.EditedAt = int(v.Message.Version), v.Message.EditedAt
	m.ScheduledId, m.ScheduledFor = v.Message.ScheduledID, v.Message.ScheduledFor
	if len(v.Reactions) > 0 {
		reactions := make([]api.Reaction, len(v.Reactions))
		for i, r := range v.Reactions {
			reactions[i] = api.Reaction{Emoji: api.ReactionEmoji(r.Emoji), Count: len(r.Actors), Actors: toActors(r.Actors)}
		}
		m.Reactions = &reactions
	}
	return m
}

// AddReaction implements add_reaction.
func (h *Messaging) AddReaction(ctx context.Context, req api.AddReactionRequestObject) (api.AddReactionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, domain.ErrReactionNotAllowed
	}
	v, err := h.svc.AddReaction(ctx, a, req.Params.IdempotencyKey, req.MessageId, string(req.Body.Emoji))
	if err != nil {
		return nil, err
	}
	return api.AddReaction200JSONResponse(toMessage(v)), nil
}

// RemoveReaction implements remove_reaction.
func (h *Messaging) RemoveReaction(ctx context.Context, req api.RemoveReactionRequestObject) (api.RemoveReactionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.RemoveReaction(ctx, a, req.Params.IdempotencyKey, req.MessageId, req.Emoji)
	if err != nil {
		return nil, err
	}
	return api.RemoveReaction200JSONResponse(toMessage(v)), nil
}

// DeleteMessage implements delete_message.
func (h *Messaging) DeleteMessage(ctx context.Context, req api.DeleteMessageRequestObject) (api.DeleteMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var ifMatch *int
	if req.Params.IfMatch != nil {
		version, err := versionOf(*req.Params.IfMatch)
		if err != nil {
			return nil, err
		}
		ifMatch = &version
	}
	v, err := h.svc.DeleteMessage(ctx, a, req.Params.IdempotencyKey, req.MessageId, ifMatch)
	if err != nil {
		return nil, err
	}
	return api.DeleteMessage200JSONResponse(toMessage(v)), nil
}

// CloseThread implements close_thread.
func (h *Messaging) CloseThread(ctx context.Context, req api.CloseThreadRequestObject) (api.CloseThreadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.CloseThread(ctx, a, req.Params.IdempotencyKey, req.ThreadId, openAsks(req.Body))
	if err != nil {
		return nil, err
	}
	return api.CloseThread200JSONResponse(toThread(v)), nil
}

// ArchiveThread implements archive_thread.
func (h *Messaging) ArchiveThread(ctx context.Context, req api.ArchiveThreadRequestObject) (api.ArchiveThreadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.ArchiveThread(ctx, a, req.Params.IdempotencyKey, req.ThreadId, openAsks(req.Body))
	if err != nil {
		return nil, err
	}
	return api.ArchiveThread200JSONResponse(toThread(v)), nil
}

// openAsks is what the caller chose for an ask still open for them: empty (the app reads it as keep) without a body.
func openAsks(b *api.CloseThreadRequest) string {
	if b == nil || b.OpenAsks == nil {
		return ""
	}
	return string(*b.OpenAsks)
}

// ReopenThread implements reopen_thread.
func (h *Messaging) ReopenThread(ctx context.Context, req api.ReopenThreadRequestObject) (api.ReopenThreadResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.ReopenThread(ctx, a, req.Params.IdempotencyKey, req.ThreadId)
	if err != nil {
		return nil, err
	}
	return api.ReopenThread200JSONResponse(toThread(v)), nil
}

// GetMessage implements get_message.
func (h *Messaging) GetMessage(ctx context.Context, req api.GetMessageRequestObject) (api.GetMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.VisibleMessage(ctx, a, req.MessageId)
	if err != nil {
		return nil, err
	}
	return api.GetMessage200JSONResponse(toMessage(v)), nil
}

// EditMessage implements edit_message.
func (h *Messaging) EditMessage(ctx context.Context, req api.EditMessageRequestObject) (api.EditMessageResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	version, err := versionOf(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	var attached *[]cards.Card
	if req.Body.Cards != nil {
		list, err := cardsOf(req.Body.Cards)
		if err != nil {
			return nil, err
		}
		if list == nil {
			list = []cards.Card{}
		}
		attached = &list
	}
	v, err := h.svc.EditMessage(ctx, a, req.Params.IdempotencyKey, req.MessageId, version, req.Body.Body, attached)
	if err != nil {
		return nil, err
	}
	return api.EditMessage200JSONResponse(toMessage(v)), nil
}

var errInvalidIfMatch = kernel.Invalid("invalid_if_match", `If-Match must be the message's version as an entity tag, e.g. "3"`,
	"Read the message (GET /v1/messages/{message_id}) and send its version.")

// versionOf reads a message version from If-Match: an entity tag ("3"), or the bare number.
func versionOf(ifMatch string) (int, error) {
	raw := strings.TrimSpace(ifMatch)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	version, err := strconv.Atoi(raw)
	if err != nil || version < 1 {
		return 0, errInvalidIfMatch
	}
	return version, nil
}

func toThread(v app.ThreadView) api.Thread {
	t := api.Thread{
		Id: v.Thread.ID, Kind: api.ThreadKind(v.Kind), ChannelId: v.Thread.SpaceID, ChannelName: v.ChannelName, Root: toMessage(v.Root),
		ReplyCount: int(v.Thread.ReplyCount), LastActivityAt: v.Thread.LastActivityAt, Repo: optional(v.Thread.Repo), RepoRemoved: removedFlag(v.RepoRemoved),
		State: api.ThreadState(v.Thread.State), ClosedAt: v.Thread.ClosedAt, ArchivedAt: v.Thread.ArchivedAt, NothingOpen: v.NothingOpen,
	}
	if v.Notify != "" {
		mode := api.ThreadNotify(v.Notify)
		t.Notify = &mode
	}
	if v.Thread.CloseReason != "" {
		reason := api.ThreadCloseReason(v.Thread.CloseReason)
		t.CloseReason = &reason
	}
	if v.Kind == string(api.ThreadKindDirect) {
		participants := toActors(v.Participants)
		t.Participants = &participants
	}
	return t
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// list is what an optional list holds: nothing when it is absent.
func list(s *[]string) []string {
	if s == nil {
		return nil
	}
	return *s
}
