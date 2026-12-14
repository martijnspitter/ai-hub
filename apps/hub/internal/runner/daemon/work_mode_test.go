package daemon_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// gitRepo is a git repo with one commit, as the home folder of a work session.
func gitRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=Anna", "-c", "user.email=anna@acme.test", "commit", "-q", "--allow-empty", "-m", "start"},
	} {
		if out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	return dir
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// tryGit is gitIn for polling: a git error is a result, not a failure. The daemon removes worktrees
// while a test polls, and git can fail mid-removal ("Invalid path .git/worktrees/…"): that is "not yet".
func tryGit(t *testing.T, dir string, args ...string) (string, bool) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err == nil
}

func allowAnyoneToWake(t *testing.T, owner *client.ClientWithResponses) {
	t.Helper()
	auto := client.WakeRuleAuto
	if resp, _ := owner.SetAgentPolicyWithResponse(context.Background(), &client.SetAgentPolicyParams{IdempotencyKey: uuid.NewString()},
		client.SetAgentPolicyRequest{WakeTalk: &auto}); resp.JSON200 == nil {
		t.Fatalf("set_agent_policy: %s", resp.Body)
	}
}

// The owner's own message is work mode: in a worktree of the home folder, with the owner's opted-in permission
// mode. Anyone else's message stays talk mode in the home folder, whatever the permission mode says (#171).
func TestTheOwnersMessageRunsInWorkModeInAWorktreeAndOthersStayInTalkMode(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	home, root := gitRepo(t), realTempDir(t)
	cfg := r.config(daemon.ClaudeCode)
	cfg.Home, cfg.WorktreeRoot, cfg.ClaudePermissionMode = home, root, daemon.PermissionBypassPermissions
	run(t, cfg)

	own := dm(t, r.anna, "anna/agent", "Fix the flaky sync test")
	eventually(t, "the agent answered Anna", func() bool {
		return len(r.turnsIn(t, own.ThreadId)) == 1 && len(agentReplies(t, r.anna, own.ThreadId)) == 1
	})
	work := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, own.ThreadId) })
	branch := "agent/" + own.ThreadId[len(own.ThreadId)-8:]
	if !strings.HasPrefix(work.Dir, root) || gitIn(t, work.Dir, "branch", "--show-current") != branch {
		t.Fatalf("the work turn ran in %q, want a worktree of %s on %s", work.Dir, home, branch)
	}
	if !slices.Contains(work.Args, "bypassPermissions") || slices.Contains(work.Args, "--tools") || slices.Contains(work.Args, "dontAsk") {
		t.Fatalf("work mode's arguments: %q", work.Args)
	}
	if want := cfg.Recipe.WorkPrompt(own.ThreadId, own.ChannelId, branch, daemon.FirstWake); work.Prompt != want {
		t.Fatalf("work mode's prompt: %q", work.Prompt)
	}
	if s := sessions(t, r.anna, own.ThreadId); len(s) != 1 || s[0].Mode != client.WakeModeWork {
		t.Fatalf("the session's mode: %+v", s)
	}

	// A follow-up resumes the work session in the same worktree.
	reply(t, r.anna, own.ThreadId, "And add a test for it")
	eventually(t, "the follow-up ran", func() bool { return len(r.turnsIn(t, own.ThreadId)) == 2 })
	if again := r.turnsIn(t, own.ThreadId)[1]; again.Dir != work.Dir || !again.Resumed || again.Session != work.Session {
		t.Fatalf("the follow-up's turn: %+v", again)
	}

	// Bob's message: talk mode, read-only flags, in the home folder, even though the permission mode is bypass.
	other := dm(t, r.bob, "anna/agent", "What does the sync job do?")
	eventually(t, "the agent answered Bob", func() bool {
		return len(r.turnsIn(t, other.ThreadId)) == 1 && len(agentReplies(t, r.bob, other.ThreadId)) == 1
	})
	talk := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, other.ThreadId) })
	if talk.Dir != home || !slices.Contains(talk.Args, "dontAsk") || slices.Contains(talk.Args, "bypassPermissions") ||
		slices.Contains(talk.Args, "acceptEdits") || !strings.Contains(talk.Prompt, "talk mode") {
		t.Fatalf("talk mode's turn: %+v", talk)
	}
	if s := sessions(t, r.anna, other.ThreadId); len(s) != 1 || s[0].Mode != client.WakeModeTalk {
		t.Fatalf("the session's mode: %+v", s)
	}
}

