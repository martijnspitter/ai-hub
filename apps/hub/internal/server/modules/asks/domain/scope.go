package domain

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Scope asks (ADR-0034, slice 5): a session token that is too narrow for what its session needs asks the agent's owner
// for one named widening, with a reason, for this turn or for the thread for 24 hours. The owner's approval card is an
// ask (a choice); the grant it becomes is checked by the hub on every request that misses the token's scope.

// Scope event types: the audit trail, ids only (never the reason, which lives in the ask's question).
const (
	TypeScopeRequested = "scope.requested"
	TypeScopeGranted   = "scope.granted"
	TypeScopeDenied    = "scope.denied"
	TypeScopeExpired   = "scope.expired"
)

// What a session may ask for (ADR-0034 Amendment 1: `read_channel` is gone, channels are readable already).
const (
	ScopeReadThread    = "read_thread"     // read one thread outside what the agent and the trigger can both see
	ScopePostInChannel = "post_in_channel" // post (start threads, reply) in one channel
)

// ScopeKinds are the scopes a session can ask for.
var ScopeKinds = []string{ScopeReadThread, ScopePostInChannel}

// How long a grant lasts.
const (
	ScopeTurn      = "turn"       // until the session's hold ends (the turn); the default
	ScopeThread24h = "thread_24h" // any later session of the agent on this thread, until 24 h after the grant
)

// ScopeDurations are the durations a scope ask can name.
var ScopeDurations = []string{ScopeTurn, ScopeThread24h}

// ScopeGrantMax is the longest a grant lasts, whatever it was granted for.
const ScopeGrantMax = 24 * time.Hour

// States of a scope request. denied and expired are final; a granted one ends when its grant does.
const (
	ScopeOpen    = "open"
	ScopeGranted = "granted"
	ScopeDenied  = "denied"
	ScopeExpired = "expired"
)

// The options of a scope request's approval card (a choice ask) and what each means.
const (
	ScopeOptionTurn = "this turn"
	ScopeOptionDay  = "24 hours"
	ScopeOptionDeny = "deny"
)

// ScopeOptions are the card's options, in order.
var ScopeOptions = []string{ScopeOptionTurn, ScopeOptionDay, ScopeOptionDeny}

// MaxScopeReason is the longest reason a session gives.
const MaxScopeReason = 500

// Errors.
var (
	// ErrScopeNotAskable is returned for what no session can ever ask for: token or runner administration, answering
	// asks, acting as the owner (ADR-0027), and anything this list doesn't name.
	ErrScopeNotAskable = kernel.Forbidden("scope_not_askable", "this can't be asked for: sessions only ask to read a thread or post in a channel",
		"Ask for read_thread <thread> or post_in_channel <channel>. Token and runner administration and answering asks are never on offer; hand it to your owner in your thread.")
	// ErrScopeNotNeeded is returned for read_channel: every channel is readable already (Amendment 1).
	ErrScopeNotNeeded = kernel.Invalid("scope_not_needed", "channels are readable by every session already: nothing to ask for",
		"Read the channel (hub read <channel>). To post there ask for post_in_channel; for a thread outside what you can read, read_thread.")
	// ErrScopeSessionOnly is returned when a token that isn't a session token asks: it has no scope to widen.
	ErrScopeSessionOnly = kernel.Forbidden("session_token_only", "only a session token asks for a wider scope",
		"A plain agent token isn't scoped. Scope asks are for the tokens a runner mints per session.")
	// ErrScopeNoOwner is returned when the agent has no owner to ask.
	ErrScopeNoOwner = kernel.Conflict("scope_no_owner", "this agent has no owner to ask", "Ask whoever runs the agent to give it an owner.")
	// ErrScopeNotFound is returned for unknown scope requests and those of other agents.
	ErrScopeNotFound = kernel.NotFound("scope_request_not_found", "no scope request with this id",
		"List yours with GET /v1/scope-requests (hub scope status).")
	// ErrScopeTurnOver is returned when the turn a request was made in is over: it can't be answered any more.
	ErrScopeTurnOver = kernel.Conflict("scope_request_expired", "the turn this request was made in is over",
		"Nothing to answer; the session ends with its turn. A new session asks again if it needs it (hub scope ask).")
	// ErrScopeInvalidDuration is returned for a duration this doesn't know.
	ErrScopeInvalidDuration = kernel.Invalid("invalid_scope_duration", "duration must be turn or thread_24h",
		"turn (the default) lasts until the session's turn ends; thread_24h covers this thread for 24 hours. There is no \"always\": a standing grant is `hub agent policy`.")
	// ErrScopeReasonRequired is returned for a missing or too long reason.
	ErrScopeReasonRequired = kernel.Invalid("scope_reason_required", "say why in 1–500 characters",
		"Give a reason your owner can judge, e.g. --reason \"Carol asked what #ops decided\".")
)

// ScopeRequested records that a session asked its owner for a scope. AskID is the owner's approval card.
type ScopeRequested struct {
	RequestID       string    `json:"request_id"`
	AgentID         string    `json:"agent_id"`
	OwnerID         string    `json:"owner_id"`
	SessionID       string    `json:"session_id"`
	RunnerID        string    `json:"runner_id,omitempty"`
	ThreadID        string    `json:"thread_id"`
	HoldSeq         int64     `json:"hold_seq"`
	Kind            string    `json:"kind"`
	Target          string    `json:"target"`
	Duration        string    `json:"duration"`
	TriggerActorIDs []string  `json:"trigger_actor_ids,omitempty"`
	AskID           string    `json:"ask_id"`
	ExpiresAt       time.Time `json:"expires_at"`
}

