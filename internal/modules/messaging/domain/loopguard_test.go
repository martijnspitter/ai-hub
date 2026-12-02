package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestHopCountsAgentsSinceTheLastPerson(t *testing.T) {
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
		{"the hub's notices don't break the chain", annasAgent, []string{hub, bobsAgent, annasAgent, anna}, -1, 3},
		{"a trigger can raise the hop", annasAgent, []string{anna}, 5, 6},
		{"pointing at an old person's message doesn't reset it", bobsAgent, []string{annasAgent, bobsAgent, annasAgent, anna}, 0, 4},
		{"an agent's new thread, no trigger", annasAgent, nil, -1, 1},
		{"an agent's new thread from a trigger", annasAgent, nil, 2, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Hop(tc.author, TrailingAgentMessages(tc.authors), tc.triggerHop); got != tc.want {
				t.Fatalf("hop %d, want %d", got, tc.want)
			}
		})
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
	notice := LimitNotice(ErrAgentLoopLimit.Code, []string{"anna", "bob"}, l)
	if !strings.HasPrefix(notice, "@anna @bob ") || !strings.Contains(notice, "4 times") {
		t.Fatalf("notice: %q", notice)
	}
}