// Without a git repo as the home folder, a work session runs in the home folder itself.
func TestWorkModeRunsInTheHomeFolderWhenItIsNotAGitRepo(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg := r.config(daemon.Pi)
	cfg.WorktreeRoot = t.TempDir()
	run(t, cfg)
	own := dm(t, r.anna, "anna/agent", "Tidy the docs")
	eventually(t, "the agent answered", func() bool { return len(r.turnsIn(t, own.ThreadId)) == 1 })
	turn := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, own.ThreadId) })
	if turn.Dir != r.workdir || slices.Contains(turn.Args, "--no-mcp") || slices.Contains(turn.Args, "--tools") {
		t.Fatalf("pi's work turn: %+v", turn)
	}
}

// A work turn that was denied commands leaves its session waiting, with a note that lists them for the owner. A
// command with a secret-looking value is redacted by the hub (#184, ADR-0012).
func TestADeniedCommandInWorkModeLeavesTheSessionWaitingWithANote(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	cfg := r.config(daemon.ClaudeCode, `FAKE_HARNESS_STDOUT={"type":"result","permission_denials":[`+
		`{"tool_name":"Bash","tool_input":{"command":"make test"}},`+
		`{"tool_name":"Bash","tool_input":{"command":"git push https://x:`+token+`@github.com/acme/web-app"}}]}`)
	run(t, cfg)
	own := dm(t, r.anna, "anna/agent", "Run the tests")
	eventually(t, "the session waits", func() bool {
		s := sessions(t, r.anna, own.ThreadId)
		return len(s) == 1 && s[0].State == client.ThreadSessionStateWaiting && s[0].Note != nil
	})
	note := *waitFirst(t, "sessions", func() []client.ThreadSession { return sessions(t, r.anna, own.ThreadId) }).Note
	if !strings.Contains(note, "- Bash: make test") || strings.Contains(note, token) || !strings.Contains(note, "[redacted]") {
		t.Fatalf("the session's note: %q", note)
	}
}

// A finished work session's worktree goes when its branch is merged, unless the worktree has uncommitted changes.
func TestWorktreesOfFinishedSessionsAreCleanedUp(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	home, root := gitRepo(t), realTempDir(t)
	cfg := r.config(daemon.ClaudeCode)
	clk := newClock()
	cfg.Home, cfg.WorktreeRoot, cfg.FreshFor, cfg.Now = home, root, time.Hour, clk.Now
	stop := run(t, cfg)
	clean, dirty := dm(t, r.anna, "anna/agent", "First"), dm(t, r.anna, "anna/agent", "Second")
	eventually(t, "both turns ran", func() bool { return len(r.turns(t)) == 2 })
	stop()
	byThread := map[string]string{}
	for _, turn := range r.turns(t) {
		byThread[turn.Thread] = turn.Dir
	}
	if err := os.WriteFile(filepath.Join(byThread[dirty.ThreadId], "notes.txt"), []byte("wip"), 0o600); err != nil {
		t.Fatal(err)
	}
	clk.advance(2 * time.Hour) // the sessions sat idle past FreshFor: nobody resumes them
	run(t, cfg)
	eventually(t, "the finished session's worktree is gone", func() bool {
		_, err := os.Stat(byThread[clean.ThreadId])
		return os.IsNotExist(err)
	})
	if _, err := os.Stat(byThread[dirty.ThreadId]); err != nil {
		t.Fatalf("a worktree with changes was removed: %v", err)
	}
	eventually(t, "the merged branch is deleted", func() bool {
		out, ok := tryGit(t, home, "branch", "--list", "agent/*")
		return ok && !strings.Contains(out, clean.ThreadId[len(clean.ThreadId)-8:])
	})
}

func realTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
