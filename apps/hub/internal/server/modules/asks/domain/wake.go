package domain

import (
	"slices"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypePolicyChanged = "agent.policy_changed"
	TypeWakeRequested = "wake.requested"
	TypeWakeAsked     = "wake.asked"
)

// Session modes (ADR-0008): talk is read-only, work may change code.
const (
	ModeTalk = "talk"
	ModeWork = "work"
)

// Wake rules and decisions: what may happen when something in an agent's inbox would wake it.
const (
	WakeAuto     = "auto"      // wake without asking
	WakeAskOwner = "ask_owner" // ask the owner first (a wake ask)
	WakeDeny     = "deny"      // don't wake
)

// Why a wake request got its decision.
const (
	ReasonOwnTrigger       = "own_trigger"        // the owner or the agent itself wrote it (#68)
	ReasonPolicy           = "policy"             // the policy's rule for the mode
	ReasonSenderNotAllowed = "sender_not_allowed" // the policy doesn't take wake-ups from this sender
	ReasonNoOwner          = "no_owner"           // ask_owner, but the agent has no owner to ask
	ReasonNoRunner         = "no_runner"          // ask_owner, but the agent has no runner to wake it (#167): no ask yet
	// The hub's CI entry in a thread where the agent never had an approved turn (#730): there is no trigger to follow
	// (ADR-0034), so it wakes nobody and nobody is asked; the item stays in the agent's inbox.
	ReasonNoThreadTurn = "no_thread_turn"
	// The loop guard (#95): the agent's answer would be past its hop limit or its thread budget.
	ReasonAgentLoopLimit      = "agent_loop_limit"
	ReasonAgentBudgetExceeded = "agent_budget_exceeded"
)

// Loop guard limits (#95) until the owner changes them.
const (
	DefaultMaxAgentHops      = 4
	DefaultAgentThreadBudget = 20
)

// WakeRecent is how long a decision that waited for a runner (ReasonNoRunner) may still become a wake ask (#167):
// older messages are no longer worth waking the agent, or bothering its owner, for.
const WakeRecent = 24 * time.Hour

// Policy is an agent's behaviour policy (ADR-0008).
type Policy struct {
	AnyoneMayWake  bool     // senders: anyone in the org (default), or only AllowedSenders
	AllowedSenders []string // actor ids
	WakeTalk       string   // WakeAuto, WakeAskOwner or WakeDeny
	WakeWork       string
	AwayCover      bool // answer in talk mode while the owner is away; off until the owner turns it on
	// The loop guard's limits (#95): the highest hop the agent may post at, and how many agent messages a thread
	// may get within an hour without a person's message.
	MaxAgentHops      int
	AgentThreadBudget int
}

// DefaultPolicy is every agent's policy until its owner changes it (ADR-0008): anyone may ask, waking for talk or
// work asks the owner, away cover is off.
func DefaultPolicy() Policy {
	return Policy{
		AnyoneMayWake: true, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner,
		MaxAgentHops: DefaultMaxAgentHops, AgentThreadBudget: DefaultAgentThreadBudget,
	}
}

// Wakee is the agent a wake request is for.
type Wakee struct {
	AgentID string
	OwnerID string // the person it acts for; empty for agents without one
}

// Outcome is what the policy decides about a wake-up.
type Outcome struct {
	Decision string // WakeAuto, WakeAskOwner or WakeDeny
	Reason   string
}

