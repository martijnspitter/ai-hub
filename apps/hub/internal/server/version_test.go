package server_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// versioned is a client that sends Hub-Client-Version: apiVersion and records the versions the hub reports.
func versioned(t *testing.T, base, token, apiVersion string, seen *[]client.HubVersions) *client.ClientWithResponses {
	t.Helper()
	c, err := client.NewClientWithResponses(base+"/v1", client.WithCredentials(client.Credentials{Token: token}),
		client.WithClientVersion(client.ClientVersion{APIVersion: apiVersion, UserAgent: "hub-test/1.0.0"}, func(v client.HubVersions) {
			*seen = append(*seen, v)
		}))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIncompatibleClientsAreRefusedBeforeAnyWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	token := devToken(t, base, "anna@acme.test", "Anna")
	anna := api(t, base, client.Credentials{Token: token})
	info, err := anna.GetServerInfoWithResponse(ctx)
	if err != nil || info.JSON200 == nil {
		t.Fatalf("get_server_info: %v", err)
	}
	hubAPI := info.JSON200.ApiVersion
	createChannel(t, anna, "dev")
	before := bootstrapSeq(t, anna)

	for _, clientAPI := range []string{"99.0.0", "0.99.0", "not-a-version", ""} {
		var seen []client.HubVersions
		old := versioned(t, base, token, clientAPI, &seen)
		r, err := old.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
			client.PostMessageRequest{Body: "written with outdated assumptions"})
		if err != nil {
			t.Fatal(err)
		}
		p := r.ApplicationproblemJSONDefault
		if r.StatusCode() != http.StatusConflict || p == nil || p.Code != "client_incompatible" || p.Hint == nil ||
			p.Detail == nil || !strings.Contains(*p.Detail, hubAPI) {
			t.Fatalf("post_message from API %q: %d %s", clientAPI, r.StatusCode(), r.Body)
		}
		if len(seen) != 1 || seen[0].APIVersion != hubAPI || seen[0].Version == "" {
			t.Fatalf("API %q: hub versions on the refusal = %+v", clientAPI, seen)
		}
		// get_server_info always answers, so the client can learn what to install.
		if r, _ := old.GetServerInfoWithResponse(ctx); r.JSON200 == nil {
			t.Fatalf("get_server_info from API %q: %d %s", clientAPI, r.StatusCode(), r.Body)
		}
	}
	if after := bootstrapSeq(t, anna); after != before {
		t.Fatalf("refused writes appended events: seq %d -> %d", before, after)
	}

	// A compatible client (and one without the header, like curl) works, and hears the hub's versions.
	var seen []client.HubVersions
	current := versioned(t, base, token, hubAPI, &seen)
	post(t, current, "dev", "written by a compatible client")
	post(t, anna, "dev", "written without Hub-Client-Version")
	// The previous minor (before 1.0) or major (from then on) is inside the window too, a newer client is not.
	if hub, ok := strings.CutPrefix(hubAPI, "0."); ok {
		minor, _, _ := strings.Cut(hub, ".")
		if n, err := strconv.Atoi(minor); err == nil && n > 0 {
			previous := versioned(t, base, token, "0."+strconv.Itoa(n-1)+".0", new([]client.HubVersions))
			post(t, previous, "dev", "written by a client of the previous minor")
		}
	}
	if len(seen) != 1 || seen[0].APIVersion != hubAPI {
		t.Fatalf("hub versions on a compatible request = %+v", seen)
	}
}
