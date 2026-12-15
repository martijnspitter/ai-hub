// Package domain holds the swarm rules (#175): a personal agent starts sub-agents, sessions on its owner's machine
// that work parts of a job in parallel, and stops them. Pure: no IO.
package domain

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeSwarmStarted          = "swarm.started"
	TypeSubAgentAdded         = "swarm.sub_agent_added"
	TypeSubAgentStarted       = "swarm.sub_agent_started"
	TypeSubAgentStopRequested = "swarm.sub_agent_stop_requested"
	TypeSubAgentFinished      = "swarm.sub_agent_finished"
	TypeSwarmStopped          = "swarm.stopped"
)

// Limits on what a swarm's agent writes.
const (
	MaxTitle = 120
	MaxBrief = 4000
)

// A swarm's states.
const (
	StateWorking = "working"
	StateStopped = "stopped"
)

// A sub-agent's states: requested (waiting for a runner), running, stopping (a stop was requested of a running
// one), and the final done, failed and stopped.
const (
	SubRequested = "requested"
	SubRunning   = "running"
	SubStopping  = "stopping"
	SubDone      = "done"
	SubFailed    = "failed"
	SubStopped   = "stopped"
)

// SwarmStates are all swarm states.
var SwarmStates = []string{StateWorking, StateStopped}

// SwarmStarted records a swarm a personal agent leads, with its swarm channel.
type SwarmStarted struct {
	SwarmID      string `json:"swarm_id"`
	AgentID      string `json:"agent_id"`
	Title        string `json:"title"`
	ChannelID    string `json:"channel_id"`
	MaxSubAgents int    `json:"max_sub_agents"` // the swarm's own cap; 0 = none: the owner's setting, read live (#770)
	KeyHash      string `json:"key_hash"`       // SHA-256 (hex) of the swarm key; never the key
	// ThreadID is the thread the starting session worked in, when its token carried one (ADR-0034): a `thread` session
	// reads and replies in the brief threads of the swarms started from its thread.
	ThreadID string `json:"thread_id,omitempty"`
}

// EventType implements kernel.Event.
func (SwarmStarted) EventType() string { return TypeSwarmStarted }

// SubAgentAdded records a sub-agent the agent asks for. ThreadID is its brief's thread in the swarm channel.
type SubAgentAdded struct {
	SwarmID  string `json:"swarm_id"`
	AgentID  string `json:"agent_id"`
	Number   int    `json:"number"`
	ThreadID string `json:"thread_id"`
	Brief    string `json:"brief"`
}

// EventType implements kernel.Event.
func (SubAgentAdded) EventType() string { return TypeSubAgentAdded }

// SubAgentStarted records a runner taking a requested sub-agent.
type SubAgentStarted struct {
	SwarmID  string `json:"swarm_id"`
	AgentID  string `json:"agent_id"`
	Number   int    `json:"number"`
	RunnerID string `json:"runner_id,omitempty"`
}

// EventType implements kernel.Event.
func (SubAgentStarted) EventType() string { return TypeSubAgentStarted }

// SubAgentStopRequested records that a running sub-agent must stop: its runner stops it.
type SubAgentStopRequested struct {
	SwarmID string `json:"swarm_id"`
	AgentID string `json:"agent_id"`
	Number  int    `json:"number"`
}

// EventType implements kernel.Event.
func (SubAgentStopRequested) EventType() string { return TypeSubAgentStopRequested }

