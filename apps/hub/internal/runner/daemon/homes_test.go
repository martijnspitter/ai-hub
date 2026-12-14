package daemon_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const (
	repoWeb = "github.com/acme/web"
	repoAPI = "github.com/acme/api"
)

// homesRig is a daemon of Anna's agent that serves two repos from two folders (#518), as a runner, and a "dev"
// channel in which Anna can start threads.
type homesRig struct {
	rig
	cfg            daemon.Config
	web, api, root string
	runnerID       string
}

func newHomesRig(t *testing.T) homesRig {
	t.Helper()
	r := newRig(t)
	cfg, runnerID := runnerDaemon(t, r, "laptop")
	h := homesRig{rig: r, cfg: cfg, web: gitRepo(t), api: gitRepo(t), root: realTempDir(t), runnerID: runnerID}
	h.cfg.Home, h.cfg.Repo = "", ""
	h.cfg.Homes = []daemon.Home{{Dir: h.web, Repos: []string{repoWeb}}, {Dir: h.api, Repos: []string{repoAPI}}}
	h.cfg.Runner = &daemon.RunnerInventory{Harnesses: []string{"claude-code"}}
	h.cfg.WorktreeRoot = h.root
	if resp, _ := r.anna.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: uuid.NewString()},
		client.CreateChannelRequest{Name: "dev"}); resp.JSON201 == nil {
		t.Fatalf("create_channel: %s", resp.Body)
	}
	return h
}

// knowsRepos waits until the runner's repos on the hub are exactly repos (a superset is a daemon that was stopped, or
// one that has not reported yet) and puts them on the org's list (Anna is the admin), which a thread or channel needs
// before it can name one (#603).
func (h homesRig) knowsRepos(t *testing.T, repos ...string) {
	t.Helper()
	eventually(t, "the hub knows exactly the runner's repos", func() bool {
		list, _ := h.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
		if list.JSON200 == nil {
			return false
		}
		return slices.ContainsFunc(list.JSON200.Data, func(r client.Runner) bool {
			return len(r.Repos) == len(repos) && !slices.ContainsFunc(repos, func(repo string) bool { return !slices.Contains(r.Repos, repo) })
		})
	})
	for _, repo := range repos {
		if resp, _ := h.anna.AddRepoWithResponse(context.Background(), &client.AddRepoParams{IdempotencyKey: uuid.NewString()}, client.AddRepoRequest{Remote: repo}); resp.JSON201 == nil && resp.StatusCode() != 409 {
			t.Fatalf("add_repo %s: %s", repo, resp.Body)
		}
	}
}

// post starts a thread in #dev with Anna's agent mentioned, in repo ("" for none).
func (h homesRig) post(t *testing.T, repo, body string) client.Message {
	t.Helper()
	req := client.PostMessageRequest{Body: "@anna/agent " + body}
	if repo != "" {
		req.Repo = &repo
	}
	resp, _ := h.anna.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: uuid.NewString()}, req)
	if resp.JSON201 == nil {
		t.Fatalf("post_message: %s", resp.Body)
	}
	return *resp.JSON201
}

func (h homesRig) setChannelRepo(t *testing.T, repo string) {
	t.Helper()
	resp, _ := h.anna.SetChannelRepoWithResponse(context.Background(), "dev", &client.SetChannelRepoParams{IdempotencyKey: uuid.NewString()},
		client.SetChannelRepoRequest{Repo: repo})
	if resp.JSON200 == nil {
		t.Fatalf("set_channel_repo: %s", resp.Body)
	}
}

// ranIn waits for the thread's first turn and says whether it ran in a worktree of home (on the thread's branch).
func (h homesRig) firstTurn(t *testing.T, thread string) Turn {
	t.Helper()
	eventually(t, "the thread's turn ran", func() bool {
		return len(turnsOf(t, h.rig, h.cfg)) > 0 && len(turnsIn(turnsOf(t, h.rig, h.cfg), thread)) > 0
	})
	return turnsIn(turnsOf(t, h.rig, h.cfg), thread)[0]
}

func turnsIn(all []Turn, thread string) []Turn {
	return slices.DeleteFunc(slices.Clone(all), func(turn Turn) bool { return turn.Thread != thread })
}

// worktreeOf is whether dir is one of home's worktrees.
func worktreeOf(t *testing.T, home, dir string) bool {
	t.Helper()
	return strings.Contains(gitIn(t, home, "worktree", "list", "--porcelain"), "worktree "+dir+"\n")
}

// worktreeGone is for polling: true only when git answered and dir is no longer one of home's worktrees.
func worktreeGone(t *testing.T, home, dir string) bool {
	t.Helper()
	out, ok := tryGit(t, home, "worktree", "list", "--porcelain")
	return ok && !strings.Contains(out, "worktree "+dir+"\n")
}

