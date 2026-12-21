package server

import (
	"context"
	"errors"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	artifactsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/app"
	artifactsdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	asksdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	swarmsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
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
	// direct conversations), or the data is the agent's own (memory) as the ADR says.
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
	"GetThread": {accessRead, func(r any) string { return r.(api.GetThreadRequestObject).ThreadId }},
	// The overview composes more than a thread read (asks, handoffs), but all of it is about this one thread.
	"GetThreadOverview":             {accessRead, func(r any) string { return r.(api.GetThreadOverviewRequestObject).ThreadId }},
	"GetMessage":                    {accessRead, func(r any) string { return r.(api.GetMessageRequestObject).MessageId }},
	"GetDirectConversation":         {accessRead, func(r any) string { return r.(api.GetDirectConversationRequestObject).ConversationId }},
	"ListDirectConversationThreads": {accessRead, func(r any) string { return r.(api.ListDirectConversationThreadsRequestObject).ConversationId }},
	// Search filters inside its query with the same intersection (messaging.Service.Search): the token's own threads,
	// and for a `thread` token what the agent and the trigger can both see.
	"Search": {},
	// Writes: the token's own threads only.
	"UpdateThreadOverview": {accessWrite, func(r any) string { return r.(api.UpdateThreadOverviewRequestObject).ThreadId }},
	// Linking a thread to a Linear issue (#425): the token's own threads only.
	"LinkThreadIssue":   {accessWrite, func(r any) string { return r.(api.LinkThreadIssueRequestObject).ThreadId }},
	"UnlinkThreadIssue": {accessWrite, func(r any) string { return r.(api.UnlinkThreadIssueRequestObject).ThreadId }},
	"ReplyToThread":     {accessWrite, func(r any) string { return r.(api.ReplyToThreadRequestObject).ThreadId }},
	// An artifact (ADR-0039) is kept by a thread: posting one is a write to the token's own threads, like a reply.
	"PostArtifact": {accessWrite, func(r any) string { return r.(api.PostArtifactRequestObject).ThreadId }},
	// Opening a pull request's or a commit's diff keeps it in the thread (the hub fetches it from GitHub): a write to the token's own thread.
	"GetPullRequestDiff": {accessWrite, func(r any) string { return r.(api.GetPullRequestDiffRequestObject).ThreadId }},
	"GetCommitDiff":      {accessWrite, func(r any) string { return r.(api.GetCommitDiffRequestObject).ThreadId }},
	// Comparing two versions of a diff keeps the answer in the thread of the artifact it names (#849): a write to the token's own thread.
	"GetDiffComparison": {accessWrite, func(r any) string { return r.(api.GetDiffComparisonRequestObject).ArtifactId }},
	"MarkThreadRead":    {accessWrite, func(r any) string { return r.(api.MarkThreadReadRequestObject).ThreadId }},
	"EditMessage":       {accessWrite, func(r any) string { return r.(api.EditMessageRequestObject).MessageId }},
	"DeleteMessage":     {accessWrite, func(r any) string { return r.(api.DeleteMessageRequestObject).MessageId }},
	"AddReaction":       {accessWrite, func(r any) string { return r.(api.AddReactionRequestObject).MessageId }},
	"RemoveReaction":    {accessWrite, func(r any) string { return r.(api.RemoveReactionRequestObject).MessageId }},
	// An ask is a message: in the thread it names, never in a new direct thread elsewhere.
	"CreateAsk": {accessWrite, func(r any) string {
		if body := r.(api.CreateAskRequestObject).Body; body != nil && body.ThreadId != nil {
			return *body.ThreadId
		}
		return ""
	}},

	// Reading an artifact or its content is reading its thread: the guard resolves the artifact to its thread, and the artifacts
	// service asks messaging for the same read intersection again (ThreadPlace).
	"GetArtifact":        {accessRead, func(r any) string { return r.(api.GetArtifactRequestObject).ArtifactId }},
	"GetArtifactContent": {accessRead, func(r any) string { return r.(api.GetArtifactContentRequestObject).ArtifactId }},

	// Channels are visible to everyone (ADR-0007), so the intersection holds for them without a lookup.
	"ListChannels": {}, "GetChannel": {}, "ListThreads": {},
	// Filtered by their services with the session's threads and the same predicate.
	"ListDirectConversations": {}, "ListInbox": {}, "NextInboxItem": {}, "AckInboxItem": {}, "CompleteInboxItem": {}, "DismissInboxItem": {},
	// The agent's own: memory, asks and the directory (ADR-0034 decision 6 accepts memory and asks).
	"ListMemory": {}, "AddMemoryEntry": {}, "EditMemoryEntry": {}, "DeleteMemoryEntry": {},
	"ListAsks": {}, "GetAsk": {},
	// Commands of the owner's extensions (ADR-0038): listing is open; running a command in a thread is a write to that thread
	// (the token's own threads only, and it must name one; naming a channel to start a thread in is refused in enforce), and a write
	// command needs an owner-trigger turn (the extensions domain).
	"ListExtensions": {}, "ListCommands": {},
	"RunCommand": {accessWrite, func(r any) string {
		if body := r.(api.RunCommandRequestObject).Body; body != nil && body.Thread != nil {
			return *body.Thread
		}
		return ""
	}},
	// A command's result (ADR-0038 amendment 2): only the invocation's own agent posts it, and a session token only from a session
	// in the invocation's thread (the run's own); the extensions service checks both on the invocation it locks.
	"PostCommandResult": {},
	// Scope asks: the session's own, answered by its owner with a person token (never a session's).
	"RequestScope": {}, "GetScopeRequest": {}, "ListScopeRequests": {},
	"GetMe": {}, "ListAgents": {}, "GetAgentProfile": {}, "GetAgentPresence": {},
	// Send later (#309): a session's own scheduled messages, in the threads it writes in. The messaging service filters by the
	// session's threads (listing and every change), as the inbox does; scheduling itself goes through post_message and reply_to_thread.
	"ListScheduledMessages": {}, "EditScheduledMessage": {}, "CancelScheduledMessage": {}, "SendScheduledMessageNow": {},
}

