package daemon_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// blockWorktrees makes creating the worktree root fail (a file sits where the folder should be); the returned func
// clears the blocker. The worktree never gets created, so the harness never starts (#481).
func blockWorktrees(t *testing.T, root string) (unblock func()) {
	t.Helper()
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root, []byte("in the way"), 0o600); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(root); err != nil {
			t.Fatal(err)
		}
	}
}

// Given a thread's first turn, when the worktree can't be created, then its session ends (the harness never saw its
// id, so resuming it would fail for good) and the next turn starts a fresh one.
func TestAFailedWorktreeOnTheFirstTurnEndsItsSession(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	root := filepath.Join(realTempDir(t), "worktrees")
	unblock := blockWorktrees(t, root)
	cfg := r.config(daemon.ClaudeCode)
	cfg.Home, cfg.WorktreeRoot = gitRepo(t), root
	run(t, cfg)

	m := dm(t, r.anna, "anna/agent", "Fix the flaky sync test")
	eventually(t, "the session ended", func() bool {
		return len(sessions(t, r.anna, m.ThreadId, client.ThreadSessionStateEnded)) > 0
	})
	if idle := sessions(t, r.anna, m.ThreadId, client.ThreadSessionStateIdle); len(idle) != 0 {
		t.Fatalf("a session that never started its harness was left idle: %+v", idle)
	}
	if turns := r.turnsIn(t, m.ThreadId); len(turns) != 0 {
		t.Fatalf("the harness ran: %+v", turns)
	}

	unblock()
	reply(t, r.anna, m.ThreadId, "Try again")
	eventually(t, "a fresh session took the turn", func() bool { return len(r.turnsIn(t, m.ThreadId)) >= 1 })
	for _, turn := range r.turnsIn(t, m.ThreadId) {
		if turn.Resumed {
			t.Fatalf("the turn resumed a session the harness never created: %+v", turn)
		}
	}
}

// Given a session that really exists, when a later turn fails before its harness starts, then it stays resumable.
func TestAFailedWorktreeOnAResumedSessionKeepsItResumable(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	root := filepath.Join(realTempDir(t), "worktrees")
	cfg := r.config(daemon.ClaudeCode)
	cfg.Home, cfg.WorktreeRoot = gitRepo(t), root
	run(t, cfg)

	m := dm(t, r.anna, "anna/agent", "Fix the flaky sync test")
	eventually(t, "the first turn ran", func() bool { return len(r.turnsIn(t, m.ThreadId)) == 1 })
	eventually(t, "the session is idle", func() bool {
		return len(sessions(t, r.anna, m.ThreadId, client.ThreadSessionStateIdle)) == 1
	})
	first := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, m.ThreadId) })

	// The worktree is gone and can't be made again.
	if out, err := os.ReadDir(root); err != nil || len(out) == 0 {
		t.Fatalf("no worktree: %v", err)
	}
	gitIn(t, cfg.Home, "worktree", "remove", "--force", filepath.Join(root, mustOne(t, root)))
	blockWorktrees(t, root)
	reply(t, r.anna, m.ThreadId, "And add a test for it")
	// Retries keep failing; the session must never end.
	eventually(t, "the failed turn was released", func() bool {
		return len(r.turnsIn(t, m.ThreadId)) == 1 && len(sessions(t, r.anna, m.ThreadId)) == 1
	})
	if s := sessions(t, r.anna, m.ThreadId); s[0].ResumeId != first.Session || s[0].State == client.ThreadSessionStateEnded {
		t.Fatalf("the resumed session after a failed turn: %+v", s)
	}
}

func mustOne(t *testing.T, root string) string {
	t.Helper()
	ents, err := os.ReadDir(root)
	if err != nil || len(ents) != 1 {
		t.Fatalf("worktrees in %s: %v %v", root, ents, err)
	}
	return ents[0].Name()
}
