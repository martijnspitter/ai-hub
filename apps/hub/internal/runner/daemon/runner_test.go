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

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func TestNormalizeRemoteKeepsOnlyHostAndPath(t *testing.T) {
	t.Parallel()
	for remote, want := range map[string]string{
		"https://github.com/acme/web-app.git":         "github.com/acme/web-app",
		"https://GitHub.com/acme/web-app/":            "github.com/acme/web-app",
		"git@github.com:acme/web-app.git":             "github.com/acme/web-app",
		"ssh://git@github.com:22/acme/web-app.git\n":  "github.com/acme/web-app",
		"https://anna:pw@gitlab.acme.test:8443/a/b":   "gitlab.acme.test:8443/a/b",
		"https://token@github.com/acme/web-app.git":   "github.com/acme/web-app",
		"git+ssh://git@gitlab.acme.test/platform/api": "gitlab.acme.test/platform/api",
	} {
		if got, ok := daemon.NormalizeRemote(remote); !ok || got != want {
			t.Errorf("NormalizeRemote(%q) = %q, %v; want %q", remote, got, ok, want)
		}
	}
	for _, local := range []string{"/Users/anna/src/web-app", "../web-app", "~/src/web-app", "file:///srv/git/web-app.git", "C:\\src\\web-app", "localhost:repo"} {
		if got, ok := daemon.NormalizeRemote(local); ok {
			t.Errorf("NormalizeRemote(%q) = %q: a local path must not leave the machine", local, got)
		}
	}
}

// A registered runner gets its tokens with its key, hands them to woken sessions through the token file, and reports
// its presence and inventory while it runs; revoked, it stops at once (#11).
func TestARunnerDaemonReportsItsPresenceAndStopsWhenRevoked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	pub, priv, _ := ed25519.GenerateKey(nil)
	registered, err := r.anna.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: "runner-1"},
		client.RegisterRunnerRequest{Name: ptr("laptop"), PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	if err != nil || registered.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, registered.Body)
	}
	runnerID := registered.JSON201.Id
	info, _ := api(t, r.base, "").GetServerInfoWithResponse(ctx)
	tokenFile := filepath.Join(t.TempDir(), "agent-token")
	tokens := daemon.NewRunnerTokens(daemon.RunnerKey{RunnerID: runnerID, InstanceID: info.JSON200.InstanceId.String(), PrivateKey: priv},
		api(t, r.base, ""), tokenFile)
	runnerAPI, err := client.NewClientWithResponses(r.base+"/v1", client.WithCredentials(client.Credentials{TokenSource: tokens.Token}))
	if err != nil {
		t.Fatal(err)
	}

	held, release := hold(t)
	cfg := r.config(daemon.ClaudeCode, held)
	cfg.API, cfg.TokenFile = runnerAPI, tokenFile
	cfg.Runner = &daemon.RunnerInventory{Harnesses: []string{"claude-code"}, Repos: []string{"github.com/acme/web-app"}}
	cfg.Isolation, cfg.IsolationVersion = daemon.IsolationNono, "0.83.0"
	cfg.Poll = 200 * time.Millisecond // the inbox poll finds the runner revoked: its next one, not one 5 s on (#749)
	done := make(chan error, 1)
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { done <- daemon.New(cfg).Run(runCtx) }()

	runner := func() client.Runner {
		list, err := r.anna.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
		if err != nil || list.JSON200 == nil || len(list.JSON200.Data) != 1 {
			t.Fatalf("list_runners: %v %s", err, list.Body)
		}
		return list.JSON200.Data[0]
	}
	eventually(t, "the runner is idle", func() bool {
		got := runner()
		return got.Presence == client.RunnerPresenceIdle && len(got.Repos) == 1 && got.Repos[0] == "github.com/acme/web-app"
	})
	// The runner says which sandbox it wraps sessions in (#152).
	if i := runner().Isolation; i.Name != client.IsolationNono || i.Version == nil || *i.Version != "0.83.0" {
		t.Fatalf("the runner's isolation: %+v", i)
	}
	// The token file holds the runner's current token, readable only by Anna.
	if st, err := os.Stat(tokenFile); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("token file: %v %v", st, err)
	}
	raw, _ := os.ReadFile(tokenFile)
	me, _ := api(t, r.base, strings.TrimSpace(string(raw))).GetMeWithResponse(ctx, &client.GetMeParams{})
	if me.JSON200 == nil || me.JSON200.Via == nil || me.JSON200.Via.RunnerId == nil || *me.JSON200.Via.RunnerId != runnerID {
		t.Fatalf("the sessions' token: %s", me.Body)
	}

	// A turn makes it working, and its reply is the runner's.
	question := dm(t, r.anna, "anna/agent", "Is the build green?")
	eventually(t, "the runner is working", func() bool { return runner().Presence == client.RunnerPresenceWorking })
	release()
	eventually(t, "the agent answered", func() bool { return len(agentReplies(t, r.anna, question.ThreadId)) == 1 })
	eventually(t, "the runner is idle again", func() bool { return runner().Presence == client.RunnerPresenceIdle })

	// Revoked, the daemon stops on its next request.
	if resp, _ := r.anna.RevokeRunnerWithResponse(ctx, runnerID); resp.StatusCode() != 204 {
		t.Fatalf("revoke_runner: %d", resp.StatusCode())
	}
	if err := <-done; err == nil || !strings.Contains(err.Error(), "hub daemon login") {
		t.Fatalf("the daemon after its runner was revoked: %v", err)
	}
}

