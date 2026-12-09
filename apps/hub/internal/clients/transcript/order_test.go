package transcript

import "testing"

func call(name, arg string) Item { return Item{Kind: Tool, Name: name, Arg: arg} }

const reply = "hub reply msg_thread - <<'EOF'\nI'll fix it: edit invoice.go && make check > out.txt; rm -r build\nEOF"

// What counts as acting before saying what you'll do (#608): a file write or edit, a command that isn't read-only, a
// hub write; and never reading. The list is explicit, so each line of it is tested.
func TestActedBeforeSaying(t *testing.T) {
	t.Parallel()
	replyTo := []string{"msg_thread", "msg_trigger"}
	for name, c := range map[string]struct {
		items []Item
		tool  string // "" for no note
	}{
		"a reply first":                   {[]Item{call("Bash", reply), call("Edit", "x.go")}, ""},
		"an edit before the reply":        {[]Item{call("Edit", "x.go"), call("Bash", reply)}, "Edit"},
		"a write before the reply":        {[]Item{call("Write", "x.go"), call("Bash", reply)}, "Write"},
		"a multi-edit":                    {[]Item{call("MultiEdit", "x.go"), call("Bash", reply)}, "MultiEdit"},
		"only reading before the reply":   {[]Item{call("Read", "x.go"), call("Grep", "Round"), call("Glob", "*.go"), call("Bash", "hub read msg_thread"), call("Bash", reply)}, ""},
		"no reply and only reading":       {[]Item{call("Read", "x.go"), call("Bash", "git status")}, ""},
		"no reply and an edit":            {[]Item{call("Edit", "x.go")}, "Edit"},
		"a reply to the waking message":   {[]Item{call("Bash", "hub reply msg_trigger 'on it'"), call("Edit", "x.go")}, ""},
		"a reply elsewhere is posting":    {[]Item{call("Bash", "hub reply msg_other 'hi'"), call("Bash", reply)}, "Bash"},
		"a reply after cd and an echo":    {[]Item{call("Bash", "cd /work && echo hi | hub reply msg_thread -"), call("Edit", "x.go")}, ""},
		"a make before the reply":         {[]Item{call("Bash", "make check"), call("Bash", reply)}, "Bash"},
		"a make after a read in one line": {[]Item{call("Bash", "git status && make check"), call("Bash", reply)}, "Bash"},
		"a hub write before the reply":    {[]Item{call("Bash", "hub post dev 'new'"), call("Bash", reply)}, "Bash"},
		"a swarm before the reply":        {[]Item{call("Bash", "hub swarm start --from-file plan.md"), call("Bash", reply)}, "Bash"},
		"a thinking-only turn":            {[]Item{{Kind: Assistant, Text: "hm"}}, ""},
		"an unknown tool is no action":    {[]Item{call("Frobnicate", "x"), call("Bash", reply)}, ""},
	} {
		tool, acted := ActedBeforeSaying(c.items, "msg_thread", replyTo)
		if acted != (c.tool != "") || tool != c.tool {
			t.Errorf("%s: %q, %v; want %q", name, tool, acted, c.tool)
		}
	}
}

// A reply to another message of the thread is saying it too: `hub reply` prints the thread it replied in, and that
// output, not the id the command names, says where it went. Without output the named ids are all there is.
func TestAReplyToAnotherMessageOfTheThreadSaysIt(t *testing.T) {
	t.Parallel()
	replyTo := []string{"msg_thread", "msg_trigger"}
	cmd := "hub reply msg_inside 'on it'"
	res := func(text string, isErr bool) Item { return Item{Kind: Result, Text: text, IsErr: isErr} }
	for name, c := range map[string]struct {
		items []Item
		tool  string
	}{
		"the thread in the output":      {[]Item{call("Read", "x"), call("Bash", cmd), call("Edit", "x.go"), res("ok", false), res("Replied in thread msg_thread as Alfred", false), res("ok", false)}, ""},
		"the thread in the json output": {[]Item{call("Bash", cmd), res(`{"id":"msg_new","thread_id":"msg_thread"}`, false), call("Edit", "x.go"), res("ok", false)}, ""},
		"another thread in the output":  {[]Item{call("Bash", cmd), res("Replied in thread msg_other as Alfred", false), call("Edit", "x.go"), res("ok", false)}, "Bash"},
		"a failed reply":                {[]Item{call("Bash", cmd), res("error: msg_thread not found", true), call("Edit", "x.go")}, "Bash"},
		"no output recorded":            {[]Item{call("Bash", cmd)}, "Bash"},
	} {
		tool, acted := ActedBeforeSaying(c.items, "msg_thread", replyTo)
		if acted != (c.tool != "") || tool != c.tool {
			t.Errorf("%s: %q, %v; want %q", name, tool, acted, c.tool)
		}
	}
}

