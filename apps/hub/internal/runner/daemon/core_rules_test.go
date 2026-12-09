package daemon

import (
	"os"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
)

// The core rules (skills/hub/rules.md) are one text in three places: the stub agents load (#607), `hub skill`, and the
// prompt of every session this daemon starts, so a woken agent has them without the stub. testdata/core-rules.golden is
// the rules as a prompt carries them: a change to the rules shows up here too. Update it with the new text of
// coreRules() when you change rules.md on purpose.
func TestThePromptsCarryTheCoreRulesFromTheSkill(t *testing.T) {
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
	for _, r := range []Recipe{Pi, ClaudeCode} {
		prompts := map[string]string{
			"first wake":  r.Prompt("msg_1", "chn_1", FirstWake),
			"resumed":     r.Prompt("msg_1", "chn_1", Resumed),
			"new/ongoing": r.Prompt("msg_1", "chn_1", NewOnOngoing),
			"work":        r.WorkPrompt("msg_1", "chn_1", "agent/x", FirstWake),
			"sub-agent":   r.SubAgentPrompt("sub-agent 1", "msg_2", "spc_1", "agent/y"),
			"lead":        r.LeadWakePrompt("msg_1", "spc_1", "", "swm_1", nil),
		}
		for name, p := range prompts {
			if !strings.Contains(p, rules) {
				t.Errorf("%s %s prompt lacks the core rules: %q", r.Harness, name, p)
			}
			if strings.Contains(p, "\n") {
				t.Errorf("%s %s prompt has a newline", r.Harness, name)
			}
		}
	}
}
