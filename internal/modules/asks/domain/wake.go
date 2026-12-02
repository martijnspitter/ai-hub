package domain

import (
	"slices"
	"time"

	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Event types.
const (
	TypePolicyChanged = "agent.policy_changed"
	TypeWakeRequested = "wake.requested"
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
)

// Policy is an agent's behaviour policy (ADR-0008).
type Policy struct {
	AnyoneMayWake  bool     // senders: anyone in the org (default), or only AllowedSenders
	AllowedSenders []string // actor ids
	WakeTalk       string   // WakeAuto, WakeAskOwner or WakeDeny
	WakeWork       string
	AwayCover      bool // answer in talk mode while the owner is away; off until the owner turns it on
}

// DefaultPolicy is every agent's policy until its owner changes it (ADR-0008): anyone may ask, waking for talk or
// work asks the owner, away cover is off.
func DefaultPolicy() Policy {
	return Policy{AnyoneMayWake: true, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner}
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
}

// EventType implements kernel.Event.
func (PolicyChanged) EventType() string { return TypePolicyChanged }

// PolicyChange is what the owner changes; nil fields stay as they are.
type PolicyChange struct {
	AnyoneMayWake  *bool
	AllowedSenders []string // with AnyoneMayWake false: who may wake the agent (the owner always may)
	WakeTalk       *string
	WakeWork       *string
	AwayCover      *bool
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
	if next.AnyoneMayWake == current.AnyoneMayWake && slices.Equal(next.AllowedSenders, current.AllowedSenders) &&
		next.WakeTalk == current.WakeTalk && next.WakeWork == current.WakeWork && next.AwayCover == current.AwayCover {
		return nil, current, nil
	}
	return []kernel.Event{PolicyChanged{
		AgentID: agentID, AnyoneMayWake: next.AnyoneMayWake, AllowedSenders: next.AllowedSenders,
		WakeTalk: next.WakeTalk, WakeWork: next.WakeWork, AwayCover: next.AwayCover,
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
	Question  string     // the wake ask's question
	ExpiresAt *time.Time // the wake ask's deadline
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
	requested := WakeRequested{
		RequestID: r.RequestID, AgentID: r.Agent.AgentID, ItemID: r.Trigger.ItemID, Mode: r.Mode,
		Decision: out.Decision, Reason: out.Reason, MessageID: r.Trigger.MessageID, ThreadID: r.Trigger.ThreadID,
		SpaceID: r.Trigger.SpaceID, TriggerAuthorID: r.Trigger.AuthorID,
	}
	if out.Decision != WakeAskOwner {
		return requested, nil, out, nil
	}
	requested.AskID = r.AskID
	options := []string{AnswerApprove, AnswerDeny}
	if r.Mode == ModeWork {
		options = []string{AnswerApprove, AnswerApproveTalk, AnswerDeny}
	}
	question, err := checkQuestion(r.Question)
	if err != nil {
		return WakeRequested{}, nil, Outcome{}, err
	}
	ask := &NewAsk{
		ID: r.AskID, Kind: KindWake, Question: question, Options: options, AskedBy: r.Agent.AgentID,
		AskedFor: []string{r.Agent.OwnerID}, ExpiresAt: r.ExpiresAt,
	}
	return requested, ask, out, nil
}

// WakeContextOf is what the wake ask for r is about.
func WakeContextOf(r WakeRequested) *WakeContext {
	return &WakeContext{AgentID: r.AgentID, Mode: r.Mode, ItemID: r.ItemID, ThreadID: r.ThreadID, TriggerAuthorID: r.TriggerAuthorID}
}

// DeniesWake reports whether the answer to a wake ask means the agent stays asleep, so the trigger's author is told.
func DeniesWake(kind, answer string) bool { return kind == KindWake && answer == AnswerDeny }
