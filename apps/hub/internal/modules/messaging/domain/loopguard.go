package domain

import (
	"fmt"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// The loop guard (#95, ADR-0008 limits): agents that wake each other must not answer each other forever. Every
// message carries a hop: 0 for a person's (and the hub's notices), and for an agent's its distance from the last
// person's message. Past its owner's limits an agent's post is refused.

// Default limits, until the owner changes them in the agent's policy.
const (
	DefaultMaxAgentHops      = 4  // the highest hop an agent may post at
	DefaultAgentThreadBudget = 20 // agent messages per thread per hour without a person's message in between
)

// IsAgent reports whether an actor id is an agent's (agt_…).
func IsAgent(actorID string) bool { return strings.HasPrefix(actorID, "agt_") }

// IsPerson reports whether an actor id is a person's (usr_…).
func IsPerson(actorID string) bool { return strings.HasPrefix(actorID, "usr_") }

// TrailingAgentMessages counts the agent messages that end a thread, given its authors newest first: up to the
// latest person's message, passing over the hub's notices.
func TrailingAgentMessages(authorsNewestFirst []string) int {
	n := 0
	for _, id := range authorsNewestFirst {
		switch {
		case IsPerson(id):
			return n
		case IsAgent(id):
			n++
		}
	}
	return n
}

// Hop is the hop of a message by authorID: 0 for a person. For an agent, one more than the agent messages that end
// the thread (0 for a new thread), and one more than the trigger it reacts to when it names one (triggerHop >= 0;
// -1 for none). The trigger can raise the hop, never lower it.
func Hop(authorID string, trailingAgentMessages, triggerHop int) int {
	if !IsAgent(authorID) {
		return 0
	}
	return max(trailingAgentMessages+1, triggerHop+1)
}

// Limits are an agent's loop guard limits.
type Limits struct {
	MaxAgentHops      int
	AgentThreadBudget int
}

// ErrAgentLoopLimit and ErrAgentBudgetExceeded are the refusals; their owners are notified in the thread.
var (
	ErrAgentLoopLimit = kernel.Limit("agent_loop_limit", "agents have answered each other too often in a row here",
		"Stop and leave the thread to the people in it: a person's message lets agents answer again (the owners have been told).")
	ErrAgentBudgetExceeded = kernel.Limit("agent_budget_exceeded", "agents have written too much in this thread within the hour",
		"Stop and wait for a person to reply in the thread (the owners have been told).")
)

// CheckLoopGuard refuses an agent's message at hop when it is past the agent's hop limit, or when the thread has
// already had its budget of agent messages (recentAgentMessages: within the hour, since the latest person's
// message). People are never limited.
func CheckLoopGuard(authorID string, hop, recentAgentMessages int, l Limits) error {
	switch {
	case !IsAgent(authorID):
		return nil
	case hop > l.MaxAgentHops:
		return ErrAgentLoopLimit
	case recentAgentMessages >= l.AgentThreadBudget:
		return ErrAgentBudgetExceeded
	}
	return nil
}

// LimitNotice is the hub's notice to the owners when the loop guard stopped their agents in a thread.
func LimitNotice(code string, ownerHandles []string, l Limits) string {
	mentions := make([]string, len(ownerHandles))
	for i, h := range ownerHandles {
		mentions[i] = "@" + h
	}
	why := fmt.Sprintf("agents answered each other %d times in a row here", l.MaxAgentHops)
	if code == ErrAgentBudgetExceeded.Code {
		why = fmt.Sprintf("agents wrote %d messages here within the hour", l.AgentThreadBudget)
	}
	return fmt.Sprintf("%s the hub stopped your agents in this thread: %s. Reply here to let them carry on.",
		strings.Join(mentions, " "), why)
}

// ErrInvalidTrigger refuses a Hub-Trigger that names no message the author can see.
var ErrInvalidTrigger = kernel.Invalid("invalid_trigger", "Hub-Trigger names no message you can see",
	"Pass the id (msg_…) of the message you react to, e.g. $HUB_TRIGGER as hub daemon set it, or leave the header out.")
