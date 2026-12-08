package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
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
func (w *worktrees) rootDir() string {
	root := w.root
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
	return d.wt.pathIn(d.homes()[0].Dir, threadID)
}

// worktreePathIn is the thread's worktree of the home folder dir: each home has its own names, so homes never share one.
func (w *worktrees) pathIn(dir, threadID string) string {
	sum := sha256.Sum256([]byte(dir))
	name := unsafePath.ReplaceAllString(filepath.Base(dir), "_") + "-" + hex.EncodeToString(sum[:3]) + "-" + threadShort(threadID)
	return filepath.Join(w.rootDir(), name)
}

func (w *worktrees) git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, text)
	}
	return text, nil
}

// isGitRepo is whether dir is the top of a git working tree (not a folder inside someone else's).
func (w *worktrees) isGitRepo(ctx context.Context, dir string) bool {
	top, err := w.git(ctx, dir, "rev-parse", "--show-toplevel")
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
	return d.wt.create(ctx, home.Dir, threadID)
}

// worktrees are the git worktrees of the daemon's work sessions: where they live, how they are made and cleaned. It
// owns the one lock of cleaning (#513) and nothing of the daemon's other state.
type worktrees struct {
	root string       // Config.WorktreeRoot: "" for the default
	log  *slog.Logger // where cleaning says what it did
	mu   sync.Mutex   // serializes clean: five callers, one cleaning at a time, across the homes
}

func (w *worktrees) create(ctx context.Context, home, threadID string) (dir, branch string, err error) {
	if !w.isGitRepo(ctx, home) {
		return home, "", nil
	}
	if err := os.MkdirAll(w.rootDir(), 0o700); err != nil {
		return "", "", err
	}
	branch, dir = branchPrefix+threadShort(threadID), w.pathIn(home, threadID)
	if _, err := os.Stat(dir); err == nil {
		return dir, branch, nil
	}
	if _, err := w.git(ctx, home, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		_, err = w.git(ctx, home, "worktree", "add", dir, branch)
		return dir, branch, err
	}
	_, err = w.git(ctx, home, "worktree", "add", "-b", branch, dir)
	return dir, branch, err
}

// cleanWorktrees cleans up after finished work sessions in every home (#518): see cleanHomeWorktrees.
func (d *Daemon) cleanWorktrees(ctx context.Context) {
	homes := d.homes()
	dirs := make([]string, len(homes))
	for i, h := range homes {
		dirs[i] = h.Dir
	}
	d.wt.clean(ctx, dirs, d.liveThreads)
}

// clean cleans the worktrees of each of these home folders, listing the live threads (once) only when one is a git repo.
func (w *worktrees) clean(ctx context.Context, homes []string, liveThreads func(context.Context) (map[string]bool, error)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var live map[string]bool
	for _, dir := range homes {
		if dir == "" || !w.isGitRepo(ctx, dir) {
			continue
		}
		if live == nil {
			var err error
			if live, err = liveThreads(ctx); err != nil {
				w.log.WarnContext(ctx, "couldn't list sessions to clean worktrees", "error", err)
				return
			}
		}
		w.cleanHomeWorktrees(ctx, dir, live)
	}
}

// cleanHomeWorktrees removes the worktrees of one home folder's threads whose session has ended and no turn runs,
// when the worktree has no uncommitted changes and its branch is merged into the home folder's HEAD or its upstream
// is gone (deleted after a merge). It never touches anything outside the worktree root, nor another home's
// worktrees. Failures are logged and retried next time.
func (w *worktrees) cleanHomeWorktrees(ctx context.Context, home string, live map[string]bool) {
	list, err := w.git(ctx, home, "worktree", "list", "--porcelain")
	if err != nil {
		w.log.WarnContext(ctx, "couldn't list worktrees", "error", err)
		return
	}
	root := w.rootDir() + string(filepath.Separator)
	mine := strings.TrimSuffix(filepath.Base(w.pathIn(home, "x")), "x") // the names of this home folder's worktrees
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
			w.cleanWorktree(ctx, home, path, branch)
		case detached && head != "":
			w.cleanDetachedWorktree(ctx, home, path, head)
		}
	}
}

