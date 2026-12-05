package domain

import (
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The token ledger (#334): every token the hub mints or ends leaves an event, so the audit log can answer who got a
// credential, of what kind, until when, and who ended it. An event never carries the token or its hash (ADR-0012):
// only its id, which is what `hub tokens` and the admin views show too. Tokens stay rows in api_tokens (credentials,
// not read models); these events are the record, not their source. An admin's bulk revocation stays one
// user.tokens_revoked event that names its tokens.

// Event types.
const (
	TypeTokenIssued  = "token.issued"
	TypeTokenRevoked = "token.revoked"
)

// Token kinds in the ledger: what the token is for.
const (
	TokenKindPerson  = "person"  // a person's token: `hub login`, the web session cookie
	TokenKindAgent   = "agent"   // an agent token the owner minted (`hub agent token`)
	TokenKindRunner  = "runner"  // the short-lived token a runner got for its signed assertion
	TokenKindSession = "session" // the token a session runs with (ADR-0034); its session.token_issued event has the turn's details
)

// Why a token ended.
const (
	RevokedByOwner   = "owner"      // its person revoked it (`hub tokens revoke`)
	RevokedSignedOut = "sign_out"   // the token signed out: `hub logout`, or the web session's sign-out
	RevokedTurnEnded = "turn_ended" // the runner ended it when its turn ended
	RevokedReplaced  = "replaced"   // a new mint for the same session ended it
)

// TokenIssued records a minted token. Mode and Scope are set for session tokens only.
type TokenIssued struct {
	TokenID   string    `json:"token_id"`
	Kind      string    `json:"kind"`
	UserID    string    `json:"user_id"` // whose credential: the person, or the agent's owner
	AgentID   string    `json:"agent_id,omitempty"`
	RunnerID  string    `json:"runner_id,omitempty"`
	SessionID string    `json:"session_id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Scope     string    `json:"scope,omitempty"`
	Mode      string    `json:"mode,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EventType implements kernel.Event.
func (TokenIssued) EventType() string { return TypeTokenIssued }

// TokenRevoked records that one token ended before it expired, and why. Who ended it is the event's actor.
type TokenRevoked struct {
	TokenID   string `json:"token_id"`
	Kind      string `json:"kind"`
	UserID    string `json:"user_id"`
	AgentID   string `json:"agent_id,omitempty"`
	RunnerID  string `json:"runner_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	Reason    string `json:"reason"`
}

// EventType implements kernel.Event.
func (TokenRevoked) EventType() string { return TypeTokenRevoked }

var (
	_ kernel.Event = TokenIssued{}
	_ kernel.Event = TokenRevoked{}
)
