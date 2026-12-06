package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestHopCountsChangesOfAgentSinceTheLastPerson(t *testing.T) {
	const anna, annasAgent, bobsAgent, hub = "usr_anna", "agt_anna", "agt_bob", "system"
	cases := []struct {
		name       string
		author     string
		authors    []string // the thread's authors, newest first
		triggerHop int
		want       int
	}{
		{"a person's message is always 0", anna, []string{bobsAgent, annasAgent}, 3, 0},
		{"an agent answering a person", annasAgent, []string{anna}, 0, 1},
		{"agents answering each other count up", bobsAgent, []string{annasAgent, bobsAgent, annasAgent, anna}, -1, 4},
		{"one agent's messages in a row are one turn", annasAgent, []string{annasAgent, annasAgent, annasAgent, annasAgent, anna}, -1, 1},
		{"one agent, ten reports", annasAgent, slices.Repeat([]string{annasAgent}, 10), -1, 1},
		{"a change after a run counts once", bobsAgent, []string{annasAgent, annasAgent, annasAgent, anna}, -1, 2},
		{"the hub's notices don't break the chain", annasAgent, []string{hub, bobsAgent, annasAgent, anna}, -1, 3},
		{"a trigger can raise the hop", annasAgent, []string{anna}, 5, 6},
		{"reacting to your own message is no change", annasAgent, []string{annasAgent, anna}, TriggerHop(annasAgent, annasAgent, 1), 1},
		{"reacting to another agent's is a change", bobsAgent, []string{annasAgent, anna}, TriggerHop(bobsAgent, annasAgent, 1), 2},
		{"pointing at an old person's message doesn't reset it", bobsAgent, []string{annasAgent, bobsAgent, annasAgent, anna}, 0, 4},
		{"an agent's new thread, no trigger", annasAgent, nil, -1, 1},
		{"an agent's new thread from a trigger", annasAgent, nil, 2, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Hop(tc.author, TrailingTurns(tc.authors), tc.triggerHop); got != tc.want {
				t.Fatalf("hop %d, want %d", got, tc.want)
			}
		})
	}
}

func TestOnlyTwoAgentsCanHitTheHopLimit(t *testing.T) {
	const anna, a, b = "usr_anna", "agt_a", "agt_b"
	l := Limits{MaxAgentHops: 4, AgentThreadBudget: 20}
	var authors []string // newest first
	for i, author := range []string{a, b, a, b, a} {
		err := CheckLoopGuard(author, Hop(author, TrailingTurns(authors), -1), 0, l)
		if (i == 4) != errors.Is(err, ErrAgentLoopLimit) {
			t.Fatalf("message %d: %v", i+1, err)
		}
		authors = append([]string{author}, authors...)
	}
	// A person's message resets it; so does nothing the hub says.
	if got := Hop(a, TrailingTurns(append([]string{"system"}, authors...)), -1); got != 5 {
		t.Fatalf("after a notice: hop %d", got)
	}
	if got := Hop(a, TrailingTurns(append([]string{anna}, authors...)), -1); got != 1 {
		t.Fatalf("after a person: hop %d", got)
	}
	// One agent never hits it.
	var solo []string
	for range 10 {
		if err := CheckLoopGuard(a, Hop(a, TrailingTurns(solo), -1), 0, l); err != nil {
			t.Fatal(err)
		}
		solo = append(solo, a)
	}
}

func TestTheBudgetNeedsTwoAgents(t *testing.T) {
	const anna, a, b = "usr_anna", "agt_a", "agt_b"
	if got := BudgetedMessages(a, TrailingTurns([]string{a, a, anna}), 30); got != 0 {
		t.Fatalf("one agent: %d", got)
	}
	if got := BudgetedMessages(a, TrailingTurns(nil), 0); got != 0 {
		t.Fatalf("new thread: %d", got)
	}
	if got := BudgetedMessages(a, TrailingTurns([]string{b, a, anna}), 30); got != 30 {
		t.Fatalf("two agents: %d", got)
	}
	if got := BudgetedMessages(b, TrailingTurns([]string{a, a, anna}), 30); got != 30 {
		t.Fatalf("a second agent joins: %d", got)
	}
	if got := BudgetedMessages(a, TrailingTurns([]string{a, anna, b, a}), 30); got != 0 {
		t.Fatalf("a person's message cuts the trail: %d", got)
	}
}

func TestTheLoopGuardStopsAgentsAtTheirLimits(t *testing.T) {
	l := Limits{MaxAgentHops: 4, AgentThreadBudget: 20}
	if err := CheckLoopGuard("agt_anna", 4, 19, l); err != nil {
		t.Fatalf("at the limits: %v", err)
	}
	if err := CheckLoopGuard("agt_anna", 5, 0, l); !errors.Is(err, ErrAgentLoopLimit) {
		t.Fatalf("past the hop limit: %v", err)
	}
	if err := CheckLoopGuard("agt_anna", 1, 20, l); !errors.Is(err, ErrAgentBudgetExceeded) {
		t.Fatalf("past the budget: %v", err)
	}
	if err := CheckLoopGuard("usr_anna", 0, 500, l); err != nil {
		t.Fatalf("people are never limited: %v", err)
	}
	notice := LimitNotice(ErrAgentLoopLimit.Code, []string{"anna", "bob"}, []string{"anna/agent", "bob/agent"}, l)
	if !strings.HasPrefix(notice, "@anna @bob ") || !strings.Contains(notice, "@anna/agent and @bob/agent answered each other 4 times") {
		t.Fatalf("notice: %q", notice)
	}
}
