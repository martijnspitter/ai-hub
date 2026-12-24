package daemon_test

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// fakeHarness is testdata/fakeharness, built once: it stands in for pi and Claude Code, so no test calls a model.
var fakeHarness string

// maxParallel is how many of the package's tests run at once unless -parallel says otherwise. Each starts a hub, a
// daemon and harness processes, and under -race they are CPU-bound: past about four at once (measured on 18 cores) the
// package gets no faster, and the slowest tests' waits come near their deadlines (#749).
const maxParallel = 4

func TestMain(m *testing.M) {
	flag.Parse()
	parallelSet := false
	flag.Visit(func(f *flag.Flag) { parallelSet = parallelSet || f.Name == "test.parallel" })
	if !parallelSet {
		if err := flag.Set("test.parallel", strconv.Itoa(min(maxParallel, runtime.GOMAXPROCS(0)))); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	dir, err := os.MkdirTemp("", "fakeharness")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakeHarness = filepath.Join(dir, "fakeharness")
	if out, err := exec.CommandContext(context.Background(), "go", "build", "-o", fakeHarness, "./testdata/fakeharness").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build the fake harness: %v\n%s", err, out)
		os.Exit(1)
	}
	// Run it once so the first test doesn't pay for the first run of a new binary (macOS scans it on first exec, which
	// under load can take longer than a test's wait for its first turn). Its exit status is of no interest.
	_ = exec.CommandContext(context.Background(), fakeHarness).Run()
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// Turn is what the fake harness records about one run.
type Turn struct {
	Args         []string  `json:"args"`
	Session      string    `json:"session"`
	Resumed      bool      `json:"resumed"`
	Thread       string    `json:"thread"`
	Prompt       string    `json:"prompt"`
	Dir          string    `json:"dir"`
	Harness      string    `json:"harness"`
	SessionLabel string    `json:"session_label"`
	TokenFile    string    `json:"token_file"`
	TokenInEnv   bool      `json:"token_in_env"`
	Trigger      string    `json:"trigger"`
	Repo         string    `json:"repo"`
	Home         string    `json:"home"`
	SecretInEnv  bool      `json:"secret_in_env"`
	Canary       bool      `json:"canary"`
	SwarmKey     bool      `json:"swarm_key"`
	SwarmStart   int       `json:"swarm_start"`
	SwarmAdd     int       `json:"swarm_add"`
	SwarmKeyHash string    `json:"swarm_key_hash"`
	SwarmSecret  bool      `json:"swarm_secret"`
	TokenHashEnd string    `json:"token_hash_end"`
	TokenHash    string    `json:"token_hash"`
	TokenPerm    uint32    `json:"token_perm"`
	ProbeThread  int       `json:"probe_thread"`
	ProbeRunners int       `json:"probe_runners"`
	Cut          bool      `json:"cut"`
	Limited      bool      `json:"limited"`
	CommandJSON  string    `json:"command_json"`
	Start        time.Time `json:"start"`
	End          time.Time `json:"end"`
}

// loadEmbedded reads what a hub reads from the binary, once for the test binary instead of for every hub a test starts (#880).
var loadEmbedded = sync.OnceValues(server.LoadEmbedded)

func startHub(t *testing.T) string {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	embedded, err := loadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	s, err := server.NewFrom(ctx, embedded, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		s.Close()
	})
	return "http://" + ln.Addr().String()
}

func api(t *testing.T, base, token string) *client.ClientWithResponses {
	t.Helper()
	c, err := client.NewClientWithResponses(base+"/v1", client.WithCredentials(client.Credentials{Token: token}))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// person signs someone in and returns a client acting as them.
func person(t *testing.T, base, email, name string) *client.ClientWithResponses {
	t.Helper()
	resp, err := api(t, base, "").CreateDevTokenWithResponse(context.Background(), client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: &name})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("sign in %s: %v", email, err)
	}
	return api(t, base, resp.JSON201.Token)
}

