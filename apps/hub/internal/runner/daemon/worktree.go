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
	return d.worktreePathIn(d.homes()[0].Dir, threadID)
}

// worktreePathIn is the thread's worktree of the home folder dir: each home has its own names, so homes never share one.
func (d *Daemon) worktreePathIn(dir, threadID string) string {
	sum := sha256.Sum256([]byte(dir))
	name := unsafePath.ReplaceAllString(filepath.Base(dir), "_") + "-" + hex.EncodeToString(sum[:3]) + "-" + threadShort(threadID)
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
func (d *Daemon) worktree(ctx context.Context, home Home, threadID string) (dir, branch string, err error) {
	if !d.isGitRepo(ctx, home.Dir) {
		return home.Dir, "", nil
	}
	if err := os.MkdirAll(d.worktreeRoot(), 0o700); err != nil {
		return "", "", err
	}
	branch, dir = branchPrefix+threadShort(threadID), d.worktreePathIn(home.Dir, threadID)
	if _, err := os.Stat(dir); err == nil {
		return dir, branch, nil
	}
	if _, err := d.git(ctx, home.Dir, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		_, err = d.git(ctx, home.Dir, "worktree", "add", dir, branch)
		return dir, branch, err
	}
	_, err = d.git(ctx, home.Dir, "worktree", "add", "-b", branch, dir)
	return dir, branch, err
}

// cleanWorktrees cleans up after finished work sessions in every home (#518): see cleanHomeWorktrees.
func (d *Daemon) cleanWorktrees(ctx context.Context) {
	d.cleanMu.Lock() // five callers: one cleaning at a time, across the homes
	defer d.cleanMu.Unlock()
	var live map[string]bool
	for _, h := range d.homes() {
		if h.Dir == "" || !d.isGitRepo(ctx, h.Dir) {
			continue
		}
		if live == nil {
			var err error
			if live, err = d.liveThreads(ctx); err != nil {
				d.log.WarnContext(ctx, "couldn't list sessions to clean worktrees", "error", err)
				return
			}
		}
		d.cleanHomeWorktrees(ctx, h.Dir, live)
	}
}

// cleanHomeWorktrees removes the worktrees of one home folder's threads whose session has ended and no turn runs,
// when the worktree has no uncommitted changes and its branch is merged into the home folder's HEAD or its upstream
// is gone (deleted after a merge). It never touches anything outside the worktree root, nor another home's
// worktrees. Failures are logged and retried next time.
func (d *Daemon) cleanHomeWorktrees(ctx context.Context, home string, live map[string]bool) {
	list, err := d.git(ctx, home, "worktree", "list", "--porcelain")
	if err != nil {
		d.log.WarnContext(ctx, "couldn't list worktrees", "error", err)
		return
	}
	root := d.worktreeRoot() + string(filepath.Separator)
	mine := strings.TrimSuffix(filepath.Base(d.worktreePathIn(home, "x")), "x") // the names of this home folder's worktrees
	// One block per worktree: "worktree <path>", "HEAD <sha>", then "branch refs/heads/<b>" or "detached".
	for _, block := range strings.Split(list, "\n\n") {
		var path, head, branch string
		detached := false
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "worktree "):
				path = strings.TrimPrefix(line, "worktree ")
			case strings.HasPrefix(line, "HEAD "):
				head = strings.TrimPrefix(line, "HEAD ")
			case strings.HasPrefix(line, "branch refs/heads/"):
				// Whatever the branch is called: a session may switch to its own (feat/187-…), the worktree is the thread's.
				branch = strings.TrimPrefix(line, "branch refs/heads/")
			case line == "detached":
				detached = true
			}
		}
		name := filepath.Base(path)
		if path == "" || !strings.HasPrefix(path, root) || !strings.HasPrefix(name, mine) || live[strings.TrimPrefix(name, mine)] {
			continue
		}
		switch {
		case branch != "":
			d.cleanWorktree(ctx, home, path, branch)
		case detached && head != "":
			d.cleanDetachedWorktree(ctx, home, path, head)
		}
	}
}

