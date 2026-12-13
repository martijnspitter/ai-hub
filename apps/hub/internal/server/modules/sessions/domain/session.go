// Package domain holds the thread session rules (ADR-0006): which harness session answers a thread for an agent,
// one per agent and thread at a time, and who holds it, so one process runs a session at a time. Pure: no IO.
package domain

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeSessionStarted  = "thread_session.started"
	TypeSessionHeld     = "thread_session.held"
	TypeSessionReleased = "thread_session.released"
	// TypeSessionStopRequested: the owner asked the process that holds a running session to stop its turn (#191).
	TypeSessionStopRequested = "thread_session.stop_requested"
	// TypeSessionTokenIssued: the hub minted the token a session runs with (ADR-0034). Ids only, never the token.
	TypeSessionTokenIssued = "session.token_issued"
	// TypeSessionActedBeforeSaying: a turn a person's message started did something before its first reply in the thread
	// (#608). The fact and a tool name only.
	TypeSessionActedBeforeSaying = "thread_session.acted_before_saying"
	// TypeSessionUsageReported: what one turn of a session used, as its holder reported it (#297). Numbers only.
	TypeSessionUsageReported = "thread_session.usage_reported"
)

// End reasons: why a session ended on its own, recorded on the release (#286). A session that ends any other way
// (replaced, restarted, stopped, a turn that ended it) has none.
const (
	// ReasonIdleTimeout: the session sat idle until nobody would resume it: the daemon past its FreshFor, or the
	// hub's safety net after HUB_SESSION_IDLE_END.
	ReasonIdleTimeout = "idle_timeout"
	// ReasonTurnFailed: the runner's turn failed (#279), with state idle (a resumed session) or ended. The thread's
	// readers are told the agent couldn't finish.
	ReasonTurnFailed = "turn_failed"
)

// States of a session. ended is final.
const (
	StateStarting = "starting" // just bound; its first turn is about to run
	StateWorking  = "working"  // a turn runs
	StateWaiting  = "waiting"  // a turn waits, e.g. for an answer
	StateIdle     = "idle"     // between turns: resumable
	StateEnded    = "ended"    // replaced by a new session, or restarted
)

// AllStates are all states; HeldStates those a holder may report; ReleasedStates those a release leaves.
var (
	AllStates      = []string{StateStarting, StateWorking, StateWaiting, StateIdle, StateEnded}
	OpenStates     = []string{StateStarting, StateWorking, StateWaiting, StateIdle}
	HeldStates     = []string{StateStarting, StateWorking, StateWaiting, StateIdle}
	ReleasedStates = []string{StateIdle, StateEnded}
)

// Session modes (ADR-0008): talk is read-only, work may change code.
const (
	ModeTalk = "talk"
	ModeWork = "work"
)

// Hold limits: a hold lasts DefaultHold unless the holder asks for another duration within them.
const (
	DefaultHold = 5 * time.Minute
	MinHold     = 30 * time.Second
	MaxHold     = time.Hour
)

// SessionStarted records a new session bound to a thread for an agent, held by Holder until HeldUntil.
type SessionStarted struct {
	SessionID string    `json:"session_id"`
	AgentID   string    `json:"agent_id"`
	ThreadID  string    `json:"thread_id"`
	Harness   string    `json:"harness"`
	ResumeID  string    `json:"resume_id"`
	Mode      string    `json:"mode"`
	Holder    string    `json:"holder"`
	HeldUntil time.Time `json:"held_until"`
	Repo      string    `json:"repo,omitempty"`      // the repo it works in, a normalised remote (#139)
	RunnerID  string    `json:"runner_id,omitempty"` // the runner that started it, whose machine holds the harness session
}

// EventType implements kernel.Event.
func (SessionStarted) EventType() string { return TypeSessionStarted }

// SessionHeld records that a holder took or renewed the hold on a session, and the state it reported.
type SessionHeld struct {
	SessionID string    `json:"session_id"`
	AgentID   string    `json:"agent_id"`
	Holder    string    `json:"holder"`
	HeldUntil time.Time `json:"held_until"`
	State     string    `json:"state"`
	Note      string    `json:"note,omitempty"` // why the holder reports this state, e.g. the commands a turn was denied (#184)
}