// agentToken mints owner's agent a token into a file, the way the docs set the daemon up.
func agentToken(t *testing.T, owner *client.ClientWithResponses) (file, token string) {
	t.Helper()
	resp, err := owner.CreateAgentTokenWithResponse(context.Background(), client.CreateAgentTokenRequest{Name: ptr("daemon")})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create_agent_token: %v", err)
	}
	file = filepath.Join(t.TempDir(), "agent-token")
	if err := os.WriteFile(file, []byte(resp.JSON201.Token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return file, resp.JSON201.Token
}

func ptr[T any](v T) *T { return &v }

// dm posts a new thread in from's direct conversation with handle and returns its message.
func dm(t *testing.T, from *client.ClientWithResponses, handle, body string) client.Message {
	t.Helper()
	ctx := context.Background()
	conv, _ := from.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: uuid.NewString()},
		client.CreateDirectConversationRequest{Participants: []string{handle}})
	c := conv.JSON201
	if c == nil {
		c = conv.JSON200
	}
	if c == nil {
		t.Fatalf("create_direct_conversation: %s", conv.Body)
	}
	msg, _ := from.PostDirectMessageWithResponse(ctx, c.Id, &client.PostDirectMessageParams{IdempotencyKey: uuid.NewString()},
		client.PostMessageRequest{Body: body, Addressed: &[]string{handle}}) // for that handle: an agent is mentioned, and woken (#833)
	if msg.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", msg.Body)
	}
	return *msg.JSON201
}

func reply(t *testing.T, c *client.ClientWithResponses, thread, body string) client.Message {
	t.Helper()
	resp, _ := c.ReplyToThreadWithResponse(context.Background(), thread, &client.ReplyToThreadParams{IdempotencyKey: uuid.NewString()},
		client.ReplyToThreadRequest{Body: body})
	if resp.JSON201 == nil {
		t.Fatalf("reply_to_thread: %s", resp.Body)
	}
	return *resp.JSON201
}

// agentReplies are the messages the agent wrote in the thread.
func agentReplies(t *testing.T, c *client.ClientWithResponses, thread string) []string {
	t.Helper()
	resp, _ := c.GetThreadWithResponse(context.Background(), thread, &client.GetThreadParams{})
	if resp.JSON200 == nil {
		t.Fatalf("get_thread: %s", resp.Body)
	}
	var out []string
	for _, m := range resp.JSON200.Messages {
		if m.Author.Type == client.ActorTypeAgent {
			out = append(out, m.Body)
		}
	}
	return out
}

func sessions(t *testing.T, c *client.ClientWithResponses, thread string, states ...client.ThreadSessionState) []client.ThreadSession {
	t.Helper()
	params := &client.ListThreadSessionsParams{ThreadId: &thread}
	if len(states) > 0 {
		params.State = &states
	}
	resp, _ := c.ListThreadSessionsWithResponse(context.Background(), params)
	if resp.JSON200 == nil {
		t.Fatalf("list_thread_sessions: %s", resp.Body)
	}
	return resp.JSON200.Data
}

func itemState(t *testing.T, agent *client.ClientWithResponses, messageID string) client.InboxItemState {
	t.Helper()
	all := []client.InboxItemState{
		client.InboxItemStatePending, client.InboxItemStateDelivered, client.InboxItemStateAcked, client.InboxItemStateDone, client.InboxItemStateDismissed,
	}
	resp, _ := agent.ListInboxWithResponse(context.Background(), &client.ListInboxParams{State: &all})
	if resp.JSON200 == nil {
		t.Fatalf("list_inbox: %s", resp.Body)
	}
	for _, it := range resp.JSON200.Data {
		if it.MessageId == messageID {
			return it.State
		}
	}
	t.Fatalf("no inbox item for %s", messageID)
	return ""
}