// branchesGone is for polling: true only when git answered and home has no agent branch.
func branchesGone(t *testing.T, home string) bool {
	t.Helper()
	out, ok := tryGit(t, home, "branch", "--list", "agent/*")
	return ok && out == ""
}

// Two homes: the runner reports both repos, as normalised remotes only, never local paths (ADR-0013).
func TestTwoHomesPutBothReposInTheInventory(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)
	list, _ := h.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
	for _, r := range list.JSON200.Data {
		for _, repo := range r.Repos {
			if strings.Contains(repo, h.web) || strings.Contains(repo, h.api) || strings.HasPrefix(repo, "/") {
				t.Fatalf("a local path in the inventory: %q", repo)
			}
		}
	}
}

// A thread with repo B wakes in a worktree of B's home, and its turn and session say B.
func TestAThreadWithRepoBWakesInBsWorktree(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)

	msg := h.post(t, repoAPI, "Fix the flaky sync test")
	turn := h.firstTurn(t, msg.Id)
	if !worktreeOf(t, h.api, turn.Dir) || worktreeOf(t, h.web, turn.Dir) || turn.Repo != repoAPI {
		t.Fatalf("the turn ran in %q (HUB_REPO %q), want a worktree of the api home", turn.Dir, turn.Repo)
	}
	eventually(t, "the session is recorded", func() bool { return len(sessions(t, h.anna, msg.Id)) == 1 })
	if s := waitFirst(t, "sessions", func() []client.ThreadSession { return sessions(t, h.anna, msg.Id) }); s.Repo == nil || *s.Repo != repoAPI {
		t.Fatalf("the session's repo: %+v", s.Repo)
	}

	other := h.post(t, repoWeb, "Update the footer")
	if turn := h.firstTurn(t, other.Id); !worktreeOf(t, h.web, turn.Dir) || turn.Repo != repoWeb {
		t.Fatalf("the second turn ran in %q (HUB_REPO %q), want a worktree of the web home", turn.Dir, turn.Repo)
	}
}

// A channel's repo applies to a new thread that names none.
func TestAChannelsRepoAppliesToANewThread(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)
	h.setChannelRepo(t, repoAPI)

	msg := h.post(t, "", "What changed last week?")
	if turn := h.firstTurn(t, msg.Id); !worktreeOf(t, h.api, turn.Dir) || turn.Repo != repoAPI {
		t.Fatalf("the turn ran in %q (HUB_REPO %q), want a worktree of the api home", turn.Dir, turn.Repo)
	}
	// The thread's own repo goes first.
	own := h.post(t, repoWeb, "And in the web app?")
	if turn := h.firstTurn(t, own.Id); !worktreeOf(t, h.web, turn.Dir) {
		t.Fatalf("the thread's own repo lost to its channel's: %q", turn.Dir)
	}
}

// With no repo anywhere, the agent's preferred repo is used, then the first home.
func TestNoRepoTakesTheAgentsPreferredRepoThenTheFirstHome(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)

	first := h.post(t, "", "Anything new?")
	if turn := h.firstTurn(t, first.Id); !worktreeOf(t, h.web, turn.Dir) {
		t.Fatalf("with no preference the turn ran in %q, want a worktree of the first home", turn.Dir)
	}
	pref := repoAPI
	if resp, _ := h.anna.SetAgentProfileWithResponse(context.Background(), &client.SetAgentProfileParams{IdempotencyKey: uuid.NewString()},
		client.SetAgentProfileRequest{PreferredRepo: &pref}); resp.JSON200 == nil {
		t.Fatalf("set_agent_profile: %s", resp.Body)
	}
	second := h.post(t, "", "And now?")
	if turn := h.firstTurn(t, second.Id); !worktreeOf(t, h.api, turn.Dir) {
		t.Fatalf("with a preferred repo the turn ran in %q, want a worktree of the api home", turn.Dir)
	}
}

// chooseMissingFolder has the owner choose a folder for the repo that doesn't exist: the runner can't serve it.
func (h homesRig) chooseMissingFolder(t *testing.T, repo string) {
	t.Helper()
	list, err := h.anna.ListRunnerRepoPlacementsWithResponse(context.Background(), h.runnerID, &client.ListRunnerRepoPlacementsParams{})
	if err != nil || list.JSON200 == nil {
		t.Fatalf("list_runner_repo_placements: %v %s", err, list.Body)
	}
	folder := "/nonexistent/" + uuid.NewString()
	for _, p := range list.JSON200.Data {
		if p.Repo != repo {
			continue
		}
		resp, err := h.anna.SetRunnerRepoPlacementWithResponse(context.Background(), h.runnerID, p.RepoId,
			&client.SetRunnerRepoPlacementParams{IdempotencyKey: uuid.NewString()}, client.SetRunnerRepoPlacementRequest{Mode: client.RepoPlacementFolder, Folder: &folder})
		if err != nil || resp.JSON200 == nil {
			t.Fatalf("set_runner_repo_placement: %v %s", err, resp.Body)
		}
		return
	}
	t.Fatalf("no placement for %s", repo)
}

