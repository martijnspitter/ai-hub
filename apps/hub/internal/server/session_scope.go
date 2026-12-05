package server

import (
	"context"
	"errors"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	swarmsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Session tokens (ADR-0034, Amendment 1). The scope check lives here, in the auth middleware next to `x-person-only`,
// and nowhere else; handlers never re-check it. Three things are decided from the spec and the hub's own records,
// never from anything the client says:
//  1. the operation's `x-session-scope`: the narrowest scope that may call it. No marker, no session token.
//  2. the thread an operation touches, as the server resolves it (a message id resolves to its thread).
//  3. the threads the token reaches right now: its own, and for a `thread` token the brief threads of the swarms
//     started from it.
//
// Writing needs the thread to be one of the token's threads. Reading also takes what the agent and the trigger can both
// see (messaging's one visibility predicate). Lists filter their own data (inbox, direct conversations) in their
// services, with the same predicate and the threads this check puts on the session.

// sessionAccess is what an operation does to the thread it names.
type sessionAccess int

const (
	// accessNone: no thread is named, or the operation filters its own data by the session (the inbox, the list of
	// direct conversations), or the data is the agent's own (tasks, memory) as the ADR says.
	accessNone sessionAccess = iota
	// accessRead: the thread must be one the token reaches, or one visible to the agent and to the trigger.
	accessRead
	// accessWrite: the thread must be one the token reaches. Nothing else widens it.
	accessWrite
)

// sessionTarget says which thread an operation touches: ref picks the id out of the request (a message id, or a
// direct conversation's), and access what it does there.
type sessionTarget struct {
	access sessionAccess
	ref    func(req any) string
}

// sessionTargets has an entry for every operation a `brief` or `thread` session token may call (the agent-scoped ones
// have no thread filter); a test walks the spec and fails when one is missing, so a new operation is a conscious choice.
var sessionTargets = map[string]sessionTarget{
	// Reads of threads, messages and direct conversations: the read intersection.
	"GetThread":                     {accessRead, func(r any) string { return r.(api.GetThreadRequestObject).ThreadId }},
	"GetMessage":                    {accessRead, func(r any) string { return r.(api.GetMessageRequestObject).MessageId }},
	"GetDirectConversation":         {accessRead, func(r any) string { return r.(api.GetDirectConversationRequestObject).ConversationId }},
	"ListDirectConversationThreads": {accessRead, func(r any) string { return r.(api.ListDirectConversationThreadsRequestObject).ConversationId }},
	// Search filters inside its query with the same intersection (messaging.Service.Search): the token's own threads,
	// and for a `thread` token what the agent and the trigger can both see.
	"Search": {},
	// Writes: the token's own threads only.
	"ReplyToThread":  {accessWrite, func(r any) string { return r.(api.ReplyToThreadRequestObject).ThreadId }},
	"MarkThreadRead": {accessWrite, func(r any) string { return r.(api.MarkThreadReadRequestObject).ThreadId }},
	"EditMessage":    {accessWrite, func(r any) string { return r.(api.EditMessageRequestObject).MessageId }},
	"DeleteMessage":  {accessWrite, func(r any) string { return r.(api.DeleteMessageRequestObject).MessageId }},
	"AddReaction":    {accessWrite, func(r any) string { return r.(api.AddReactionRequestObject).MessageId }},
	"RemoveReaction": {accessWrite, func(r any) string { return r.(api.RemoveReactionRequestObject).MessageId }},
	// An ask is a message: in the thread it names, never in a new direct thread elsewhere.
	"CreateAsk": {accessWrite, func(r any) string {
		if body := r.(api.CreateAskRequestObject).Body; body != nil && body.ThreadId != nil {
			return *body.ThreadId
		}
		return ""
	}},

	// Channels are visible to everyone (ADR-0007), so the intersection holds for them without a lookup.
	"ListChannels": {}, "GetChannel": {}, "ListThreads": {},
	// Filtered by their services with the session's threads and the same predicate.
	"ListDirectConversations": {}, "ListInbox": {}, "NextInboxItem": {}, "AckInboxItem": {}, "CompleteInboxItem": {}, "DismissInboxItem": {},
	// The agent's own: tasks, memory, asks and the directory (ADR-0034 decision 6 accepts memory, tasks and asks).
	"ListTasks": {}, "GetTask": {}, "CreateTask": {}, "ClaimTask": {}, "ClaimReadyTask": {}, "RenewTask": {}, "ReleaseTask": {},
	"CompleteTask": {}, "FailTask": {}, "CancelTask": {},
	"ListMemory": {}, "AddMemoryEntry": {}, "EditMemoryEntry": {}, "DeleteMemoryEntry": {},
	"ListAsks": {}, "GetAsk": {},
	"GetMe": {}, "GetAgent": {}, "ListAgents": {}, "GetAgentProfile": {}, "GetAgentPresence": {},
}

// sessionGuard enforces the scope of session tokens. It reads the hub's own records through messaging and swarms.
type sessionGuard struct {
	messaging *messagingapp.Service
	swarms    *swarmsapp.Service
}

// enforce decides whether the session token behind a may call the operation with this request, and returns the
// context to run it in: the actor carries the threads the token reaches, for the services that filter by them.
// scope is the operation's `x-session-scope` ("" when it has none).
func (g *sessionGuard) enforce(ctx context.Context, a auth.Actor, operation string, scope auth.SessionScope, req any) (context.Context, error) {
	s := a.Session
	if scope == "" {
		return ctx, auth.ErrTokenScope(s, "call this operation: session tokens can't use it")
	}
	if s.Scope.Rank() < scope.Rank() {
		return ctx, auth.ErrTokenScope(s, "call this operation: it needs a wider scope than "+string(s.Scope))
	}
	if s.Scope == auth.ScopeAgent { // the owner's own turn: no thread filter
		return ctx, nil
	}
	threads, err := g.threads(ctx, a)
	if err != nil {
		return ctx, err
	}
	scoped := *s
	scoped.Threads = threads
	a.Session = &scoped
	ctx = auth.WithActor(ctx, a)

	target, declared := sessionTargets[operation]
	if !declared {
		// Fail closed: a thread/brief operation that never said what thread it touches isn't callable.
		return ctx, auth.ErrTokenScope(s, "call this operation: it doesn't say which thread it touches")
	}
	if target.access == accessNone {
		return ctx, nil
	}
	ref := target.ref(req)
	if ref == "" {
		return ctx, auth.ErrTokenScope(s, "do that without naming the thread it happens in")
	}
	switch target.access {
	case accessRead:
		ok, err := g.messaging.SessionMayRead(ctx, a, ref)
		if err != nil {
			return ctx, err
		}
		if !ok {
			return ctx, auth.ErrTokenScope(s, "read that thread or conversation")
		}
	case accessWrite:
		thread, err := g.messaging.ThreadOf(ctx, ref)
		if errors.Is(err, messagingdomain.ErrThreadNotFound) {
			return ctx, nil // nothing to write to: the operation answers not found
		}
		if err != nil {
			return ctx, err
		}
		if !scoped.InThreads(thread) {
			return ctx, auth.ErrTokenScope(s, "write in that thread")
		}
	}
	return ctx, nil
}

// threads are the threads the token reaches now: its own, and for a `thread` token the brief threads of the swarms
// started from it, read from the hub's records at request time (decision 5).
func (g *sessionGuard) threads(ctx context.Context, a auth.Actor) ([]string, error) {
	threads := []string{a.Session.ThreadID}
	if a.Session.Scope == auth.ScopeThread {
		briefs, err := g.swarms.BriefThreads(ctx, a.ID, a.Session.ThreadID)
		if err != nil {
			return nil, err
		}
		threads = append(threads, briefs...)
	}
	return threads, nil
}

// hasSessionTarget reports whether the operation (an operationId such as get_thread) says which thread it touches.
// Tests use it to make sure a new operation open to brief or thread tokens makes that choice.
func hasSessionTarget(operationID string) bool {
	_, ok := sessionTargets[goOperationName(operationID)]
	return ok
}