// defaultRef is the remote's default branch (origin/main, via origin/HEAD), or "" when the home folder has none.
func (d *Daemon) defaultRef(ctx context.Context, home string) string {
	ref, err := d.git(ctx, home, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return ""
	}
	return ref
}

// reachable is whether commit is an ancestor of the home folder's HEAD or of the default branch.
func (d *Daemon) reachable(ctx context.Context, home, commit, def string) bool {
	for _, into := range []string{"HEAD", def} {
		if into == "" {
			continue
		}
		if _, err := d.git(ctx, home, "merge-base", "--is-ancestor", commit, into); err == nil {
			return true
		}
	}
	return false
}

// contentMerged is whether everything the branch changed is already on the default branch, as after a squash or
// rebase merge, which leaves different commits: merging the tip into the default branch (in memory, no checkout)
// must give exactly the default branch's tree. A later commit with real changes makes the trees differ, so it
// keeps the branch. A conflict, an old git without merge-tree --write-tree, or no default branch all mean "no".
func (d *Daemon) contentMerged(ctx context.Context, home, tip, def string) bool {
	if def == "" {
		return false
	}
	merged, err := d.git(ctx, home, "merge-tree", "--write-tree", def, tip)
	if err != nil {
		return false
	}
	want, err := d.git(ctx, home, "rev-parse", def+"^{tree}")
	return err == nil && merged == want
}

func (d *Daemon) cleanDetachedWorktree(ctx context.Context, home, path, head string) {
	if status, err := d.git(ctx, path, "status", "--porcelain"); err != nil || status != "" {
		d.log.InfoContext(ctx, "keeping the worktree of a finished session: it has uncommitted changes", "path", path, "head", head)
		return
	}
	if !d.reachable(ctx, home, head, d.defaultRef(ctx, home)) {
		d.log.InfoContext(ctx, "keeping the detached worktree of a finished session: its commit isn't merged", "path", path, "head", head)
		return
	}
	if _, err := d.git(ctx, home, "worktree", "remove", path); err != nil {
		d.log.WarnContext(ctx, "couldn't remove a worktree", "path", path, "error", err)
		return
	}
	d.log.Info("removed the detached worktree of a finished work session", "path", path, "head", head)
}

// cleanWorktree removes a finished session's clean worktree and its branch only when the branch's work is merged:
// reachable from the home folder's HEAD or the default branch, or (for a squash merge) when its upstream is gone
// and its content is already on the default branch. A gone upstream alone proves nothing: later local commits
// would be lost. Deleting uses git's safe -d; -D only follows a content check above, since git can't see a squash.
func (d *Daemon) cleanWorktree(ctx context.Context, home, path, branch string) {
	if status, err := d.git(ctx, path, "status", "--porcelain"); err != nil || status != "" {
		d.log.InfoContext(ctx, "keeping the worktree of a finished session: it has uncommitted changes", "path", path, "branch", branch)
		return
	}
	def := d.defaultRef(ctx, home)
	forceOK := false
	if !d.reachable(ctx, home, "refs/heads/"+branch, def) {
		track, _ := d.git(ctx, home, "for-each-ref", "--format=%(upstream:track)", "refs/heads/"+branch)
		if track != "[gone]" || !d.contentMerged(ctx, home, "refs/heads/"+branch, def) {
			d.log.InfoContext(ctx, "keeping the worktree of a finished session: its branch isn't merged into the home folder's HEAD or the default branch (unpushed or unmerged work)", "path", path, "branch", branch)
			return
		}
		forceOK = true
	}
	if _, err := d.git(ctx, home, "worktree", "remove", path); err != nil {
		d.log.WarnContext(ctx, "couldn't remove a worktree", "path", path, "error", err)
		return
	}
	if _, err := d.git(ctx, home, "branch", "-d", branch); err != nil {
		if !forceOK {
			d.log.InfoContext(ctx, "kept a worktree's branch: git refuses to delete it", "branch", branch, "path", path, "error", err)
			return
		}
		if _, err := d.git(ctx, home, "branch", "-D", branch); err != nil { // squash-merged: verified above
			d.log.WarnContext(ctx, "couldn't delete a worktree's branch", "branch", branch, "error", err)
			return
		}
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