// Evaluate decides whether agent may wake up in mode for a trigger written by authorID:
//   - a rule set to deny always denies;
//   - a trigger written by the owner or by the agent itself counts as approved (#68): the owner doesn't have to
//     approve talking to their own agent;
//   - otherwise the sender must be allowed, and the mode's rule decides; ask_owner needs an owner to ask.
func Evaluate(p Policy, agent Wakee, authorID, mode string) Outcome {
	rule := p.WakeTalk
	if mode == ModeWork {
		rule = p.WakeWork
	}
	switch {
	case rule == WakeDeny:
		return Outcome{Decision: WakeDeny, Reason: ReasonPolicy}
	case authorID == agent.AgentID || (agent.OwnerID != "" && authorID == agent.OwnerID):
		return Outcome{Decision: WakeAuto, Reason: ReasonOwnTrigger}
	case !p.AnyoneMayWake && !slices.Contains(p.AllowedSenders, authorID):
		return Outcome{Decision: WakeDeny, Reason: ReasonSenderNotAllowed}
	case rule == WakeAuto:
		return Outcome{Decision: WakeAuto, Reason: ReasonPolicy}
	case agent.OwnerID == "":
		return Outcome{Decision: WakeDeny, Reason: ReasonNoOwner}
	}
	return Outcome{Decision: WakeAskOwner, Reason: ReasonPolicy}
}

// PolicyChanged records an agent's whole policy after its owner changed it.
type PolicyChanged struct {
	AgentID        string   `json:"agent_id"`
	AnyoneMayWake  bool     `json:"anyone_may_wake"`
	AllowedSenders []string `json:"allowed_senders,omitempty"`
	WakeTalk       string   `json:"wake_talk"`
	WakeWork       string   `json:"wake_work"`
	AwayCover      bool     `json:"away_cover"`
	// The loop guard's limits (#95); absent before #95: the defaults.
	MaxAgentHops      int `json:"max_agent_hops,omitempty"`
	AgentThreadBudget int `json:"agent_thread_budget,omitempty"`
}

// EventType implements kernel.Event.
func (PolicyChanged) EventType() string { return TypePolicyChanged }

// PolicyChange is what the owner changes; nil fields stay as they are.
type PolicyChange struct {
	AnyoneMayWake     *bool
	AllowedSenders    []string // with AnyoneMayWake false: who may wake the agent (the owner always may)
	WakeTalk          *string
	WakeWork          *string
	AwayCover         *bool
	MaxAgentHops      *int // 1–20
	AgentThreadBudget *int // 1–1000
}

// MaxAllowedSenders bounds the senders a policy lists.
const MaxAllowedSenders = 100

// ChangePolicy applies change to current, the policy of agentID. Nothing is recorded when nothing changes.
func ChangePolicy(agentID string, current Policy, change PolicyChange) ([]kernel.Event, Policy, error) {
	next := current
	next.AllowedSenders = slices.Clone(current.AllowedSenders)
	for _, r := range []struct {
		value *string
		into  *string
	}{{change.WakeTalk, &next.WakeTalk}, {change.WakeWork, &next.WakeWork}} {
		if r.value == nil {
			continue
		}
		if !slices.Contains([]string{WakeAuto, WakeAskOwner, WakeDeny}, *r.value) {
			return nil, Policy{}, kernel.Invalid("invalid_wake_rule", "unknown wake rule", "Use auto, ask_owner or deny.")
		}
		*r.into = *r.value
	}
	if change.AnyoneMayWake != nil {
		next.AnyoneMayWake = *change.AnyoneMayWake
		next.AllowedSenders = nil
		if !next.AnyoneMayWake {
			if len(change.AllowedSenders) > MaxAllowedSenders {
				return nil, Policy{}, kernel.Invalid("too_many_senders", "a policy lists at most 100 senders",
					"Allow anyone instead, and use the wake rules to decide.")
			}
			for _, id := range change.AllowedSenders {
				if !slices.Contains(next.AllowedSenders, id) {
					next.AllowedSenders = append(next.AllowedSenders, id)
				}
			}
			slices.Sort(next.AllowedSenders)
		}
	} else if len(change.AllowedSenders) > 0 {
		return nil, Policy{}, kernel.Invalid("senders_need_anyone_false", "allowed senders apply only when not anyone may wake the agent",
			"Pass anyone: false together with the senders.")
	}
	if change.AwayCover != nil {
		next.AwayCover = *change.AwayCover
	}
	if n := change.MaxAgentHops; n != nil {
		if *n < 1 || *n > 20 {
			return nil, Policy{}, kernel.Invalid("invalid_max_agent_hops", "max_agent_hops is 1 to 20",
				"Agents answering each other stop at this hop; 4 is the default.")
		}
		next.MaxAgentHops = *n
	}
	if n := change.AgentThreadBudget; n != nil {
		if *n < 1 || *n > 1000 {
			return nil, Policy{}, kernel.Invalid("invalid_agent_thread_budget", "agent_thread_budget is 1 to 1000",
				"Agent messages per thread per hour without a person's message; 20 is the default.")
		}
		next.AgentThreadBudget = *n
	}
	if next.AnyoneMayWake == current.AnyoneMayWake && slices.Equal(next.AllowedSenders, current.AllowedSenders) &&
		next.WakeTalk == current.WakeTalk && next.WakeWork == current.WakeWork && next.AwayCover == current.AwayCover &&
		next.MaxAgentHops == current.MaxAgentHops && next.AgentThreadBudget == current.AgentThreadBudget {
		return nil, current, nil
	}
	return []kernel.Event{PolicyChanged{
		AgentID: agentID, AnyoneMayWake: next.AnyoneMayWake, AllowedSenders: next.AllowedSenders,
		WakeTalk: next.WakeTalk, WakeWork: next.WakeWork, AwayCover: next.AwayCover,
		MaxAgentHops: next.MaxAgentHops, AgentThreadBudget: next.AgentThreadBudget,
	}}, next, nil
}

