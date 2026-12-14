package daemon

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=Anna", "-c", "user.email=anna@acme.test", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

type cleanRig struct {
	d    *Daemon
	home string
	root string
}

// newCleanRig is a home folder cloned from an origin whose main has one commit, and a daemon over it.
func newCleanRig(t *testing.T) *cleanRig {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	origin, home, root := filepath.Join(tmp, "origin.git"), filepath.Join(tmp, "home"), filepath.Join(tmp, "wt")
	git(t, tmp, "init", "-q", "--bare", "-b", "main", origin)
	git(t, tmp, "clone", "-q", origin, home)
	git(t, home, "checkout", "-q", "-B", "main")
	writeFile(t, home, "a.txt", "a\n")
	git(t, home, "add", ".")
	git(t, home, "commit", "-q", "-m", "start")
	git(t, home, "push", "-q", "-u", "origin", "main")
	git(t, home, "remote", "set-head", "origin", "main")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[],"next_cursor":null}`))
	}))
	t.Cleanup(srv.Close)
	api, err := client.NewClientWithResponses(srv.URL+"/v1", client.WithCredentials(client.Credentials{Token: "tok"}))
	if err != nil {
		t.Fatal(err)
	}
	return &cleanRig{d: New(Config{API: api, Home: home, WorktreeRoot: root, Recipe: Pi}), home: home, root: root}
}

// worktree adds the thread's worktree on a new branch with one commit (b.txt), pushed with an upstream.
func (r *cleanRig) worktree(t *testing.T, thread string) (dir, branch string) {
	t.Helper()
	branch, dir = branchPrefix+threadShort(thread), r.d.worktreePath(thread)
	git(t, r.home, "worktree", "add", "-q", "-b", branch, dir)
	writeFile(t, dir, threadShort(thread)+".txt", "b\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "work")
	git(t, dir, "push", "-q", "-u", "origin", branch)
	return dir, branch
}

// squashMerge squashes the branch into main, pushes it, and deletes the remote branch, so the upstream is gone.
func (r *cleanRig) squashMerge(t *testing.T, branch string) {
	t.Helper()
	git(t, r.home, "merge", "-q", "--squash", branch)
	git(t, r.home, "commit", "-q", "-m", "squash "+branch)
	git(t, r.home, "push", "-q", "origin", "main")
	git(t, r.home, "push", "-q", "origin", "--delete", branch)
	git(t, r.home, "fetch", "-q", "--prune")
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func (r *cleanRig) hasBranch(t *testing.T, branch string) bool {
	t.Helper()
	return git(t, r.home, "branch", "--list", branch) != ""
}

func TestCleanKeepsUnmergedBranchWithGoneUpstreamAndNewerCommit(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	dir, branch := r.worktree(t, "msg_00000000aaaaaaaa")
	r.squashMerge(t, branch)
	writeFile(t, dir, "c.txt", "later\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "later local work")
	r.d.cleanWorktrees(t.Context())
	if !exists(dir) || !r.hasBranch(t, branch) {
		t.Fatalf("unmerged work was removed (worktree %v, branch %v)", exists(dir), r.hasBranch(t, branch))
	}
}

func TestCleanRemovesSquashMergedBranch(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	dir, branch := r.worktree(t, "msg_00000000bbbbbbbb")
	r.squashMerge(t, branch)
	r.d.cleanWorktrees(t.Context())
	if exists(dir) || r.hasBranch(t, branch) {
		t.Fatalf("a squash-merged branch stayed (worktree %v, branch %v)", exists(dir), r.hasBranch(t, branch))
	}
}

func TestCleanKeepsGoneUpstreamBranchThatWasNeverMerged(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	dir, branch := r.worktree(t, "msg_00000000cccccccc")
	git(t, r.home, "push", "-q", "origin", "--delete", branch)
	git(t, r.home, "fetch", "-q", "--prune")
	r.d.cleanWorktrees(t.Context())
	if !exists(dir) || !r.hasBranch(t, branch) {
		t.Fatal("a branch whose upstream was deleted without a merge was removed")
	}
}

func TestCleanRemovesMergedBranch(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	dir, branch := r.worktree(t, "msg_00000000dddddddd")
	git(t, r.home, "merge", "-q", "--no-edit", branch)
	r.d.cleanWorktrees(t.Context())
	if exists(dir) || r.hasBranch(t, branch) {
		t.Fatal("a merged branch stayed")
	}
}

func TestCleanKeepsDirtyWorktree(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	dir, branch := r.worktree(t, "msg_00000000eeeeeeee")
	git(t, r.home, "merge", "-q", "--no-edit", branch)
	writeFile(t, dir, "dirty.txt", "x\n")
	r.d.cleanWorktrees(t.Context())
	if !exists(dir) || !r.hasBranch(t, branch) {
		t.Fatal("a dirty worktree was removed")
	}
}

func TestCleanDetachedWorktree(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	merged, branch := r.worktree(t, "msg_00000000ffffffff")
	git(t, r.home, "merge", "-q", "--no-edit", branch)
	git(t, merged, "checkout", "-q", "--detach")
	unmerged := r.d.worktreePath("msg_00000000gggggggg")
	git(t, r.home, "worktree", "add", "-q", "--detach", unmerged)
	writeFile(t, unmerged, "u.txt", "u\n")
	git(t, unmerged, "add", ".")
	git(t, unmerged, "commit", "-q", "-m", "unmerged")
	r.d.cleanWorktrees(t.Context())
	if exists(merged) {
		t.Fatal("a clean detached worktree at a merged commit stayed")
	}
	if !exists(unmerged) {
		t.Fatal("a detached worktree with an unmerged commit was removed")
	}
}

func TestConcurrentCleanupsDontRace(t *testing.T) {
	t.Parallel()
	r := newCleanRig(t)
	var dirs []string
	for _, th := range []string{"msg_0000000hhhhhhhh1", "msg_0000000hhhhhhhh2", "msg_0000000hhhhhhhh3"} {
		dir, branch := r.worktree(t, th)
		git(t, r.home, "merge", "-q", "--no-edit", branch)
		dirs = append(dirs, dir)
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { r.d.cleanWorktrees(t.Context()) })
	}
	wg.Wait()
	for _, dir := range dirs {
		if exists(dir) {
			t.Fatalf("%s stayed", dir)
		}
	}
	if out := git(t, r.home, "branch", "--list", "agent/*"); out != "" {
		t.Fatalf("branches left: %s", out)
	}
}