// EventType implements kernel.Event.
func (SessionHeld) EventType() string { return TypeSessionHeld }

// SessionReleased records that a session's hold ended, leaving it idle (resumable) or ended.
type SessionReleased struct {
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"`
	State     string `json:"state"`
	Reason    string `json:"reason,omitempty"` // why it ended on its own (ReasonIdleTimeout); optional, so version 1 stays (#286)
}

// EventType implements kernel.Event.
func (SessionReleased) EventType() string { return TypeSessionReleased }

// SessionStopRequested records that the owner asked the holder to stop the session's running turn. The holder sees it
// on the session (stop_requested) and releases it ended; a request nobody holds is an ordinary release.
type SessionStopRequested struct {
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"`
}

// EventType implements kernel.Event.
func (SessionStopRequested) EventType() string { return TypeSessionStopRequested }

// SessionUsageReported is what one turn used (#297): the tokens and, when the harness says, the cost. Numbers and a
// model identifier only (ADR-0012): the struct has no room for a prompt, an output or a file name. A nil number was
// not reported by the harness, which is not zero.
type SessionUsageReported struct {
	SessionID        string   `json:"session_id"`
	AgentID          string   `json:"agent_id"`
	ThreadID         string   `json:"thread_id"`
	Harness          string   `json:"harness"`
	SwarmID          string   `json:"swarm_id,omitempty"`
	Model            string   `json:"model,omitempty"`
	InputTokens      *int64   `json:"input_tokens,omitempty"`
	OutputTokens     *int64   `json:"output_tokens,omitempty"`
	CacheReadTokens  *int64   `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens *int64   `json:"cache_write_tokens,omitempty"`
	CostUSD          *float64 `json:"cost_usd,omitempty"`
}

// EventType implements kernel.Event.
func (SessionUsageReported) EventType() string { return TypeSessionUsageReported }

// SessionActedBeforeSaying is the soft check of #608: a turn a person's message started did something with side effects
// before its first reply in the thread. The tool's name only (ADR-0012): the struct has no room for a command, a file
// name or any text.
type SessionActedBeforeSaying struct {
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"`
	ThreadID  string `json:"thread_id"`
	Tool      string `json:"tool"`
}

// EventType implements kernel.Event.
func (SessionActedBeforeSaying) EventType() string { return TypeSessionActedBeforeSaying }