// A daemon stopping says so: its runner goes offline.
func TestARunnerDaemonGoesOfflineWhenItStops(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	pub, priv, _ := ed25519.GenerateKey(nil)
	registered, _ := r.anna.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: "runner-1"},
		client.RegisterRunnerRequest{PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	info, _ := api(t, r.base, "").GetServerInfoWithResponse(ctx)
	tokenFile := filepath.Join(t.TempDir(), "agent-token")
	tokens := daemon.NewRunnerTokens(daemon.RunnerKey{RunnerID: registered.JSON201.Id, InstanceID: info.JSON200.InstanceId.String(), PrivateKey: priv},
		api(t, r.base, ""), tokenFile)
	runnerAPI, _ := client.NewClientWithResponses(r.base+"/v1", client.WithCredentials(client.Credentials{TokenSource: tokens.Token}))
	cfg := r.config(daemon.ClaudeCode)
	cfg.API, cfg.TokenFile, cfg.Runner = runnerAPI, tokenFile, &daemon.RunnerInventory{}
	stop := run(t, cfg)

	presence := func() client.RunnerPresence {
		p, _ := r.bob.GetAgentPresenceWithResponse(ctx, registered.JSON201.AgentId)
		return p.JSON200.Presence
	}
	eventually(t, "anna's agent is idle", func() bool { return presence() == client.RunnerPresenceIdle })
	stop()
	if p := presence(); p != client.RunnerPresenceOffline {
		t.Fatalf("presence after the daemon stopped: %s", p)
	}
}

// runnerDaemon is a daemon for one of Anna's agent's runners, registered as name, working in github.com/acme/web-app
// and recording its turns in its own log.
func runnerDaemon(t *testing.T, r rig, name string) (cfg daemon.Config, runnerID string) {
	t.Helper()
	ctx := context.Background()
	pub, priv, _ := ed25519.GenerateKey(nil)
	registered, err := r.anna.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: "runner-" + name},
		client.RegisterRunnerRequest{Name: ptr(name), PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	if err != nil || registered.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, registered.Body)
	}
	runnerID = registered.JSON201.Id
	info, _ := api(t, r.base, "").GetServerInfoWithResponse(ctx)
	tokenFile := filepath.Join(t.TempDir(), "agent-token")
	tokens := daemon.NewRunnerTokens(daemon.RunnerKey{RunnerID: runnerID, InstanceID: info.JSON200.InstanceId.String(), PrivateKey: priv},
		api(t, r.base, ""), tokenFile)
	runnerAPI, err := client.NewClientWithResponses(r.base+"/v1", client.WithCredentials(client.Credentials{TokenSource: tokens.Token}))
	if err != nil {
		t.Fatal(err)
	}
	cfg = r.config(daemon.ClaudeCode, "FAKE_HARNESS_LOG="+filepath.Join(t.TempDir(), name+".jsonl"))
	cfg.API, cfg.TokenFile, cfg.RunnerID, cfg.Repo = runnerAPI, tokenFile, runnerID, "github.com/acme/web-app"
	cfg.Runner = &daemon.RunnerInventory{Harnesses: []string{"claude-code"}, Repos: []string{"github.com/acme/web-app"}}
	// Tests never clone from the network (#603): a repo with no checkout fails at once, from a folder that doesn't exist.
	cfg.ReposRoot = realTempDir(t)
	cfg.CloneURLs = func(string) []string { return []string{filepath.Join(cfg.ReposRoot, "no-such-remote.git")} }
	return cfg, runnerID
}