// sessionGuard enforces the scope of session tokens. It reads the hub's own records through messaging, swarms and, for
// what the owner approved by a scope ask (ADR-0034), asks.
type sessionGuard struct {
	messaging *messagingapp.Service
	swarms    *swarmsapp.Service
	scopes    *asksapp.Service
	artifacts *artifactsapp.Service
}

// Scope asks widen exactly two things, each by a live grant that names the very thread or channel, looked up from the
// hub's records on every request that misses the token's scope (a token carries no grant):
//   - read_thread: GetThread and GetMessage of that thread (accessRead misses), and Search finds it too, so reading
//     and search widen together;
//   - post_in_channel: PostMessage to that channel, and ReplyToThread in a thread of it.
//
// Nothing else is ever widened: editing, deleting, marking read, asks, administration stay with the token's scope.
var grantableReads = map[string]bool{"GetThread": true, "GetMessage": true}

// enforce decides whether the session token behind a may call the operation with this request, and returns the
// context to run it in: the actor carries the threads the token reaches, for the services that filter by them.
// scope is the operation's `x-session-scope` ("" when it has none).
func (g *sessionGuard) enforce(ctx context.Context, a auth.Actor, operation string, scope auth.SessionScope, req any) (context.Context, error) {
	s := a.Session
	if scope == "" {
		return ctx, auth.ErrTokenScope(s, "call this operation: session tokens can't use it")
	}
	if body := runCommandBody(req); body != nil && body.Space != nil && *body.Space != "" {
		// A command that starts a thread posts its root in a channel: a session starts none, whatever its scope (#769). It runs
		// a command in a thread, or asks its owner to run it.
		return ctx, auth.ErrTokenScope(s, "start a thread with a command: run it in a thread instead")
	}
	if s.Scope.Rank() < scope.Rank() {
		if operation == "PostMessage" {
			return g.postInChannel(ctx, a, req.(api.PostMessageRequestObject).Channel)
		}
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
	if operation == "Search" { // search finds what the session may read, owner-approved threads included
		if scoped.ReadGrants, err = g.scopes.GrantedThreads(ctx, a); err != nil {
			return ctx, err
		}
	}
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
	ref, err = g.threadOf(ctx, ref)
	if err != nil {
		return ctx, err
	}
	switch target.access {
	case accessRead:
		ok, err := g.messaging.SessionMayRead(ctx, a, ref)
		if err != nil {
			return ctx, err
		}
		if !ok {
			return g.readGrant(ctx, a, operation, ref)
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
			if operation == "ReplyToThread" {
				return g.replyGrant(ctx, a, ref)
			}
			return ctx, auth.ErrTokenScope(s, "write in that thread")
		}
	}
	return ctx, nil
}

// threadOf resolves what a request names to a message or thread the scope check can look up: an artifact is read where its thread is
// read (ADR-0039). One that doesn't exist stays as it is, and so names nothing: the operation answers not found.
func (g *sessionGuard) threadOf(ctx context.Context, ref string) (string, error) {
	if !kernel.HasPrefix(ref, "art") {
		return ref, nil
	}
	thread, err := g.artifacts.ThreadOf(ctx, ref)
	if errors.Is(err, artifactsdomain.ErrNotFound) {
		return ref, nil
	}
	return thread, err
}

// runCommandBody is the body of a run_command request, nil for any other.
func runCommandBody(req any) *api.RunCommandRequest {
	if r, ok := req.(api.RunCommandRequestObject); ok {
		return r.Body
	}
	return nil
}

// readGrant is what a read of a thread outside the token's reach comes to: allowed when a live read_thread grant names
// that very thread, refused (with the command to ask for it) otherwise.
func (g *sessionGuard) readGrant(ctx context.Context, a auth.Actor, operation, ref string) (context.Context, error) {
	s := a.Session
	if !grantableReads[operation] {
		return ctx, auth.ErrTokenScope(s, "read that thread or conversation")
	}
	thread, err := g.messaging.ThreadOf(ctx, ref)
	if err != nil {
		return ctx, auth.ErrTokenScope(s, "read that thread or conversation")
	}
	ok, err := g.scopes.ScopeAllows(ctx, a, asksdomain.ScopeReadThread, thread)
	if err != nil {
		return ctx, err
	}
	if !ok {
		return ctx, auth.ErrTokenScopeAsk(s, "read that thread or conversation", "hub scope ask --read-thread "+thread+` --reason "why you need it"`)
	}
	return ctx, nil
}

// postInChannel decides PostMessage for a token whose scope is too narrow for it: only a live post_in_channel grant
// for that channel lets it through.
func (g *sessionGuard) postInChannel(ctx context.Context, a auth.Actor, channel string) (context.Context, error) {
	s := a.Session
	id, name, err := g.messaging.ChannelOf(ctx, channel)
	if err != nil {
		return ctx, auth.ErrTokenScope(s, "call this operation: it needs a wider scope than "+string(s.Scope))
	}
	ok, err := g.scopes.ScopeAllows(ctx, a, asksdomain.ScopePostInChannel, id)
	if err != nil {
		return ctx, err
	}
	if !ok {
		return ctx, auth.ErrTokenScopeAsk(s, "post in that channel", "hub scope ask --post-channel "+name+` --reason "why you need to post there"`)
	}
	return ctx, nil
}

// replyGrant decides a reply outside the token's threads: allowed in a thread of a channel with a live post_in_channel grant.
func (g *sessionGuard) replyGrant(ctx context.Context, a auth.Actor, ref string) (context.Context, error) {
	s := a.Session
	space, err := g.messaging.SpaceOf(ctx, ref)
	if err != nil {
		return ctx, auth.ErrTokenScope(s, "write in that thread")
	}
	ok, err := g.scopes.ScopeAllows(ctx, a, asksdomain.ScopePostInChannel, space)
	if err != nil {
		return ctx, err
	}
	if !ok {
		if _, name, cerr := g.messaging.ChannelOf(ctx, space); cerr == nil {
			return ctx, auth.ErrTokenScopeAsk(s, "write in that thread", "hub scope ask --post-channel "+name+` --reason "why you need to post there"`)
		}
		return ctx, auth.ErrTokenScope(s, "write in that thread")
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