// A repo no home has and this runner can't serve (the owner's folder for it isn't there; an automatic one would be
// cloned, #603): the thread is told, no session starts, and nothing runs in another repo's folder.
func TestAnUnknownRepoIsRefusedInTheThread(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	stop := run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)
	stop()
	// The same runner, back with only the api home: the hub still knows the web repo, and sends it the thread.
	h.cfg.Homes = h.cfg.Homes[1:]
	run(t, h.cfg)
	h.knowsRepos(t, repoAPI)
	h.chooseMissingFolder(t, repoWeb)

	// Posted at once, before any status report applied the folder: the daemon reads the owner's folders again before
	// it picks one, so it refuses instead of cloning on the stale automatic placement (#699).
	msg := h.post(t, repoWeb, "Update the footer")
	eventually(t, "the agent says it has no checkout", func() bool { return len(agentReplies(t, h.anna, msg.Id)) == 1 })
	if reply := waitFirst(t, "agentReplies", func() []string { return agentReplies(t, h.anna, msg.Id) }); !strings.Contains(reply, "no checkout of `"+repoWeb+"`") || strings.Contains(reply, h.web) || strings.Contains(reply, h.api) {
		t.Fatalf("the refusal: %q", reply)
	}
	if got := sessions(t, h.anna, msg.Id, client.ThreadSessionStateStarting, client.ThreadSessionStateWorking, client.ThreadSessionStateWaiting, client.ThreadSessionStateIdle); len(got) != 0 {
		t.Fatalf("a session started: %+v", got)
	}
	if turns := turnsIn(turnsOf(t, h.rig, h.cfg), msg.Id); len(turns) != 0 {
		t.Fatalf("the harness ran: %+v", turns)
	}
	eventually(t, "the item is done", func() bool { return itemState(t, h.agent, msg.Id) == client.InboxItemStateDone })
}

// A resumed session goes back to the repo it started in, even when the channel's repo changed meanwhile.
func TestAResumeKeepsItsHome(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)
	h.setChannelRepo(t, repoAPI)

	msg := h.post(t, "", "Look at the sync job")
	first := h.firstTurn(t, msg.Id)
	if !worktreeOf(t, h.api, first.Dir) {
		t.Fatalf("the first turn ran in %q", first.Dir)
	}
	eventually(t, "the session is idle", func() bool {
		s := sessions(t, h.anna, msg.Id)
		return len(s) == 1 && s[0].State == client.ThreadSessionStateIdle
	})
	h.setChannelRepo(t, repoWeb)
	reply(t, h.anna, msg.Id, "And the retry logic?")
	eventually(t, "the follow-up ran", func() bool { return len(turnsIn(turnsOf(t, h.rig, h.cfg), msg.Id)) == 2 })
	again := turnsIn(turnsOf(t, h.rig, h.cfg), msg.Id)[1]
	if again.Dir != first.Dir || !again.Resumed || again.Session != first.Session || again.Repo != repoAPI {
		t.Fatalf("the follow-up: %+v, first: %+v", again, first)
	}
}

// Worktrees of finished sessions are cleaned up in every home, each from its own repo.
func TestWorktreesAreCleanedUpPerHome(t *testing.T) {
	t.Parallel()
	h := newHomesRig(t)
	stop := run(t, h.cfg)
	h.knowsRepos(t, repoWeb, repoAPI)
	a, b := h.post(t, repoWeb, "First"), h.post(t, repoAPI, "Second")
	dirA, dirB := h.firstTurn(t, a.Id).Dir, h.firstTurn(t, b.Id).Dir
	eventually(t, "both sessions are idle", func() bool {
		return len(sessions(t, h.anna, a.Id, client.ThreadSessionStateIdle)) == 1 && len(sessions(t, h.anna, b.Id, client.ThreadSessionStateIdle)) == 1
	})
	stop()
	for _, thread := range []string{a.Id, b.Id} {
		for _, s := range sessions(t, h.anna, thread) {
			if resp, _ := h.anna.ReleaseThreadSessionWithResponse(context.Background(), s.Id, &client.ReleaseThreadSessionParams{IdempotencyKey: uuid.NewString()},
				client.ReleaseThreadSessionRequest{State: client.ReleaseThreadSessionStateEnded}); resp.JSON200 == nil {
				t.Fatalf("release_thread_session: %s", resp.Body)
			}
		}
	}
	run(t, h.cfg)
	// The branch goes after its worktree: wait for both.
	eventually(t, "the worktrees and branches of both homes are gone", func() bool {
		return worktreeGone(t, h.web, dirA) && worktreeGone(t, h.api, dirB) && branchesGone(t, h.web) && branchesGone(t, h.api)
	})
}