// waitFirst waits until get returns a record, then returns the first one. A record that never comes fails the test
// with a message instead of panicking on [0], which would abort the whole package and hide every later result (#464).
func waitFirst[T any](t *testing.T, what string, get func() []T) T {
	t.Helper()
	var all []T
	eventually(t, "there is a record from "+what, func() bool {
		all = get()
		return len(all) > 0
	})
	return all[0]
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting until %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// hold makes the fake harness's turns run until release is called ($FAKE_HARNESS_HOLD), so a test acts while a turn
// is in flight without sleeping for a guess at how long it takes (#749). The test's end releases it at the latest.
func hold(t *testing.T) (env string, release func()) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "release")
	release = func() {
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(release)
	return "FAKE_HARNESS_HOLD=" + file, release
}

// settled waits until the agents are done with thread: none of their items in it is open and no session of it is
// starting or working. Nothing then wakes them again unless someone posts (#749: no fixed wait for "they settle down").
func settled(t *testing.T, owner *client.ClientWithResponses, thread string, agents ...*client.ClientWithResponses) {
	t.Helper()
	open := []client.InboxItemState{client.InboxItemStatePending, client.InboxItemStateDelivered, client.InboxItemStateAcked}
	eventually(t, "the agents settled down in "+thread, func() bool {
		if len(sessions(t, owner, thread, client.ThreadSessionStateStarting, client.ThreadSessionStateWorking)) > 0 {
			return false
		}
		for _, agent := range agents {
			resp, _ := agent.ListInboxWithResponse(context.Background(), &client.ListInboxParams{State: &open})
			if resp.JSON200 == nil {
				t.Fatalf("list_inbox: %s", resp.Body)
			}
			for _, it := range resp.JSON200.Data {
				if it.Message.ThreadId == thread {
					return false
				}
			}
		}
		return true
	})
}

type rig struct {
	base      string
	anna      *client.ClientWithResponses // the owner
	agent     *client.ClientWithResponses // her agent, with the daemon's token
	bob       *client.ClientWithResponses
	tokenFile string
	token     string
	log       string // the fake harness's turns
	workdir   string
}

func newRig(t *testing.T) rig {
	t.Helper()
	base := startHub(t)
	anna := person(t, base, "anna@acme.test", "Anna")
	file, token := agentToken(t, anna)
	workdir, err := filepath.EvalSymlinks(t.TempDir()) // as the harness sees it (macOS: /var is /private/var)
	if err != nil {
		t.Fatal(err)
	}
	return rig{
		base: base, anna: anna, agent: api(t, base, token), bob: person(t, base, "bob@acme.test", "Bob"),
		tokenFile: file, token: token, log: filepath.Join(t.TempDir(), "turns.jsonl"), workdir: workdir,
	}
}

// config is a daemon for Anna's agent that runs the fake harness with recipe's arguments; env adds to the fake's.
func (r rig) config(recipe daemon.Recipe, env ...string) daemon.Config {
	recipe.Bin = fakeHarness
	return daemon.Config{
		API: r.agent, Server: r.base, TokenFile: r.tokenFile, Recipe: recipe, Home: r.workdir,
		Env:  append(append(os.Environ(), "HUB_TOKEN="+r.token, "FAKE_HARNESS_LOG="+r.log), env...),
		Poll: 5 * time.Second, Hold: 30 * time.Second, SwarmKeyFile: filepath.Join(filepath.Dir(r.log), "swarm-keys.json"),
	}
}

// run runs a daemon until the test ends or stop is called.
func run(t *testing.T, cfg daemon.Config) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- daemon.New(cfg).Run(ctx) }()
	var once sync.Once
	stop = func() {
		once.Do(func() {
			cancel()
			if err := <-done; err != nil {
				t.Errorf("daemon: %v", err)
			}
		})
	}
	t.Cleanup(stop)
	return stop
}

func (r rig) turns(t *testing.T) []Turn {
	t.Helper()
	f, err := os.Open(r.log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []Turn
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var turn Turn
		if err := json.Unmarshal(sc.Bytes(), &turn); err != nil {
			t.Fatal(err)
		}
		out = append(out, turn)
	}
	return out
}

