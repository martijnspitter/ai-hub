package daemon

import (
	"os"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The core rules (skills/hub/rules.md) are one text in three places: the stub agents load (#607), `hub skill`, and the
// prompt of every session this daemon starts, so a woken agent has them without the stub. testdata/core-rules.golden is
// the rules as a prompt carries them: a change to the rules shows up here too. Update it with the new text of
// coreRules() when you change rules.md on purpose.
func TestThePromptsCarryTheCoreRulesFromTheSkill(t *testing.T) {
	t.Parallel()
	want, err := os.ReadFile("testdata/core-rules.golden")
	if err != nil {
		t.Fatal(err)
	}
	rules := strings.TrimRight(string(want), "\n")
	if got := coreRules(); got != rules {
		t.Fatalf("the rules in the prompts changed:\n got %q\nwant %q", got, rules)
	}
	if !strings.Contains(coreRules(), skills.RulesInline()) {
		t.Fatal("the prompt's rules aren't the skill's")
	}
	// A turn a person's message started has the same rules plus one: say what you'll do before you act (#608). The
	// golden is the rules as that prompt carries them.
	person, err := os.ReadFile("testdata/core-rules-person.golden")
	if err != nil {
		t.Fatal(err)
	}
	personRules := strings.TrimRight(string(person), "\n")
	if got := personCoreRules(); got != personRules {
		t.Fatalf("the rules in the person-triggered prompts changed:\n got %q\nwant %q", got, personRules)
	}
	if !strings.Contains(personRules, "**Say what you'll do before you act.** When a person's message asks you to do something") ||
		strings.Contains(rules, "Say what you'll do") {
		t.Fatal("the rule to say first is in the prompts of turns no person started, or not in the others")
	}
	for _, r := range []Recipe{Pi, ClaudeCode} {
		// Person-triggered: the new rule's prompt has it, whatever the mode or what the thread's history needs.
		person := map[string]string{
			"first wake":   r.Prompt("msg_1", "chn_1", FirstWake),
			"resumed":      r.Prompt("msg_1", "chn_1", Resumed),
			"new/ongoing":  r.Prompt("msg_1", "chn_1", NewOnOngoing),
			"work":         r.WorkPrompt("msg_1", "chn_1", "agent/x", FirstWake),
			"work resumed": r.WorkPrompt("msg_1", "chn_1", "", Resumed),
		}
		// Not person-triggered: an agent's or an integration's message, a sub-agent (ADR-0034 brief), a lead woken
		// because a sub-agent ended, and the reconnect and continue prompts (#340, #572).
		other := map[string]string{
			"agent first wake": r.AgentPrompt("msg_1", "chn_1", FirstWake),
			"agent work":       r.AgentWorkPrompt("msg_1", "chn_1", "agent/x", Resumed),
			"sub-agent":        r.SubAgentPrompt("sub-agent 1", "msg_2", "spc_1", "agent/y"),
			"lead":             r.LeadWakePrompt("msg_1", "spc_1", "", "swm_1", nil),
		}
		for name, p := range person {
			if !strings.Contains(p, personRules) {
				t.Errorf("%s %s prompt lacks the core rules with the rule to say first: %q", r.Harness, name, p)
			}
		}
		for name, p := range other {
			if !strings.Contains(p, rules) || strings.Contains(p, "Say what you'll do") {
				t.Errorf("%s %s prompt has the wrong rules: %q", r.Harness, name, p)
			}
		}
		for _, p := range []string{r.ReconnectPrompt("msg_1", "chn_1"), r.ContinuePrompt("msg_1", "chn_1")} {
			if strings.Contains(p, "Say what you'll do") {
				t.Errorf("%s: a reconnect or continue prompt has the rule to say first: %q", r.Harness, p)
			}
		}
		for name, p := range person {
			if strings.Contains(p, "\n") {
				t.Errorf("%s %s prompt has a newline", r.Harness, name)
			}
		}
		for name, p := range other {
			if strings.Contains(p, "\n") {
				t.Errorf("%s %s prompt has a newline", r.Harness, name)
			}
		}
	}
}

// Who a turn's prompt is for (#608): only a person's message makes it person-triggered.
func TestOnlyAPersonsMessageMakesATurnPersonTriggered(t *testing.T) {
	t.Parallel()
	item := func(kind client.ActorType) client.InboxItem {
		return client.InboxItem{Message: client.Message{Author: client.Actor{Type: kind}}}
	}
	for name, c := range map[string]struct {
		items    []client.InboxItem
		leadWake bool
		want     bool
	}{
		"a person":                     {[]client.InboxItem{item(client.ActorTypeUser)}, false, true},
		"an agent":                     {[]client.InboxItem{item(client.ActorTypeAgent)}, false, false},
		"an integration (a connector)": {[]client.InboxItem{item(client.ActorTypeIntegration)}, false, false},
		"a person among agents":        {[]client.InboxItem{item(client.ActorTypeAgent), item(client.ActorTypeUser)}, false, true},
		"a lead wake":                  {[]client.InboxItem{item(client.ActorTypeUser)}, true, false},
		"nothing":                      {nil, false, false},
	} {
		if got := personTriggered(c.items, c.leadWake); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
