package tui

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/runnerauth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// connectRunner registers a runner for the owner behind api and reports it idle with its own token.
func connectRunner(t *testing.T, hub string, owner client.ClientWithResponsesInterface) {
	t.Helper()
	ctx := t.Context()
	pub, priv, _ := ed25519.GenerateKey(nil)
	reg, err := owner.RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: "laptop"},
		client.RegisterRunnerRequest{PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	if err != nil || reg.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, reg.Body)
	}
	info, err := owner.GetServerInfoWithResponse(ctx)
	if err != nil || info.JSON200 == nil {
		t.Fatalf("get_server_info: %v", err)
	}
	signed, err := runnerauth.Sign(priv, reg.JSON201.Id, info.JSON200.InstanceId.String(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	issued, err := owner.CreateRunnerTokenWithResponse(ctx, client.RunnerTokenRequest{Assertion: signed})
	if err != nil || issued.JSON201 == nil {
		t.Fatalf("create_runner_token: %v %s", err, issued.Body)
	}
	runner, err := client.NewClientWithResponses(hub+"/v1", client.WithCredentials(client.Credentials{Token: issued.JSON201.Token}))
	if err != nil {
		t.Fatal(err)
	}
	status, err := runner.ReportRunnerStatusWithResponse(ctx, &client.ReportRunnerStatusParams{IdempotencyKey: "status"},
		client.RunnerStatusRequest{Presence: client.RunnerPresenceIdle})
	if err != nil || status.JSON200 == nil {
		t.Fatalf("report_runner_status: %v %s", err, status.Body)
	}
}

// The chat with an agent says whether it is there (#139): offline means your messages wait until one of its runners
// connects; a presence change on the stream updates it.
func TestTheChatShowsTheAgentsPresence(t *testing.T) {
	hub := startHub(t)
	anna := signIn(t, hub, "Anna", client.Credentials{})
	d := newDriver(t, New(t.Context(), anna, hub, me(t, anna)))
	if title := d.m.chatTitle(); !strings.Contains(title, "@anna/agent offline · queued") {
		t.Fatalf("the chat with Anna's agent before any runner: %q", title)
	}

	connectRunner(t, hub, anna)
	d.send(changeMsg(Change{Presence: true}))
	if title := d.m.chatTitle(); !strings.Contains(title, "@anna/agent idle") || strings.Contains(title, "offline") {
		t.Fatalf("the chat with Anna's agent once a runner is idle: %q", title)
	}
}

func TestStreamReportsPresenceChanges(t *testing.T) {
	if c, ok := changeOf(client.Event{Type: "runner.presence_changed", Payload: map[string]any{"runner_id": "run_1"}}); !ok || c != (Change{Presence: true}) {
		t.Fatalf("runner.presence_changed: %+v %v", c, ok)
	}
}