func (r rig) turnsIn(t *testing.T, thread string) []Turn {
	t.Helper()
	return slices.DeleteFunc(r.turns(t), func(turn Turn) bool { return turn.Thread != thread })
}

// A DM to the agent wakes a session that answers in the thread; a follow-up resumes the same session; a daemon
// restart resumes it too instead of starting a second one (#14). The same with both recipes.
func TestADirectMessageWakesASessionAndFollowUpsResumeIt(t *testing.T) {
	t.Parallel()
	for _, recipe := range []daemon.Recipe{daemon.Pi, daemon.ClaudeCode} {
		t.Run(recipe.Harness, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			stop := run(t, r.config(recipe))

			// Anna's own message needs no approval (#68).
			question := dm(t, r.anna, "anna/agent", "What does the migration in this branch do?")
			eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, question.ThreadId)) == 1 && len(r.turns(t)) == 1 })
			first := r.turns(t)
			if len(first) != 1 {
				t.Fatalf("turns: %+v", first)
			}
			turn := first[0]
			bound := sessions(t, r.anna, question.ThreadId)
			if len(bound) != 1 || bound[0].ResumeId != turn.Session || bound[0].Harness != recipe.Harness || turn.Resumed {
				t.Fatalf("the thread's session on the hub: %+v; the turn: %+v", bound, turn)
			}
			eventually(t, "the session is idle", func() bool {
				s := sessions(t, r.anna, question.ThreadId)
				return len(s) == 1 && s[0].State == client.ThreadSessionStateIdle && s[0].Holder == nil
			})
			// The turn ran in the workdir, as the agent through the token file, labelled with its harness and thread.
			if turn.Thread != question.ThreadId || turn.Dir != r.workdir || turn.Harness != recipe.Harness || turn.TokenFile != r.tokenFile ||
				turn.TokenInEnv || turn.SessionLabel != "thread "+question.ThreadId || slices.Contains(turn.Args, r.token) ||
				turn.Trigger != question.Id {
				t.Fatalf("the turn's environment: %+v", turn)
			}
			// The prompt points at the thread; the message itself never goes into it. Anna's own message: work mode.
			if turn.Prompt != recipe.WorkPrompt(question.ThreadId, question.ChannelId, "", daemon.FirstWake) || strings.Contains(turn.Prompt, "migration") {
				t.Fatalf("prompt: %q", turn.Prompt)
			}
			eventually(t, "the item is done", func() bool { return itemState(t, r.agent, question.Id) == client.InboxItemStateDone })

			// A follow-up resumes the same session.
			followUp := reply(t, r.anna, question.ThreadId, "And is it safe to run today?")
			eventually(t, "the agent answered again", func() bool { return len(agentReplies(t, r.anna, question.ThreadId)) == 2 && len(r.turns(t)) == 2 })
			second := r.turns(t)[1]
			if second.Session != turn.Session || (recipe.Harness == "claude-code") != second.Resumed {
				t.Fatalf("the follow-up's turn: %+v", second)
			}
			// A resumed session keeps its context: it is told to read only what's new (#285).
			if second.Prompt != recipe.WorkPrompt(question.ThreadId, question.ChannelId, "", daemon.Resumed) {
				t.Fatalf("the resumed turn's prompt: %q", second.Prompt)
			}
			eventually(t, "the follow-up is done", func() bool { return itemState(t, r.agent, followUp.Id) == client.InboxItemStateDone })

			// A restarted daemon resumes the thread's session instead of starting a second one.
			stop()
			run(t, r.config(recipe))
			reply(t, r.anna, question.ThreadId, "Thanks! One more: does it lock the table?")
			eventually(t, "the agent answered after the restart", func() bool {
				return len(agentReplies(t, r.anna, question.ThreadId)) == 3 && len(r.turns(t)) == 3
			})
			if third := r.turns(t)[2]; third.Session != turn.Session {
				t.Fatalf("after a restart: %+v", third)
			}
			all := []client.ThreadSessionState{
				client.ThreadSessionStateStarting, client.ThreadSessionStateWorking, client.ThreadSessionStateWaiting,
				client.ThreadSessionStateIdle, client.ThreadSessionStateEnded,
			}
			if got := sessions(t, r.anna, question.ThreadId, all...); len(got) != 1 {
				t.Fatalf("one session for the thread: %+v", got)
			}
		})
	}
}

