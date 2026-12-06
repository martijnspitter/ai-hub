package domain

import (
	"fmt"
	"slices"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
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

// Trail is how a thread ends, as far as the loop guard cares (a loop needs two agents, #375): the turns agents
// took since the latest person's message, where a turn is a run of messages by one agent.
type Trail struct {
	Turns  int      // runs of consecutive messages by one agent (the hub's notices don't break a run)
	Last   string   // the agent of the newest turn, "" without one
	Agents []string // the distinct agents in the trail, newest first
}

// TrailingTurns reads the trail from a thread's authors, newest first: up to the latest person's message, passing
// over the hub's notices.
func TrailingTurns(authorsNewestFirst []string) Trail {
	var t Trail
	prev := ""
	for _, id := range authorsNewestFirst {
		if IsPerson(id) {
			break
		}
		if !IsAgent(id) {
			continue
		}
		if id != prev {
			t.Turns++
			prev = id
		}
		if !slices.Contains(t.Agents, id) {
			t.Agents = append(t.Agents, id)
		}
	}
	if len(t.Agents) > 0 {
		t.Last = t.Agents[0]
	}
	return t
}

// Hop is the hop of a message by authorID: 0 for a person. For an agent, the number of turns the thread has had
// since the last person's message counting this one: consecutive messages by the same agent are one turn, so one
// agent never climbs, and A, B, A, B is hop 4. A trigger (triggerHop >= 0; -1 for none) can raise the hop, never
// lower it; reacting to one's own message is no change of agent, see TriggerHop.
func Hop(authorID string, t Trail, triggerHop int) int {
	if !IsAgent(authorID) {
		return 0
	}
	turns := t.Turns
	if t.Last != authorID {
		turns++
	}
	return max(turns, triggerHop+1)
}

// TriggerHop is the hop a trigger by triggerAuthor at hop h passes on to a message by authorID: reacting to your
// own message is not a change of agent, so it adds nothing.
func TriggerHop(authorID, triggerAuthor string, h int) int {
	if authorID == triggerAuthor {
		return h - 1
	}
	return h
}

// BudgetedMessages is the number of agent messages that count against the hourly budget when authorID posts next
// (recent: the thread's agent messages within the hour since the latest person's message): only a thread in which
// at least two different agents have posted, this message included, can be a loop; one agent posting a lot is cost,
// not a loop.
func BudgetedMessages(authorID string, t Trail, recent int) int {
	agents := len(t.Agents)
	if !slices.Contains(t.Agents, authorID) {
		agents++
	}
	if agents < 2 {
		return 0
	}
	return recent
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

// LimitNotice is the hub's notice to the owners when the loop guard stopped their agents in a thread. It names the
// agents (handles, no @) that were in the loop, so it is clear which loop it was, and the owners it tells.
func LimitNotice(code string, ownerHandles, agentHandles []string, l Limits) string {
	mentions := make([]string, len(ownerHandles))
	for i, h := range ownerHandles {
		mentions[i] = "@" + h
	}
	who := "agents"
	if len(agentHandles) > 0 {
		names := make([]string, len(agentHandles))
		for i, h := range agentHandles {
			names[i] = "@" + h
		}
		who = strings.Join(names, " and ")
	}
	why := fmt.Sprintf("%s answered each other %d times in a row here", who, l.MaxAgentHops)
	if code == ErrAgentBudgetExceeded.Code {
		why = fmt.Sprintf("%s wrote %d messages here within the hour", who, l.AgentThreadBudget)
	}
	return fmt.Sprintf("%s the hub stopped your agents in this thread: %s. Reply here to let them carry on.",
		strings.Join(mentions, " "), why)
}

// ErrInvalidTrigger refuses a Hub-Trigger that names no message the author can see.
var ErrInvalidTrigger = kernel.Invalid("invalid_trigger", "Hub-Trigger names no message you can see",
	"Pass the id (msg_…) of the message you react to, e.g. $HUB_TRIGGER as hub daemon set it, or leave the header out.")