// EventType implements kernel.Event.
func (ScopeRequested) EventType() string { return TypeScopeRequested }

// ScopeGrantedEvent records that the owner granted a scope: for this turn or for the thread, until ExpiresAt.
type ScopeGrantedEvent struct {
	RequestID string    `json:"request_id"`
	GrantID   string    `json:"grant_id"`
	AgentID   string    `json:"agent_id"`
	OwnerID   string    `json:"owner_id"`
	SessionID string    `json:"session_id"`
	RunnerID  string    `json:"runner_id,omitempty"`
	ThreadID  string    `json:"thread_id"`
	HoldSeq   int64     `json:"hold_seq"`
	Kind      string    `json:"kind"`
	Target    string    `json:"target"`
	Duration  string    `json:"duration"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EventType implements kernel.Event.
func (ScopeGrantedEvent) EventType() string { return TypeScopeGranted }

// ScopeDeniedEvent records that the owner denied the request.
type ScopeDeniedEvent struct {
	RequestID string `json:"request_id"`
	DeniedBy  string `json:"denied_by"`
}

// EventType implements kernel.Event.
func (ScopeDeniedEvent) EventType() string { return TypeScopeDenied }

// ScopeExpiredEvent records the end of a request: unanswered when its turn ended, or a grant that ran out (its turn
// ended, or 24 h passed).
type ScopeExpiredEvent struct {
	RequestID string `json:"request_id"`
	GrantID   string `json:"grant_id,omitempty"`
}

// EventType implements kernel.Event.
func (ScopeExpiredEvent) EventType() string { return TypeScopeExpired }

// ScopeKind checks the kind a session asks for. Everything that isn't one of the two askable kinds is refused:
// administration of tokens and runners, answering asks and acting as the owner are never on offer.
func ScopeKind(kind string) error {
	switch {
	case slices.Contains(ScopeKinds, kind):
		return nil
	case kind == "read_channel":
		return ErrScopeNotNeeded
	}
	return ErrScopeNotAskable
}

// ScopeDuration returns the duration asked for: turn when none.
func ScopeDuration(d string) (string, error) {
	switch d {
	case "":
		return ScopeTurn, nil
	case ScopeTurn, ScopeThread24h:
		return d, nil
	}
	return "", ErrScopeInvalidDuration
}

// ScopeReason checks the reason: 1–500 characters, trimmed. It is untrusted text, shown as such.
func ScopeReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > MaxScopeReason {
		return "", ErrScopeReasonRequired
	}
	return reason, nil
}

// OneLine makes untrusted text safe for a line of a card or a terminal: control and bidi control characters go,
// whitespace runs become one space, and it is cut to max characters.
func OneLine(s string, max int) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			space = b.Len() > 0
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || unicode.Is(unicode.Cf, r):
		default:
			if space {
				b.WriteByte(' ')
				space = false
			}
			b.WriteRune(r)
		}
	}
	out := b.String()
	if utf8.RuneCountInString(out) > max {
		out = string([]rune(out)[:max-1]) + "…"
	}
	return out
}

// ScopeRequest is what decisions need to know about a request.
type ScopeRequest struct {
	Exists    bool
	ID        string
	AgentID   string
	OwnerID   string
	SessionID string
	RunnerID  string
	ThreadID  string
	HoldSeq   int64
	Kind      string
	Target    string
	State     string
}

// ScopeChoice maps the card's answer to a duration, or "" for a denial.
func ScopeChoice(answer string) (duration string, granted bool) {
	switch answer {
	case ScopeOptionTurn:
		return ScopeTurn, true
	case ScopeOptionDay:
		return ScopeThread24h, true
	}
	return "", false
}

// DecideScope turns the owner's answer to the request's card into the request's event. turnOver is whether the hold the
// request was made in has ended: then nothing is granted (the request expires with its turn).
func DecideScope(r ScopeRequest, ownerID, answer, grantID string, turnOver bool, now time.Time) (kernel.Event, error) {
	switch {
	case !r.Exists:
		return nil, ErrScopeNotFound
	case r.OwnerID != ownerID:
		return nil, ErrNotAsked
	case r.State != ScopeOpen:
		return nil, errAnswered
	case turnOver:
		return nil, ErrScopeTurnOver
	}
	duration, granted := ScopeChoice(answer)
	if !granted {
		return ScopeDeniedEvent{RequestID: r.ID, DeniedBy: ownerID}, nil
	}
	return ScopeGrantedEvent{
		RequestID: r.ID, GrantID: grantID, AgentID: r.AgentID, OwnerID: ownerID, SessionID: r.SessionID, RunnerID: r.RunnerID,
		ThreadID: r.ThreadID, HoldSeq: r.HoldSeq, Kind: r.Kind, Target: r.Target, Duration: duration,
		// Never past 24 h, a turn grant included: it is also bound to its hold, which ends sooner.
		ExpiresAt: now.Add(ScopeGrantMax),
	}, nil
}

// ScopeStateNow is what a request comes to now: a granted one whose grant ended, an open one whose turn ended, or one
// whose card expired is expired. turnOver says its hold ended; grantEnded that its grant is revoked or ran out.
func ScopeStateNow(state string, turnOver, askExpired, grantEnded bool) string {
	switch state {
	case ScopeOpen:
		if turnOver || askExpired {
			return ScopeExpired
		}
	case ScopeGranted:
		if grantEnded {
			return ScopeExpired
		}
	}
	return state
}