func TestCommandsThatOnlyReadNeverCount(t *testing.T) {
	t.Parallel()
	replyTo := []string{"msg_thread"}
	for _, cmd := range []string{
		"git status", "git -C /work/x log --oneline -5", "git diff main...HEAD | head -50", "git branch -a", "git branch --show-current", "git stash list",
		"git remote -v", "git worktree list", "gh pr view 12", "gh pr checks 12 --watch", "gh issue list --label bug", "gh api repos/acme/web-app/pulls/1",
		"ls -la && pwd", "cat billing/invoice.go | wc -l", "grep -rn Round . 2>/dev/null", "rg Round", "find . -name '*.go'", "sed -n '1,20p' x.go",
		"echo \"a; rm b\"", "echo hi 2>&1", "FOO=1 cat x", "cat $(git rev-parse --show-toplevel)/go.mod", "hub read msg_thread --new", "hub inbox", "hub memory",
		"hub overview msg_thread", "hub sessions", "hub session tail ses_1", "hub swarm status", "hub ask show ask_1", "hub whoami", "hub skill wait",
		"hub read msg_thread\nhub memory", "test -f x && echo yes",
	} {
		if tool, acted := ActedBeforeSaying([]Item{call("Bash", cmd)}, "msg_thread", replyTo); acted {
			t.Errorf("%q counted as acting (%s)", cmd, tool)
		}
	}
	for _, cmd := range []string{
		"make check", "go test ./...", "rm x", "mv a b", "cp a b", "touch x", "mkdir x", "git commit -m x", "git push", "git checkout -b x", "git branch x", "git branch -d x",
		"git stash", "git stash pop", "git add .", "git config user.name x", "gh pr create --fill", "gh pr merge 1", "gh api -X POST repos/x", "gh issue comment 1 -b x",
		"echo x > file", "echo x >> file", "cat a | tee b", "sed -i s/a/b/ x", "find . -delete", "find . -exec rm {} ;", "npm install", "hub post dev x", "hub react msg_1 ✅",
		"hub handoff x", "hub memory add x", "hub overview set msg_thread", "hub channels create x", "hub sessions restart msg_thread", "cat $(rm x)", "echo `touch x`",
		"curl -o x http://example.test", "python script.py", "./run.sh", "cd /work && make",
	} {
		if _, acted := ActedBeforeSaying([]Item{call("Bash", cmd)}, "msg_thread", replyTo); !acted {
			t.Errorf("%q didn't count as acting", cmd)
		}
	}
}

// A heredoc's body is the text of a reply, not commands: a plan that mentions rm and && isn't acting.
func TestAReplysMarkdownIsNotRead(t *testing.T) {
	t.Parallel()
	if tool, acted := ActedBeforeSaying([]Item{call("Bash", reply), call("Edit", "x.go")}, "msg_thread", []string{"msg_thread"}); acted {
		t.Fatalf("the reply's body was read as commands: %s", tool)
	}
}

// Both harnesses' transcripts give items, and the turn is what was added since the offset.
func TestItemsSinceReadsOnlyWhatATurnAdded(t *testing.T) {
	t.Parallel()
	for harness, path := range map[string]string{HarnessPi: "testdata/pi.jsonl", HarnessClaudeCode: "testdata/claude.jsonl"} {
		all, err := ItemsSince(harness, path, 0)
		if err != nil || len(all) == 0 {
			t.Fatalf("%s: %v %d", harness, err, len(all))
		}
		if rest, err := ItemsSince(harness, path, Size(path)); err != nil || len(rest) != 0 {
			t.Fatalf("%s from the end: %v %d", harness, err, len(rest))
		}
		// The recorded turn reads, edits a file and runs make, and never replies into the thread.
		if tool, acted := ActedBeforeSaying(all, "msg_example1", []string{"msg_example1"}); !acted || (tool != "Bash" && tool != "Edit") {
			t.Errorf("%s: %q %v", harness, tool, acted)
		}
	}
	if Size("testdata/nothing.jsonl") != 0 || Size("") != 0 {
		t.Fatal("the size of no file isn't 0")
	}
}
