package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// Handoffs (#173, glossary): a person or agent asks another agent to take on a piece of work, and that agent's owner
// accepts. The owner's approval card is an ask (choice: work, talk, decline); work for someone else needs a
// runner that reports isolation (#182, ADR-0029), which the application checks before it accepts as work.

// Handoff event types.
const (
	TypeHandoffRequested = "handoff.requested"
	TypeHandoffAccepted  = "handoff.accepted"
	TypeHandoffDeclined  = "handoff.declined"
	TypeHandoffWorking   = "handoff.working"
	TypeHandoffFinished  = "handoff.finished"
)

// States of a handoff. declined, done and failed are final.
const (
	HandoffRequested = "requested"
	HandoffAccepted  = "accepted"
	HandoffDeclined  = "declined"
	HandoffWorking   = "working"
	HandoffDone      = "done"
	HandoffFailed    = "failed"
)

// The answers of a handoff's approval card (a choice ask).
const (
	HandoffAnswerWork    = "work"    // accept as work: the agent may change code, isolated
	HandoffAnswerTalk    = "talk"    // accept talk only: the agent answers with a plan; the owner gives the go-ahead later
	HandoffAnswerDecline = "decline" // decline
)

// ReasonHandoff: the owner accepted a handoff, so its brief wakes the agent without a policy ask.
const ReasonHandoff = "handoff"

// Handoff limits.
const (
	MaxHandoffWhat    = 2000
	MaxHandoffRepo    = 200
	MaxHandoffSummary = 2000
	MaxHandoffPRURL   = 500
)

// HandoffRequestedEvent records that someone asked an agent to take on work; AskID is the owner's approval card.
type HandoffRequestedEvent struct {
	HandoffID   string `json:"handoff_id"`
	RequesterID string `json:"requester_id"`
	AgentID     string `json:"agent_id"`
	OwnerID     string `json:"owner_id"`
	ThreadID    string `json:"thread_id"`
	SpaceID     string `json:"space_id"`
	Repo        string `json:"repo,omitempty"`
	What        string `json:"what"`
	AskID       string `json:"ask_id"`
	// CardMessageID is the hub's message in the thread with the handoff@1 card (#187); empty before the card.
	CardMessageID string `json:"card_message_id,omitempty"`
}

// EventType implements kernel.Event.
func (HandoffRequestedEvent) EventType() string { return TypeHandoffRequested }

// HandoffAcceptedEvent records that the owner accepted: as work, or for talk only (the agent plans). BriefMessageID
// is the hub's message that hands the agent the work.
type HandoffAcceptedEvent struct {
	HandoffID      string `json:"handoff_id"`
	Mode           string `json:"mode"` // ModeWork or ModeTalk
	AcceptedBy     string `json:"accepted_by"`
	BriefMessageID string `json:"brief_message_id"`
}

// EventType implements kernel.Event.
func (HandoffAcceptedEvent) EventType() string { return TypeHandoffAccepted }

// HandoffDeclinedEvent records that the owner declined.
type HandoffDeclinedEvent struct {
	HandoffID  string `json:"handoff_id"`
	DeclinedBy string `json:"declined_by"`
}

// EventType implements kernel.Event.
func (HandoffDeclinedEvent) EventType() string { return TypeHandoffDeclined }

// HandoffWorkingEvent records that the agent's work session for the handoff was woken.
type HandoffWorkingEvent struct {
	HandoffID string `json:"handoff_id"`
}

// EventType implements kernel.Event.
func (HandoffWorkingEvent) EventType() string { return TypeHandoffWorking }

// HandoffFinishedEvent records the outcome the agent reported: done (with the pull request) or failed.
type HandoffFinishedEvent struct {
	HandoffID string `json:"handoff_id"`
	Outcome   string `json:"outcome"` // HandoffDone or HandoffFailed
	PRURL     string `json:"pr_url,omitempty"`
	Summary   string `json:"summary,omitempty"`
}

// EventType implements kernel.Event.
func (HandoffFinishedEvent) EventType() string { return TypeHandoffFinished }

// Handoff is what handoff decisions need to know about one.
type Handoff struct {
	Exists      bool
	ID          string
	RequesterID string
	AgentID     string
	OwnerID     string
	State       string
	Mode        string // how it was accepted: "", ModeTalk or ModeWork
}

