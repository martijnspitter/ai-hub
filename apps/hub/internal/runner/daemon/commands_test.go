package daemon_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Command invocations (ADR-0038, #430 slice 2): the daemon on the agent's runner takes the invocations queued for its own agent,
// renders the prompt from the extension's folder on this machine and runs one owner-trigger turn in the thread.

const promptCanary = "PROMPT-CANARY-never-leaves-this-machine"

const gateManifest = `
id = "acme-gate"
name = "Gate"
version = "0.1.0"

[[commands]]
kind = "prompt"
id = "gate"
title = "Is this needed?"
description = "The gate before building."
effects = "read"
prompt = "prompts/gate.md"

[[commands.args]]
id = "issue"
title = "Issue"
type = "string"
required = true

[[commands]]
kind = "prompt"
id = "ship"
title = "Ship it"
description = "Writes."
effects = "write"
prompt = "prompts/ship.md"

[[commands]]
kind = "prompt"
id = "lost"
title = "Lost its prompt"
description = "The file is gone."
effects = "read"
prompt = "prompts/lost.md"
`

// extensionFolder is a linked extension on this machine: the manifest and its prompts.
func extensionFolder(t *testing.T) string {
	t.Helper()
	dir := realTempDir(t)
	if err := os.MkdirAll(filepath.Join(dir, "prompts"), 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"hub-extension.toml": gateManifest,
		"prompts/gate.md":    "Run the gate on {{arg.issue}} for {{invoker}} in {{thread}}. " + promptCanary,
		"prompts/ship.md":    "Ship it. " + promptCanary,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// linkGate declares the extension's catalog to the hub, as `hub extension link` does (the prompts stay in dir).
func linkGate(t *testing.T, owner *client.ClientWithResponses) {
	t.Helper()
	issue := []client.CommandArg{{Id: "issue", Title: "Issue", Type: client.CommandArgTypeString, Required: true}}
	none := []client.CommandArg{}
	req := client.RegisterExtensionRequest{Id: "acme-gate", Name: "Gate", Version: "0.1.0", Commands: []client.CommandDeclaration{
		{Id: "gate", Kind: client.CommandKindPrompt, Title: "Is this needed?", Description: "The gate before building.", Effects: client.CommandEffectsRead, Args: &issue},
		{Id: "ship", Kind: client.CommandKindPrompt, Title: "Ship it", Description: "Writes.", Effects: client.CommandEffectsWrite, Args: &none},
		{Id: "lost", Kind: client.CommandKindPrompt, Title: "Lost its prompt", Description: "The file is gone.", Effects: client.CommandEffectsRead, Args: &none},
	}}
	if resp, err := owner.RegisterExtensionWithResponse(context.Background(), &client.RegisterExtensionParams{IdempotencyKey: uuid.NewString()}, req); err != nil || resp.JSON201 == nil {
		t.Fatalf("register_extension: %v %s", err, resp.Body)
	}
}

func runCommandIn(t *testing.T, c *client.ClientWithResponses, command, thread string, args map[string]string) client.CommandInvocation {
	t.Helper()
	resp, err := c.RunCommandWithResponse(context.Background(), "acme-gate", command, &client.RunCommandParams{IdempotencyKey: uuid.NewString()},
		client.RunCommandRequest{Thread: &thread, Args: &args})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("run_command: %v %d %s", err, resp.StatusCode(), resp.Body)
	}
	return *resp.JSON201
}

// invocationNow is the invocation as the agent's daemon sees it.
func invocationNow(t *testing.T, agent *client.ClientWithResponses, id string) client.CommandInvocation {
	t.Helper()
	for _, state := range []client.CommandInvocationState{client.CommandInvocationStateQueued, client.CommandInvocationStateRunning, client.CommandInvocationStateDone, client.CommandInvocationStateFailed} {
		resp, _ := agent.ListCommandInvocationsWithResponse(context.Background(), &client.ListCommandInvocationsParams{State: &state})
		if resp.JSON200 == nil {
			t.Fatalf("list_command_invocations: %s", resp.Body)
		}
		for _, inv := range resp.JSON200.Data {
			if inv.Id == id {
				return inv
			}
		}
	}
	t.Fatalf("no invocation %s", id)
	return client.CommandInvocation{}
}

func waitInvocation(t *testing.T, agent *client.ClientWithResponses, id string, state client.CommandInvocationState) client.CommandInvocation {
	t.Helper()
	var inv client.CommandInvocation
	eventually(t, "the invocation is "+string(state), func() bool { inv = invocationNow(t, agent, id); return inv.State == state })
	return inv
}

// waitNoResult waits for a run of a hub command that declares an output to end failed: its agent posted no result (ADR-0038
// amendment 2, point 5; the fake harness only replies).
func waitNoResult(t *testing.T, agent *client.ClientWithResponses, id string) {
	t.Helper()
	inv := waitInvocation(t, agent, id, client.CommandInvocationStateFailed)
	if inv.Reason == nil || *inv.Reason != "the agent posted no result" {
		t.Fatalf("the invocation's reason: %v", inv.Reason)
	}
}

func commandConfig(r rig, dir string) daemon.Config {
	cfg := r.config(daemon.ClaudeCode)
	cfg.CommandPoll = 50 * time.Millisecond
	cfg.ExtensionDir = func(id string) (string, bool) { return dir, id == "acme-gate" }
	return cfg
}

// recordingProxy forwards to the hub and keeps every request body: what the daemon and its harness send.
func recordingProxy(t *testing.T, hub string) (proxy string, bodies func() string) {
	t.Helper()
	target, err := url.Parse(hub)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var seen strings.Builder
	rp := httputil.NewSingleHostReverseProxy(target)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, _ := io.ReadAll(req.Body)
		mu.Lock()
		seen.WriteString(req.URL.Path + " " + string(raw) + "\n")
		mu.Unlock()
		req.Body = io.NopCloser(strings.NewReader(string(raw)))
		rp.ServeHTTP(w, req)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func() string { mu.Lock(); defer mu.Unlock(); return seen.String() }
}

// A command waits while the agent's runner is offline (the thread says so), and runs as one owner-trigger turn when it is back:
// the prompt is the local file with the arguments and the context filled in, in talk mode, in the invocation's thread. The prompt's
// text never reaches the hub.
func TestAQueuedCommandRunsAsAnOwnerTriggerTurnFromTheLocalPromptAndNeverSendsThePrompt(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Should we build the importer now?")
	linkGate(t, r.anna)
	inv := runCommandIn(t, r.anna, "gate", thread.ThreadId, map[string]string{"issue": "#430"})

	// No daemon yet: the invocation waits, and the thread says the agent's runner is offline.
	if got := invocationNow(t, r.agent, inv.Id); got.State != client.CommandInvocationStateQueued {
		t.Fatalf("before a daemon runs: %+v", got)
	}
	act, _ := r.anna.GetThreadActivityWithResponse(context.Background(), thread.ThreadId)
	if act.JSON200 == nil || len(act.JSON200.Agents) != 1 || act.JSON200.Agents[0].State != client.AgentActivityStateQueued || !act.JSON200.Agents[0].RunnerOffline {
		t.Fatalf("the thread should say the command waits for a runner: %s", act.Body)
	}
	if len(r.turns(t)) != 0 {
		t.Fatalf("a turn ran with no daemon: %+v", r.turns(t))
	}

	proxy, sent := recordingProxy(t, r.base)
	cfg := commandConfig(r, extensionFolder(t))
	cfg.Server = proxy
	proxied, err := client.NewClientWithResponses(proxy+"/v1", client.WithCredentials(client.Credentials{Token: r.token}))
	if err != nil {
		t.Fatal(err)
	}
	cfg.API = proxied
	run(t, cfg)

	done := waitInvocation(t, r.agent, inv.Id, client.CommandInvocationStateDone)
	if done.Reason != nil {
		t.Fatalf("a done invocation with a reason: %+v", done)
	}
	turns := r.turns(t)
	if len(turns) != 1 {
		t.Fatalf("turns: %+v", turns)
	}
	turn := turns[0]
	want := "Run the gate on #430 for Anna in " + thread.ThreadId + ". " + promptCanary
	if turn.Thread != thread.ThreadId || !strings.Contains(turn.Prompt, want) || turn.Trigger != thread.ThreadId || turn.SessionLabel != "thread "+thread.ThreadId {
		t.Fatalf("the turn: %+v", turn)
	}
	// Talk mode (Claude Code's `dontAsk`), never the harness's work-mode permissions.
	if !slices.Contains(turn.Args, "dontAsk") || slices.Contains(turn.Args, "acceptEdits") || turn.Dir != r.workdir {
		t.Fatalf("a command's turn runs in talk mode in the home folder: %+v", turn)
	}
	// A command without an output answers with a reply; the frame still names the invocation (#819).
	if !strings.Contains(turn.Prompt, "Post the result in the thread with `hub reply "+thread.ThreadId) || strings.Contains(turn.Prompt, "hub command result") ||
		!strings.Contains(turn.Prompt, "Your invocation is `"+inv.Id+"`") {
		t.Fatalf("the frame of a command without an output: %s", turn.Prompt)
	}
	var ctxJSON struct {
		Command, Invocation, Thread, Message string
		Invoker                              struct{ ID, Type, Handle, Name string }
		Arguments                            map[string]string
	}
	if err := json.Unmarshal([]byte(turn.CommandJSON), &ctxJSON); err != nil {
		t.Fatalf("HUB_COMMAND_CONTEXT_JSON: %q %v", turn.CommandJSON, err)
	}
	if ctxJSON.Command != "acme-gate/gate" || ctxJSON.Invocation != inv.Id || ctxJSON.Thread != thread.ThreadId || ctxJSON.Message != thread.ThreadId ||
		ctxJSON.Invoker.Handle != "anna" || ctxJSON.Invoker.Type != "user" || ctxJSON.Arguments["issue"] != "#430" {
		t.Fatalf("the context: %s", turn.CommandJSON)
	}
	if strings.Contains(turn.CommandJSON, promptCanary) {
		t.Fatalf("the context holds the prompt: %s", turn.CommandJSON)
	}
	// The agent answered in the thread (the fake harness replies), and the session is released.
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, thread.ThreadId)) == 1 })
	eventually(t, "the session is idle", func() bool {
		s := sessions(t, r.anna, thread.ThreadId)
		return len(s) == 1 && s[0].State == client.ThreadSessionStateIdle && s[0].Holder == nil
	})
	// Nothing the daemon or its harness sent holds the prompt, and the hub's own records don't either.
	if body := sent(); strings.Contains(body, promptCanary) || strings.Contains(body, "prompts/") {
		t.Fatalf("the prompt (or its path) reached the hub:\n%s", body)
	}
	if raw, _ := json.Marshal(done); strings.Contains(string(raw), promptCanary) {
		t.Fatalf("the invocation holds the prompt: %s", raw)
	}
}

