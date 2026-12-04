package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A work session runs in its own git worktree of the home folder (#171), on a branch agent/<thread-short>, so
// parallel threads don't collide. Talk sessions read the home folder itself.

const branchPrefix = "agent/"

// threadShort is the part of a thread's id that names its branch and worktree: the id's last 8 characters.
func threadShort(threadID string) string {
	if len(threadID) <= 8 {
		return threadID
	}
	return threadID[len(threadID)-8:]
}

var unsafePath = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// worktreeRoot is the folder of the worktrees, with symlinks resolved as git reports paths (macOS: /var is
// /private/var), so paths compare equal.
func (d *Daemon) worktreeRoot() string {
	root := d.cfg.WorktreeRoot
	if root == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			cache = os.TempDir()
		}
		root = filepath.Join(cache, "ai-hub", "worktrees")
	}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		return real
	}
	return root
}

// worktreePath is the thread's worktree: stable across turns, so a resumed harness session finds its directory.
func (d *Daemon) worktreePath(threadID string) string {
	sum := sha256.Sum256([]byte(d.cfg.Home))
	name := unsafePath.ReplaceAllString(filepath.Base(d.cfg.Home), "_") + "-" + hex.EncodeToString(sum[:3]) + "-" + threadShort(threadID)
	return filepath.Join(d.worktreeRoot(), name)
}

func (d *Daemon) git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, text)
	}
	return text, nil
}

// isGitRepo is whether dir is the top of a git working tree (not a folder inside someone else's).
func (d *Daemon) isGitRepo(ctx context.Context, dir string) bool {
	top, err := d.git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return false
	}
	a, _ := filepath.EvalSymlinks(top)
	b, _ := filepath.EvalSymlinks(dir)
	return a == b
}

// worktree is where a work session for the thread runs, and its branch: the thread's worktree of the home folder,
// created on first use, when the home folder is a git repo; else the home folder itself, with no branch.
func (d *Daemon) worktree(ctx context.Context, threadID string) (dir, branch string, err error) {
	if !d.isGitRepo(ctx, d.cfg.Home) {
		return d.cfg.Home, "", nil
	}
	if err := os.MkdirAll(d.worktreeRoot(), 0o700); err != nil {
		return "", "", err
	}
	branch, dir = branchPrefix+threadShort(threadID), d.worktreePath(threadID)
	if _, err := os.Stat(dir); err == nil {
		return dir, branch, nil
	}
	if _, err := d.git(ctx, d.cfg.Home, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		_, err = d.git(ctx, d.cfg.Home, "worktree", "add", dir, branch)
		return dir, branch, err
	}
	_, err = d.git(ctx, d.cfg.Home, "worktree", "add", "-b", branch, dir)
	return dir, branch, err
}

// cleanWorktrees removes the worktrees of threads whose session has ended and no turn runs, when the worktree has
// no uncommitted changes and its branch is merged into the home folder's HEAD or its upstream is gone (deleted
// after a merge). It never touches anything outside the worktree root. Failures are logged and retried next time.
func (d *Daemon) cleanWorktrees(ctx context.Context) {
	if d.cfg.Home == "" || !d.isGitRepo(ctx, d.cfg.Home) {
		return
	}
	list, err := d.git(ctx, d.cfg.Home, "worktree", "list", "--porcelain")
	if err != nil {
		d.log.WarnContext(ctx, "couldn't list worktrees", "error", err)
		return
	}
	root := d.worktreeRoot() + string(filepath.Separator)
	live, err := d.liveThreads(ctx)
	if err != nil {
		d.log.WarnContext(ctx, "couldn't list sessions to clean worktrees", "error", err)
		return
	}
	mine := strings.TrimSuffix(filepath.Base(d.worktreePath("x")), "x") // the names of this home folder's worktrees
	var path string
	for _, line := range append(strings.Split(list, "\n"), "") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			path = strings.TrimPrefix(line, "worktree ")
		case strings.HasPrefix(line, "branch refs/heads/"):
			// Whatever the branch is called: a session may switch to its own (feat/187-…), the worktree is the thread's.
			branch := strings.TrimPrefix(line, "branch refs/heads/")
			name := filepath.Base(path)
			if strings.HasPrefix(path, root) && strings.HasPrefix(name, mine) && !live[strings.TrimPrefix(name, mine)] {
				d.cleanWorktree(ctx, path, branch)
			}
		}
	}
}

func (d *Daemon) cleanWorktree(ctx context.Context, path, branch string) {
	if status, err := d.git(ctx, path, "status", "--porcelain"); err != nil || status != "" {
		d.log.InfoContext(ctx, "keeping the worktree of a finished session: it has uncommitted changes", "path", path, "branch", branch)
		return
	}
	_, mergeErr := d.git(ctx, d.cfg.Home, "merge-base", "--is-ancestor", branch, "HEAD")
	track, _ := d.git(ctx, d.cfg.Home, "for-each-ref", "--format=%(upstream:track)", "refs/heads/"+branch)
	if mergeErr != nil && track != "[gone]" {
		d.log.InfoContext(ctx, "keeping the worktree of a finished session: its branch isn't merged into the home folder's HEAD and its upstream isn't gone (unpushed or unmerged work)", "path", path, "branch", branch)
		return
	}
	if _, err := d.git(ctx, d.cfg.Home, "worktree", "remove", path); err != nil {
		d.log.WarnContext(ctx, "couldn't remove a worktree", "path", path, "error", err)
		return
	}
	if _, err := d.git(ctx, d.cfg.Home, "branch", "-D", branch); err != nil {
		d.log.WarnContext(ctx, "couldn't delete a worktree's branch", "branch", branch, "error", err)
		return
	}
	d.log.Info("removed the worktree of a finished work session", "path", path, "branch", branch)
}

// liveThreads are the threads (by threadShort) that have a session that hasn't ended (or sat idle past FreshFor) or a turn that runs.
func (d *Daemon) liveThreads(ctx context.Context) (map[string]bool, error) {
	live := map[string]bool{}
	limit := 100
	var after *string
	for {
		resp, err := d.cfg.API.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{Limit: &limit, After: after})
		if err != nil {
			return nil, err
		}
		if resp.JSON200 == nil {
			return nil, problemError("list_thread_sessions", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
		}
		for _, s := range resp.JSON200.Data {
			if s.State == client.ThreadSessionStateIdle && time.Since(s.UpdatedAt) >= d.cfg.FreshFor {
				continue // never resumed again: the next turn starts a new session
			}
			live[threadShort(s.ThreadId)] = true
		}
		if resp.JSON200.NextCursor == nil || *resp.JSON200.NextCursor == "" {
			break
		}
		after = resp.JSON200.NextCursor
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for id := range d.threads {
		live[threadShort(id)] = true
	}
	return live, nil
}