// Errors of handoffs.
var (
	ErrHandoffNotFound = kernel.NotFound("handoff_not_found", "no handoff with this id that you can see",
		"List yours with GET /v1/handoffs (hub handoff list).")
	ErrHandoffOwnerOnly = kernel.Forbidden("handoff_owner_only", "only the owner of the agent asked can give the go-ahead",
		"Ask them to run `hub handoff go-ahead`, or say go ahead in the thread.")
	ErrHandoffAgentOnly = kernel.Forbidden("handoff_agent_only", "only the agent that was asked reports how its handoff went",
		"Call this with that agent's token.")
	ErrHandoffOwnAgent = kernel.Invalid("handoff_own_agent", "a handoff goes to someone else's agent: you can talk to your own directly",
		"Write to your own agent in the thread, or hand off to another person's agent.")
	ErrHandoffNoOwner = kernel.Invalid("handoff_no_owner", "this agent has no owner to accept a handoff",
		"Hand off to a person's agent (anna/agent).")
	ErrHandoffNotAnAgent = kernel.Invalid("handoff_agents_only", "a handoff goes to an agent",
		"Name an agent, e.g. bob/agent: find the expert with `hub agent expertise` (GET /v1/agents).")
	ErrHandoffPrivateThread = kernel.Invalid("handoff_thread_private", "a handoff is made in a channel's thread: the agent asked can't read a direct conversation",
		"Make it in a channel's thread, e.g. in #dev.")
	errHandoffAskedAlready = kernel.Conflict("handoff_closed", "this handoff was already decided",
		"Read where it stands with GET /v1/handoffs/{handoff_id} (hub handoff show).")
	errHandoffNotTalkOnly = kernel.Conflict("handoff_not_talk_only", "the go-ahead is for a handoff accepted for talk only",
		"Nothing to give the go-ahead for: it is not waiting on you.")
	errHandoffNotOpen = kernel.Conflict("handoff_not_accepted", "the agent reports on a handoff its owner accepted",
		"Wait until the owner accepted it, and report before it is done or failed.")
	errInvalidHandoffWhat = kernel.Invalid("invalid_handoff_what", "say what to do in 1–2,000 characters",
		"Describe the work in a few sentences: the outcome you want and where.")
	errInvalidHandoffRepo = kernel.Invalid("invalid_handoff_repo", "the repo is at most 200 plain characters",
		"Name it like github.com/acme/web-app, or leave it out.")
	errInvalidHandoffOutcome = kernel.Invalid("invalid_handoff_outcome", "report done or failed, with a summary of at most 2,000 characters and a pull request link of at most 500",
		"Use --done --pr <url>, or --failed with the reason.")
)

// NewHandoff is a request to hand work to an agent.
type NewHandoff struct {
	HandoffID     string
	AskID         string
	CardMessageID string // the hub's message in the thread that carries the handoff@1 card
	RequesterID   string
	AgentID       string
	OwnerID       string // the agent's owner; "" for an agent without one
	// RequesterOwns: the requester is the agent's owner or its unit (their own agent).
	RequesterOwns bool
	ThreadID      string
	SpaceID       string
	Repo          string
	What          string
}

// RequestHandoff checks a handoff request and returns the event that records it.
func RequestHandoff(n NewHandoff) (HandoffRequestedEvent, error) {
	what := strings.TrimSpace(n.What)
	repo := strings.TrimSpace(n.Repo)
	switch {
	case !strings.HasPrefix(n.AgentID, "agt_"):
		return HandoffRequestedEvent{}, ErrHandoffNotAnAgent
	case n.OwnerID == "":
		return HandoffRequestedEvent{}, ErrHandoffNoOwner
	case n.RequesterOwns || n.RequesterID == n.AgentID:
		return HandoffRequestedEvent{}, ErrHandoffOwnAgent
	case what == "" || utf8.RuneCountInString(what) > MaxHandoffWhat:
		return HandoffRequestedEvent{}, errInvalidHandoffWhat
	case utf8.RuneCountInString(repo) > MaxHandoffRepo || strings.ContainsFunc(repo, unicode.IsSpace) || hasControl(repo):
		return HandoffRequestedEvent{}, errInvalidHandoffRepo
	}
	return HandoffRequestedEvent{
		HandoffID: n.HandoffID, RequesterID: n.RequesterID, AgentID: n.AgentID, OwnerID: n.OwnerID, ThreadID: n.ThreadID,
		SpaceID: n.SpaceID, Repo: repo, What: what, AskID: n.AskID, CardMessageID: n.CardMessageID,
	}, nil
}

func hasControl(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) })
}

