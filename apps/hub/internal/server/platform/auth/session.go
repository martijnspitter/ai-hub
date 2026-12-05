package auth

import (
	"fmt"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// SessionScope is how far a session token reaches (ADR-0034). The scopes nest: brief ⊂ thread ⊂ agent.
type SessionScope string

// Session scopes.
const (
	// ScopeBrief is a sub-agent's: its brief thread and tasks.
	ScopeBrief SessionScope = "brief"
	// ScopeThread is a session woken by someone else's words: it writes in its thread (and the brief threads of the
	// swarms started from it) and reads what both the agent and the trigger can see (Amendment 1).
	ScopeThread SessionScope = "thread"
	// ScopeAgent is the owner's own turn: everything the agent can do, minus token and runner administration.
	ScopeAgent SessionScope = "agent"
)

// ParseSessionScope returns the scope named s, or false.
func ParseSessionScope(s string) (SessionScope, bool) {
	switch sc := SessionScope(s); sc {
	case ScopeBrief, ScopeThread, ScopeAgent:
		return sc, true
	}
	return "", false
}

// Rank orders the scopes: a token may call an operation when its rank is at least the operation's marker's.
func (s SessionScope) Rank() int {
	switch s {
	case ScopeBrief:
		return 1
	case ScopeThread:
		return 2
	case ScopeAgent:
		return 3
	}
	return 0
}

// Session is what a session token carries, read from the token's own row (never from the request).
type Session struct {
	Scope     SessionScope
	ThreadID  string // the session's thread (a root message id); a brief token's brief thread
	TriggerID string // who triggered the turn (the author of the waking message, or who handed off): thread tokens only

	// Threads are the threads the token may write in and whose inbox items it sees: its own thread, and for a
	// `thread` token the brief threads of the swarms started from it. The scope check fills it in for each request,
	// from the hub's own records. Empty for an `agent` token, which has no thread filter.
	Threads []string
}

// Filtered reports whether the token only reaches Threads (everything but an `agent` token).
func (s *Session) Filtered() bool { return s != nil && s.Scope != ScopeAgent }

// InThreads reports whether the thread is one the token may write in.
func (s *Session) InThreads(threadID string) bool { return slices.Contains(s.Threads, threadID) }

// OnlyThreads returns the threads to restrict a query to: nil (no restriction) for no session or an `agent` token.
func (s *Session) OnlyThreads() []string {
	if !s.Filtered() {
		return nil
	}
	if s.Threads == nil {
		return []string{}
	}
	return s.Threads
}

// ErrTokenScope is returned when a session token reaches beyond its scope. The hint names the thread it may use.
func ErrTokenScope(s *Session, what string) error {
	hint := "This session token is limited to the thread it was started for."
	if s != nil && s.ThreadID != "" {
		hint = fmt.Sprintf("This session token is limited to thread %s (and what that thread started). Ask your owner to do this, or hand it off through your thread.", s.ThreadID)
	}
	return kernel.Forbidden("token_scope", "this session token can't "+what, hint)
}
