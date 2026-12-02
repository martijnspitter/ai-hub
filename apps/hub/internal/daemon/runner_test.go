package daemon_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/daemon"
)

func TestNormalizeRemoteKeepsOnlyHostAndPath(t *testing.T) {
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

	cfg := r.config(daemon.ClaudeCode, "FAKE_HARNESS_SLEEP=2s")
	cfg.API, cfg.TokenFile = runnerAPI, tokenFile
	cfg.Runner = &daemon.RunnerInventory{Harnesses: []string{"claude-code"}, Repos: []string{"github.com/acme/web-app"}}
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
