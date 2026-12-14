package daemon_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Placements (#603): the owner's folder for a repo on the hub is validated by the daemon, followed live and used.

// repoCheckout is a git repo with origin = remote.
func repoCheckout(t *testing.T, remote string) string {
	t.Helper()
	dir := gitRepo(t)
	gitIn(t, dir, "remote", "add", "origin", "https://"+remote+".git")
	return dir
}

// placementsRig is a daemon whose only own home is the web repo's, as a runner whose status poll is fast.
type placementsRig struct {
	homesRig
	runnerID string
	repos    map[string]string // remote → org repo id
}

func newPlacementsRig(t *testing.T) placementsRig {
	t.Helper()
	r := newRig(t)
	cfg, runnerID := runnerDaemon(t, r, "laptop")
	h := placementsRig{homesRig: homesRig{rig: r, cfg: cfg, web: repoCheckout(t, repoWeb), root: realTempDir(t)}, runnerID: runnerID, repos: map[string]string{}}
	h.cfg.Home, h.cfg.Repo = "", ""
	h.cfg.Homes = []daemon.Home{{Dir: h.web, Repos: []string{repoWeb}}}
	h.cfg.Runner = &daemon.RunnerInventory{Harnesses: []string{"claude-code"}}
	h.cfg.WorktreeRoot = h.root
	h.cfg.StatusEvery = 100 * time.Millisecond
	if resp, _ := r.anna.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: uuid.NewString()},
		client.CreateChannelRequest{Name: "dev"}); resp.JSON201 == nil {
		t.Fatalf("create_channel: %s", resp.Body)
	}
	for _, remote := range []string{repoWeb, repoAPI} {
		resp, _ := r.anna.AddRepoWithResponse(context.Background(), &client.AddRepoParams{IdempotencyKey: uuid.NewString()}, client.AddRepoRequest{Remote: remote})
		if resp.JSON201 == nil {
			t.Fatalf("add_repo %s: %s", remote, resp.Body)
		}
		h.repos[remote] = resp.JSON201.Id
	}
	return h
}

func (h placementsRig) set(t *testing.T, remote string, mode client.RepoPlacementMode, folder string) {
	t.Helper()
	body := client.SetRunnerRepoPlacementRequest{Mode: mode}
	if folder != "" {
		body.Folder = &folder
	}
	resp, err := h.anna.SetRunnerRepoPlacementWithResponse(context.Background(), h.runnerID, h.repos[remote],
		&client.SetRunnerRepoPlacementParams{IdempotencyKey: uuid.NewString()}, body)
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("set_runner_repo_placement: %v %s", err, resp.Body)
	}
}

// placement is the owner's view of the runner's placement for the repo.
func (h placementsRig) placement(t *testing.T, remote string) client.RunnerRepoPlacement {
	t.Helper()
	resp, err := h.anna.ListRunnerRepoPlacementsWithResponse(context.Background(), h.runnerID, &client.ListRunnerRepoPlacementsParams{})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("list_runner_repo_placements: %v %s", err, resp.Body)
	}
	for _, p := range resp.JSON200.Data {
		if p.Repo == remote {
			return p
		}
	}
	t.Fatalf("no placement for %s: %s", remote, resp.Body)
	return client.RunnerRepoPlacement{}
}

func (h placementsRig) waitCheck(t *testing.T, remote string, want client.RepoPlacementCheck) {
	t.Helper()
	eventually(t, "the hub shows the daemon's check "+string(want)+" for "+remote, func() bool {
		c := h.placement(t, remote).Check
		return c != nil && *c == want
	})
}

func (h placementsRig) thread(t *testing.T, repo, body string) Turn {
	t.Helper()
	return h.firstTurn(t, h.post(t, repo, body).Id)
}