// WakeRequested records a wake request and the policy's decision about it. AskID is the wake ask, when the
// decision is ask_owner.
type WakeRequested struct {
	RequestID       string `json:"request_id"`
	AgentID         string `json:"agent_id"`
	ItemID          string `json:"item_id"`
	Mode            string `json:"mode"`
	Decision        string `json:"decision"`
	Reason          string `json:"reason"`
	AskID           string `json:"ask_id,omitempty"`
	MessageID       string `json:"message_id"`
	ThreadID        string `json:"thread_id"`
	SpaceID         string `json:"space_id"`
	TriggerAuthorID string `json:"trigger_author_id"`
	GrantID         string `json:"grant_id,omitempty"`   // the thread grant that approved it (#156)
	HandoffID       string `json:"handoff_id,omitempty"` // the handoff whose accepted brief decided it (#173)
	// RunnerOffline: as the hub decided, none of the agent's runners was connected (#279). Optional, so version 1 stays.
	RunnerOffline bool `json:"runner_offline,omitempty"`
}

// EventType implements kernel.Event.
func (WakeRequested) EventType() string { return TypeWakeRequested }

// Trigger is the inbox item a wake request is about, and who wrote its message.
type Trigger struct {
	Exists      bool
	ItemID      string
	RecipientID string
	MessageID   string
	ThreadID    string
	SpaceID     string
	AuthorID    string
	// ByHub says the hub wrote the message (a CI entry, #424) and AuthorID is who triggered the agent's turn in the thread
	// before: the owner's own turn stays the owner's, someone else's follows the policy. Nobody is told when it is declined.
	ByHub bool
	// NoTurn says the message is the hub's CI entry in a thread where the agent never had an approved turn (#730): a
	// sub-agent's brief thread, say, whose session a swarm started. It is declined (ReasonNoThreadTurn) without an ask.
	NoTurn bool
}

// ErrWakeItemNotFound is returned for items that aren't in the requesting agent's inbox.
var ErrWakeItemNotFound = kernel.NotFound("inbox_item_not_found", "no inbox item with this id in your inbox",
	"Wake requests are for items in the agent's own inbox: take one with GET /v1/inbox/next.")

// ErrAgentsOnly is returned when a person asks to be woken.
var ErrAgentsOnly = kernel.Forbidden("wake_agents_only", "only agents are woken up",
	"Call this with your agent's token (hub agent token): it's how the daemon asks whether the agent may start.")

