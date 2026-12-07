// Package domain holds what the hub tells the readers of a thread about the agents answering in it (#279). Pure: no IO.
package domain

import (
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ErrThreadNotFound is what a reader gets for a thread that doesn't exist or that they can't see. It carries the same
// code as messaging's, so the problem document is the same (activity doesn't import messaging, ADR-0015).
var ErrThreadNotFound = kernel.NotFound("thread_not_found", "no thread or message with this id",
	"List a channel's threads with GET /v1/channels/{channel}/threads (hub read <channel>).")

// TypeChanged is the event type: an agent's activity in a thread changed.
const TypeChanged = "thread.agent_activity_changed"

// What an agent is doing in a thread.
const (
	StateQueued        = "queued"         // its wake is approved and no runner picked the message up yet
	StateNeedsApproval = "needs_approval" // its owner is asked to let it wake up
	StateStarting      = "starting"       // a session is bound; its turn is about to run
	StateWorking       = "working"        // a turn runs
	StateWaiting       = "waiting"        // a turn waits, e.g. for an answer
	StateFailed        = "failed"         // the turn failed
	StateIdle          = "idle"           // nothing is going on (shown as nothing)
)

// ReasonTurnFailed is the release reason with which a runner says a turn failed (see sessions/domain).
const ReasonTurnFailed = "turn_failed"

// Changed tells the readers of a thread that an agent's activity in it changed, with what it is now. It is a
// notification of the read model (the projector's state is the truth); the scope is the thread's own, so only
// people who can read the thread hear it, and nothing about the agent's other threads.
type Changed struct {
	ThreadID      string    `json:"thread_id"`
	AgentID       string    `json:"agent_id"`
	AgentHandle   string    `json:"agent_handle"`
	AgentName     string    `json:"agent_name"`
	OwnerName     string    `json:"owner_name,omitempty"`
	State         string    `json:"state"`
	RunnerOffline bool      `json:"runner_offline,omitempty"`
	AskID         string    `json:"ask_id,omitempty"` // the wake ask, while needs_approval
	Since         time.Time `json:"since"`
	// QueuedCount and QueuedMessageIDs: messages that arrived while the agent's turn runs and wait for its next one
	// (#367); omitted when none. Optional, so version 1 stays (ADR-0015).
	QueuedCount      int      `json:"queued_count,omitempty"`
	QueuedMessageIDs []string `json:"queued_message_ids,omitempty"`
}

// EventType implements kernel.Event.
func (Changed) EventType() string { return TypeChanged }

var _ kernel.Event = Changed{}

// OfSession is the activity a session's reported state means; idle for states that mean nothing is going on.
func OfSession(state string) string {
	switch state {
	case "starting":
		return StateStarting
	case "working":
		return StateWorking
	case "waiting":
		return StateWaiting
	}
	return StateIdle
}

// ApprovesWake reports whether the answer to a wake ask lets the agent wake up.
func ApprovesWake(answer string) bool {
	switch answer {
	case "approve", "approve_talk", "approve_thread":
		return true
	}
	return false
}

// ClearedByReply are the states a reply of the agent in the thread ends: it was waiting to answer, and now it has.
// A turn that still runs (working, waiting) goes on until its session says it is done.
func ClearedByReply(state string) bool {
	return state == StateQueued || state == StateNeedsApproval || state == StateStarting || state == StateFailed
}

// HoldsAWake reports whether a wake that arrives in this state waits behind a running turn instead of starting
// one: the agent's session in the thread is held for a turn (#367).
func HoldsAWake(state string) bool { return state == StateWorking || state == StateWaiting }