// SessionTokenIssued is the audit trail of a minted session token (ADR-0034 decision 10): who it acts for, what it is
// bound to and how far it reaches, as the hub derived them. Ids only: never the token, never its hash.
type SessionTokenIssued struct {
	TokenID   string `json:"token_id"`
	AgentID   string `json:"agent_id"`
	RunnerID  string `json:"runner_id"`
	SessionID string `json:"session_id"`
	ThreadID  string `json:"thread_id"`
	Scope     string `json:"scope"`
	Mode      string `json:"mode"`
	TriggerID string `json:"trigger_actor_id,omitempty"` // what events before the list carry
	// TriggerIDs are all the distinct actors that triggered the turn's items; SwarmID is set for a lead wake.
	TriggerIDs []string  `json:"trigger_actor_ids,omitempty"`
	SwarmID    string    `json:"swarm_id,omitempty"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// EventType implements kernel.Event.
func (SessionTokenIssued) EventType() string { return TypeSessionTokenIssued }

// Session is what decisions need to know about a thread session.
type Session struct {
	Exists    bool
	ID        string
	AgentID   string
	ThreadID  string
	Harness   string
	State     string
	Holder    string    // empty when nobody holds it
	HeldUntil time.Time // when Holder's hold expires
	UpdatedAt time.Time // when it was last held, released or reported on
	RunnerID  string    // the runner that started it; empty when none did (#706)
}

// HeldBy reports who holds the session at now: Holder until its hold expires, then nobody.
func (s Session) HeldBy(now time.Time) string {
	if s.Holder == "" || !now.Before(s.HeldUntil) {
		return ""
	}
	return s.Holder
}

// heldByOther reports whether someone other than holder holds the session at now.
func (s Session) heldByOther(holder string, now time.Time) bool {
	by := s.HeldBy(now)
	return by != "" && by != holder
}

var (
	ErrNotFound = kernel.NotFound("thread_session_not_found", "no thread session with this id for your agent",
		"List your agent's sessions with GET /v1/thread-sessions (hub sessions).")
	ErrHeld = kernel.Conflict("thread_session_held", "another process holds this thread's session",
		"One process runs a session at a time (ADR-0006): try again once its hold expires (see held_until), or leave the thread to it.")
	ErrEnded = kernel.Conflict("thread_session_ended", "this session has ended",
		"Start a new session for the thread (POST /v1/thread-sessions); it rereads the thread.")
	ErrAgentsOnly = kernel.Forbidden("thread_sessions_agents_only", "only an agent's runner starts and holds its sessions",
		"Call this with your agent's token (hub agent token): it's what hub daemon runs with.")
	ErrNotHeld = kernel.Conflict("thread_session_not_held", "nobody holds this session",
		"A session's token is minted for a session the runner holds: take the hold (start or hold_thread_session) first.")
	ErrModeNotGranted = kernel.Forbidden("mode_not_granted", "the hub didn't grant this session mode for what triggered the turn",
		"A session runs in the mode its wake or handoff was approved for (ADR-0034 decision 3): ask for the wake in that mode (request_wake), or leave mode out to take the wake's.")
	ErrTriggerUnknown = kernel.Conflict("session_trigger_unknown", "the hub has no approved wake or handoff for this session's thread",
		"A session token's scope comes from what triggered the turn: request the wake for the thread's inbox item (request_wake) and wait for it to be approved.")
	ErrScopeNarrower = kernel.Conflict("session_scope_narrower", "this session's token is narrower than what the turn's items warrant",
		"A session never gets a wider token than it started with: end it and start a new session for the thread, then mint again.")
	ErrTurnRequired = kernel.Invalid("session_turn_required", "name the inbox items (item_ids) or the swarm (swarm_id) this turn is for",
		"A session's token is bound to the items of its turn: pass the ids of the inbox items the turn runs for, or for a lead wake the swarm whose sub-agent ended. A sub-agent's session needs neither.")
	errInvalidHarness = kernel.Invalid("invalid_harness", "the harness must be a short lowercase name",
		"Use e.g. pi or claude-code: lowercase letters, digits and dashes, up to 32 characters.")
	errInvalidResumeID = kernel.Invalid("invalid_resume_id", "the resume id must be 1–200 printable characters",
		"Pass the harness's own session id, e.g. the UUID you start claude --session-id with.")
	errInvalidHolder = kernel.Invalid("invalid_holder", "the holder must be 1–200 printable characters",
		"Name the holding process, e.g. hub-daemon@<host>/<pid>.")
	errInvalidMode = kernel.Invalid("invalid_mode", "unknown session mode", "Use talk or work.")
	errInvalidRepo = kernel.Invalid("invalid_repo", "a session's repo must be a normalised git remote (host/owner/name)",
		"Send e.g. github.com/acme/web-app: never a local path, a URL scheme, user info or a .git suffix (ADR-0013).")
	errInvalidReason = kernel.Invalid("invalid_end_reason", "unknown end reason, or one given for a session that doesn't end",
		"Leave reason out, send turn_failed, or send idle_timeout together with state ended.")
	errInvalidState = kernel.Invalid("invalid_thread_session_state", "this state can't be reported here",
		"Holding reports starting, working, waiting or idle; releasing leaves idle or ended.")
	errInvalidHold = kernel.Invalid("invalid_hold_seconds", fmt.Sprintf("a hold lasts %s to %s", MinHold, MaxHold),
		"Pass hold_seconds between 30 and 3600, and renew the hold while the turn runs.")
)

var (
	errInvalidUsage = kernel.Invalid("invalid_usage", "a usage report is numbers: tokens (whole, not negative), a cost, a model identifier and a swarm id",
		"Send only what the harness reported; the model is e.g. claude-sonnet-4-5 (letters, digits and . _ : / @ + -), never text.")
	modelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,99}$`)
	swarmID   = regexp.MustCompile(`^swm_[a-z0-9]{1,64}$`)
)

// Usage is what a turn used, as reported (#297): every number optional, a missing one is not zero.
type Usage struct {
	SwarmID          string
	Model            string
	InputTokens      *int64
	OutputTokens     *int64
	CacheReadTokens  *int64
	CacheWriteTokens *int64
	CostUSD          *float64
}

