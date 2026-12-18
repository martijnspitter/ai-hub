package daemon

import (
	"slices"
	"strings"
	"testing"
)

func TestRecipesStartAndResumeTheSessionInTalkMode(t *testing.T) {
	t.Parallel()
	const id, prompt = "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "There's new activity in hub thread msg_1."
	piArgs := []string{"-p", "--mode", "json", "--session-id", id, "--no-mcp", "--no-extensions", "--tools", "read,grep,find,ls,bash", "--", prompt}
	cases := []struct {
		recipe Recipe
		resume bool
		want   []string
	}{
		{Pi, false, piArgs},
		{Pi, true, piArgs},
		{ClaudeCode, false, []string{
			"-p", prompt, "--session-id", id, "--permission-mode", "dontAsk", "--tools", "Read,Grep,Glob,Bash",
			"--allowedTools", "Read,Grep,Glob,Bash(hub *)", "--disallowedTools", "Bash(hub swarm *)",
		}},
		{ClaudeCode, true, []string{
			"-p", prompt, "--resume", id, "--permission-mode", "dontAsk", "--tools", "Read,Grep,Glob,Bash",
			"--allowedTools", "Read,Grep,Glob,Bash(hub *)", "--disallowedTools", "Bash(hub swarm *)",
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
	t.Parallel()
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
	t.Parallel()
	const thread, space = "msg_01jd7k6n9fexbr5q2w8y3zt4hq", "spc_01jd7k6n9fexbr5q2w8y3zt4hp"
	for _, recipe := range []Recipe{ClaudeCode, Pi} {
		p := recipe.Prompt(thread, space, FirstWake)
		for _, want := range []string{"`hub memory`", "`hub read " + thread + "`", "`hub reply " + thread + " - <<'EOF'`", "reaches nobody", "talk mode"} {
			if !strings.Contains(p, want) {
				t.Errorf("%s: the prompt lacks %q: %s", recipe.Harness, want, p)
			}
		}
	}
}

func TestWorkModeRecipes(t *testing.T) {
	t.Parallel()
	const id, prompt = "3f0c2a8e-6b1d-4c57-9a2e-0d4b7e1f5c93", "go"
	cases := []struct {
		recipe Recipe
		resume bool
		mode   string
		want   []string
	}{
		{Pi, false, "", []string{"-p", "--mode", "json", "--session-id", id, "--", prompt}},
		{Pi, true, PermissionBypassPermissions, []string{"-p", "--mode", "json", "--session-id", id, "--", prompt}},
		{ClaudeCode, false, "", []string{"-p", prompt, "--session-id", id, "--permission-mode", "acceptEdits", "--allowedTools", "Bash(hub *)", "--output-format", "json"}},
		{ClaudeCode, true, PermissionBypassPermissions, []string{"-p", prompt, "--resume", id, "--permission-mode", "bypassPermissions", "--allowedTools", "Bash(hub *)", "--output-format", "json"}},
	}
	for _, tc := range cases {
		if got := tc.recipe.WorkArgs(tc.resume, id, prompt, tc.mode); !slices.Equal(got, tc.want) {
			t.Errorf("%s resume=%v mode=%q:\n got %q\nwant %q", tc.recipe.Harness, tc.resume, tc.mode, got, tc.want)
		}
	}
	// Talk mode's arguments never take a permission mode.
	for _, a := range slices.Concat(ClaudeCode.Start, ClaudeCode.Resume, Pi.Start, Pi.Resume) {
		if strings.Contains(a, "{permission_mode}") || a == PermissionAcceptEdits || a == PermissionBypassPermissions {
			t.Errorf("a talk mode argument takes a permission mode: %q", a)
		}
	}
	p := ClaudeCode.WorkPrompt("msg_1", "spc_1", "agent/abcd1234", FirstWake)
	for _, want := range []string{"work mode", "agent/abcd1234", "pull request", "link card"} {
		if !strings.Contains(p, want) {
			t.Errorf("the work prompt lacks %q: %s", want, p)
		}
	}
}

func TestPermissionDenialsListTheDeniedCommands(t *testing.T) {
	t.Parallel()
	obj := `{"type":"result","permission_denials":[{"tool_name":"Bash","tool_input":{"command":"make test"}},{"tool_name":"Write","tool_input":{}}]}`
	for _, out := range []string{obj, `[{"type":"system"},` + obj + `]`} {
		if got := permissionDenials([]byte(out)); !slices.Equal(got, []string{"Bash: make test", "Write"}) {
			t.Errorf("denials of %s: %q", out, got)
		}
	}
	for _, out := range []string{"", "plain text", `{"type":"result"}`} {
		if got := permissionDenials([]byte(out)); len(got) != 0 {
			t.Errorf("denials of %q: %q", out, got)
		}
	}
}

func TestDeniedNoteListsTheCommandsOnOneLineEach(t *testing.T) {
	t.Parallel()
	got := deniedNote([]string{"Bash: make\ttest\n  now", "Write"})
	for _, want := range []string{"denied these commands", "- Bash: make test now", "- Write"} {
		if !strings.Contains(got, want) {
			t.Errorf("the note lacks %q: %q", want, got)
		}
	}
	var many []string
	for i := 0; i < 25; i++ {
		many = append(many, "Bash: x")
	}
	if got := deniedNote(many); !strings.Contains(got, "… and 15 more") || strings.Count(got, "\n") > 11 {
		t.Errorf("a long list isn't cut: %q", got)
	}
}

func TestThePromptSaysHowToReadByHowTheSessionStarts(t *testing.T) {
	t.Parallel()
	const thread, space = "msg_01jd7k6n9fexbr5q2w8y3zt4hq", "spc_01jd7k6n9fexbr5q2w8y3zt4hp"
	read := "`hub read " + thread
	cases := []struct {
		kind   PromptKind
		has    []string
		hasNot []string
	}{
		{FirstWake, []string{"`hub memory`", read + "`"}, []string{"--new", "--tail"}},
		{Resumed, []string{read + " --new`"}, []string{"--tail", "`hub memory`"}},
		{NewOnOngoing, []string{"new session for an ongoing thread", "`hub memory`", read + " --tail 40`", "--after", "open asks"}, []string{"--new"}},
	}
	for _, tc := range cases {
		for _, p := range []string{Pi.Prompt(thread, space, tc.kind), ClaudeCode.WorkPrompt(thread, space, "agent/x", tc.kind)} {
			for _, w := range tc.has {
				if !strings.Contains(p, w) {
					t.Errorf("kind %d: the prompt lacks %q: %s", tc.kind, w, p)
				}
			}
			for _, w := range tc.hasNot {
				if strings.Contains(p, w) {
					t.Errorf("kind %d: the prompt has %q: %s", tc.kind, w, p)
				}
			}
			if !strings.Contains(p, "`hub reply "+thread+" - <<'EOF'`") {
				t.Errorf("kind %d: no reply instruction: %s", tc.kind, p)
			}
		}
	}
}

// Every wake prompt depends on `hub`, so work mode never depends on the owner's own rules (#819): `Bash(hub *)` is always allowed,
// next to them (--allowedTools adds, it doesn't replace) and in every permission mode, for a start and a resume.
func TestClaudeCodeWorkModeAlwaysAllowsHub(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"", PermissionAcceptEdits, PermissionBypassPermissions} {
		for _, resume := range []bool{false, true} {
			args := ClaudeCode.WorkArgs(resume, "id", "go", mode)
			i := slices.Index(args, "--allowedTools")
			if i < 0 || i+1 >= len(args) || args[i+1] != "Bash(hub *)" {
				t.Errorf("work mode (resume=%v, mode=%q) doesn't allow `Bash(hub *)`: %q", resume, mode, args)
			}
			if slices.Contains(args, "--tools") || slices.Contains(args, "--disallowedTools") {
				t.Errorf("work mode restricts the harness's tools: %q", args)
			}
		}
	}
}

func TestTheBuiltInRecipesCanRunHubInEveryMode(t *testing.T) {
	t.Parallel()
	for name, r := range Recipes {
		if got := r.ModesWithoutHub(); len(got) != 0 {
			t.Errorf("%s can't run hub in: %v", name, got)
		}
	}
}

func TestARecipeWhoseFlagsCantRunHubIsFound(t *testing.T) {
	t.Parallel()
	const prompt = "{prompt}"
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"talk mode today", ClaudeCode.Start, true},
		{"allowed after others", []string{"-p", prompt, "--allowedTools", "Read,Grep,Bash(hub *)"}, true},
		{"all of bash", []string{"-p", prompt, "--allowedTools", "Bash"}, true},
		{"nothing allowed", []string{"-p", prompt, "--permission-mode", "acceptEdits", "--output-format", "json"}, false},
		{"another command allowed", []string{"-p", prompt, "--allowedTools", "Bash(git status)", "--output-format", "json"}, false},
		{"bypass allows everything", []string{"-p", prompt, "--permission-mode", "bypassPermissions"}, true},
		{"bash isn't a tool", []string{"-p", prompt, "--tools", "Read,Grep", "--allowedTools", "Bash(hub *)"}, false},
		{"hub is disallowed", []string{"-p", prompt, "--allowedTools", "Bash(hub *)", "--disallowedTools", "Bash(hub *)"}, false},
		{"only hub swarm is disallowed", []string{"-p", prompt, "--allowedTools", "Bash(hub *)", "--disallowedTools", "Bash(hub swarm *)"}, true},
	}
	for _, tc := range cases {
		if got := claudeRunsHub(tc.args); got != tc.want {
			t.Errorf("%s: claudeRunsHub(%q) = %v", tc.name, tc.args, got)
		}
	}
	// A recipe built from the old work-mode flags is reported by mode, a start and a resume apart.
	old := ClaudeCode
	old.WorkStart = []string{"-p", "{prompt}", "--session-id", "{session}", "--permission-mode", "{permission_mode}", "--output-format", "json"}
	if got := old.ModesWithoutHub(); !slices.Equal(got, []string{"work mode"}) {
		t.Errorf("modes without hub: %v", got)
	}
}

func TestACommandPromptNamesTheInvocationAndHowToAnswer(t *testing.T) {
	t.Parallel()
	frame := CommandFrame{Thread: "msg_1", Command: "hub/decide", Invocation: "cmi_01abc", Invoker: "Anna", FromHub: true, HasOutput: true, Instructions: "Decide."}
	p := ClaudeCode.CommandPrompt(frame)
	for _, want := range []string{
		"Your invocation is `cmi_01abc`", "`hub command result cmi_01abc --from-file -`", "`hub command context`",
		"If the hub refuses the card", "`hub reply msg_1 - <<'EOF'`", "Decide.",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("a command with an output: the prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "Post the result in the thread with `hub reply") || strings.Contains(p, "environment variable") {
		t.Errorf("a command with an output is told to reply, or to read the environment:\n%s", p)
	}
	frame.HasOutput = false
	p = ClaudeCode.CommandPrompt(frame)
	if !strings.Contains(p, "Post the result in the thread with `hub reply msg_1 - <<'EOF'`") || strings.Contains(p, "hub command result") {
		t.Errorf("a command without an output answers with hub reply:\n%s", p)
	}
}
