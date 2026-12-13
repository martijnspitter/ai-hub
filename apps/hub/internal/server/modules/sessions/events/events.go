// Package events is the read-only vocabulary of sessions's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. sessions/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeSessionHeld              = domain.TypeSessionHeld              // thread_session.held
	TypeSessionReleased          = domain.TypeSessionReleased          // thread_session.released
	TypeSessionStarted           = domain.TypeSessionStarted           // thread_session.started
	TypeSessionStopRequested     = domain.TypeSessionStopRequested     // thread_session.stop_requested
	TypeSessionTokenIssued       = domain.TypeSessionTokenIssued       // session.token_issued
	TypeSessionActedBeforeSaying = domain.TypeSessionActedBeforeSaying // thread_session.acted_before_saying
	TypeSessionUsageReported     = domain.TypeSessionUsageReported     // thread_session.usage_reported
	TypeRunnerViewRequested      = domain.TypeRunnerViewRequested      // runner.view_requested
	TypeRunnerViewAnswered       = domain.TypeRunnerViewAnswered       // runner.view_answered
)

// Payloads.
type (
	// RunnerViewAnswered is runner.view_answered: records what the runner did with a request to open a live view of a session (#706).
	RunnerViewAnswered = domain.RunnerViewAnswered
	// RunnerViewRequested is runner.view_requested: records that the owner asked the runner that ran a session to open a live view of it (#706).
	RunnerViewRequested = domain.RunnerViewRequested
	// SessionActedBeforeSaying is thread_session.acted_before_saying: records that a person-triggered turn acted before saying what it would do (#608).
	SessionActedBeforeSaying = domain.SessionActedBeforeSaying
	// SessionHeld is thread_session.held: records that a holder took or renewed the hold on a session, and the state it reported.
	SessionHeld = domain.SessionHeld
	// SessionReleased is thread_session.released: records that a session's hold ended, leaving it idle (resumable) or ended.
	SessionReleased = domain.SessionReleased
	// SessionStarted is thread_session.started: records a new session bound to a thread for an agent, held by Holder until HeldUntil.
	SessionStarted = domain.SessionStarted
	// SessionStopRequested is thread_session.stop_requested: records that the owner asked the holder to stop the session's running turn.
	SessionStopRequested = domain.SessionStopRequested
	// SessionTokenIssued is session.token_issued: is the audit trail of a minted session token (ADR-0034 decision 10).
	SessionTokenIssued = domain.SessionTokenIssued
	// SessionUsageReported is thread_session.usage_reported: is what one turn used (#297).
	SessionUsageReported = domain.SessionUsageReported
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	RunnerViewAnswered{},
	RunnerViewRequested{},
	SessionActedBeforeSaying{},
	SessionHeld{},
	SessionReleased{},
	SessionStarted{},
	SessionStopRequested{},
	SessionTokenIssued{},
	SessionUsageReported{},
}