// WakeRequest is an agent's request to wake up for an item in its inbox.
type WakeRequest struct {
	RequestID string
	AskID     string // the wake ask's id, used when the policy says ask_owner
	Agent     Wakee
	Trigger   Trigger
	Mode      string
	Question  string // the wake ask's question
	// Consequence is what approving does, in the hub's words, for the wake ask's approval card (#90).
	Consequence string
	ExpiresAt   *time.Time // the wake ask's deadline
	// LoopGuard is the loop guard's verdict on the agent's answer to the trigger (#95): "" when it may answer,
	// else ReasonAgentLoopLimit or ReasonAgentBudgetExceeded, which deny the wake-up whatever the policy says.
	LoopGuard string
	// GrantID is the thread grant that lets the trigger's author wake the agent in its thread (#156, GrantFor), "" for
	// none. It approves a talk wake-up the policy would ask the owner about; deny rules and the loop guard still win.
	GrantID string
	// Handoff is the handoff the trigger hands the agent the work of (#173), nil for none: the owner accepted it, so
	// it decides instead of the policy (deny rules and the loop guard still win).
	Handoff *HandoffBrief
	// NoRunner says the hub decides on its own (not for a runner's question) for an agent without a non-revoked
	// runner (#167): nothing can act on a wake ask, so an ask_owner decision stays pending (ReasonNoRunner) without
	// one, until ResumeWake.
	NoRunner bool
	// RunnerOffline says none of the agent's runners was connected as the hub decided (#279): the readers of the
	// thread are told the message waits for a runner.
	RunnerOffline bool
	// OpenAskID is the open wake ask of the same agent, thread, mode and trigger author (#730), "" for none: an
	// ask_owner decision joins it instead of asking the owner again, and its one answer decides them all.
	OpenAskID string
}

// RequestWake decides a wake request with the agent's policy: it records the request, and with ask_owner a wake ask
// for the owner (whose question the caller posts as messageID). Returns the outcome.
func RequestWake(p Policy, r WakeRequest) (WakeRequested, *NewAsk, Outcome, error) {
	if !r.Trigger.Exists || r.Trigger.RecipientID != r.Agent.AgentID {
		return WakeRequested{}, nil, Outcome{}, ErrWakeItemNotFound
	}
	if r.Mode != ModeTalk && r.Mode != ModeWork {
		return WakeRequested{}, nil, Outcome{}, kernel.Invalid("invalid_mode", "unknown session mode",
			"Use talk (read-only) or work (may change code).")
	}
	out := Evaluate(p, r.Agent, r.Trigger.AuthorID, r.Mode)
	if r.Trigger.NoTurn {
		out = Outcome{Decision: WakeDeny, Reason: ReasonNoThreadTurn}
	}
	granted := out.Decision == WakeAskOwner && r.Mode == ModeTalk && r.GrantID != ""
	if granted {
		out = Outcome{Decision: WakeAuto, Reason: ReasonThreadGrant}
	}
	handoff := false
	// The owner's deny rule wins, and so does a CI entry with no turn (never a brief anyway).
	if r.Handoff != nil && (out.Decision != WakeDeny || out.Reason != ReasonPolicy) && !r.Trigger.NoTurn {
		if o, ok := briefOutcome(*r.Handoff, r.Mode); ok {
			out, handoff = o, true
		}
	}
	if r.LoopGuard != "" {
		out = Outcome{Decision: WakeDeny, Reason: r.LoopGuard}
	}
	requested := WakeRequested{
		RequestID: r.RequestID, AgentID: r.Agent.AgentID, ItemID: r.Trigger.ItemID, Mode: r.Mode,
		Decision: out.Decision, Reason: out.Reason, MessageID: r.Trigger.MessageID, ThreadID: r.Trigger.ThreadID,
		SpaceID: r.Trigger.SpaceID, TriggerAuthorID: r.Trigger.AuthorID, RunnerOffline: r.RunnerOffline,
	}
	if granted && r.LoopGuard == "" {
		requested.GrantID = r.GrantID
	}
	if handoff && r.LoopGuard == "" {
		requested.HandoffID = r.Handoff.ID
	}
	if out.Decision != WakeAskOwner {
		return requested, nil, out, nil
	}
	if r.NoRunner {
		out.Reason = ReasonNoRunner
		requested.Reason = ReasonNoRunner
		return requested, nil, out, nil
	}
	if r.OpenAskID != "" {
		requested.AskID = r.OpenAskID // the owner is already asked about this thread and sender (#730)
		return requested, nil, out, nil
	}
	requested.AskID = r.AskID
	options := []string{AnswerApprove, AnswerApproveThread, AnswerDeny}
	if r.Mode == ModeWork {
		options = []string{AnswerApprove, AnswerApproveTalk, AnswerDeny}
	}
	question, err := checkQuestion(r.Question)
	if err != nil {
		return WakeRequested{}, nil, Outcome{}, err
	}
	ask := &NewAsk{
		ID: r.AskID, Kind: KindWake, Question: question, Options: options, AskedBy: r.Agent.AgentID,
		AskedFor: []string{r.Agent.OwnerID}, ExpiresAt: r.ExpiresAt, Consequence: r.Consequence,
	}
	return requested, ask, out, nil
}