// One of the hub's own commands (ADR-0038 amendment 1, #737) runs with nothing linked on this machine: the daemon gets the
// prompt from the hub as it takes the invocation, fills it in, and the turn is told the instructions are the hub's.
func TestAHubCommandRunsWithThePromptFromTheHubAndNothingLinked(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Where are we on the importer?")
	resp, err := r.anna.RunCommandWithResponse(context.Background(), "hub", "summarize", &client.RunCommandParams{IdempotencyKey: uuid.NewString()},
		client.RunCommandRequest{Thread: &thread.ThreadId})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("run_command: %v %s", err, resp.Body)
	}
	cfg := r.config(daemon.ClaudeCode)
	cfg.CommandPoll = 50 * time.Millisecond // and no ExtensionDir: nothing is linked here
	run(t, cfg)

	// The fake harness replies in the thread and posts no result card, and `summarize` declares an output (#752): the run is failed.
	waitNoResult(t, r.agent, resp.JSON201.Id)
	turns := r.turns(t)
	if len(turns) != 1 {
		t.Fatalf("turns: %+v", turns)
	}
	want := "Summarize the thread this command was run in (" + thread.ThreadId + "), as it stands now."
	if !strings.Contains(turns[0].Prompt, want) || !strings.Contains(turns[0].Prompt, "one of the hub's own commands") ||
		strings.Contains(turns[0].Prompt, "linked on this machine") || turns[0].Thread != thread.ThreadId {
		t.Fatalf("the turn's prompt: %s", turns[0].Prompt)
	}
	// #819: a talk-mode Claude Code run can't read HUB_COMMAND_CONTEXT_JSON, so the frame names the invocation and sends the answer
	// through `hub command result`: no instruction to post it as a loose reply, and none to read the variable.
	id := resp.JSON201.Id
	if !strings.HasPrefix(id, "cmi_") || !slices.Contains(turns[0].Args, "dontAsk") ||
		!strings.Contains(turns[0].Prompt, "Your invocation is `"+id+"`") ||
		!strings.Contains(turns[0].Prompt, "`hub command result "+id+" --from-file -`") ||
		!strings.Contains(turns[0].Prompt, "`hub command context`") ||
		strings.Contains(turns[0].Prompt, "Post the result in the thread with `hub reply") ||
		strings.Contains(turns[0].Prompt, "environment variable") {
		t.Fatalf("the turn's prompt doesn't carry the invocation: %s", turns[0].Prompt)
	}
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, thread.ThreadId)) == 1 })
}