// A folder the owner chose is validated, reported (without its path) and worked in, worktree per thread as before.
func TestAFolderTheOwnerChoseIsValidatedAndUsed(t *testing.T) {
	t.Parallel()
	h := newPlacementsRig(t)
	apiDir := repoCheckout(t, repoAPI)
	h.set(t, repoAPI, client.RepoPlacementFolder, apiDir)
	run(t, h.cfg)

	h.waitCheck(t, repoAPI, client.RepoPlacementOk)
	if p := h.placement(t, repoWeb); p.Mode != client.RepoPlacementAutomatic || p.Check != nil {
		t.Fatalf("an automatic repo with no environment has nothing to report: %+v", p)
	}
	turn := h.thread(t, repoAPI, "Fix the flaky sync test")
	if !worktreeOf(t, apiDir, turn.Dir) || turn.Repo != repoAPI {
		t.Fatalf("the turn ran in %q (HUB_REPO %q), want a worktree of the chosen folder", turn.Dir, turn.Repo)
	}
	// Automatic keeps today's behaviour: the own home for the web repo.
	if turn := h.thread(t, repoWeb, "Update the footer"); !worktreeOf(t, h.web, turn.Dir) {
		t.Fatalf("the web turn ran in %q", turn.Dir)
	}
	// The runner reports the folder's repo in its inventory, as a remote: never the path.
	list, _ := h.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
	for _, r := range list.JSON200.Data {
		for _, repo := range r.Repos {
			if strings.Contains(repo, apiDir) || strings.HasPrefix(repo, "/") {
				t.Fatalf("a path in the inventory: %q", repo)
			}
		}
	}
}

// The daemon follows the owner's changes without a restart: a new folder, another folder, and back to automatic.
func TestADaemonFollowsPlacementChangesLive(t *testing.T) {
	t.Parallel()
	h := newPlacementsRig(t)
	run(t, h.cfg)
	eventually(t, "the daemon reported in", func() bool {
		return h.placement(t, repoAPI).Mode == client.RepoPlacementAutomatic && len(h.runnerRepos(t)) > 0
	})

	first, second := repoCheckout(t, repoAPI), repoCheckout(t, repoAPI)
	h.set(t, repoAPI, client.RepoPlacementFolder, first)
	h.waitCheck(t, repoAPI, client.RepoPlacementOk)
	if turn := h.thread(t, repoAPI, "First"); !worktreeOf(t, first, turn.Dir) {
		t.Fatalf("the turn ran in %q, want the first folder", turn.Dir)
	}
	h.set(t, repoAPI, client.RepoPlacementFolder, second)
	eventually(t, "the second folder is checked", func() bool { c := h.placement(t, repoAPI).Check; return c != nil })
	if turn := h.thread(t, repoAPI, "Second"); !worktreeOf(t, second, turn.Dir) {
		t.Fatalf("the turn ran in %q, want the second folder", turn.Dir)
	}
	// Back to automatic: this runner has no other home for the repo, so it says so instead of guessing.
	h.set(t, repoAPI, client.RepoPlacementAutomatic, "")
	eventually(t, "the daemon dropped the folder: its inventory lacks the repo", func() bool { return !slices.Contains(h.runnerRepos(t), repoAPI) })
	msg := h.post(t, repoAPI, "Third")
	eventually(t, "the daemon says so in the thread", func() bool { return len(agentReplies(t, h.anna, msg.Id)) == 1 })
}

func (h placementsRig) runnerRepos(t *testing.T) []string {
	t.Helper()
	list, _ := h.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
	for _, r := range list.JSON200.Data {
		if r.Id == h.runnerID {
			return r.Repos
		}
	}
	return nil
}