// defaultRef is the remote's default branch (origin/main, via origin/HEAD), or "" when the home folder has none.
func (w *worktrees) defaultRef(ctx context.Context, home string) string {
	ref, err := w.git(ctx, home, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return ""
	}
	return ref
}

// reachable is whether commit is an ancestor of the home folder's HEAD or of the default branch.
func (w *worktrees) reachable(ctx context.Context, home, commit, def string) bool {
	for _, into := range []string{"HEAD", def} {
		if into == "" {
			continue
		}
		if _, err := w.git(ctx, home, "merge-base", "--is-ancestor", commit, into); err == nil {
			return true
		}
	}
	return false
}

// contentMerged is whether everything the branch changed is already on the default branch, as after a squash or
// rebase merge, which leaves different commits: merging the tip into the default branch (in memory, no checkout)
// must give exactly the default branch's tree. A later commit with real changes makes the trees differ, so it
// keeps the branch. A conflict, an old git without merge-tree --write-tree, or no default branch all mean "no".
func (w *worktrees) contentMerged(ctx context.Context, home, tip, def string) bool {
	if def == "" {
		return false
	}
	merged, err := w.git(ctx, home, "merge-tree", "--write-tree", def, tip)
	if err != nil {
		return false
	}
	want, err := w.git(ctx, home, "rev-parse", def+"^{tree}")
	return err == nil && merged == want
}

func (w *worktrees) cleanDetachedWorktree(ctx context.Context, home, path, head string) {
	if status, err := w.git(ctx, path, "status", "--porcelain"); err != nil || status != "" {
		w.log.InfoContext(ctx, "keeping the worktree of a finished session: it has uncommitted changes", "path", path, "head", head)
		return
	}
	if !w.reachable(ctx, home, head, w.defaultRef(ctx, home)) {
		w.log.InfoContext(ctx, "keeping the detached worktree of a finished session: its commit isn't merged", "path", path, "head", head)
		return
	}
	if _, err := w.git(ctx, home, "worktree", "remove", path); err != nil {
		w.log.WarnContext(ctx, "couldn't remove a worktree", "path", path, "error", err)
		return
	}
	w.log.Info("removed the detached worktree of a finished work session", "path", path, "head", head)
}

// cleanWorktree removes a finished session's clean worktree and its branch only when the branch's work is merged:
// reachable from the home folder's HEAD or the default branch, or (for a squash merge) when its upstream is gone
// and its content is already on the default branch. A gone upstream alone proves nothing: later local commits
// would be lost. Deleting uses git's safe -d; -D only follows a content check above, since git can't see a squash.
func (w *worktrees) cleanWorktree(ctx context.Context, home, path, branch string) {
	if status, err := w.git(ctx, path, "status", "--porcelain"); err != nil || status != "" {
		w.log.InfoContext(ctx, "keeping the worktree of a finished session: it has uncommitted changes", "path", path, "branch", branch)
		return
	}
	def := w.defaultRef(ctx, home)
	forceOK := false
	if !w.reachable(ctx, home, "refs/heads/"+branch, def) {
		track, _ := w.git(ctx, home, "for-each-ref", "--format=%(upstream:track)", "refs/heads/"+branch)
		if track != "[gone]" || !w.contentMerged(ctx, home, "refs/heads/"+branch, def) {
			w.log.InfoContext(ctx, "keeping the worktree of a finished session: its branch isn't merged into the home folder's HEAD or the default branch (unpushed or unmerged work)", "path", path, "branch", branch)
			return
		}
		forceOK = true
	}
	if _, err := w.git(ctx, home, "worktree", "remove", path); err != nil {
		w.log.WarnContext(ctx, "couldn't remove a worktree", "path", path, "error", err)
		return
	}
	if _, err := w.git(ctx, home, "branch", "-d", branch); err != nil {
		if !forceOK {
			w.log.InfoContext(ctx, "kept a worktree's branch: git refuses to delete it", "branch", branch, "path", path, "error", err)
			return
		}
		if _, err := w.git(ctx, home, "branch", "-D", branch); err != nil { // squash-merged: verified above
			w.log.WarnContext(ctx, "couldn't delete a worktree's branch", "branch", branch, "error", err)
			return
		}
	}
	w.log.Info("removed the worktree of a finished work session", "path", path, "branch", branch)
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
