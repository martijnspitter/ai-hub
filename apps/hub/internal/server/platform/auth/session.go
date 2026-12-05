package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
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
	Scope      SessionScope
	ThreadID   string   // the session's thread (a root message id); a brief token's brief thread
	TriggerIDs []string // who triggered the turn's items (the author of each waking message, or who handed off): thread tokens only
	SessionID  string   // the thread session the token is bound to; empty for a sub-agent's token and for test fixtures
	Mode       string   // the session's mode, copied at mint (talk or work)
	Harness    string   // the session's harness and repo, copied at mint: `via` comes from the token, never from headers
	Repo       string
	Label      string

	// Threads are the threads the token may write in and whose inbox items it sees: its own thread, and for a
	// `thread` token the brief threads of the swarms started from it. The scope check fills it in for each request,
	// from the hub's own records. Empty for an `agent` token, which has no thread filter.
	Threads []string

	// ReadGrants are the threads the owner let the session read with a live scope grant (`read_thread`), filled in by
	// the scope check for the requests that read or search. Reading and search both use them, so they widen both or neither.
	ReadGrants []string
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

// ErrTokenScopeAsk is ErrTokenScope for what a session can ask its owner for: the hint names the exact command
// (ADR-0034, Scope asks). command is built from ids and names the hub resolved, never from the request's own words.
func ErrTokenScopeAsk(s *Session, what, command string) error {
	err := ErrTokenScope(s, what)
	var ke *kernel.Error
	if errors.As(err, &ke) {
		ke.Hint += " Or ask your owner for exactly this, for this turn or 24 hours: " + command
	}
	return err
}

// SessionRef names what a session token is bound to, and so what keeps it alive: a held thread session (and for a
// sub-agent's, a sub-agent that still runs).
type SessionRef struct {
	AgentID   string
	SessionID string
}

// SessionLiveness says whether what a session token is bound to still exists: a thread session someone holds (and, for
// a sub-agent's, a sub-agent that runs). The sessions and swarms modules implement it (ADR-0034 decision 8); the identity module asks it
// on every request with such a token, so release, stop, an expired hold and the end of a sub-agent end the token.
type SessionLiveness func(ctx context.Context, ref SessionRef) (bool, error)

// SessionTokenSpec is what the hub decided about a session token it mints; the identity module stores it, hashed.
type SessionTokenSpec struct {
	UserID     string // the agent's owner
	AgentID    string
	RunnerID   string // the runner that minted it: revoking the runner ends the token
	Ref        SessionRef
	Scope      SessionScope
	Mode       string
	Harness    string // the session's harness and repo, from the hub's record of it: `via` of everything the token writes
	Repo       string
	Label      string // what the runner named the session when it minted the token
	ThreadID   string
	TriggerIDs []string // thread tokens: every distinct actor that triggered the turn's items
	SwarmID    string   // a lead wake's token: the swarm whose sub-agent ended
	Name       string
	TTL        time.Duration
}

// IssuedSessionToken is a freshly minted token: the secret is shown once and never stored.
type IssuedSessionToken struct {
	Token     string
	ID        string
	ExpiresAt time.Time
	// Audit is the token ledger's events (token.issued, and token.revoked for each token this mint replaced): the
	// caller appends them in the same command (#334).
	Audit []eventstore.NewEvent
}

// PreviousSessionToken is the latest token minted for a session (alive or not): a re-mint never widens it.
type PreviousSessionToken struct {
	Scope      SessionScope
	ThreadID   string
	TriggerIDs []string
}

// SessionTokens is what the sessions module needs of the identity module's token store (ADR-0015: modules depend on
// interfaces, not on each other's tables).
type SessionTokens interface {
	// IssueSessionToken ends the tokens the session already has and stores a new one, in the command's transaction.
	IssueSessionToken(ctx context.Context, tx pgx.Tx, spec SessionTokenSpec) (IssuedSessionToken, error)
	// LatestSessionToken is the latest token minted for the session, or nil.
	LatestSessionToken(ctx context.Context, ref SessionRef) (*PreviousSessionToken, error)
	// LastLeadWakeMint is when a lead wake's token was last minted for the swarm; nil when never.
	LastLeadWakeMint(ctx context.Context, swarmID string) (*time.Time, error)
	// RevokeRunnersSessionToken ends a session token of a session of the runner; false when there is none such.
	RevokeRunnersSessionToken(ctx context.Context, a Actor, tokenID string) (bool, error)
}

// SessionTrigger is what triggered the agent's latest approved turn in a thread, from the hub's wake and handoff
// records (ADR-0034 decision 1).
type SessionTrigger struct {
	Found     bool
	ItemID    string   // the inbox item the wake was for
	ActorID   string   // who triggered it: the author of the waking message, or who handed off
	ActorIDs  []string // for a turn's items: every distinct ActorID among them
	Modes     []string // the modes the wake was approved for: "talk", "work"; for a turn's items, those every item has
	HandoffID string   // set when the turn is a handoff's work
}

// SessionTriggers reads what triggered a thread's turns. The asks module implements it.
type SessionTriggers interface {
	// SessionTrigger is the trigger of the thread's latest approved turn: it decides the mode a session may start in.
	SessionTrigger(ctx context.Context, agentID, threadID string) (SessionTrigger, error)
	// TurnTrigger is what triggered the turn that runs for these inbox items: Found only when every item is the
	// agent's, in the thread, and has an approved wake or handoff (ADR-0034 decision 1).
	TurnTrigger(ctx context.Context, agentID, threadID string, itemIDs []string) (SessionTrigger, error)
}