// Two threads run in two sessions at once; a message that arrives while its thread's turn runs joins that thread's
// session in the next turn; never more than MaxParallel turns at once (#14).
func TestThreadsRunInParallelAndAFollowUpJoinsItsBusyThread(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	held, release := hold(t)
	cfg := r.config(daemon.Pi, held)
	cfg.MaxParallel = 2
	run(t, cfg)

	a := dm(t, r.anna, "anna/agent", "Thread A")
	b := dm(t, r.anna, "anna/agent", "Thread B")
	working := func(thread string) bool {
		s := sessions(t, r.anna, thread)
		return len(s) == 1 && s[0].State == client.ThreadSessionStateWorking
	}
	eventually(t, "A's and B's first turns run", func() bool { return working(a.ThreadId) && working(b.ThreadId) })
	more := reply(t, r.anna, a.ThreadId, "A, one more thing")
	c := dm(t, r.anna, "anna/agent", "Thread C")
	eventually(t, "the daemon took A's follow-up while A's turn runs", func() bool {
		st := itemState(t, r.agent, more.Id)
		return st == client.InboxItemStateDelivered || st == client.InboxItemStateAcked
	})
	release()
	eventually(t, "every message is answered", func() bool {
		return len(agentReplies(t, r.anna, a.ThreadId)) == 2 && len(agentReplies(t, r.anna, b.ThreadId)) == 1 &&
			len(agentReplies(t, r.anna, c.ThreadId)) == 1 && len(r.turns(t)) == 4
	})

	turnsA := r.turnsIn(t, a.ThreadId)
	if len(turnsA) != 2 || turnsA[0].Session != turnsA[1].Session || turnsA[1].Start.Before(turnsA[0].End) {
		t.Fatalf("the follow-up joins A's session after its turn: %+v", turnsA)
	}
	if len(sessions(t, r.anna, a.ThreadId)) != 1 || len(sessions(t, r.anna, b.ThreadId)) != 1 {
		t.Fatal("one session per thread")
	}
	if tb := r.turnsIn(t, b.ThreadId); tb[0].Session == turnsA[0].Session {
		t.Fatal("threads get their own sessions")
	}
	// Turns overlapped, but never more than two at once.
	turns := r.turns(t)
	most := 0
	for _, x := range turns {
		n := 0
		for _, y := range turns {
			if !y.Start.After(x.Start) && y.End.After(x.Start) {
				n++
			}
		}
		most = max(most, n)
	}
	if most != 2 {
		t.Fatalf("at most two turns at once, and two did run together: %d", most)
	}
}