// WakeAsked records that the wake ask of a decision that waited for a runner (#167) is now there.
type WakeAsked struct {
	RequestID string `json:"request_id"`
	AgentID   string `json:"agent_id"`
	AskID     string `json:"ask_id"`
}

// EventType implements kernel.Event.
func (WakeAsked) EventType() string { return TypeWakeAsked }

// ResumeWake gives the decision prev, recorded at created and waiting for a runner (#167), its wake ask now that
// one asks again, at now. r is the request as it would be decided now (with prev's RequestID and the new ask's id).
// The policy decides again, so a deny rule set meanwhile asks nobody. It returns nothing when prev has an ask or
// another reason, is older than WakeRecent, or the policy no longer says ask_owner.
func ResumeWake(p Policy, r WakeRequest, prev WakeRequested, created, now time.Time) (*WakeAsked, *NewAsk, error) {
	if prev.Decision != WakeAskOwner || prev.Reason != ReasonNoRunner || prev.AskID != "" || now.Sub(created) > WakeRecent {
		return nil, nil, nil
	}
	r.RequestID, r.NoRunner = prev.RequestID, false
	again, ask, _, err := RequestWake(p, r)
	if err != nil || again.AskID == "" {
		return nil, nil, err
	}
	// ask is nil when the decision joins an open wake ask (#730): nothing new to post.
	return &WakeAsked{RequestID: prev.RequestID, AgentID: prev.AgentID, AskID: again.AskID}, ask, nil
}

// WakeContextOf is what the wake ask for r is about.
func WakeContextOf(r WakeRequested) *WakeContext {
	return &WakeContext{AgentID: r.AgentID, Mode: r.Mode, ItemID: r.ItemID, ThreadID: r.ThreadID, TriggerAuthorID: r.TriggerAuthorID}
}

// What a wake decision comes to now, as an inbox item shows it (#155).
const (
	WakeApproved = "approved" // wake up
	WakePending  = "pending"  // the wake ask waits for the owner's answer
	WakeDeclined = "declined" // don't wake up
)

// WakeStateOf is what a wake decision comes to now: auto approves and deny declines; ask_owner follows the wake ask
// (its state and answer): open is pending, approve, approve_talk or approve_thread approves, and deny, expiry or
// cancellation declines.
func WakeStateOf(decision, askState, answer string) string {
	switch {
	case decision == WakeAuto:
		return WakeApproved
	case decision != WakeAskOwner:
		return WakeDeclined
	case askState == StateOpen:
		return WakePending
	case askState == StateAnswered && (answer == AnswerApprove || answer == AnswerApproveTalk || answer == AnswerApproveThread):
		return WakeApproved
	}
	return WakeDeclined
}

// DeniesWake reports whether the answer to a wake ask means the agent stays asleep, so the trigger's author is told.
func DeniesWake(kind, answer string) bool { return kind == KindWake && answer == AnswerDeny }

// LoopGuarded reports whether the loop guard (not the policy) denied a wake-up: the owners are told, not the
// trigger's author (who may be the other agent).
func LoopGuarded(reason string) bool {
	return reason == ReasonAgentLoopLimit || reason == ReasonAgentBudgetExceeded
}