// A folder named to this run (--home, HUB_DAEMON_HOMES) wins over the hub's preference for that repo, and the hub is told.
func TestTheEnvironmentWinsOverTheHubsPreference(t *testing.T) {
	t.Parallel()
	h := newPlacementsRig(t)
	apiHome, other := repoCheckout(t, repoAPI), repoCheckout(t, repoAPI)
	h.cfg.Homes = append(h.cfg.Homes, daemon.Home{Dir: apiHome, Repos: []string{repoAPI}, Explicit: true})
	h.set(t, repoAPI, client.RepoPlacementFolder, other)
	run(t, h.cfg)

	h.waitCheck(t, repoAPI, client.RepoPlacementEnvironment)
	if p := h.placement(t, repoAPI); p.Mode != client.RepoPlacementFolder || p.Folder == nil || *p.Folder != other {
		t.Fatalf("the owner's choice stays what it was: %+v", p)
	}
	if turn := h.thread(t, repoAPI, "Fix it"); !worktreeOf(t, apiHome, turn.Dir) || worktreeOf(t, other, turn.Dir) {
		t.Fatalf("the turn ran in %q, want the home named to this run", turn.Dir)
	}
}

// A home that is only the working directory (not named to this run) doesn't beat the owner's choice.
func TestTheWorkingDirectoryFallbackDoesNotBeatTheOwnersChoice(t *testing.T) {
	t.Parallel()
	h := newPlacementsRig(t)
	cwd, chosen := repoCheckout(t, repoAPI), repoCheckout(t, repoAPI)
	h.cfg.Homes = append(h.cfg.Homes, daemon.Home{Dir: cwd, Repos: []string{repoAPI}})
	h.set(t, repoAPI, client.RepoPlacementFolder, chosen)
	run(t, h.cfg)

	h.waitCheck(t, repoAPI, client.RepoPlacementOk)
	if turn := h.thread(t, repoAPI, "Fix it"); !worktreeOf(t, chosen, turn.Dir) {
		t.Fatalf("the turn ran in %q, want the owner's folder", turn.Dir)
	}
}

// Each thing the daemon can find at a folder.
func TestEachFolderResultIsReportedToTheHub(t *testing.T) {
	t.Parallel()
	h := newPlacementsRig(t)
	notARepo, aFile, otherRemote := realTempDir(t), filepath.Join(realTempDir(t), "file"), repoCheckout(t, "github.com/acme/elsewhere")
	if err := os.WriteFile(aFile, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, h.cfg)
	for _, c := range []struct {
		folder string
		want   client.RepoPlacementCheck
	}{
		{filepath.Join(realTempDir(t), "missing"), client.RepoPlacementNotFound},
		{notARepo, client.RepoPlacementNotARepo},
		{aFile, client.RepoPlacementNotARepo},
		{otherRemote, client.RepoPlacementDifferentRemote},
		{repoCheckout(t, repoAPI), client.RepoPlacementOk},
	} {
		h.set(t, repoAPI, client.RepoPlacementFolder, c.folder)
		h.waitCheck(t, repoAPI, c.want)
	}
	// What the daemon told the hub never holds a path.
	events, _ := h.anna.GetBootstrapWithResponse(context.Background(), &client.GetBootstrapParams{})
	if events.JSON200 == nil || strings.Contains(string(events.Body), "/tmp") {
		t.Fatalf("a path in the bootstrap: %s", events.Body)
	}
}

func TestValidateFolderExpandsHomeAndResolvesSymlinks(t *testing.T) {
	home := realTempDir(t)
	t.Setenv("HOME", home)
	checkout := filepath.Join(home, "src", "web")
	if err := os.MkdirAll(filepath.Dir(checkout), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(repoCheckout(t, repoWeb), checkout); err != nil {
		t.Skipf("can't move the checkout across file systems: %v", err)
	}
	dir, check, remotes := daemon.ValidateFolder(context.Background(), "~/src/web", repoWeb)
	if check != daemon.CheckOK || dir != checkout || len(remotes) != 1 || remotes[0] != repoWeb {
		t.Fatalf("~/src/web: %q %q %v", dir, check, remotes)
	}
	if _, check, _ := daemon.ValidateFolder(context.Background(), "relative/dir", repoWeb); check != daemon.CheckNotFound {
		t.Fatalf("a relative folder: %q", check)
	}
}
