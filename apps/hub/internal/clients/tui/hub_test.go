package tui

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// startHub runs a real hub (dev mode, fresh database) and returns its base URL.
func startHub(t *testing.T) string {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t)
	ctx, cancel := context.WithCancel(context.Background())
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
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

// signIn returns a client for a person on the hub, with creds' provenance.
func signIn(t *testing.T, hub, name string, creds client.Credentials) client.ClientWithResponsesInterface {
	t.Helper()
	api, _ := signInWithToken(t, hub, name, creds)
	return api
}

// signInAgent returns a client for a person's agent, with an agent token they issued (ADR-0027).
func signInAgent(t *testing.T, hub, name string, creds client.Credentials) client.ClientWithResponsesInterface {
	t.Helper()
	_, token := signInWithToken(t, hub, name, client.Credentials{})
	owner, err := client.NewClientWithResponses(hub+"/v1", client.WithCredentials(client.Credentials{Token: token}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := owner.CreateAgentTokenWithResponse(t.Context(), client.CreateAgentTokenRequest{})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("agent token: %v %s", err, resp.Body)
	}
	creds.Token = resp.JSON201.Token
	api, err := client.NewClientWithResponses(hub+"/v1", client.WithCredentials(creds))
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func signInWithToken(t *testing.T, hub, name string, creds client.Credentials) (client.ClientWithResponsesInterface, string) {
	t.Helper()
	anon, err := client.NewClientWithResponses(hub + "/v1")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := anon.CreateDevTokenWithResponse(t.Context(), client.DevTokenRequest{Email: openapi_types.Email(strings.ToLower(name) + "@acme.test"), DisplayName: &name})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("dev token: %v %s", err, resp.Body)
	}
	creds.Token = resp.JSON201.Token
	api, err := client.NewClientWithResponses(hub+"/v1", client.WithCredentials(creds))
	if err != nil {
		t.Fatal(err)
	}
	return api, creds.Token
}

func me(t *testing.T, api client.ClientWithResponsesInterface) client.Me {
	t.Helper()
	resp, err := api.GetMeWithResponse(t.Context(), &client.GetMeParams{})
	if err != nil || resp.JSON200 == nil {
		t.Fatalf("me: %v", err)
	}
	return *resp.JSON200
}

func createChannel(t *testing.T, api client.ClientWithResponsesInterface, name, topic string) client.Channel {
	t.Helper()
	resp, err := api.CreateChannelWithResponse(t.Context(), &client.CreateChannelParams{IdempotencyKey: newIdempotencyKey()},
		client.CreateChannelRequest{Name: name, Topic: &topic})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create channel %s: %v %s", name, err, resp.Body)
	}
	return *resp.JSON201
}

func post(t *testing.T, api client.ClientWithResponsesInterface, channel, body string) client.Message {
	t.Helper()
	resp, err := api.PostMessageWithResponse(t.Context(), channel, &client.PostMessageParams{IdempotencyKey: newIdempotencyKey()},
		client.PostMessageRequest{Body: body})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("post: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

// startDirect starts (or continues) a direct conversation and posts a first message in it.
func startDirect(t *testing.T, api client.ClientWithResponsesInterface, body string, handles ...string) client.Message {
	t.Helper()
	dm, err := api.CreateDirectConversationWithResponse(t.Context(), &client.CreateDirectConversationParams{IdempotencyKey: newIdempotencyKey()},
		client.CreateDirectConversationRequest{Participants: handles})
	if err != nil || dm.JSON201 == nil && dm.JSON200 == nil {
		t.Fatalf("direct conversation: %v %s", err, dm.Body)
	}
	conv := dm.JSON201
	if conv == nil {
		conv = dm.JSON200
	}
	resp, err := api.PostDirectMessageWithResponse(t.Context(), conv.Id, &client.PostDirectMessageParams{IdempotencyKey: newIdempotencyKey()},
		client.PostMessageRequest{Body: body})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("direct message: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func reply(t *testing.T, api client.ClientWithResponsesInterface, thread, body string) client.Message {
	t.Helper()
	resp, err := api.ReplyToThreadWithResponse(t.Context(), thread, &client.ReplyToThreadParams{IdempotencyKey: newIdempotencyKey()},
		client.ReplyToThreadRequest{Body: body})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("reply: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

// driver runs a Model the way Bubble Tea does, but synchronously: every command runs to completion
// and its message is fed back into Update.
type driver struct {
	t *testing.T
	m Model
}

func newDriver(t *testing.T, m Model) *driver {
	t.Helper()
	d := &driver{t: t, m: m}
	d.send(tea.WindowSizeMsg{Width: 120, Height: 40})
	d.run(m.Init())
	return d
}

func (d *driver) send(msg tea.Msg) {
	d.t.Helper()
	next, cmd := d.m.Update(msg)
	d.m = next.(Model)
	d.run(cmd)
}

func (d *driver) run(cmd tea.Cmd) {
	d.t.Helper()
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil, tea.QuitMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			d.run(c)
		}
	default:
		d.send(msg)
	}
}

// press sends keys: "tab", "enter", "shift+enter", "esc", "backspace", or a single character.
func (d *driver) press(keys ...string) {
	d.t.Helper()
	for _, k := range keys {
		d.send(keyPress(k))
	}
}

// typeText types text key by key.
func (d *driver) typeText(s string) {
	d.t.Helper()
	for _, r := range s {
		d.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func keyPress(k string) tea.KeyPressMsg {
	switch k {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "shift+enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift}
	case "alt+enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModAlt}
	case "ctrl+j":
		return tea.KeyPressMsg{Code: 'j', Mod: tea.ModCtrl}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	r := []rune(k)[0]
	return tea.KeyPressMsg{Code: r, Text: k}
}