// turnsOf are the turns a runner daemon's fake harness recorded.
func turnsOf(t *testing.T, r rig, cfg daemon.Config) []Turn {
	t.Helper()
	for _, kv := range slices.Backward(cfg.Env) {
		if log, ok := strings.CutPrefix(kv, "FAKE_HARNESS_LOG="); ok {
			r.log = log
			return r.turns(t)
		}
	}
	t.Fatal("no FAKE_HARNESS_LOG")
	return nil
}

// An agent with two runners (#139): the runner that started a thread's session gets its follow-ups and resumes the
// session; once that runner is offline, the other one takes the thread and starts a fresh session. Sessions and
// replies say which repo they worked in.
func TestAThreadStaysWithTheRunnerHoldingItsSession(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	laptop, laptopID := runnerDaemon(t, r, "laptop")
	desktop, desktopID := runnerDaemon(t, r, "desktop")
	stopLaptop := run(t, laptop)

	question := dm(t, r.anna, "anna/agent", "Which migration runs next?")
	eventually(t, "the laptop answered", func() bool { return len(agentReplies(t, r.anna, question.ThreadId)) == 1 })
	bound := sessions(t, r.anna, question.ThreadId)
	if len(bound) != 1 || bound[0].RunnerId == nil || *bound[0].RunnerId != laptopID || bound[0].Repo == nil || *bound[0].Repo != "github.com/acme/web-app" {
		t.Fatalf("the thread's session: %+v", bound)
	}
	first := waitFirst(t, "turnsOf", func() []Turn { return turnsOf(t, r, laptop) })
	if first.Repo != "github.com/acme/web-app" {
		t.Fatalf("the turn's HUB_REPO: %+v", first)
	}
	msgs := threadMessages(t, r.anna, question.ThreadId)
	if last := msgs[len(msgs)-1]; last.Via == nil || last.Via.Repo == nil || *last.Via.Repo != "github.com/acme/web-app" {
		t.Fatalf("the reply's provenance: %+v", last.Via)
	}

	// With both runners connected, the follow-up goes to the laptop, which resumes its session.
	run(t, desktop)
	eventually(t, "the desktop is connected", func() bool {
		list, _ := r.anna.ListRunnersWithResponse(context.Background(), &client.ListRunnersParams{})
		return list.JSON200 != nil && slices.ContainsFunc(list.JSON200.Data, func(x client.Runner) bool {
			return x.Id == desktopID && x.Presence == client.RunnerPresenceIdle
		})
	})
	reply(t, r.anna, question.ThreadId, "And after that one?")
	eventually(t, "the laptop answered the follow-up", func() bool { return len(agentReplies(t, r.anna, question.ThreadId)) == 2 })
	eventually(t, "the laptop's second turn ended", func() bool { return len(turnsOf(t, r, laptop)) == 2 })
	if got := turnsOf(t, r, laptop); len(got) != 2 || !got[1].Resumed || got[1].Session != first.Session {
		t.Fatalf("the laptop's turns: %+v", got)
	}
	if got := turnsOf(t, r, desktop); len(got) != 0 {
		t.Fatalf("the desktop took the laptop's thread: %+v", got)
	}

	// The laptop stops (offline): the desktop takes the thread with a new session of its own.
	stopLaptop()
	reply(t, r.anna, question.ThreadId, "Thanks, I'm on the desktop now.")
	eventually(t, "the desktop answered", func() bool { return len(agentReplies(t, r.anna, question.ThreadId)) == 3 })
	// The fake harness records a turn when its process ends, after the reply it posted (checking at once flaked in CI on #825).
	eventually(t, "the desktop's turn ended", func() bool { return len(turnsOf(t, r, desktop)) > 0 })
	got := turnsOf(t, r, desktop)
	if len(got) != 1 || got[0].Resumed || got[0].Session == first.Session {
		t.Fatalf("the desktop's turn: %+v", got)
	}
	if now := sessions(t, r.anna, question.ThreadId); len(now) != 1 || now[0].RunnerId == nil || *now[0].RunnerId != desktopID {
		t.Fatalf("the thread's session after the switch: %+v", now)
	}
}