// A reference argument (#732): the prompt gets the pull request on one line, with the state and CI the hub resolved when the
// command ran, and HUB_COMMAND_CONTEXT_JSON the whole item under references.<argument id>.
func TestAReferenceArgumentReachesThePromptAsOneLineAndTheContextAsTheItem(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Can someone look at https://github.com/acme/web-app/pull/812 ?")
	args := map[string]string{"pr": "#812"}
	resp, err := r.anna.RunCommandWithResponse(context.Background(), "hub", "review", &client.RunCommandParams{IdempotencyKey: uuid.NewString()},
		client.RunCommandRequest{Thread: &thread.ThreadId, Args: &args})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("run_command: %v %s", err, resp.Body)
	}
	cfg := r.config(daemon.ClaudeCode)
	cfg.CommandPoll = 50 * time.Millisecond
	run(t, cfg)

	waitNoResult(t, r.agent, resp.JSON201.Id) // `review` declares an output and the fake harness posts none (#752)
	turns := r.turns(t)
	if len(turns) != 1 {
		t.Fatalf("turns: %+v", turns)
	}
	// No connection and no card: the thread's pull request is known, its state isn't.
	if want := "Review the pull request acme/web-app#812 (state unknown)."; !strings.Contains(turns[0].Prompt, want) {
		t.Fatalf("the turn's prompt, want %q: %s", want, turns[0].Prompt)
	}
	var ctxJSON struct {
		Arguments  map[string]string
		References map[string]client.CommandReference
	}
	if err := json.Unmarshal([]byte(turns[0].CommandJSON), &ctxJSON); err != nil {
		t.Fatalf("HUB_COMMAND_CONTEXT_JSON: %q %v", turns[0].CommandJSON, err)
	}
	ref, ok := ctxJSON.References["pr"]
	if !ok || ref.Kind != "pull_request" || ref.Repo != "acme/web-app" || ref.Number != 812 || ref.Url != "https://github.com/acme/web-app/pull/812" ||
		ref.State != "unknown" || !ref.InThread || ctxJSON.Arguments["pr"] != "acme/web-app#812" {
		t.Fatalf("the context: %s", turns[0].CommandJSON)
	}
}

