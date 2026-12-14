package daemon_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"path/filepath"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Work for someone else runs only isolated (#173, #182, ADR-0029): Bob hands off work to Anna's agent, Anna accepts it
// as work, and the daemon wakes her agent in work mode inside the sandbox, never on the owner's unisolated work path.
func TestAHandoffsWorkSessionRunsInTheSandbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newRig(t)
	cfg := isolatedConfig(t, &r, daemon.IsolationNono)

	// The daemon is Anna's registered runner, so it reports that it isolates.
	pub, priv, _ := ed25519.GenerateKey(nil)
	registered, err := r.anna.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: "runner-1"},
		client.RegisterRunnerRequest{Name: ptr("laptop"), PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	if err != nil || registered.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, registered.Body)
	}
	info, _ := api(t, r.base, "").GetServerInfoWithResponse(ctx)
	tokenFile := filepath.Join(t.TempDir(), "agent-token")
	tokens := daemon.NewRunnerTokens(daemon.RunnerKey{RunnerID: registered.JSON201.Id, InstanceID: info.JSON200.InstanceId.String(), PrivateKey: priv},
		api(t, r.base, ""), tokenFile)
	runnerAPI, err := client.NewClientWithResponses(r.base+"/v1", client.WithCredentials(client.Credentials{TokenSource: tokens.Token}))
	if err != nil {
		t.Fatal(err)
	}
	cfg.API, cfg.TokenFile = runnerAPI, tokenFile
	cfg.Runner = &daemon.RunnerInventory{Harnesses: []string{"pi"}}
	cfg.IsolationVersion = "0.83.0"
	run(t, cfg)
	eventually(t, "the runner reports isolation", func() bool {
		list, err := r.anna.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
		return err == nil && list.JSON200 != nil && len(list.JSON200.Data) == 1 && list.JSON200.Data[0].Isolation.Name == client.IsolationNono
	})

	if c, err := r.anna.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: "channel-dev"}, client.CreateChannelRequest{Name: "dev"}); err != nil || c.JSON201 == nil {
		t.Fatalf("create_channel: %v %s", err, c.Body)
	}
	root, err := r.bob.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: "root-1"},
		client.PostMessageRequest{Body: "The billing UI needs a retry column from the API."})
	if err != nil || root.JSON201 == nil {
		t.Fatalf("post_message: %v %s", err, root.Body)
	}
	h, err := r.bob.CreateHandoffWithResponse(ctx, &client.CreateHandoffParams{IdempotencyKey: "handoff-1"},
		client.CreateHandoffRequest{Agent: "anna/agent", ThreadId: root.JSON201.Id, What: "Add the retry column to the API."})
	if err != nil || h.JSON201 == nil {
		t.Fatalf("create_handoff: %v %s", err, h.Body)
	}
	if a, err := r.anna.AnswerAskWithResponse(ctx, h.JSON201.AskId, &client.AnswerAskParams{IdempotencyKey: "answer-1"},
		client.AnswerAskRequest{Answer: "work"}); err != nil || a.JSON200 == nil {
		t.Fatalf("answer work: %v %s", err, a.Body)
	}

	eventually(t, "the agent worked on the handoff", func() bool { return len(r.turnsIn(t, root.JSON201.Id)) == 1 })
	work := waitFirst(t, "turnsIn", func() []Turn { return r.turnsIn(t, root.JSON201.Id) })
	if work.Canary || work.SecretInEnv || work.Home != filepath.Join(cfg.SandboxRoot, "pi") {
		t.Fatalf("the handoff's work turn ran outside the sandbox: %+v", work)
	}
	if s := sessions(t, r.anna, root.JSON201.Id); len(s) != 1 || s[0].Mode != client.WakeModeWork {
		t.Fatalf("the session's mode: %+v", s)
	}
	got, err := r.bob.GetHandoffWithResponse(ctx, h.JSON201.Id)
	if err != nil || got.JSON200 == nil || got.JSON200.State != client.HandoffStateWorking {
		t.Fatalf("the handoff while the agent works: %v %s", err, got.Body)
	}
}
