package domain

import (
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// Thread grants (#156, ADR-0008): the owner answers a talk wake ask with "approve for this thread", and follow-ups
// from the same sender in that thread wake the agent without a new ask, for GrantDuration or until the owner revokes
// the grant. A grant covers one sender in one thread, in talk mode; deny rules and the loop guard still win.

// Event types.
const (
	TypeGrantCreated = "wake.grant_created"
	TypeGrantRevoked = "wake.grant_revoked"
)

// ReasonThreadGrant: the owner approved this sender for this thread (a grant), so the wake-up needs no ask.
const ReasonThreadGrant = "thread_grant"

// GrantDuration is how long a thread grant lasts unless the owner revokes it first.
const GrantDuration = 24 * time.Hour

// Grant is a thread grant as the decisions see it.
type Grant struct {
	Exists    bool
	ID        string
	AgentID   string
	OwnerID   string
	ThreadID  string
	SenderID  string
	ExpiresAt time.Time
	Revoked   bool
}

// Active reports whether the grant still lets its sender wake the agent at now.
func (g Grant) Active(now time.Time) bool { return g.Exists && !g.Revoked && now.Before(g.ExpiresAt) }

// GrantFor returns the grant among grants that lets senderID wake agentID in threadID at now, if any.
func GrantFor(grants []Grant, agentID, threadID, senderID string, now time.Time) (Grant, bool) {
	for _, g := range grants {
		if g.Active(now) && g.AgentID == agentID && g.ThreadID == threadID && g.SenderID == senderID {
			return g, true
		}
	}
	return Grant{}, false
}

// GrantCreated records a thread grant: the owner approved a wake ask for the whole thread.
type GrantCreated struct {
	GrantID   string    `json:"grant_id"`
	AgentID   string    `json:"agent_id"`
	OwnerID   string    `json:"owner_id"`
	ThreadID  string    `json:"thread_id"`
	SenderID  string    `json:"sender_id"`
	AskID     string    `json:"ask_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EventType implements kernel.Event.
func (GrantCreated) EventType() string { return TypeGrantCreated }

// GrantRevoked records that the owner revoked a thread grant before it expired.
type GrantRevoked struct {
	GrantID string `json:"grant_id"`
	AgentID string `json:"agent_id"`
	OwnerID string `json:"owner_id"`
}

// EventType implements kernel.Event.
func (GrantRevoked) EventType() string { return TypeGrantRevoked }

// GrantThread is the grant that answered makes when it approves a talk wake ask (wake) for the thread: its trigger's
// author may wake the agent there until now + GrantDuration. ok is false for every other answer.
func GrantThread(answered AskAnswered, wake WakeContext, grantID, ownerID string, now time.Time) (GrantCreated, bool) {
	if answered.Answer != AnswerApproveThread || wake.Mode != ModeTalk {
		return GrantCreated{}, false
	}
	return GrantCreated{
		GrantID: grantID, AgentID: wake.AgentID, OwnerID: ownerID, ThreadID: wake.ThreadID, SenderID: wake.TriggerAuthorID,
		AskID: answered.AskID, ExpiresAt: now.Add(GrantDuration),
	}, true
}

// ErrGrantNotFound is returned for grants that aren't the owner's.
var ErrGrantNotFound = kernel.NotFound("wake_grant_not_found", "no thread grant with this id for your agent",
	"List your agent's grants with: hub agent grants")

// RevokeGrant revokes ownerID's grant g. Revoking a revoked or expired grant changes nothing.
func RevokeGrant(g Grant, ownerID string, now time.Time) ([]kernel.Event, error) {
	if !g.Exists || g.OwnerID != ownerID {
		return nil, ErrGrantNotFound
	}
	if !g.Active(now) {
		return nil, nil
	}
	return []kernel.Event{GrantRevoked{GrantID: g.ID, AgentID: g.AgentID, OwnerID: g.OwnerID}}, nil
}