// SubAgentFinished records how a sub-agent ended, with what the harness reported it cost.
type SubAgentFinished struct {
	SwarmID      string   `json:"swarm_id"`
	AgentID      string   `json:"agent_id"`
	Number       int      `json:"number"`
	State        string   `json:"state"` // done, failed or stopped
	Reason       string   `json:"reason,omitempty"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
	InputTokens  *int64   `json:"input_tokens,omitempty"`
	OutputTokens *int64   `json:"output_tokens,omitempty"`
}

// EventType implements kernel.Event.
func (SubAgentFinished) EventType() string { return TypeSubAgentFinished }

// SwarmStopped records that the swarm's work is done.
type SwarmStopped struct {
	SwarmID string `json:"swarm_id"`
	AgentID string `json:"agent_id"`
}

// EventType implements kernel.Event.
func (SwarmStopped) EventType() string { return TypeSwarmStopped }

// SubAgent is what decisions need to know about a sub-agent.
type SubAgent struct {
	Number int
	State  string
}

// Active reports whether the sub-agent still counts against the swarm's limit.
func (s SubAgent) Active() bool {
	return s.State == SubRequested || s.State == SubRunning || s.State == SubStopping
}

// Swarm is what decisions need to know about a swarm.
type Swarm struct {
	Exists       bool
	ID           string
	AgentID      string
	State        string
	MaxSubAgents int // the swarm's own cap; 0 = none (#770)
	// OwnerMax is the owner's setting as it is now (Settings.EffectiveMaxSubAgents), read when the decision is made: a
	// swarm without a cap of its own follows it, so raising it lets a running swarm add more (#770).
	OwnerMax  int
	KeyHash   string
	SubAgents []SubAgent
}

// Limit is how many sub-agents the swarm may have at work at once: its own cap when it has one, else the owner's
// setting.
func (s Swarm) Limit() int {
	switch {
	case s.MaxSubAgents > 0:
		return s.MaxSubAgents
	case s.OwnerMax > 0:
		return s.OwnerMax
	}
	return DefaultMaxSubAgents
}

func (s Swarm) activeCount() int {
	n := 0
	for _, a := range s.SubAgents {
		if a.Active() {
			n++
		}
	}
	return n
}

func (s Swarm) subAgent(number int) (SubAgent, bool) {
	for _, a := range s.SubAgents {
		if a.Number == number {
			return a, true
		}
	}
	return SubAgent{}, false
}

var (
	ErrNotFound = kernel.NotFound("swarm_not_found", "no swarm with this id for your agent",
		"List your agent's swarms with GET /v1/swarms (hub swarm status).")
	ErrSubAgentNotFound = kernel.NotFound("sub_agent_not_found", "this swarm has no sub-agent with this number",
		"See the swarm's sub-agents with GET /v1/swarms/{id} (hub swarm status).")
	ErrAgentsOnly = kernel.Forbidden("swarms_agents_only", "only a personal agent runs a swarm",
		"Call this with your agent's token (hub agent token): sub-agents are your agent's, and you direct them through it.")
	ErrStopped = kernel.Conflict("swarm_stopped", "this swarm has stopped",
		"Start a new swarm for new work (hub swarm start).")
	ErrLimit = kernel.Conflict("sub_agent_limit", "the swarm has as many sub-agents at work as it may",
		"Wait for one to finish, stop one (hub swarm stop <swarm> --sub-agent <n>), or ask your owner to raise the number in My agent → Swarm settings (a swarm without its own cap follows it at once).")
	ErrTaken = kernel.Conflict("sub_agent_taken", "another process took this sub-agent, or it isn't requested any more",
		"Leave it to the process that has it.")
	ErrNeedsOwnerWork = kernel.Forbidden("swarm_needs_owner_work", "only your agent's work-mode session starts or directs a swarm",
		"hub daemon gives HUB_SWARM_KEY only to your own work-mode turns, never to talk mode, a handoff's work or a sub-agent: ask your agent in its own thread.")
	errTitle = kernel.Invalid("invalid_swarm_title", "a swarm's title is 1–120 characters", "Name the job in a few words.")
	errBrief = kernel.Invalid("invalid_brief", "a sub-agent's brief is 1–4000 characters",
		"Say what this sub-agent works on; point it at the thread or issue for the details.")
	errFinish = kernel.Invalid("invalid_sub_agent_state", "a sub-agent ends as done, failed or stopped", "Pass one of them.")
)

// KeyHash is the SHA-256 (hex) of a swarm key; the hub keeps only this.
func KeyHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// StartSwarm starts a swarm for agentID with the swarm channel channelID. max is the swarm's own cap on sub-agents at
// work at once, for a swarm that should run fewer than the owner's setting allows (0 or less: none, the swarm follows
// the setting, #770). key
// is the swarm key of an owner's work-mode turn: without one nothing starts (ADR-0029: talk mode must not reach the
// owner's rights through sub-agents).
func StartSwarm(id, agentID, title, channelID, key string, max int) ([]kernel.Event, error) {
	if key == "" {
		return nil, ErrNeedsOwnerWork
	}
	title = strings.TrimSpace(title)
	if n := utf8.RuneCountInString(title); n < 1 || n > MaxTitle {
		return nil, errTitle
	}
	if max < 0 {
		max = 0
	}
	return []kernel.Event{SwarmStarted{SwarmID: id, AgentID: agentID, Title: title, ChannelID: channelID, MaxSubAgents: max, KeyHash: KeyHash(key)}}, nil
}

// CheckBrief trims and checks a sub-agent's brief.
func CheckBrief(brief string) (string, error) {
	brief = strings.TrimSpace(brief)
	if n := utf8.RuneCountInString(brief); n < 1 || n > MaxBrief {
		return "", errBrief
	}
	return brief, nil
}

// CanAdd reports whether the swarm may take one more sub-agent, so the brief is only posted when it may.
func CanAdd(s Swarm) error {
	switch {
	case !s.Exists:
		return ErrNotFound
	case s.State == StateStopped:
		return ErrStopped
	case s.activeCount() >= s.Limit():
		return ErrLimit
	}
	return nil
}

// CheckKey reports whether key is the one the swarm was started with: only its lead session adds sub-agents.
func CheckKey(s Swarm, key string) error {
	if !s.Exists {
		return ErrNotFound
	}
	if key == "" || subtle.ConstantTimeCompare([]byte(KeyHash(key)), []byte(s.KeyHash)) != 1 {
		return ErrNeedsOwnerWork
	}
	return nil
}

// AddSubAgent adds the next sub-agent, whose brief is the first message of threadID. key must be the swarm's own.
func AddSubAgent(s Swarm, key, threadID, brief string) ([]kernel.Event, error) {
	if err := CheckKey(s, key); err != nil {
		return nil, err
	}
	if err := CanAdd(s); err != nil {
		return nil, err
	}
	brief, err := CheckBrief(brief)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{SubAgentAdded{SwarmID: s.ID, AgentID: s.AgentID, Number: len(s.SubAgents) + 1, ThreadID: threadID, Brief: brief}}, nil
}

// StartSubAgent lets a runner take a requested sub-agent.
func StartSubAgent(s Swarm, number int, runnerID string) ([]kernel.Event, error) {
	a, ok := s.subAgent(number)
	switch {
	case !s.Exists:
		return nil, ErrNotFound
	case !ok:
		return nil, ErrSubAgentNotFound
	case s.State == StateStopped || a.State != SubRequested:
		return nil, ErrTaken
	}
	return []kernel.Event{SubAgentStarted{SwarmID: s.ID, AgentID: s.AgentID, Number: number, RunnerID: runnerID}}, nil
}

// StopSubAgent stops a sub-agent: one nobody took ends at once, a running one is asked to stop; a no-op for those
// that ended or are stopping.
func StopSubAgent(s Swarm, number int) ([]kernel.Event, error) {
	a, ok := s.subAgent(number)
	switch {
	case !s.Exists:
		return nil, ErrNotFound
	case !ok:
		return nil, ErrSubAgentNotFound
	}
	return stopEvents(s, a), nil
}

func stopEvents(s Swarm, a SubAgent) []kernel.Event {
	switch a.State {
	case SubRequested:
		return []kernel.Event{SubAgentFinished{SwarmID: s.ID, AgentID: s.AgentID, Number: a.Number, State: SubStopped}}
	case SubRunning:
		return []kernel.Event{SubAgentStopRequested{SwarmID: s.ID, AgentID: s.AgentID, Number: a.Number}}
	}
	return nil
}

// StopSwarm stops every sub-agent and the swarm; a no-op once stopped.
func StopSwarm(s Swarm) ([]kernel.Event, error) {
	if !s.Exists {
		return nil, ErrNotFound
	}
	if s.State == StateStopped {
		return nil, nil
	}
	var events []kernel.Event
	for _, a := range s.SubAgents {
		events = append(events, stopEvents(s, a)...)
	}
	return append(events, SwarmStopped{SwarmID: s.ID, AgentID: s.AgentID}), nil
}

// FinishSubAgent records how a running or stopping sub-agent ended; a no-op for one that ended already or never started.
func FinishSubAgent(s Swarm, number int, state, reason string, cost *float64, in, out *int64) ([]kernel.Event, error) {
	a, ok := s.subAgent(number)
	switch {
	case !s.Exists:
		return nil, ErrNotFound
	case !ok:
		return nil, ErrSubAgentNotFound
	case state != SubDone && state != SubFailed && state != SubStopped:
		return nil, errFinish
	case a.State != SubRunning && a.State != SubStopping:
		return nil, nil // not started yet, or ended already
	}
	return []kernel.Event{SubAgentFinished{SwarmID: s.ID, AgentID: s.AgentID, Number: number, State: state, Reason: reason, CostUSD: cost, InputTokens: in, OutputTokens: out}}, nil
}
