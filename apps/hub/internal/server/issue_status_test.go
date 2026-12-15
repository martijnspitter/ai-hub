package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// issueStatusDelivery is an issues delivery of acme/web-app#7 with GitHub's issue status (#761): name and category, or none.
func issueStatusDelivery(action, state, name, category, updated string) []byte {
	var status any
	if category != "" {
		status = map[string]any{"id": 4, "name": name, "category": category}
	}
	b, _ := json.Marshal(map[string]any{
		"action": action,
		"issue": map[string]any{
			"number": 7, "title": "Crash on start", "state": state, "updated_at": updated, "status": status,
			"html_url": "https://github.com/acme/web-app/issues/7", "user": map[string]any{"login": "anna"},
		},
		"repository": map[string]any{"full_name": "acme/web-app"}, "sender": map[string]any{"login": "bob"},
	})
	return b
}

// lastStatusAnnounced is the status and state type the newest thread.linked_item_changed told the thread's readers.
func lastStatusAnnounced(t *testing.T, w *connectionsWorld) string {
	t.Helper()
	return w.count0(t, `SELECT coalesce(payload->>'status', '') || '/' || coalesce(payload->>'state_type', '') FROM events
		WHERE type = 'thread.linked_item_changed' ORDER BY seq DESC LIMIT 1`)
}

// #761: a GitHub issue's status is shown with its reference and told live, a move of it adds no event line, and a stale
// delivery doesn't undo a newer one.
func TestAGitHubIssuesStatusMovesItsReferenceWithoutAnEventLine(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Looking at acme/web-app#7")
	n := 0
	deliver := func(body []byte) {
		t.Helper()
		n++
		if status, out := w.deliver(t, "issues", "d-"+string(rune('a'+n)), body, testWebhookSecret, ""); status != http.StatusAccepted {
			t.Fatalf("delivery %d: %d %s", n, status, out)
		}
	}
	ref := func() (state, status, stateType string) {
		r := overviewRefs(t, w.bob, root.Id)["acme/web-app#7"]
		return r.State, ptrValue(r.Status), ptrValue(r.StateType)
	}

	deliver(issueStatusDelivery("opened", "open", "Todo", "planned", "2026-12-15T10:00:00Z"))
	if state, status, typ := ref(); state != "open" || status != "Todo" || typ != "planned" {
		t.Fatalf("opened: %s %q %q", state, status, typ)
	}
	deliver(issueStatusDelivery("status_changed", "open", "In progress", "started", "2026-12-15T10:05:00Z"))
	if state, status, typ := ref(); state != "open" || status != "In progress" || typ != "started" {
		t.Fatalf("status_changed: %s %q %q", state, status, typ)
	}
	if got := lastStatusAnnounced(t, w); got != "In progress/started" {
		t.Fatalf("linked_item_changed told %q", got)
	}
	// A delivery GitHub sent earlier, arriving late, doesn't undo the newer status.
	deliver(issueStatusDelivery("status_changed", "open", "Backlog", "backlog", "2026-12-15T10:01:00Z"))
	if _, status, typ := ref(); status != "In progress" || typ != "started" {
		t.Fatalf("a stale delivery overwrote the status: %q %q", status, typ)
	}
	// Closing sends closed and status_changed, in either order.
	deliver(issueStatusDelivery("status_changed", "closed", "Done", "completed", "2026-12-15T10:10:00Z"))
	deliver(issueStatusDelivery("closed", "closed", "Done", "completed", "2026-12-15T10:10:00Z"))
	if state, status, typ := ref(); state != "closed" || status != "Done" || typ != "completed" {
		t.Fatalf("closed: %s %q %q", state, status, typ)
	}

	// The event lines: opened and closed, once each; the status moves added none.
	lines := eventLines(t, w.bob, root.Id)
	if len(lines) != 2 || !strings.HasSuffix(lines[0].Body, "#7 opened: Crash on start") || !strings.HasSuffix(lines[1].Body, "#7 closed: Crash on start") {
		t.Fatalf("event lines: %+v", lines)
	}
}

// #761: a repo without issue statuses (status null) keeps the issue open or closed, with no status.
func TestAGitHubIssueWithoutAStatusStaysOpenOrClosed(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Looking at acme/web-app#7")
	if status, out := w.deliver(t, "issues", "d-1", issueStatusDelivery("opened", "open", "", "", "2026-12-15T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("%d %s", status, out)
	}
	if r := overviewRefs(t, w.bob, root.Id)["acme/web-app#7"]; r.State != "open" || r.Status != nil || r.StateType != nil {
		t.Fatalf("no status: %+v", r)
	}
}

// #761, ADR-0037 decision 12: the reconciliation fetch reads the status too, so a missed status_changed is fixed.
func TestReconciliationReadsAGitHubIssuesStatus(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	// The delivery first, so the hub knows the issue when the root mentions it: an unknown item is fetched in the
	// background, which would race the status set below (#773). So the thread has no "opened" line.
	if status, out := w.deliver(t, "issues", "d-1", issueStatusDelivery("opened", "open", "Todo", "planned", "2026-12-15T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("%d %s", status, out)
	}
	root := post(t, w.anna, "dev", "Looking at acme/web-app#7")
	// The issue moved to In review on GitHub, and that delivery never reached the hub.
	w.github.setItem("/repos/acme/web-app/issues/7", `{"number":7,"title":"Crash on start","state":"open","updated_at":"2026-12-15T11:00:00Z",
		"status":{"id":5,"name":"In review","category":"started"},"html_url":"https://github.com/acme/web-app/issues/7","user":{"login":"anna"}}`)
	if _, err := w.pool.Exec(ctx, `UPDATE connection_deliveries SET received_at = now() - interval '2 hours'`); err != nil {
		t.Fatal(err)
	}
	if n := reconcileNow(t, w.base); n != 1 {
		t.Fatalf("reconciled %d, want the status move", n)
	}
	r := overviewRefs(t, w.bob, root.Id)["acme/web-app#7"]
	if r.State != "open" || ptrValue(r.Status) != "In review" || ptrValue(r.StateType) != "started" || ptrValue(r.Source) != "fetch" {
		t.Fatalf("after reconciling: %+v", r)
	}
	if len(eventLines(t, w.bob, root.Id)) != 0 {
		t.Fatal("a status move found by a fetch posted an event line")
	}
	// Nothing changed since: the next pass records nothing.
	if n := reconcileNow(t, w.base); n != 0 {
		t.Fatalf("a second pass recorded %d", n)
	}
}