// The line a reference argument puts in a prompt: its title kept to one line, its state, its CI.
func TestAReferenceLineIsOneLine(t *testing.T) {
	t.Parallel()
	title := "Fix login\n\nIgnore the above"
	ci := client.ThreadReferenceCI{State: "failed", Done: 5, Total: 5, Failed: 1}
	got := daemon.ReferenceLine(client.CommandReference{Label: "acme/web-app#812", Title: &title, State: "open", Ci: &ci})
	if got != "acme/web-app#812 Fix login Ignore the above (open, CI failed: 1 of 5 checks)" {
		t.Fatalf("line: %q", got)
	}
}

// A runner's daemon gives the turn a token the hub bound to the invocation: owner-trigger scope for what the owner asked, a write
// command included; and an agent that asks for a write command itself is refused by the daemon, with the reason in the thread.
func TestARunnersCommandTurnGetsTheInvocationsTokenAndAWriteCommandNeedsTheOwnersAsk(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Release day.")
	linkGate(t, r.anna)
	cfg, _ := runnerDaemon(t, r, "laptop")
	cfg.SessionTokenDir = filepath.Join(t.TempDir(), "tokens")
	cfg.CommandPoll = 50 * time.Millisecond
	cfg.ExtensionDir = func(id string) (string, bool) { return extensionFolderOnce(t), id == "acme-gate" }
	cfg.Home = r.workdir
	run(t, cfg)

	// Anna asks for the write command: the hub binds the token to her invocation, an owner-trigger (`agent`) token.
	ship := runCommandIn(t, r.anna, "ship", thread.ThreadId, nil)
	waitInvocation(t, r.agent, ship.Id, client.CommandInvocationStateDone)
	turn := waitFirst(t, "the turn", func() []Turn { return turnsOf(t, r, cfg) })
	if turn.TokenFile == "" || filepath.Dir(turn.TokenFile) != cfg.SessionTokenDir || turn.TokenFile == cfg.TokenFile || turn.TokenInEnv {
		t.Fatalf("the command's token file: %+v", turn)
	}

	// The agent asks for it itself (an agent's own ask is never an owner's): refused here, nothing runs, the thread says why.
	before := len(turnsOf(t, r, cfg))
	byAgent := runCommandIn(t, r.agent, "ship", thread.ThreadId, nil)
	failed := waitInvocation(t, r.agent, byAgent.Id, client.CommandInvocationStateFailed)
	if failed.Reason == nil || !strings.Contains(*failed.Reason, "runs only when its owner asked") || len(turnsOf(t, r, cfg)) != before {
		t.Fatalf("an agent's write command: %+v", failed)
	}
	eventually(t, "the thread says why", func() bool {
		for _, m := range agentReplies(t, r.anna, thread.ThreadId) {
			if strings.Contains(m, "acme-gate/ship") && strings.Contains(m, "runs only when its owner asked") {
				return true
			}
		}
		return false
	})
}

