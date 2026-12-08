// Package events is the read-only vocabulary of asks's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. asks/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeAskAnswered      = domain.TypeAskAnswered      // ask.answered
	TypeAskCancelled     = domain.TypeAskCancelled     // ask.cancelled
	TypeAskCreated       = domain.TypeAskCreated       // ask.created
	TypeAskExpired       = domain.TypeAskExpired       // ask.expired
	TypeGrantCreated     = domain.TypeGrantCreated     // wake.grant_created
	TypeGrantRevoked     = domain.TypeGrantRevoked     // wake.grant_revoked
	TypeHandoffAccepted  = domain.TypeHandoffAccepted  // handoff.accepted
	TypeHandoffDeclined  = domain.TypeHandoffDeclined  // handoff.declined
	TypeHandoffFinished  = domain.TypeHandoffFinished  // handoff.finished
	TypeHandoffRequested = domain.TypeHandoffRequested // handoff.requested
	TypeHandoffWorking   = domain.TypeHandoffWorking   // handoff.working
	TypePolicyChanged    = domain.TypePolicyChanged    // agent.policy_changed
	TypeScopeDenied      = domain.TypeScopeDenied      // scope.denied
	TypeScopeExpired     = domain.TypeScopeExpired     // scope.expired
	TypeScopeGranted     = domain.TypeScopeGranted     // scope.granted
	TypeScopeRequested   = domain.TypeScopeRequested   // scope.requested
	TypeWakeAsked        = domain.TypeWakeAsked        // wake.asked
	TypeWakeRequested    = domain.TypeWakeRequested    // wake.requested
)

// Reasons of ask.cancelled.
const (
	CancelQuestionDeleted = domain.CancelQuestionDeleted // the question message was deleted
	CancelThreadClosed    = domain.CancelThreadClosed    // its thread was closed anyway
)

// Payloads.
type (
	// AskAnswered is ask.answered: records the answer of one of the people asked.
	AskAnswered = domain.AskAnswered
	// AskCancelled is ask.cancelled: records that an open ask was closed because its question (the message MessageID) was deleted.
	AskCancelled = domain.AskCancelled
	// AskCreated is ask.created: records a new ask.
	AskCreated = domain.AskCreated
	// AskExpired is ask.expired: records that an ask's deadline passed without an answer.
	AskExpired = domain.AskExpired
	// GrantCreated is wake.grant_created: records a thread grant.
	GrantCreated = domain.GrantCreated
	// GrantRevoked is wake.grant_revoked: records that the owner revoked a thread grant before it expired.
	GrantRevoked = domain.GrantRevoked
	// HandoffAccepted is handoff.accepted: records that the owner accepted.
	HandoffAccepted = domain.HandoffAcceptedEvent
	// HandoffDeclined is handoff.declined: records that the owner declined.
	HandoffDeclined = domain.HandoffDeclinedEvent
	// HandoffFinished is handoff.finished: records the outcome the agent reported.
	HandoffFinished = domain.HandoffFinishedEvent
	// HandoffRequested is handoff.requested: records that someone asked an agent to take on work; AskID is the owner's approval card.
	HandoffRequested = domain.HandoffRequestedEvent
	// HandoffWorking is handoff.working: records that the agent's work session for the handoff was woken.
	HandoffWorking = domain.HandoffWorkingEvent
	// PolicyChanged is agent.policy_changed: records an agent's whole policy after its owner changed it.
	PolicyChanged = domain.PolicyChanged
	// ScopeDenied is scope.denied: records that the owner denied the request.
	ScopeDenied = domain.ScopeDeniedEvent
	// ScopeExpired is scope.expired: records the end of a request.
	ScopeExpired = domain.ScopeExpiredEvent
	// ScopeGranted is scope.granted: records that the owner granted a scope.
	ScopeGranted = domain.ScopeGrantedEvent
	// ScopeRequested is scope.requested: records that a session asked its owner for a scope.
	ScopeRequested = domain.ScopeRequested
	// WakeAsked is wake.asked: records that the wake ask of a decision that waited for a runner (#167) is now there.
	WakeAsked = domain.WakeAsked
	// WakeRequested is wake.requested: records a wake request and the policy's decision about it.
	WakeRequested = domain.WakeRequested
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	AskAnswered{},
	AskCancelled{},
	AskCreated{},
	AskExpired{},
	GrantCreated{},
	GrantRevoked{},
	HandoffAccepted{},
	HandoffDeclined{},
	HandoffFinished{},
	HandoffRequested{},
	HandoffWorking{},
	PolicyChanged{},
	ScopeDenied{},
	ScopeExpired{},
	ScopeGranted{},
	ScopeRequested{},
	WakeAsked{},
	WakeRequested{},
}