// Someone else's message waits for the owner's approval (ADR-0008); meanwhile the owner's own threads keep flowing.
// A denied wake-up dismisses the item and runs nothing.
func TestWakeAsksWaitForTheOwnerWhileOtherThreadsFlow(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	run(t, r.config(daemon.ClaudeCode))
	ctx := context.Background()

	fromBob := dm(t, r.bob, "anna/agent", "Can your agent look at the flaky test?")
	var askID string
	eventually(t, "Anna is asked", func() bool {
		resp, _ := r.anna.ListAsksWithResponse(ctx, &client.ListAsksParams{})
		if resp.JSON200 == nil || len(resp.JSON200.Data) == 0 {
			return false
		}
		askID = resp.JSON200.Data[0].Id
		return true
	})
	own := dm(t, r.anna, "anna/agent", "Meanwhile: summarise yesterday's incident")
	eventually(t, "Anna's own thread is answered while the ask waits", func() bool { return len(agentReplies(t, r.anna, own.ThreadId)) == 1 })
	if got := agentReplies(t, r.bob, fromBob.ThreadId); len(got) != 0 {
		t.Fatalf("bob's thread ran before Anna approved: %v", got)
	}

	if resp, _ := r.anna.AnswerAskWithResponse(ctx, askID, &client.AnswerAskParams{IdempotencyKey: uuid.NewString()},
		client.AnswerAskRequest{Answer: "approve"}); resp.JSON200 == nil {
		t.Fatalf("answer_ask: %s", resp.Body)
	}
	eventually(t, "bob's thread is answered once approved", func() bool { return len(agentReplies(t, r.bob, fromBob.ThreadId)) == 1 })

	denied := dm(t, r.bob, "anna/agent", "And the deploy script?")
	eventually(t, "Anna is asked again", func() bool {
		resp, _ := r.anna.ListAsksWithResponse(ctx, &client.ListAsksParams{})
		if resp.JSON200 == nil || len(resp.JSON200.Data) == 0 {
			return false
		}
		askID = resp.JSON200.Data[0].Id
		return resp.JSON200.Data[0].Wake != nil && resp.JSON200.Data[0].Wake.ThreadId == denied.ThreadId
	})
	if resp, _ := r.anna.AnswerAskWithResponse(ctx, askID, &client.AnswerAskParams{IdempotencyKey: uuid.NewString()},
		client.AnswerAskRequest{Answer: "deny"}); resp.JSON200 == nil {
		t.Fatalf("answer_ask: %s", resp.Body)
	}
	eventually(t, "the denied item is dismissed", func() bool { return itemState(t, r.agent, denied.Id) == client.InboxItemStateDismissed })
	if got := r.turnsIn(t, denied.ThreadId); len(got) != 0 {
		t.Fatalf("a denied wake-up ran: %+v", got)
	}
}

