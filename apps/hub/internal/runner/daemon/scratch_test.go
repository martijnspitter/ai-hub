package daemon_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The scratch folder (#814): a talk or command turn in a thread whose repo this machine can't clone runs in an empty
// folder of the daemon's, and its prompt says there is no checkout. Work mode is refused, in the hub's words.

// unreachableRig is a managed rig whose clone always fails (a private repo), counting the attempts.
type unreachableRig struct {
	*managedRig
	cloneTries atomic.Int32
}

func newUnreachableRig(t *testing.T) *unreachableRig {
	t.Helper()
	u := &unreachableRig{managedRig: newManagedRig(t)}
	gone := "https://user:s3cretvalue@github.invalid/acme/api.git"
	u.cfg.CloneURLs = func(string) []string {
		u.cloneTries.Add(1)
		return []string{filepath.Join(u.reposRoot, "gone.git"), gone}
	}
	allowAnyoneToWake(t, u.anna)
	return u
}

// bobAsks is Bob's message in #dev, mentioning Anna's agent: a talk-mode wake, in repo.
func (u *unreachableRig) bobAsks(t *testing.T, repo, body string) client.Message {
	t.Helper()
	resp, _ := u.bob.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: uuid.NewString()},
		client.PostMessageRequest{Body: "@anna/agent " + body, Repo: &repo})
	if resp.JSON201 == nil {
		t.Fatalf("post_message: %s", resp.Body)
	}
	return *resp.JSON201
}

func (u *unreachableRig) turnsOfThread(t *testing.T, thread string) []Turn {
	t.Helper()
	return turnsIn(turnsOf(t, u.rig, u.cfg), thread)
}

// noGitText fails when a message carries what git said, a path or a secret.
func noGitText(t *testing.T, where, text string, paths ...string) {
	t.Helper()
	for _, leak := range append([]string{"fatal", "Repository not found", "https:", "s3cretvalue", "github.invalid", "gone.git"}, paths...) {
		if strings.Contains(text, leak) {
			t.Fatalf("%s leaks %q: %s", where, leak, text)
		}
	}
}

// A talk wake runs in the thread's own scratch folder, empty of repos, told there is no checkout; its next turn resumes
// there without cloning again; another thread has a folder of its own.
func TestATalkWakeInAThreadWithAnUnreachableRepoWorksInItsScratchFolder(t *testing.T) {
	t.Parallel()
	u := newUnreachableRig(t)
	run(t, u.cfg)

	first := u.bobAsks(t, repoAPI, "What did we decide about the importer?")
	turn := u.firstTurn(t, first.Id)
	scratch := filepath.Join(u.reposRoot, ".scratch", first.ThreadId)
	if turn.Dir != scratch {
		t.Fatalf("the talk turn ran in %q, want the thread's scratch folder %q", turn.Dir, scratch)
	}
	if entries, err := os.ReadDir(turn.Dir); err != nil || len(entries) != 0 {
		t.Fatalf("the scratch folder isn't empty: %v %v", entries, err)
	}
	if turn.Repo != "" || !strings.Contains(turn.Prompt, "no checkout of `acme/api`") || !strings.Contains(turn.Prompt, "talk mode") {
		t.Fatalf("the prompt and repo of the scratch turn: repo %q, prompt %q", turn.Repo, turn.Prompt)
	}
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, u.bob, first.ThreadId)) == 1 })
	for _, reply := range agentReplies(t, u.bob, first.ThreadId) {
		noGitText(t, "the thread", reply, u.reposRoot)
	}
	// The reply is posted during the turn: the session is idle only once the turn has ended (checking at once flaked in CI on #826).
	eventually(t, "the session is idle", func() bool {
		return len(sessions(t, u.anna, first.ThreadId, client.ThreadSessionStateIdle)) == 1
	})
	if got := sessions(t, u.anna, first.ThreadId, client.ThreadSessionStateIdle); len(got) != 1 || got[0].Mode != client.WakeModeTalk || (got[0].Repo != nil && *got[0].Repo != "") {
		t.Fatalf("the session: %+v", got)
	}
	if _, err := os.Stat(u.cloneDir()); err == nil {
		t.Fatal("a failed clone left a folder behind")
	}

	// The next message resumes the session in the same folder, and doesn't try the clone again.
	tries := u.cloneTries.Load()
	resp, _ := u.bob.ReplyToThreadWithResponse(context.Background(), first.ThreadId, &client.ReplyToThreadParams{IdempotencyKey: uuid.NewString()},
		client.ReplyToThreadRequest{Body: "@anna/agent and the exporter?"})
	if resp.JSON201 == nil {
		t.Fatalf("reply_to_thread: %s", resp.Body)
	}
	eventually(t, "the second turn ran", func() bool { return len(u.turnsOfThread(t, first.ThreadId)) == 2 })
	if again := u.turnsOfThread(t, first.ThreadId)[1]; again.Dir != scratch || !again.Resumed || again.Session != turn.Session {
		t.Fatalf("the second turn: %+v", again)
	}
	if got := u.cloneTries.Load(); got != tries {
		t.Fatalf("the resumed turn tried to clone again: %d attempts, was %d", got, tries)
	}

	// Another thread: a folder of its own, still no repo anywhere.
	other := u.bobAsks(t, repoAPI, "And the billing job?")
	if o := u.firstTurn(t, other.Id); o.Dir != filepath.Join(u.reposRoot, ".scratch", other.ThreadId) || o.Dir == scratch {
		t.Fatalf("the other thread's turn ran in %q", o.Dir)
	}
	if _, err := os.Stat(filepath.Join(scratch, ".git")); err == nil {
		t.Fatal("the scratch folder became a checkout")
	}
}

