package daemon

import (
	"slices"
	"strings"
	"testing"
)

func TestRecipesStartAndResumeTheSessionInTalkMode(t *testing.T) {
	const id, prompt = "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "There's new activity in hub thread msg_1."
	cases := []struct {
		recipe Recipe
		resume bool
		want   []string
	}{
		{Pi, false, []string{"-p", "--session-id", id, "--tools", "read,grep,find,ls,bash", "--", prompt}},
		{Pi, true, []string{"-p", "--session-id", id, "--tools", "read,grep,find,ls,bash", "--", prompt}},
		{ClaudeCode, false, []string{
			"-p", prompt, "--session-id", id, "--permission-mode", "dontAsk", "--tools", "Read,Grep,Glob,Bash",
			"--allowedTools", "Read,Grep,Glob,Bash(hub *)",
		}},
		{ClaudeCode, true, []string{
			"-p", prompt, "--resume", id, "--permission-mode", "dontAsk", "--tools", "Read,Grep,Glob,Bash",
			"--allowedTools", "Read,Grep,Glob,Bash(hub *)",
		}},
	}
	for _, tc := range cases {
		if got := tc.recipe.Args(tc.resume, id, prompt); !slices.Equal(got, tc.want) {
			t.Errorf("%s resume=%v:\n got %q\nwant %q", tc.recipe.Harness, tc.resume, got, tc.want)
		}
	}
	if got := HarnessNames(); !slices.Equal(got, []string{"claude-code", "pi"}) {
		t.Errorf("harnesses: %v", got)
	}
}

func TestThePromptPointsAtTheThread(t *testing.T) {
	p := Prompt("msg_01jd7k6n9fexbr5q2w8y3zt4hq", "spc_01jd7k6n9fexbr5q2w8y3zt4hp")
	for _, want := range []string{"hub read msg_01jd7k6n9fexbr5q2w8y3zt4hq", "hub reply msg_01jd7k6n9fexbr5q2w8y3zt4hq", "reaches nobody", "talk mode"} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt lacks %q: %s", want, p)
		}
	}
}