// TestTheDaemonFollowsDecisionsMadeWhileItWasStopped covers #155: the hub decides as the items arrive, and a daemon
// that starts later wakes at once for an approved item, dismisses a declined one, and waits on a pending wake ask.
func TestTheDaemonFollowsDecisionsMadeWhileItWasStopped(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	ctx := context.Background()
	// Anna has a runner (the hub asks about wake-ups only then, #167); it isn't the daemon of this test.
	pub, _, _ := ed25519.GenerateKey(nil)
	if reg, err := r.anna.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: "runner-1"},
		client.RegisterRunnerRequest{Name: ptr("laptop"), PublicKey: base64.RawURLEncoding.EncodeToString(pub)}); err != nil || reg.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, reg.Body)
	}
	wakeAsk := func(thread string) string {
		t.Helper()
		resp, _ := r.anna.ListAsksWithResponse(ctx, &client.ListAsksParams{})
		if resp.JSON200 == nil {
			t.Fatalf("list_asks: %s", resp.Body)
		}
		for _, a := range resp.JSON200.Data {
			if a.Wake != nil && a.Wake.ThreadId == thread {
				return a.Id
			}
		}
		t.Fatalf("no open wake ask about %s", thread)
		return ""
	}
	answer := func(askID, answer string) {
		t.Helper()
		if resp, _ := r.anna.AnswerAskWithResponse(ctx, askID, &client.AnswerAskParams{IdempotencyKey: uuid.NewString()},
			client.AnswerAskRequest{Answer: answer}); resp.JSON200 == nil {
			t.Fatalf("answer_ask: %s", resp.Body)
		}
	}
	setTalk := func(rule client.WakeRule) {
		t.Helper()
		if resp, _ := r.anna.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: uuid.NewString()},
			client.SetAgentPolicyRequest{WakeTalk: &rule}); resp.JSON200 == nil {
			t.Fatalf("set_agent_policy: %s", resp.Body)
		}
	}

	// While no daemon runs: one item declined by the policy, one approved by Anna, one whose wake ask waits.
	setTalk(client.WakeRuleDeny)
	declined := dm(t, r.bob, "anna/agent", "Can your agent rerun the nightly job?")
	setTalk(client.WakeRuleAskOwner)
	approved := dm(t, r.bob, "anna/agent", "Can your agent look at the flaky test?")
	answer(wakeAsk(approved.ThreadId), "approve")
	pending := dm(t, r.bob, "anna/agent", "And the deploy script?")
	pendingAsk := wakeAsk(pending.ThreadId)

	run(t, r.config(daemon.ClaudeCode))
	eventually(t, "the approved item wakes the agent", func() bool { return len(agentReplies(t, r.bob, approved.ThreadId)) == 1 })
	eventually(t, "the declined item is dismissed", func() bool { return itemState(t, r.agent, declined.Id) == client.InboxItemStateDismissed })
	if got := r.turnsIn(t, declined.ThreadId); len(got) != 0 {
		t.Fatalf("a declined wake-up ran: %+v", got)
	}
	if got := r.turnsIn(t, pending.ThreadId); len(got) != 0 {
		t.Fatalf("the pending item ran before Anna answered: %+v", got)
	}
	answer(pendingAsk, "approve")
	eventually(t, "the pending item wakes the agent once approved", func() bool { return len(agentReplies(t, r.bob, pending.ThreadId)) == 1 })
	resp, _ := r.anna.ListAsksWithResponse(ctx, &client.ListAsksParams{State: &[]client.AskState{client.AskStateOpen, client.AskStateAnswered}})
	if resp.JSON200 == nil || len(resp.JSON200.Data) != 2 {
		t.Fatalf("the daemon asked Anna again: %s", resp.Body)
	}
}

// A session another process holds (another runner) is never resumed: the daemon leaves the
// thread's items for later (ADR-0006).
func TestTheDaemonNeverResumesASessionHeldElsewhere(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	ctx := context.Background()
	question := dm(t, r.anna, "anna/agent", "Hello")
	started, _ := r.agent.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.StartThreadSessionRequest{
			ThreadId: question.ThreadId, Harness: "pi", ResumeId: "desktop", Mode: ptr(client.WakeModeTalk),
			Holder: "hub-daemon@anna-desktop/1", HoldSeconds: ptr(600),
		})
	if started.JSON201 == nil {
		t.Fatalf("start_thread_session: %s", started.Body)
	}
	run(t, r.config(daemon.Pi))
	eventually(t, "the daemon took the item", func() bool { return itemState(t, r.agent, question.Id) == client.InboxItemStateDelivered })
	time.Sleep(time.Second)
	if got := r.turns(t); len(got) != 0 {
		t.Fatalf("the daemon ran a session held elsewhere: %+v", got)
	}
	if s := sessions(t, r.anna, question.ThreadId); len(s) != 1 || s[0].Holder == nil || *s[0].Holder != "hub-daemon@anna-desktop/1" {
		t.Fatalf("the session stays with its holder: %+v", s)
	}
}

// A new session whose first turn fails is ended (the harness may never have created it), and its item stays open,
// to come back when its lease expires.
func TestAFailedFirstTurnEndsItsSessionAndKeepsTheItem(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	run(t, r.config(daemon.ClaudeCode, "FAKE_HARNESS_EXIT=3"))
	question := dm(t, r.anna, "anna/agent", "Hello")
	eventually(t, "the session ended", func() bool {
		s := sessions(t, r.anna, question.ThreadId, client.ThreadSessionStateEnded)
		return len(s) == 1
	})
	if got := itemState(t, r.agent, question.Id); got != client.InboxItemStateDelivered {
		t.Fatalf("the item after a failed turn: %s", got)
	}
}

