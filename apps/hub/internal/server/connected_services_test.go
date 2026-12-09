package server_test

import (
	"bytes"
	"context"
	"slices"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// connectedServices is what get_bootstrap says the org has connected, as the caller c sees it.
func connectedServices(t *testing.T, c *client.ClientWithResponses) []string {
	t.Helper()
	r, err := c.GetBootstrapWithResponse(context.Background(), &client.GetBootstrapParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_bootstrap: %v %v", err, r)
	}
	return r.JSON200.ConnectedServices
}

func TestBootstrapListsTheKindsOfTheOrgsConnections(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	// A hub with none lists none (an empty list, not a missing one), for a person, a non-admin and an agent.
	for name, c := range map[string]*client.ClientWithResponses{"anna": w.anna, "bob": w.bob, "agent": w.annasAgent} {
		if got := connectedServices(t, c); got == nil || len(got) != 0 {
			t.Fatalf("%s before any connection: %#v", name, got)
		}
	}
	gh := w.connect(t)
	w.linear.issues = map[string]string{}
	w.connectLinear(t)
	for name, c := range map[string]*client.ClientWithResponses{"anna": w.anna, "bob": w.bob, "agent": w.annasAgent} {
		if got := connectedServices(t, c); !slices.Equal(got, []string{"github", "linear"}) {
			t.Fatalf("%s with both: %v", name, got)
		}
	}
	// A revoked connection is no longer listed.
	if r, _ := w.anna.RevokeConnectionWithResponse(ctx, gh.Id, &client.RevokeConnectionParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("revoke: %d %s", r.StatusCode(), r.Body)
	}
	if got := connectedServices(t, w.bob); !slices.Equal(got, []string{"linear"}) {
		t.Fatalf("after revoking github: %v", got)
	}
}

func TestServerInfoNeverSaysWhatIsConnected(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	r, err := client.NewClientWithResponses(w.base+"/v1", client.WithCredentials(client.Credentials{}))
	if err != nil {
		t.Fatal(err)
	}
	info, err := r.GetServerInfoWithResponse(context.Background())
	if err != nil || info.StatusCode() != 200 {
		t.Fatalf("get_server_info: %v %v", err, info)
	}
	if bytes.Contains(info.Body, []byte("connected_services")) || bytes.Contains(info.Body, []byte("linear")) {
		t.Fatalf("the public info leaks connections: %s", info.Body)
	}
}