// A command run in such a thread works in the scratch folder too, and the prompt says there is no checkout.
func TestACommandInAThreadWithAnUnreachableRepoRunsInTheScratchFolder(t *testing.T) {
	t.Parallel()
	u := newUnreachableRig(t)
	u.cfg.CommandPoll = 50 * time.Millisecond
	u.cfg.ExtensionDir = func(id string) (string, bool) { return extensionFolderOnce(t), id == "acme-gate" }
	linkGate(t, u.anna)
	repo := repoAPI
	posted, _ := u.anna.PostMessageWithResponse(context.Background(), "dev", &client.PostMessageParams{IdempotencyKey: uuid.NewString()},
		client.PostMessageRequest{Body: "Standup notes for the vault", Repo: &repo}) // no mention: nothing wakes
	if posted.JSON201 == nil {
		t.Fatalf("post_message: %s", posted.Body)
	}
	run(t, u.cfg)

	inv := runCommandIn(t, u.anna, "gate", posted.JSON201.ThreadId, map[string]string{"issue": "#814"})
	done := waitInvocation(t, u.agent, inv.Id, client.CommandInvocationStateDone)
	if done.Reason != nil {
		t.Fatalf("the command ended with a reason: %+v", done)
	}
	turn := waitFirst(t, "the command's turn", func() []Turn { return u.turnsOfThread(t, posted.JSON201.ThreadId) })
	if want := filepath.Join(u.reposRoot, ".scratch", posted.JSON201.ThreadId); turn.Dir != want {
		t.Fatalf("the command ran in %q, want %q", turn.Dir, want)
	}
	if turn.Repo != "" || !strings.Contains(turn.Prompt, "no checkout of `acme/api`") || !strings.Contains(turn.Prompt, promptCanary) {
		t.Fatalf("the command's prompt: repo %q, %q", turn.Repo, turn.Prompt)
	}
	for _, reply := range agentReplies(t, u.anna, posted.JSON201.ThreadId) {
		noGitText(t, "the thread", reply, u.reposRoot)
	}
}

// Work mode keeps refusing: no session outside the repo. The thread is told in the hub's words, never git's.
func TestAWorkWakeInAThreadWithAnUnreachableRepoIsRefusedInTheHubsWords(t *testing.T) {
	t.Parallel()
	u := newUnreachableRig(t)
	run(t, u.cfg)

	msg := u.post(t, repoAPI, "Fix it")
	eventually(t, "the thread says why", func() bool { return len(agentReplies(t, u.anna, msg.Id)) == 1 })
	reply := agentReplies(t, u.anna, msg.Id)[0]
	for _, want := range []string{"can't reach `acme/api`", "private", "hub runner repos set", "ask from a channel bound to a repo you can read"} {
		if !strings.Contains(reply, want) {
			t.Fatalf("the refusal %q lacks %q", reply, want)
		}
	}
	noGitText(t, "the refusal", reply, u.reposRoot)
	if got := sessions(t, u.anna, msg.Id, client.ThreadSessionStateStarting, client.ThreadSessionStateWorking, client.ThreadSessionStateWaiting, client.ThreadSessionStateIdle); len(got) != 0 {
		t.Fatalf("a session started: %+v", got)
	}
	if turns := u.turnsOfThread(t, msg.Id); len(turns) != 0 {
		t.Fatalf("the harness ran: %+v", turns)
	}
	if _, err := os.Stat(filepath.Join(u.reposRoot, ".scratch", msg.Id)); err == nil {
		t.Fatal("a work wake made a scratch folder")
	}
}

// A repo whose folder the owner chose isn't there is not cloned and has no checkout: a talk wake still works, in the
// scratch folder, and tells so; the clone isn't tried.
func TestATalkWakeForARepoWithNoCheckoutWorksInTheScratchFolder(t *testing.T) {
	t.Parallel()
	u := newUnreachableRig(t)
	u.set(t, repoAPI, client.RepoPlacementFolder, "/nonexistent/"+uuid.NewString())
	run(t, u.cfg)
	u.waitCheck(t, repoAPI, client.RepoPlacementNotFound)

	msg := u.bobAsks(t, repoAPI, "What is the status of the importer?")
	turn := u.firstTurn(t, msg.Id)
	if want := filepath.Join(u.reposRoot, ".scratch", msg.ThreadId); turn.Dir != want || turn.Repo != "" || !strings.Contains(turn.Prompt, "no checkout of `acme/api`") {
		t.Fatalf("the turn: dir %q (want %q), repo %q, prompt %q", turn.Dir, want, turn.Repo, turn.Prompt)
	}
	if got := u.cloneTries.Load(); got != 0 {
		t.Fatalf("cloned a repo whose folder the owner chose: %d attempts", got)
	}
}