// AnswerHandoff applies the owner's answer to the approval card (work, talk or decline) to a requested handoff.
// briefID is the id of the hub's message that hands the agent the work, used when it is accepted.
func AnswerHandoff(h Handoff, ownerID, answer, briefID string) (kernel.Event, error) {
	if !h.Exists {
		return nil, ErrHandoffNotFound
	}
	if h.State != HandoffRequested {
		return nil, errHandoffAskedAlready
	}
	switch answer {
	case HandoffAnswerWork:
		return HandoffAcceptedEvent{HandoffID: h.ID, Mode: ModeWork, AcceptedBy: ownerID, BriefMessageID: briefID}, nil
	case HandoffAnswerTalk:
		return HandoffAcceptedEvent{HandoffID: h.ID, Mode: ModeTalk, AcceptedBy: ownerID, BriefMessageID: briefID}, nil
	case HandoffAnswerDecline:
		return HandoffDeclinedEvent{HandoffID: h.ID, DeclinedBy: ownerID}, nil
	}
	return nil, kernel.Invalid("invalid_answer", "answer with one of: work, talk, decline", "Pick one of the ask's options.")
}

// GoAhead is the owner's go-ahead for a handoff accepted for talk only: the agent may now do the work. It is
// the second way to accept (plan first): the agent answered in talk mode with a plan.
func GoAhead(h Handoff, userID, briefID string) (kernel.Event, error) {
	switch {
	case !h.Exists:
		return nil, ErrHandoffNotFound
	case h.OwnerID != userID:
		return nil, ErrHandoffOwnerOnly
	case h.State != HandoffAccepted || h.Mode != ModeTalk:
		return nil, errHandoffNotTalkOnly
	}
	return HandoffAcceptedEvent{HandoffID: h.ID, Mode: ModeWork, AcceptedBy: userID, BriefMessageID: briefID}, nil
}

// StartWork records that the agent's work session was woken: an accepted-as-work handoff becomes working. Nothing
// for a handoff that is already working.
func StartWork(h Handoff) []kernel.Event {
	if !h.Exists || h.State != HandoffAccepted || h.Mode != ModeWork {
		return nil
	}
	return []kernel.Event{HandoffWorkingEvent{HandoffID: h.ID}}
}

// FinishHandoff records the outcome the agent reported for a handoff its owner accepted.
func FinishHandoff(h Handoff, agentID, outcome, prURL, summary string) (kernel.Event, error) {
	prURL, summary = strings.TrimSpace(prURL), strings.TrimSpace(summary)
	switch {
	case !h.Exists:
		return nil, ErrHandoffNotFound
	case h.AgentID != agentID:
		return nil, ErrHandoffAgentOnly
	case h.State != HandoffAccepted && h.State != HandoffWorking:
		return nil, errHandoffNotOpen
	case outcome != HandoffDone && outcome != HandoffFailed,
		utf8.RuneCountInString(summary) > MaxHandoffSummary, utf8.RuneCountInString(prURL) > MaxHandoffPRURL,
		hasControl(prURL), strings.ContainsFunc(prURL, unicode.IsSpace), outcome == HandoffFailed && prURL != "":
		return nil, errInvalidHandoffOutcome
	}
	return HandoffFinishedEvent{HandoffID: h.ID, Outcome: outcome, PRURL: prURL, Summary: summary}, nil
}

// HandoffStateNow is a handoff's state as the owner's ask says it stands: a requested handoff whose approval card
// expired or was cancelled counts as declined.
func HandoffStateNow(state, askState string) string {
	if state == HandoffRequested && (askState == StateExpired || askState == StateCancelled) {
		return HandoffDeclined
	}
	return state
}

// HandoffBrief is the handoff a wake request's trigger hands the agent the work of, and the mode it was accepted in.
type HandoffBrief struct {
	ID    string
	State string
	Mode  string
}

// briefOutcome is what the wake policy decides for a handoff's brief: the owner already accepted it, so waking in
// talk mode needs no ask, and work mode follows how it was accepted. A brief of a closed handoff is nobody's work.
func briefOutcome(b HandoffBrief, mode string) (Outcome, bool) {
	if b.State != HandoffAccepted && b.State != HandoffWorking {
		return Outcome{}, false
	}
	if mode == ModeWork && b.Mode != ModeWork {
		return Outcome{Decision: WakeDeny, Reason: ReasonHandoff}, true
	}
	return Outcome{Decision: WakeAuto, Reason: ReasonHandoff}, true
}