// ReportUsage records what a turn of the session used, from its holder (someone else's unexpired hold refuses it).
// The session may have ended by then: a failed first turn ends it, and its usage still happened.
func ReportUsage(s Session, holder string, u Usage, now time.Time) ([]kernel.Event, error) {
	if !s.Exists {
		return nil, ErrNotFound
	}
	if !printable(holder) {
		return nil, errInvalidHolder
	}
	for _, n := range []*int64{u.InputTokens, u.OutputTokens, u.CacheReadTokens, u.CacheWriteTokens} {
		if n != nil && (*n < 0 || *n > maxTokens) {
			return nil, errInvalidUsage
		}
	}
	if c := u.CostUSD; c != nil && (math.IsNaN(*c) || math.IsInf(*c, 0) || *c < 0 || *c > maxCostUSD) {
		return nil, errInvalidUsage
	}
	if (u.Model != "" && !modelName.MatchString(u.Model)) || (u.SwarmID != "" && !swarmID.MatchString(u.SwarmID)) {
		return nil, errInvalidUsage
	}
	if s.heldByOther(holder, now) {
		return nil, ErrHeld
	}
	return []kernel.Event{SessionUsageReported{
		SessionID: s.ID, AgentID: s.AgentID, ThreadID: s.ThreadID, Harness: s.Harness, SwarmID: u.SwarmID, Model: u.Model,
		InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, CacheReadTokens: u.CacheReadTokens, CacheWriteTokens: u.CacheWriteTokens, CostUSD: u.CostUSD,
	}}, nil
}

var errInvalidTool = kernel.Invalid("invalid_tool", "the tool must be a short name like Edit or Bash",
	"Send only the tool's name (a letter, then letters, digits and . _ -, up to 40): never a command, a path or text.")

