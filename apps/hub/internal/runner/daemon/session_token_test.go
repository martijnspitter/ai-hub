package daemon_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Session tokens, slice 3 (ADR-0034, #275): a daemon that runs as a runner gives each session a token of its own.

func sha(s string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(s)))
	return hex.EncodeToString(sum[:])
}

func channelThread(t *testing.T, c *client.ClientWithResponses, channel, body string) client.Message {
	t.Helper()
	resp, _ := c.PostMessageWithResponse(context.Background(), channel, &client.PostMessageParams{IdempotencyKey: uuid.NewString()}, client.PostMessageRequest{Body: body})
	if resp.JSON201 == nil {
		t.Fatalf("post_message: %s", resp.Body)
	}
	return *resp.JSON201
}

func createDev(t *testing.T, owner *client.ClientWithResponses) {
	t.Helper()
	if resp, _ := owner.CreateChannelWithResponse(context.Background(), &client.CreateChannelParams{IdempotencyKey: uuid.NewString()}, client.CreateChannelRequest{Name: "dev"}); resp.JSON201 == nil {
		t.Fatalf("create_channel: %s", resp.Body)
	}
}

// A thread session reaches only its thread, runs with a token of its own (0600, a file of its own, not the runner's),
// the token is revoked and its file removed when the turn ends, and the runner's token never reaches the session.
func TestARunnersSessionGetsATokenOfItsOwnThatEndsWithTheTurn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	cfg, runnerID := runnerDaemon(t, r, "laptop")
	cfg.SessionTokenDir = filepath.Join(t.TempDir(), "tokens")
	leaked := filepath.Join(t.TempDir(), "leaked-token")
	private := dm(t, r.anna, "bob", "Between us: the salary review.") // a thread the agent's session must not reach
	cfg.Env = append(cfg.Env, "FAKE_HARNESS_PROBE_THREAD="+private.ThreadId, "FAKE_HARNESS_TOKEN_OUT="+leaked)
	run(t, cfg)

	// Bob's message wakes Anna's agent for talk: a `thread` token.
	question := channelOrDM(t, r)
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.bob, question.ThreadId)) == 1 })
	turn := waitFirst(t, "turnsOf", func() []Turn { return turnsOf(t, r, cfg) })
	if turn.TokenFile == "" || filepath.Dir(turn.TokenFile) != cfg.SessionTokenDir || turn.TokenFile == cfg.TokenFile || turn.TokenInEnv {
		t.Fatalf("the session's token file: %+v (runner's %s)", turn, cfg.TokenFile)
	}
	if turn.TokenPerm != 0o600 {
		t.Fatalf("the token file's permissions: %o", turn.TokenPerm)
	}
	if turn.ProbeThread != http.StatusForbidden || turn.ProbeRunners != http.StatusForbidden {
		t.Fatalf("a thread session reached beyond its thread: reply elsewhere %d, runner administration %d", turn.ProbeThread, turn.ProbeRunners)
	}
	// The runner's own token is another token than the session's: it never went to the session.
	runnerToken, _ := os.ReadFile(cfg.TokenFile)
	if len(runnerToken) > 0 && turn.TokenHash == sha(string(runnerToken)) {
		t.Fatal("the session ran with the runner's token")
	}
	// When the turn ended its token was revoked and its file removed.
	eventually(t, "the token file was removed", func() bool { _, err := os.Stat(turn.TokenFile); return os.IsNotExist(err) })
	raw, err := os.ReadFile(leaked)
	if err != nil {
		t.Fatal(err)
	}
	if me, _ := api(t, r.base, strings.TrimSpace(string(raw))).GetMeWithResponse(context.Background(), &client.GetMeParams{}); me.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("the session's token after its turn: %d %s", me.StatusCode(), me.Body)
	}
	if bound := sessions(t, r.anna, question.ThreadId); len(bound) != 1 || bound[0].RunnerId == nil || *bound[0].RunnerId != runnerID {
		t.Fatalf("the thread's session: %+v", bound)
	}
}

// channelOrDM is Bob's message to Anna's agent (talk mode, someone else's words).
func channelOrDM(t *testing.T, r rig) client.Message {
	t.Helper()
	return dm(t, r.bob, "anna/agent", "What does the importer do?")
}

// The owner's own turn is an agent token: it can write in any thread.
func TestTheOwnersTurnGetsAnAgentToken(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg, _ := runnerDaemon(t, r, "laptop")
	cfg.Home, cfg.WorktreeRoot = gitRepo(t), realTempDir(t)
	other := dm(t, r.anna, "bob", "Another thread")
	cfg.Env = append(cfg.Env, "FAKE_HARNESS_PROBE_THREAD="+other.ThreadId)
	run(t, cfg)
	own := dm(t, r.anna, "anna/agent", "Look at the importer")
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, own.ThreadId)) == 1 })
	turn := waitFirst(t, "turnsOf", func() []Turn { return turnsOf(t, r, cfg) })
	if turn.ProbeThread != http.StatusCreated || turn.ProbeRunners != http.StatusForbidden {
		t.Fatalf("an owner turn: reply elsewhere %d (want 201), runner administration %d (want 403)", turn.ProbeThread, turn.ProbeRunners)
	}
}