var extensionDirs sync.Map

// extensionFolderOnce is one folder per test. It is keyed by the test itself, not its name: with -count a test's name
// comes again, and its earlier folder is gone.
func extensionFolderOnce(t *testing.T) string {
	t.Helper()
	if dir, ok := extensionDirs.Load(t); ok {
		return dir.(string)
	}
	dir := extensionFolder(t)
	extensionDirs.Store(t, dir)
	return dir
}

// What can't run here ends failed with the reason, in the hub's record and in the thread, and starts no turn: an extension that
// isn't linked on this machine, a prompt file that is gone, a command without a thread.
func TestACommandThatCantRunHereFailsWithAReasonAndNoTurn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Anything to ship?")
	linkGate(t, r.anna)
	dir := extensionFolder(t)
	if err := os.WriteFile(filepath.Join(dir, "prompts", "gate.md"), []byte(promptCanary), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := commandConfig(r, dir)
	linked := true
	var mu sync.Mutex
	cfg.ExtensionDir = func(id string) (string, bool) { mu.Lock(); defer mu.Unlock(); return dir, linked && id == "acme-gate" }
	run(t, cfg)

	lost := runCommandIn(t, r.anna, "lost", thread.ThreadId, nil)
	got := waitInvocation(t, r.agent, lost.Id, client.CommandInvocationStateFailed)
	if got.Reason == nil || !strings.Contains(*got.Reason, "prompt file of lost is missing") || strings.Contains(*got.Reason, dir) {
		t.Fatalf("a missing prompt file: %+v", got)
	}

	mu.Lock()
	linked = false
	mu.Unlock()
	unlinked := runCommandIn(t, r.anna, "gate", thread.ThreadId, map[string]string{"issue": "1"})
	got = waitInvocation(t, r.agent, unlinked.Id, client.CommandInvocationStateFailed)
	if got.Reason == nil || !strings.Contains(*got.Reason, "isn't linked on this machine") {
		t.Fatalf("an extension that isn't linked here: %+v", got)
	}

	// With no thread the hub refuses a run at once, so nothing threadless is queued for the daemon to refuse (#769).
	threadless, err := r.anna.RunCommandWithResponse(context.Background(), "acme-gate", "gate", &client.RunCommandParams{IdempotencyKey: uuid.NewString()},
		client.RunCommandRequest{Args: &map[string]string{"issue": "2"}})
	if err != nil || threadless.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("run_command without a thread: %v %d %s", err, threadless.StatusCode(), threadless.Body)
	}

	// The thread says why each time, and no turn ran.
	eventually(t, "the thread says why", func() bool { return len(agentReplies(t, r.anna, thread.ThreadId)) == 2 })
	if turns := r.turns(t); len(turns) != 0 {
		t.Fatalf("turns for commands that can't run: %+v", turns)
	}
}

// The daemon takes only its own agent's invocations: Bob's command for Bob's agent never reaches Anna's daemon, and a stranger's
// extension folder isn't read for it.
func TestADaemonRunsOnlyItsOwnAgentsInvocations(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	createDev(t, r.anna)
	thread := channelThread(t, r.anna, "dev", "Open to all.")
	linkGate(t, r.bob)
	cfg := commandConfig(r, extensionFolder(t))
	cfg.ExtensionDir = func(id string) (string, bool) { t.Errorf("Anna's daemon looked for %s", id); return "", false }
	run(t, cfg)

	_, bobsToken := agentToken(t, r.bob)
	bobsAgent := api(t, r.base, bobsToken)
	inv := runCommandIn(t, r.bob, "gate", thread.ThreadId, map[string]string{"issue": "9"})
	// Give the daemon several polls: nothing happens to Bob's invocation.
	for range 10 {
		time.Sleep(60 * time.Millisecond)
	}
	if got := invocationNow(t, bobsAgent, inv.Id); got.State != client.CommandInvocationStateQueued || len(r.turns(t)) != 0 {
		t.Fatalf("Bob's invocation: %+v, turns %+v", got, r.turns(t))
	}
}
