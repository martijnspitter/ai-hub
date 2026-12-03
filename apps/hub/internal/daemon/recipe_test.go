package daemon

import (
	"slices"
	"strings"
	"testing"
)

func TestRecipesStartAndResumeTheSessionInTalkMode(t *testing.T) {
	const id, prompt = "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "There's new activity in hub thread msg_1."
	piArgs := []string{"-p", "--session-id", id, "--no-mcp", "--no-extensions", "--tools", "read,grep,find,ls,bash", "--", prompt}
	cases := []struct {
		recipe Recipe
		resume bool
		want   []string
	}{
		{Pi, false, piArgs},
		{Pi, true, piArgs},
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

// Agents reach the hub through the hub CLI only (ADR-0029): a recipe loads no extension and no MCP tools, and pi's
// talk mode is the read-only tools plus bash, because pi can't limit bash to `hub` commands.
func TestRecipesReachTheHubThroughTheCLIOnly(t *testing.T) {
	for _, args := range [][]string{Pi.Start, Pi.Resume} {
		i := slices.Index(args, "--tools")
		if i < 0 || i+1 >= len(args) || args[i+1] != "read,grep,find,ls,bash" {
			t.Errorf("pi's talk mode tools: %q", args)
		}
		if slices.Contains(args, "-e") || slices.Contains(args, "--extension") || !slices.Contains(args, "--no-extensions") ||
			!slices.Contains(args, "--no-mcp") {
			t.Errorf("pi's talk mode loads an extension or MCP tools: %q", args)
		}
	}
}

func TestThePromptPointsAtTheThread(t *testing.T) {
	const thread, space = "msg_01jd7k6n9fexbr5q2w8y3zt4hq", "spc_01jd7k6n9fexbr5q2w8y3zt4hp"
	for _, recipe := range []Recipe{ClaudeCode, Pi} {
		p := recipe.Prompt(thread, space)
		for _, want := range []string{"`hub memory`", "`hub read " + thread + "`", "`hub reply " + thread + " - <<'EOF'`", "reaches nobody", "talk mode"} {
			if !strings.Contains(p, want) {
				t.Errorf("%s: the prompt lacks %q: %s", recipe.Harness, want, p)
			}
		}
	}
}
