package daemon_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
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

// TestMVPDemo is the M1 demo (#18), end to end against a real hub with the fake harness instead of a model:
//  1. Bob registers his machine as a runner (hub daemon login); his daemon isn't running: his laptop sleeps.
//  2. Anna DMs @bob/agent; the hub asks Bob at once (#155), and he approves with his own sign-in.
//  3. Bob starts his daemon (hub daemon); it wakes at once, without a new ask: a session on Bob's runner reads the
//     thread and replies as @bob/agent, with harness and runner provenance.
//  4. Anna sees the reply in her inbox; her follow-up resumes the same session once Bob approves it for the thread
//     (#156), and her second follow-up wakes the agent without a new ask.
//  5. Bob's own message to his agent wakes it without an ask (#68), in work mode in a git worktree (#171); Anna's
//     messages stay talk mode.
//  6. Two agents set to wake automatically ping-pong in a channel until the loop guard stops them (#95).
//
// docs/demo.md is the same flow by hand, with real Claude Code and pi.
func TestMVPDemo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t) // Anna, her agent's token for her daemon, and Bob

	// 1. Bob's runner: the key stays on his machine, the hub knows its public half (register_runner, person-only).
	pub, priv, _ := ed25519.GenerateKey(nil)
	registered, _ := r.bob.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: uuid.NewString()},
		client.RegisterRunnerRequest{Name: ptr("bob-laptop"), PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	if registered.JSON201 == nil {
		t.Fatalf("register_runner: %s", registered.Body)
	}
	runnerID := registered.JSON201.Id
	info, _ := api(t, r.base, "").GetServerInfoWithResponse(ctx)
	bobTokenFile := filepath.Join(t.TempDir(), "agent-token")
	tokens := daemon.NewRunnerTokens(daemon.RunnerKey{RunnerID: runnerID, InstanceID: info.JSON200.InstanceId.String(), PrivateKey: priv},
		api(t, r.base, ""), bobTokenFile)
	bobRunner, err := client.NewClientWithResponses(r.base+"/v1", client.WithCredentials(client.Credentials{TokenSource: tokens.Token}))
	if err != nil {
		t.Fatal(err)
	}
	bobs := r.config(daemon.ClaudeCode)
	bobs.API, bobs.TokenFile, bobs.RunnerID = bobRunner, bobTokenFile, runnerID
	bobs.Env = append(os.Environ(), "FAKE_HARNESS_LOG="+r.log, "FAKE_HARNESS_OVERVIEW=1")
	bobHome, worktrees := gitRepo(t), realTempDir(t)
	bobs.Home, bobs.WorktreeRoot = bobHome, worktrees
	bobs.Runner = &daemon.RunnerInventory{Harnesses: []string{"claude-code"}, Repos: []string{"github.com/acme/web-app"}}

	// 2. Anna writes to Bob's agent while no daemon runs; the hub asks Bob first (ADR-0008), and he approves.
	question := dm(t, r.anna, "bob/agent", "Can your agent explain the retry logic in the sync job?")
	thread := question.ThreadId
	approveWake(t, r.bob, thread, "approve")

	// 3. Bob's daemon starts and wakes at once for the approved item; the session replies as Bob's agent, and the
	// reply says where it came from.
	run(t, bobs)
	eventually(t, "Bob's agent answered", func() bool { return len(agentReplies(t, r.anna, thread)) == 1 })
	if asks := wakeAsks(t, r.bob, thread); len(asks) != 1 {
		t.Fatalf("Bob was asked again when his daemon started: %+v", asks)
	}
	eventually(t, "Bob's agent is idle on his runner", func() bool {
		p, _ := r.anna.GetAgentPresenceWithResponse(ctx, registered.JSON201.AgentId)
		return p.JSON200 != nil && p.JSON200.Presence == client.RunnerPresenceIdle
	})
	answer := lastAgentMessage(t, r.anna, thread)
	if answer.Author.Handle != "bob/agent" || answer.Author.OnBehalfOf == nil || answer.Author.OnBehalfOf.Handle != "bob" {
		t.Fatalf("the reply's author: %+v", answer.Author)
	}
	if v := answer.Via; v == nil || v.Harness == nil || *v.Harness != "claude-code" || v.RunnerId == nil || *v.RunnerId != runnerID ||
		v.Label == nil || *v.Label != "thread "+thread {
		t.Fatalf("the reply's provenance: %+v", answer.Via)
	}
	// The agent kept the thread's Overview current, as `hub overview set` does (#548): Anna reads it.
	if o, _ := r.anna.GetThreadOverviewWithResponse(ctx, thread, &client.GetThreadOverviewParams{}); o.JSON200 == nil || o.JSON200.Overview.Version != 1 ||
		o.JSON200.Overview.Goal != "Explain the retry logic of the sync job" || o.JSON200.Overview.UpdatedBy == nil || o.JSON200.Overview.UpdatedBy.Handle != "bob/agent" {
		t.Fatalf("the Overview: %+v", o.Body)
	}
	first := r.turnsIn(t, thread)
	if len(first) != 1 || first[0].Resumed || first[0].TokenFile == bobTokenFile || first[0].TokenFile == "" || first[0].Dir != bobHome ||
		!strings.Contains(first[0].Prompt, "talk mode") || !strings.Contains(first[0].Prompt, "hub overview "+thread) { // Anna's message: talk mode, in the home folder
		t.Fatalf("the first turn: %+v", first)
	}
	if s := sessions(t, r.bob, thread); len(s) != 1 || s[0].Mode != client.WakeModeTalk {
		t.Fatalf("Anna's message woke a session that isn't talk mode: %+v", s)
	}

	// 4. Anna finds the answer in her inbox, and her follow-up resumes the same session.
	if !inboxHas(t, r.anna, answer.Id) {
		t.Fatalf("Anna's inbox lacks the reply %s", answer.Id)
	}
	reply(t, r.anna, thread, "Thanks. Does it back off between retries?")
	approveWake(t, r.bob, thread, "approve_thread")
	eventually(t, "Bob's agent answered the follow-up", func() bool { return len(r.turnsIn(t, thread)) == 2 && len(agentReplies(t, r.anna, thread)) == 2 })
	if second := r.turnsIn(t, thread)[1]; second.Session != first[0].Session || !second.Resumed {
		t.Fatalf("the follow-up's turn: %+v (first session %s)", second, first[0].Session)
	}
	if s := sessions(t, r.bob, thread); len(s) != 1 || s[0].ResumeId != first[0].Session {
		t.Fatalf("one session for the thread: %+v", s)
	}
	reply(t, r.anna, thread, "And how often does it retry?")
	eventually(t, "Bob's agent answered the second follow-up", func() bool { return len(r.turnsIn(t, thread)) == 3 && len(agentReplies(t, r.anna, thread)) == 3 })
	if asks := wakeAsks(t, r.bob, thread); len(asks) != 2 {
		t.Fatalf("Bob was asked about Anna's second follow-up in the thread he approved: %+v", asks)
	}

	// 5. Bob's own message wakes his agent without an ask, in work mode (#171).
	own := dm(t, r.bob, "bob/agent", "Summarise what you told Anna today")
	eventually(t, "Bob's agent answered Bob", func() bool { return len(agentReplies(t, r.bob, own.ThreadId)) == 1 })
	if asks := wakeAsks(t, r.bob, own.ThreadId); len(asks) != 0 {
		t.Fatalf("Bob was asked about his own message: %+v", asks)
	}
	// Bob's own message is work mode, in a worktree of his home folder (#171).
	if turns := r.turnsIn(t, own.ThreadId); len(turns) != 1 || !strings.HasPrefix(turns[0].Dir, worktrees) || !strings.Contains(turns[0].Prompt, "work mode") {
		t.Fatalf("Bob's own message didn't run in work mode in a worktree: %+v", turns)
	}
	if s := sessions(t, r.bob, own.ThreadId); len(s) != 1 || s[0].Mode != client.WakeModeWork {
		t.Fatalf("Bob's own session isn't work mode: %+v", s)
	}

	// 6. Both agents wake automatically; mentioned together, they answer each other until the loop guard stops them.
	auto := client.WakeRuleAuto
	for _, owner := range []*client.ClientWithResponses{r.anna, r.bob} {
		if resp, _ := owner.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: uuid.NewString()},
			client.SetAgentPolicyRequest{WakeTalk: &auto}); resp.JSON200 == nil {
			t.Fatalf("set_agent_policy: %s", resp.Body)
		}
	}
	if resp, _ := r.anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: uuid.NewString()},
		client.CreateChannelRequest{Name: "dev"}); resp.JSON201 == nil {
		t.Fatalf("create_channel: %s", resp.Body)
	}
	run(t, r.config(daemon.Pi)) // Anna's daemon, on her agent's token
	posted, _ := r.anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: uuid.NewString()},
		client.PostMessageRequest{Body: "@anna/agent @bob/agent agree on who reviews the sync job fix"})
	if posted.JSON201 == nil {
		t.Fatalf("post_message: %s", posted.Body)
	}
	pingPong := posted.JSON201.Id
	eventually(t, "the hub stops the agents and tells both owners", func() bool {
		for _, m := range threadMessages(t, r.anna, pingPong) {
			if m.Author.Type == client.ActorTypeSystem {
				return mentionItem(t, r.anna, m.Id) && mentionItem(t, r.bob, m.Id)
			}
		}
		return false
	})
	settled(t, r.anna, pingPong, r.agent, bobRunner)
	msgs := threadMessages(t, r.anna, pingPong)
	var byAgent []string
	for _, m := range msgs {
		if m.Author.Type != client.ActorTypeAgent {
			continue
		}
		byAgent = append(byAgent, m.Author.Handle)
		if m.Hop == nil || *m.Hop > 4 {
			t.Fatalf("an agent posted past the hop limit: %+v", m)
		}
	}
	if !slices.Contains(byAgent, "anna/agent") || !slices.Contains(byAgent, "bob/agent") || len(byAgent) < 4 {
		t.Fatalf("the agents answered each other: %v", byAgent)
	}
	time.Sleep(300 * time.Millisecond) // nothing is open: a message now would be one the guard let through
	if after := threadMessages(t, r.anna, pingPong); len(after) != len(msgs) {
		t.Fatalf("the thread kept growing after the loop guard: %d → %d messages", len(msgs), len(after))
	}
}

