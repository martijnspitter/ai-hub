package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRecipesStartAndResumeTheSessionInTalkMode(t *testing.T) {
	const id, prompt = "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "There's new activity in hub thread msg_1."
	pi := Pi
	pi.Extension = "/home/anna/.local/share/ai-hub/pi-hub-bridge"
	piArgs := []string{
		"-p", "--session-id", id, "-e", pi.Extension, "--no-mcp",
		"--tools", "read,grep,find,ls,hub_read,hub_reply,hub_post,hub_dm,hub_inbox", "--", prompt,
	}
	cases := []struct {
		recipe Recipe
		resume bool
		want   []string
	}{
		{pi, false, piArgs},
		{pi, true, piArgs},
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

// pi can't limit bash to `hub` commands, so pi's talk mode has no bash at all (#127): its hub tools come from the
// bridge.
func TestPiTalkModeHasNoBash(t *testing.T) {
	for _, args := range [][]string{Pi.Start, Pi.Resume} {
		i := slices.Index(args, "--tools")
		if i < 0 || i+1 >= len(args) {
			t.Fatalf("pi runs without a tool allowlist: %q", args)
		}
		for tool := range strings.SplitSeq(args[i+1], ",") {
			if tool == "bash" || strings.Contains(tool, "*") || !slices.Contains(append([]string{"read", "grep", "find", "ls"}, Pi.HubTools...), tool) {
				t.Errorf("pi's talk mode allows %q: %q", tool, args)
			}
		}
		if !slices.Contains(args, "--no-mcp") || !slices.Contains(args, "{extension}") {
			t.Errorf("pi's talk mode keeps MCP tools or doesn't load the bridge: %q", args)
		}
	}
}

func TestThePromptPointsAtTheThread(t *testing.T) {
	const thread, space = "msg_01jd7k6n9fexbr5q2w8y3zt4hq", "spc_01jd7k6n9fexbr5q2w8y3zt4hp"
	for recipe, wants := range map[*Recipe][]string{
		&ClaudeCode: {"hub read " + thread, "hub reply " + thread},
		&Pi:         {"the hub_read tool (ref " + thread + ")", "the hub_reply tool (thread " + thread + ")"},
	} {
		p := recipe.Prompt(thread, space)
		for _, want := range append(wants, "reaches nobody", "talk mode") {
			if !strings.Contains(p, want) {
				t.Errorf("%s: the prompt lacks %q: %s", recipe.Harness, want, p)
			}
		}
		if recipe.Harness == "pi" && strings.Contains(p, "`hub ") {
			t.Errorf("pi has no shell, but its prompt names the hub CLI: %s", p)
		}
	}
}

// hub daemon runs pi only with a bridge that provides the hub tools: the repository's bridge does; a missing
// bridge, or one from before #127, doesn't.
func TestPiNeedsABridgeWithTheHubTools(t *testing.T) {
	repoBridge := filepath.Join("..", "..", "..", "..", "packages", "pi-hub-bridge")
	dir, err := Pi.CheckBridge(repoBridge)
	if err != nil || !filepath.IsAbs(dir) {
		t.Fatalf("the repository's bridge: %q %v", dir, err)
	}

	old := t.TempDir()
	if err := os.WriteFile(filepath.Join(old, "package.json"), []byte(`{"name":"@ai-hub/pi-hub-bridge","version":"0.1.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{old, filepath.Join(t.TempDir(), "missing")} {
		if _, err := Pi.CheckBridge(d); !errors.Is(err, ErrBridgeLacksTools) {
			t.Errorf("bridge %s: %v", d, err)
		}
	}
}
