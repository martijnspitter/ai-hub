package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Connection health (#651): the connection says when the hub last heard from the service's webhook, and when and why it last
// refused a delivery. Not an event per delivery: the webhook handlers write it on the connection's read model.

func (w *connectionsWorld) connection(t *testing.T, id string) client.Connection {
	t.Helper()
	r, err := w.anna.GetConnectionWithResponse(context.Background(), id)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_connection: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return *r.JSON200
}

func TestAVerifiedDeliverySetsLastDeliveryAndABadSignatureTheRefusal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	c := w.connect(t)
	if c.LastDeliveryAt != nil || c.LastRejectedAt != nil || c.LastRejectedReason != nil {
		t.Fatalf("a new connection has heard nothing: %+v", c)
	}
	before := time.Now().Add(-time.Second)
	// GitHub's ping (an event the hub doesn't record) is a verified delivery too: it is the first thing GitHub sends.
	if status, out := w.deliver(t, "ping", "health-1", []byte(`{"zen":"Keep it logically awesome."}`), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("ping: %d %s", status, out)
	}
	got := w.connection(t, c.Id)
	if got.LastDeliveryAt == nil || got.LastDeliveryAt.Before(before) || got.LastRejectedAt != nil || got.LastRejectedReason != nil {
		t.Fatalf("after a verified delivery: %+v", got)
	}
	first := *got.LastDeliveryAt

	// Within the minute another delivery writes nothing (throttled).
	if status, _ := w.deliver(t, "pull_request", "health-2", prBody("Fix the login"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("second delivery: %d", status)
	}
	if got := w.connection(t, c.Id); !got.LastDeliveryAt.Equal(first) {
		t.Fatalf("a second delivery within the minute moved last_delivery_at: %v → %v", first, got.LastDeliveryAt)
	}

	// A bad signature: refused, and the connection says so, with nothing of the request.
	body := prBody("a body that is never kept")
	if status, _ := w.deliver(t, "pull_request", "health-3", body, "another-webhook-secret-9876543210", ""); status != http.StatusUnauthorized {
		t.Fatalf("bad signature: %d", status)
	}
	got = w.connection(t, c.Id)
	if got.LastRejectedAt == nil || got.LastRejectedReason == nil || *got.LastRejectedReason != "invalid_signature" || got.LastRejectedAt.Before(first) {
		t.Fatalf("after a bad signature: %+v", got)
	}
	if w.count(t, `SELECT count(*) FROM connection_health WHERE row_to_json(connection_health)::text LIKE '%never kept%' OR row_to_json(connection_health)::text LIKE '%health-3%'`) != 0 {
		t.Fatal("a refused delivery left something of its request")
	}

	// A verified delivery after the refusal is recorded at once, even within the minute: the order is what the card shows.
	if status, _ := w.deliver(t, "pull_request", "health-4", prBody("Fix the login again"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("delivery after the refusal: %d", status)
	}
	got = w.connection(t, c.Id)
	if got.LastDeliveryAt == nil || got.LastDeliveryAt.Before(*got.LastRejectedAt) {
		t.Fatalf("a verified delivery after a refusal must be the newer: %+v", got)
	}

	// The list says the same, and a rebuild of the read models keeps it (it isn't projected).
	if r, err := w.anna.RebuildProjectionsWithResponse(ctx, &client.RebuildProjectionsParams{IdempotencyKey: key()}, client.RebuildProjectionsRequest{Projection: "all"}); err != nil || r.JSON200 == nil {
		t.Fatalf("rebuild: %v %d %s", err, r.StatusCode(), r.Body)
	}
	list, err := w.anna.ListConnectionsWithResponse(ctx, &client.ListConnectionsParams{})
	if err != nil || list.JSON200 == nil || len(list.JSON200.Data) != 1 {
		t.Fatalf("list_connections: %v %d %s", err, list.StatusCode(), list.Body)
	}
	if l := list.JSON200.Data[0]; l.LastDeliveryAt == nil || !l.LastDeliveryAt.Equal(*got.LastDeliveryAt) || l.LastRejectedAt == nil || l.LastRejectedReason == nil {
		t.Fatalf("listed after a rebuild: %+v", l)
	}
}

func TestALinearDeliveryWithABadSignatureOrAStaleTimeIsARefusal(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	c := w.connectLinear(t)
	body := linearBody("Issue", "update", issueData("ENG", 1234, "issue-1", "Fix the login", "In Progress", "started", time.Now().UTC().Format(time.RFC3339)), time.Now())
	if status, _ := w.deliverLinear(t, "Issue", "lin-health-1", body, "another-webhook-secret-9876543210", ""); status != http.StatusUnauthorized {
		t.Fatalf("bad signature: %d", status)
	}
	got := w.connection(t, c.Id)
	if got.LastDeliveryAt != nil || got.LastRejectedAt == nil || got.LastRejectedReason == nil || *got.LastRejectedReason != "invalid_signature" {
		t.Fatalf("after a bad signature: %+v", got)
	}
	stale := linearBody("Issue", "update", issueData("ENG", 1234, "issue-1", "Fix the login", "In Progress", "started", time.Now().UTC().Format(time.RFC3339)), time.Now().Add(-time.Hour))
	if status, out := w.deliverLinear(t, "Issue", "lin-health-2", stale, testLinearSecret, ""); status != http.StatusUnauthorized || !strings.Contains(out, "stale_delivery") {
		t.Fatalf("stale: %d %s", status, out)
	}
	if got := w.connection(t, c.Id); got.LastRejectedReason == nil || *got.LastRejectedReason != "stale_delivery" {
		t.Fatalf("a different reason is recorded at once: %+v", got)
	}
	if status, out := w.deliverLinear(t, "Issue", "lin-health-3", body, testLinearSecret, ""); status != http.StatusAccepted {
		t.Fatalf("verified: %d %s", status, out)
	}
	if got := w.connection(t, c.Id); got.LastDeliveryAt == nil || got.LastDeliveryAt.Before(*got.LastRejectedAt) {
		t.Fatalf("after a verified delivery: %+v", got)
	}
}