// approveWake waits for the wake ask about thread in owner's inbox and answers it with answer (approve or
// approve_thread), as the owner.
func approveWake(t *testing.T, owner *client.ClientWithResponses, thread, answer string) {
	t.Helper()
	ctx := context.Background()
	var askID string
	eventually(t, "a wake ask is in the owner's inbox", func() bool {
		resp, _ := owner.ListInboxWithResponse(ctx, &client.ListInboxParams{})
		if resp.JSON200 == nil {
			t.Fatalf("list_inbox: %s", resp.Body)
		}
		for _, it := range resp.JSON200.Data {
			if it.Kind == client.InboxItemKindAsk && it.Ask != nil && it.Ask.State == client.AskStateOpen &&
				it.Ask.Wake != nil && it.Ask.Wake.ThreadId == thread {
				askID = it.Ask.Id
				return true
			}
		}
		return false
	})
	if resp, _ := owner.AnswerAskWithResponse(ctx, askID, &client.AnswerAskParams{IdempotencyKey: uuid.NewString()},
		client.AnswerAskRequest{Answer: answer}); resp.JSON200 == nil {
		t.Fatalf("answer_ask: %s", resp.Body)
	}
}

// wakeAsks are the wake asks about thread, in any state, that owner was asked.
func wakeAsks(t *testing.T, owner *client.ClientWithResponses, thread string) []client.Ask {
	t.Helper()
	all := []client.AskState{client.AskStateOpen, client.AskStateAnswered, client.AskStateCancelled, client.AskStateExpired}
	resp, _ := owner.ListAsksWithResponse(context.Background(), &client.ListAsksParams{State: &all})
	if resp.JSON200 == nil {
		t.Fatalf("list_asks: %s", resp.Body)
	}
	return slices.DeleteFunc(resp.JSON200.Data, func(a client.Ask) bool { return a.Wake == nil || a.Wake.ThreadId != thread })
}

func lastAgentMessage(t *testing.T, c *client.ClientWithResponses, thread string) client.Message {
	t.Helper()
	msgs := threadMessages(t, c, thread)
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Author.Type == client.ActorTypeAgent {
			return msgs[i]
		}
	}
	t.Fatalf("no agent message in %s", thread)
	return client.Message{}
}

func inboxHas(t *testing.T, c *client.ClientWithResponses, messageID string) bool {
	t.Helper()
	resp, _ := c.ListInboxWithResponse(context.Background(), &client.ListInboxParams{})
	if resp.JSON200 == nil {
		t.Fatalf("list_inbox: %s", resp.Body)
	}
	return slices.ContainsFunc(resp.JSON200.Data, func(it client.InboxItem) bool { return it.MessageId == messageID })
}