var toolName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,39}$`)

// ReportActedBeforeSaying records that a turn acted before saying what it would do (#608), from the session's holder
// (someone else's unexpired hold refuses it). The tool's name is all it says.
func ReportActedBeforeSaying(s Session, holder, tool string, now time.Time) ([]kernel.Event, error) {
	if !s.Exists {
		return nil, ErrNotFound
	}
	if !printable(holder) {
		return nil, errInvalidHolder
	}
	if !toolName.MatchString(tool) {
		return nil, errInvalidTool
	}
	if s.heldByOther(holder, now) {
		return nil, ErrHeld
	}
	return []kernel.Event{SessionActedBeforeSaying{SessionID: s.ID, AgentID: s.AgentID, ThreadID: s.ThreadID, Tool: tool}}, nil
}

// Sanity limits on one turn's numbers: a report beyond them is a bug or an attack, not a turn.
const (
	maxTokens  = 1 << 40
	maxCostUSD = 1_000_000
)

var harnessName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// printable reports whether s is 1–200 characters without control characters.
func printable(s string) bool {
	n := 0
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
		n++
	}
	return n >= 1 && n <= 200
}

func checkHold(d time.Duration) (time.Duration, error) {
	if d == 0 {
		return DefaultHold, nil
	}
	if d < MinHold || d > MaxHold {
		return 0, errInvalidHold
	}
	return d, nil
}

// Start is a request to bind a new session to a thread for an agent.
type Start struct {
	SessionID string
	AgentID   string
	ThreadID  string
	Harness   string
	ResumeID  string
	Mode      string
	Holder    string
	Hold      time.Duration // 0: DefaultHold
	Repo      string        // optional: the repo it works in
	RunnerID  string        // the runner that starts it, if any
}

// StartSession binds a new session to the thread, held by in.Holder, and ends the thread's current session
// (current, when it Exists). The current one must not be held by someone else.
func StartSession(current Session, in Start, now time.Time) ([]kernel.Event, error) {
	switch {
	case !harnessName.MatchString(in.Harness):
		return nil, errInvalidHarness
	case !printable(in.ResumeID):
		return nil, errInvalidResumeID
	case !printable(in.Holder):
		return nil, errInvalidHolder
	case in.Mode != ModeTalk && in.Mode != ModeWork:
		return nil, errInvalidMode
	case in.Repo != "" && !kernel.ValidRepo(in.Repo):
		return nil, errInvalidRepo
	}
	hold, err := checkHold(in.Hold)
	if err != nil {
		return nil, err
	}
	var out []kernel.Event
	if current.Exists && current.State != StateEnded {
		if current.heldByOther(in.Holder, now) {
			return nil, ErrHeld
		}
		out = append(out, SessionReleased{SessionID: current.ID, AgentID: current.AgentID, State: StateEnded})
	}
	return append(out, SessionStarted{
		SessionID: in.SessionID, AgentID: in.AgentID, ThreadID: in.ThreadID, Harness: in.Harness, ResumeID: in.ResumeID,
		Mode: in.Mode, Holder: in.Holder, HeldUntil: now.Add(hold), Repo: in.Repo, RunnerID: in.RunnerID,
	}), nil
}

// Hold gives holder the session until hold from now (0: DefaultHold) and reports its state, and a note on why (#184). Someone else's
// unexpired hold, or an ended session, refuses it.
func Hold(s Session, holder, state, note string, hold time.Duration, now time.Time) ([]kernel.Event, error) {
	if !s.Exists {
		return nil, ErrNotFound
	}
	if !printable(holder) {
		return nil, errInvalidHolder
	}
	if !slices.Contains(HeldStates, state) {
		return nil, errInvalidState
	}
	d, err := checkHold(hold)
	if err != nil {
		return nil, err
	}
	switch {
	case s.State == StateEnded:
		return nil, ErrEnded
	case s.heldByOther(holder, now):
		return nil, ErrHeld
	}
	return []kernel.Event{SessionHeld{SessionID: s.ID, AgentID: s.AgentID, Holder: holder, HeldUntil: now.Add(d), State: state, Note: note}}, nil
}

// Release ends holder's hold and leaves the session in state (idle or ended), with the reason it ended on its own
// (empty, ReasonTurnFailed, or ReasonIdleTimeout with state ended). Someone else's unexpired hold refuses it; an ended session stays as it is.
func Release(s Session, holder, state, reason string, now time.Time) ([]kernel.Event, error) {
	if !s.Exists {
		return nil, ErrNotFound
	}
	if !slices.Contains(ReleasedStates, state) {
		return nil, errInvalidState
	}
	if reason != "" && reason != ReasonTurnFailed && (reason != ReasonIdleTimeout || state != StateEnded) {
		return nil, errInvalidReason
	}
	if s.State == StateEnded {
		return nil, nil
	}
	if s.heldByOther(holder, now) {
		return nil, ErrHeld
	}
	return []kernel.Event{SessionReleased{SessionID: s.ID, AgentID: s.AgentID, State: state, Reason: reason}}, nil
}

// EndIfIdle is the hub's safety net for sessions nobody resumes (#286): an idle session not updated for limit ends
// with ReasonIdleTimeout. Never a session that is starting, working or waiting, or one whose hold hasn't expired
// (its holder is still at it). It decides on the session as read under its lock, so a session that became active
// since the sweep looked is left alone. The runner is not asked: it may be off or gone.
func EndIfIdle(s Session, limit time.Duration, now time.Time) []kernel.Event {
	if !s.Exists || s.State != StateIdle || s.HeldBy(now) != "" || now.Sub(s.UpdatedAt) < limit {
		return nil
	}
	return []kernel.Event{SessionReleased{SessionID: s.ID, AgentID: s.AgentID, State: StateEnded, Reason: ReasonIdleTimeout}}
}

// RequestStop is the owner's request to stop a session. A session someone holds is running a turn: the holder is
// asked to stop it (SessionStopRequested), and it ends when the holder releases it. A session nobody holds ends at once.
// An ended session stays as it is.
func RequestStop(s Session, now time.Time) ([]kernel.Event, error) {
	switch {
	case !s.Exists:
		return nil, ErrNotFound
	case s.State == StateEnded:
		return nil, nil
	case s.HeldBy(now) == "":
		return []kernel.Event{SessionReleased{SessionID: s.ID, AgentID: s.AgentID, State: StateEnded}}, nil
	}
	return []kernel.Event{SessionStopRequested{SessionID: s.ID, AgentID: s.AgentID}}, nil
}
