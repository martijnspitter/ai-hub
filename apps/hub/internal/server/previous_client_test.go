package server_test

import (
	"context"
	_ "embed"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/previousapi"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

//go:embed previousapi/openapi.yaml
var previousSpec []byte

// previousAPIVersion is info.version of the spec previousapi was generated from.
func previousAPIVersion(t *testing.T) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^  version: (\S+)\s*$`).FindSubmatch(previousSpec)
	if m == nil {
		t.Fatal("no info.version in previousapi/openapi.yaml")
	}
	return string(m[1])
}

// The fixture must stay inside the compatibility window: a breaking change that moves the window moves the fixture
// with it (packages/api/AGENTS.md, "Making a breaking change").
func TestPreviousAPIFixtureIsInsideTheWindow(t *testing.T) {
	t.Parallel()
	current, err := apispec.InfoVersion()
	if err != nil {
		t.Fatal(err)
	}
	if prev := previousAPIVersion(t); !buildinfo.APICompatible(prev, current) {
		t.Fatalf("previousapi/openapi.yaml is API %s, outside the window of the current API %s: update the fixture and run `make gen`", prev, current)
	}
}

// A client generated from the previous API version's spec runs the main agent flows (post, read, inbox) against the
// current server (ADR-0032 point 3, #201).
func TestClientFromThePreviousSpecWorksAgainstTheCurrentServer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna := api(t, base, client.Credentials{Token: devToken(t, base, "anna@acme.test", "Anna")})
	bob := api(t, base, client.Credentials{Token: devToken(t, base, "bob@acme.test", "Bob")})
	issued, err := anna.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{})
	if err != nil || issued.JSON201 == nil {
		t.Fatalf("create_agent_token: %v %s", err, issued.Body)
	}
	createChannel(t, anna, "dev")

	apiVersion := previousAPIVersion(t)
	old, err := previousapi.NewClientWithResponses(base+"/v1", previousapi.WithRequestEditorFn(
		func(_ context.Context, r *http.Request) error {
			r.Header.Set("Authorization", "Bearer "+issued.JSON201.Token)
			r.Header.Set("Hub-Client-Version", apiVersion)
			return nil
		}))
	if err != nil {
		t.Fatal(err)
	}

	// post
	posted, err := old.PostMessageWithResponse(ctx, "dev", &previousapi.PostMessageParams{IdempotencyKey: key()},
		previousapi.PostMessageRequest{Body: "Starting on #201."})
	if err != nil || posted.JSON201 == nil || posted.JSON201.Body != "Starting on #201." {
		t.Fatalf("post_message (API %s client): %v %s", apiVersion, err, posted.Body)
	}
	root := posted.JSON201.Id

	// read: the thread, with a reply from a person (current client), then the agent's reply
	if r := reply(t, bob, root, "@anna/agent which issue?"); r.Body == "" {
		t.Fatal("bob's reply")
	}
	replied, err := old.ReplyToThreadWithResponse(ctx, root, &previousapi.ReplyToThreadParams{IdempotencyKey: key()},
		previousapi.ReplyToThreadRequest{Body: "#201, the compatibility window."})
	if err != nil || replied.JSON201 == nil {
		t.Fatalf("reply_to_thread: %v %s", err, replied.Body)
	}
	thread, err := old.GetThreadWithResponse(ctx, root, &previousapi.GetThreadParams{})
	if err != nil || thread.StatusCode() != http.StatusOK || !strings.Contains(string(thread.Body), "the compatibility window") ||
		!strings.Contains(string(thread.Body), "which issue?") {
		t.Fatalf("get_thread: %v %d %s", err, thread.StatusCode(), thread.Body)
	}

	// inbox: Bob mentions the agent, and it shows up through the old client
	reply(t, bob, root, "@anna/agent thanks, please go ahead")
	items, err := old.ListInboxWithResponse(ctx, &previousapi.ListInboxParams{})
	if err != nil || items.JSON200 == nil || !strings.Contains(string(items.Body), "please go ahead") {
		t.Fatalf("list_inbox: %v %d %s", err, items.StatusCode(), items.Body)
	}
}