// A long turn's token is renewed: the file is rewritten while the turn runs, and the session keeps working.
func TestARunningTurnsTokenFileIsRewrittenByRenewal(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	cfg, _ := runnerDaemon(t, r, "laptop")
	cfg.TokenRenew = 200 * time.Millisecond
	cfg.Env = append(cfg.Env, "FAKE_HARNESS_AWAIT_RENEWAL=1")
	run(t, cfg)
	question := channelOrDM(t, r)
	// The reply after the sleep reads the file again: it works only with the renewed token.
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.bob, question.ThreadId)) == 1 })
	turn := waitFirst(t, "turnsOf", func() []Turn { return turnsOf(t, r, cfg) })
	if turn.TokenHash == "" || turn.TokenHashEnd == "" || turn.TokenHash == turn.TokenHashEnd {
		t.Fatalf("renewal didn't rewrite the token file: start %q end %q", turn.TokenHash, turn.TokenHashEnd)
	}
}

// The owner writing in a thread that someone else's words started gets a session (and a token) of her own: the
// first session's `thread` token never carries over to her turn (a session never gets a wider token; when its mode
// would have let it resume, the hub refuses with session_scope_narrower and the daemon starts a new session).
func TestTheOwnersReplyInSomeoneElsesThreadGetsAnAgentToken(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	allowAnyoneToWake(t, r.anna)
	createDev(t, r.anna)
	cfg, _ := runnerDaemon(t, r, "laptop")
	cfg.Home, cfg.WorktreeRoot = gitRepo(t), realTempDir(t)
	private := dm(t, r.anna, "bob", "Between us.")
	cfg.Env = append(cfg.Env, "FAKE_HARNESS_PROBE_THREAD="+private.ThreadId)
	run(t, cfg)

	root := channelThread(t, r.bob, "dev", "@anna/agent what changed in the importer?")
	eventually(t, "the agent answered Bob", func() bool { return len(agentReplies(t, r.bob, root.ThreadId)) == 1 })
	first := sessions(t, r.anna, root.ThreadId)
	if len(first) != 1 || first[0].Mode != client.WakeModeTalk {
		t.Fatalf("the first session: %+v", first)
	}
	reply(t, r.anna, root.ThreadId, "@anna/agent go ahead and fix it")
	eventually(t, "the agent answered Anna", func() bool { return len(agentReplies(t, r.anna, root.ThreadId)) == 2 })
	turns := turnsOf(t, r, cfg)
	if len(turns) != 2 || turns[0].ProbeThread != http.StatusForbidden || turns[1].ProbeThread != http.StatusCreated || turns[0].TokenHash == turns[1].TokenHash {
		t.Fatalf("Bob's turn then Anna's: %+v", turns)
	}
	if open := sessions(t, r.anna, root.ThreadId); len(open) != 1 || open[0].Id == first[0].Id || open[0].Mode != client.WakeModeWork {
		t.Fatalf("the open sessions after the owner wrote in the thread: %+v (first %s)", open, first[0].Id)
	}
}

// A lead woken for its sub-agents (#195) has no inbox item: its token comes from the hub's swarm record (the swarm the
// lead started, a sub-agent of which ended), as an agent token, so it can add to the swarm again. A runner can't replay it.
func TestARunnersLeadWakeMintsFromTheSwarmRecord(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	cfg, _ := runnerDaemon(t, r, "laptop")
	cfg.Env = append(cfg.Env, "FAKE_HARNESS_SWARM=start")
	cfg.Home, cfg.WorktreeRoot, cfg.SwarmPoll = gitRepo(t), realTempDir(t), 50*time.Millisecond
	for _, kv := range cfg.Env {
		if log, ok := strings.CutPrefix(kv, "FAKE_HARNESS_LOG="); ok {
			r.log = log // the runner daemon's own log
		}
	}
	swarm, first := leadASwarm(t, r, cfg)

	eventually(t, "the lead was woken after each sub-agent ended", func() bool { return len(r.turnsIn(t, first.Thread)) == 3 })
	var lead []Turn
	for _, turn := range turnsOf(t, r, cfg) {
		if turn.Thread == first.Thread {
			lead = append(lead, turn)
		}
	}
	if len(lead) != 3 {
		t.Fatalf("the lead's turns: %d", len(lead))
	}
	if lead[1].SwarmAdd != 201 || lead[1].TokenHash == "" || lead[1].TokenHash == lead[0].TokenHash || !lead[1].SwarmKey {
		t.Fatalf("the woken lead: add %d, token %q (first turn's %q), key %v", lead[1].SwarmAdd, lead[1].TokenHash, lead[0].TokenHash, lead[1].SwarmKey)
	}
	if sw := swarmOf(t, r.anna, swarm.Id); len(sw.SubAgents) != 2 {
		t.Fatalf("the swarm: %+v", sw.SubAgents)
	}
}
