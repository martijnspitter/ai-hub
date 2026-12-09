package app

import "testing"

func TestAnAgentBranchNamesItsThreadByTheLastEightCharacters(t *testing.T) {
	t.Parallel()
	if got := AgentBranch("msg_01m9dm7d0ge0v9rrqzdv86qj9v"); got != "agent/dv86qj9v" {
		t.Errorf("branch %q", got)
	}
	if got := AgentBranch("short"); got != "" {
		t.Errorf("a short id has no branch: %q", got)
	}
	for branch, want := range map[string]string{
		"agent/dv86qj9v": "dv86qj9v", "agent/dv86qj9": "", "agent/dv86qj9vx": "", "feature/dv86qj9v": "", "agent/dv86%q9v": "", "": "",
	} {
		if got := branchSuffix(branch); got != want {
			t.Errorf("branchSuffix(%q) = %q, want %q", branch, got, want)
		}
	}
}