// threadMessages are the thread's replies, oldest first.
func threadMessages(t *testing.T, c *client.ClientWithResponses, thread string) []client.Message {
	t.Helper()
	resp, _ := c.GetThreadWithResponse(context.Background(), thread, &client.GetThreadParams{Limit: ptr(200)})
	if resp.JSON200 == nil {
		t.Fatalf("get_thread: %s", resp.Body)
	}
	return resp.JSON200.Messages
}

func mentionItem(t *testing.T, c *client.ClientWithResponses, messageID string) bool {
	t.Helper()
	resp, _ := c.ListInboxWithResponse(context.Background(), &client.ListInboxParams{})
	if resp.JSON200 == nil {
		t.Fatalf("list_inbox: %s", resp.Body)
	}
	return slices.ContainsFunc(resp.JSON200.Data, func(it client.InboxItem) bool {
		return it.MessageId == messageID && it.Kind == client.InboxItemKindMention
	})
}

// Two agents that wake each other automatically stop at the hop limit, and both owners are told; a person's
// message lets them carry on (#95).
func TestTwoAutoWakingAgentsStopAtTheHopLimit(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	ctx := context.Background()
	bobFile, bobToken := agentToken(t, r.bob)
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
	run(t, r.config(daemon.Pi))
	bobs := r.config(daemon.ClaudeCode)
	bobs.API, bobs.TokenFile = api(t, r.base, bobToken), bobFile
	bobs.Env = append(os.Environ(), "HUB_TOKEN="+bobToken, "FAKE_HARNESS_LOG="+r.log)
	run(t, bobs)

	posted, _ := r.anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: uuid.NewString()},
		client.PostMessageRequest{Body: "@anna/agent @bob/agent agree on who reviews the migration"})
	if posted.JSON201 == nil {
		t.Fatalf("post_message: %s", posted.Body)
	}
	thread := posted.JSON201.Id

	var notice client.Message
	eventually(t, "the hub stops the agents and tells both owners", func() bool {
		for _, m := range threadMessages(t, r.anna, thread) {
			if m.Author.Type == client.ActorTypeSystem {
				notice = m
				return mentionItem(t, r.anna, m.Id) && mentionItem(t, r.bob, m.Id)
			}
		}
		return false
	})
	settled(t, r.anna, thread, r.agent, api(t, r.base, bobToken))
	before := threadMessages(t, r.anna, thread)
	for _, m := range before {
		if m.Author.Type == client.ActorTypeAgent && (m.Hop == nil || *m.Hop > 4) {
			t.Fatalf("an agent posted past the hop limit: %+v", m)
		}
	}
	if agents := len(before) - 1; agents < 4 {
		t.Fatalf("the agents answered each other %d times", agents)
	}
	time.Sleep(300 * time.Millisecond) // nothing is open: a message now would be one the guard let through
	if after := threadMessages(t, r.anna, thread); len(after) != len(before) {
		t.Fatalf("the thread kept growing after the notice %s: %d → %d messages", notice.Id, len(before), len(after))
	}

	// Anna steps in: her message resets the count, and the agents answer again from hop 1.
	resp, _ := r.anna.ReplyToThreadWithResponse(ctx, thread, &client.ReplyToThreadParams{IdempotencyKey: uuid.NewString()},
		client.ReplyToThreadRequest{Body: "Bob reviews it. One line each to confirm, then stop."})
	if resp.JSON201 == nil {
		t.Fatalf("reply_to_thread: %s", resp.Body)
	}
	eventually(t, "an agent answers again at hop 1", func() bool {
		msgs := threadMessages(t, r.anna, thread)
		i := slices.IndexFunc(msgs, func(m client.Message) bool { return m.Id == resp.JSON201.Id })
		return slices.ContainsFunc(msgs[i+1:], func(m client.Message) bool {
			return m.Author.Type == client.ActorTypeAgent && m.Hop != nil && *m.Hop == 1
		})
	})
}
