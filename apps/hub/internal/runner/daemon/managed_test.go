package daemon_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Managed clones (#603): an automatic repo with no checkout on the runner is cloned by the daemon at the first wake,
// with a local bare repository standing in for the remote.

// bareRemote is a bare repository with one commit, and a way to push another.
type bareRemote struct {
	dir, work string
}

func newBareRemote(t *testing.T) bareRemote {
	t.Helper()
	work := gitRepo(t)
	dir := filepath.Join(realTempDir(t), "api.git")
	gitIn(t, work, "clone", "-q", "--bare", ".", dir)
	gitIn(t, work, "remote", "add", "origin", dir)
	gitIn(t, work, "fetch", "-q", "origin")
	gitIn(t, work, "branch", "-q", "--set-upstream-to=origin/main", "main")
	return bareRemote{dir: dir, work: work}
}

// commit pushes a new commit with the message to the remote's main.
func (b bareRemote) commit(t *testing.T, message string) {
	t.Helper()
	gitIn(t, b.work, "-c", "user.name=Anna", "-c", "user.email=anna@acme.test", "commit", "-q", "--allow-empty", "-m", message)
	gitIn(t, b.work, "push", "-q", "origin", "main")
}

// managedRig is a placements rig whose daemon clones the API repo from the bare remote.
type managedRig struct {
	placementsRig
	remote    bareRemote
	reposRoot string
	mu        sync.Mutex
	urls      []string
}

func newManagedRig(t *testing.T) *managedRig {
	t.Helper()
	m := &managedRig{placementsRig: newPlacementsRig(t), remote: newBareRemote(t), reposRoot: realTempDir(t)}
	m.urls = []string{m.remote.dir}
	m.cfg.ReposRoot = m.reposRoot
	m.cfg.CloneURLs = func(string) []string {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.urls
	}
	return m
}

func (m *managedRig) setURLs(urls ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.urls = urls
}

func (m *managedRig) cloneDir() string {
	return filepath.Join(m.reposRoot, "github.com", "acme", "api")
}

func (m *managedRig) runner(t *testing.T) client.Runner {
	t.Helper()
	list, _ := m.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
	for _, r := range list.JSON200.Data {
		if r.Id == m.runnerID {
			return r
		}
	}
	t.Fatal("no runner")
	return client.Runner{}
}

// The first wake clones the repo, a worktree per thread works in it; the second wake reuses the clone.
func TestTheFirstWakeClonesAnAutomaticRepoAndTheSecondReusesIt(t *testing.T) {
	t.Parallel()
	m := newManagedRig(t)
	run(t, m.cfg)
	if _, err := os.Stat(m.cloneDir()); err == nil {
		t.Fatal("the clone was made before any wake")
	}
	first := m.thread(t, repoAPI, "Fix the flaky sync test")
	if !worktreeOf(t, m.cloneDir(), first.Dir) || first.Repo != repoAPI {
		t.Fatalf("the turn ran in %q (HUB_REPO %q), want a worktree of the managed clone", first.Dir, first.Repo)
	}
	// An untracked file stays: the clone is reused, not made again.
	if err := os.WriteFile(filepath.Join(m.cloneDir(), "mark"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	second := m.thread(t, repoAPI, "Another one")
	if !worktreeOf(t, m.cloneDir(), second.Dir) {
		t.Fatalf("the second turn ran in %q", second.Dir)
	}
	if _, err := os.Stat(filepath.Join(m.cloneDir(), "mark")); err != nil {
		t.Fatalf("the clone was made again: %v", err)
	}
	// The hub hears of it as remotes and a number, never a path: it has the repo now, and weighs the clone.
	eventually(t, "the inventory has the clone, and its size", func() bool {
		r := m.runner(t)
		return contains(r.Repos, repoAPI) && contains(r.CanServe, repoAPI) && contains(r.CanServe, repoWeb) && r.ManagedClonesBytes > 0
	})
}

// The clone is fetched before each turn: a commit pushed meanwhile is in the next thread's worktree.
func TestTheCloneIsFetchedBeforeEachTurn(t *testing.T) {
	t.Parallel()
	m := newManagedRig(t)
	run(t, m.cfg)
	m.thread(t, repoAPI, "First")
	m.remote.commit(t, "a commit pushed after the clone")
	turn := m.thread(t, repoAPI, "Second")
	if log := gitIn(t, turn.Dir, "log", "--format=%s", "-3"); !strings.Contains(log, "a commit pushed after the clone") {
		t.Fatalf("the new thread's worktree doesn't have the pushed commit:\n%s", log)
	}
}

// No access: the reason is told in the thread (no path, no secret), the item is settled; the next wake tries again.
func TestACloneFailureIsToldInTheThreadAndTheNextWakeTriesAgain(t *testing.T) {
	t.Parallel()
	m := newManagedRig(t)
	m.setURLs(filepath.Join(m.reposRoot, "gone.git"), "https://user:s3cretvalue@github.invalid/acme/api.git")
	run(t, m.cfg)
	msg := m.post(t, repoAPI, "Fix it")
	var body string
	eventually(t, "the thread says why it can't clone", func() bool {
		replies := agentReplies(t, m.anna, msg.Id)
		if len(replies) == 0 {
			return false
		}
		body = replies[0]
		return true
	})
	for _, want := range []string{"can't reach `acme/api`", "private"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the reply %q lacks %q", body, want)
		}
	}
	// The hub's words, never git's (#814): not the reason, no URL, no path, no secret.
	for _, leak := range []string{m.reposRoot, "s3cretvalue", "github.invalid", "https:", "fatal"} {
		if strings.Contains(body, leak) {
			t.Fatalf("the reply leaks %q: %s", leak, body)
		}
	}
	eventually(t, "the item is settled", func() bool { return itemState(t, m.agent, msg.Id) == client.InboxItemStateDone })
	if _, err := os.Stat(m.cloneDir()); err == nil {
		t.Fatal("a failed clone left a folder behind")
	}
	// Access is back: the next wake clones.
	m.setURLs(m.remote.dir)
	turn := m.thread(t, repoAPI, "Try again")
	if !worktreeOf(t, m.cloneDir(), turn.Dir) {
		t.Fatalf("the next wake ran in %q", turn.Dir)
	}
}

// A folder the owner chose, and one named to this run, still win: nothing is cloned.
func TestAChosenFolderAndTheEnvironmentStillWin(t *testing.T) {
	t.Parallel()
	m := newManagedRig(t)
	chosen := repoCheckout(t, repoAPI)
	m.set(t, repoAPI, client.RepoPlacementFolder, chosen)
	run(t, m.cfg)
	m.waitCheck(t, repoAPI, client.RepoPlacementOk)
	if turn := m.thread(t, repoAPI, "Fix it"); !worktreeOf(t, chosen, turn.Dir) {
		t.Fatalf("the turn ran in %q, want the owner's folder", turn.Dir)
	}
	if _, err := os.Stat(m.cloneDir()); err == nil {
		t.Fatal("cloned a repo the owner chose a folder for")
	}
	// The own home for the web repo is an own home: no clone either, though its placement is automatic.
	if turn := m.thread(t, repoWeb, "Update the footer"); !worktreeOf(t, m.web, turn.Dir) {
		t.Fatalf("the web turn ran in %q", turn.Dir)
	}
	if _, err := os.Stat(filepath.Join(m.reposRoot, "github.com", "acme", "web")); err == nil {
		t.Fatal("cloned a repo the daemon has a home for")
	}
}

// A repo that left the org's list: its clone is deleted after the grace period, only when no worktree uses it, and only
// ever under the managed root: a folder the owner chose stays.
func TestCleanUpDeletesOnlyManagedClonesOfRemovedRepos(t *testing.T) {
	t.Parallel()
	m := newManagedRig(t)
	clk := newClock()
	m.cfg.CloneGrace, m.cfg.Now = time.Hour, clk.Now
	run(t, m.cfg)
	turn := m.thread(t, repoAPI, "Fix it")

	if resp, _ := m.anna.RemoveRepoWithResponse(context.Background(), repoAPI); resp.JSON200 == nil {
		t.Fatalf("remove_repo: %s", resp.Body)
	}
	m.waitRemovedSeen(t)
	clk.advance(2 * time.Hour)
	time.Sleep(300 * time.Millisecond) // several status rounds past the grace period
	if _, err := os.Stat(m.cloneDir()); err != nil {
		t.Fatalf("a clone a thread's worktree still uses was deleted: %v", err)
	}
	// The worktree goes (as clean-up #258 does for a finished thread): the clone follows.
	gitIn(t, m.cloneDir(), "worktree", "remove", "--force", turn.Dir)
	// The clone goes first, then its empty owner folder (#699): wait for both, a deleted clone alone is a moment early.
	owner := filepath.Join(m.reposRoot, "github.com", "acme")
	eventually(t, "the clone of the removed repo and its empty owner folder are deleted", func() bool {
		_, cloneErr := os.Stat(m.cloneDir())
		_, ownerErr := os.Stat(owner)
		return os.IsNotExist(cloneErr) && os.IsNotExist(ownerErr)
	})
	if _, err := os.Stat(m.web); err != nil {
		t.Fatalf("the own home was touched: %v", err)
	}
}

// A repo added back before the grace period ends keeps its clone.
func TestAClonePutBackBeforeTheGracePeriodStays(t *testing.T) {
	t.Parallel()
	m := newManagedRig(t)
	clk := newClock()
	m.cfg.CloneGrace, m.cfg.Now = time.Hour, clk.Now
	run(t, m.cfg)
	turn := m.thread(t, repoAPI, "Fix it")
	gitIn(t, m.cloneDir(), "worktree", "remove", "--force", turn.Dir)
	if resp, _ := m.anna.RemoveRepoWithResponse(context.Background(), repoAPI); resp.JSON200 == nil {
		t.Fatalf("remove_repo: %s", resp.Body)
	}
	m.waitRemovedSeen(t)
	if resp, _ := m.anna.AddRepoWithResponse(context.Background(), &client.AddRepoParams{IdempotencyKey: uuid.NewString()}, client.AddRepoRequest{Remote: repoAPI}); resp.JSON201 == nil {
		t.Fatalf("add_repo: %s", resp.Body)
	}
	eventually(t, "the daemon saw the repo come back", func() bool { _, err := os.Stat(m.removedMarker()); return os.IsNotExist(err) })
	clk.advance(2 * time.Hour)
	time.Sleep(300 * time.Millisecond) // several status rounds past the grace period
	if _, err := os.Stat(m.cloneDir()); err != nil {
		t.Fatalf("the clone of a repo that came back was deleted: %v", err)
	}
}

// removedMarker is where the daemon notes when it first saw the clone's repo gone from the org's list (managed.go).
func (m *managedRig) removedMarker() string {
	return filepath.Join(m.cloneDir(), ".git", "ai-hub-removed-from-org")
}

// waitRemovedSeen waits until the daemon saw the clone's repo leave the org's list: the grace period runs from then.
func (m *managedRig) waitRemovedSeen(t *testing.T) {
	t.Helper()
	eventually(t, "the daemon saw the repo leave the org's list", func() bool { _, err := os.Stat(m.removedMarker()); return err == nil })
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
