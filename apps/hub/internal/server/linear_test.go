package server_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const (
	testLinearKey    = "lin_api_example0000000000000000000000000000"
	testLinearSecret = "example-linear-signing-secret-0123456789"
)

// fakeLinear is Linear's GraphQL API for these tests (no real network): it answers the workspace query and an issue read only to
// the right API key.
type fakeLinear struct {
	*httptest.Server
	reads atomic.Int32 // reads of an issue

	mu     sync.Mutex
	teams  []string
	issues map[string]string // key (ENG-1234) or id → the JSON of the issue, as Linear's API describes it
}

func newFakeLinear(t *testing.T) *fakeLinear {
	t.Helper()
	f := &fakeLinear{teams: []string{"WEB", "ENG"}, issues: map[string]string{}}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)
	return f
}

// setIssue makes the fake show an issue (under its key and its id).
func (f *fakeLinear) setIssue(team string, number int, id, title, status, stateType, assignee string, priority int, updated string) {
	issue := map[string]any{
		"id": id, "identifier": fmt.Sprintf("%s-%d", team, number), "number": number, "title": title, "updatedAt": updated, "priority": priority,
		"url": fmt.Sprintf("https://linear.app/acme/issue/%s-%d/slug", team, number), "team": map[string]any{"key": team},
		"state": map[string]any{"name": status, "type": stateType},
	}
	if assignee != "" {
		issue["assignee"] = map[string]any{"name": assignee}
	}
	b, _ := json.Marshal(issue)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.issues[fmt.Sprintf("%s-%d", team, number)], f.issues[id] = string(b), string(b)
}

func (f *fakeLinear) serve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query     string
		Variables map[string]string
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if r.Method != http.MethodPost || r.Header.Get("Authorization") != testLinearKey {
		http.Error(w, `{"errors":[{"message":"Authentication required"}]}`, http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if strings.Contains(req.Query, "viewer") {
		nodes := make([]map[string]string, len(f.teams))
		for i, k := range f.teams {
			nodes[i] = map[string]string{"key": k}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"viewer": map[string]string{"id": "usr-1"}, "organization": map[string]string{"urlKey": "acme"}, "teams": map[string]any{"nodes": nodes},
		}})
		return
	}
	f.reads.Add(1)
	issue, ok := f.issues[req.Variables["id"]]
	if !ok {
		_, _ = io.WriteString(w, `{"data":null,"errors":[{"message":"Entity not found: Issue"}]}`)
		return
	}
	_, _ = io.WriteString(w, `{"data":{"issue":`+issue+`}}`)
}

func (w *connectionsWorld) connectLinear(t *testing.T) client.Connection {
	t.Helper()
	r := w.setupLinear(t, w.anna, testLinearKey)
	if r.JSON201 == nil {
		t.Fatalf("create_connection (linear): %d %s", r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

func (w *connectionsWorld) setupLinear(t *testing.T, c *client.ClientWithResponses, apiKey string) *client.CreateConnectionResponse {
	t.Helper()
	secret := testLinearSecret
	r, err := c.CreateConnectionWithResponse(context.Background(), &client.CreateConnectionParams{IdempotencyKey: key()}, client.CreateConnectionRequest{
		Kind: "linear", ApiKey: &apiKey, WebhookSecret: secret,
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// linearBody is a Linear delivery of type typ, stamped now unless sent says otherwise.
func linearBody(typ, action string, data map[string]any, sent time.Time) []byte {
	b, _ := json.Marshal(map[string]any{
		"action": action, "type": typ, "data": data, "webhookTimestamp": sent.UnixMilli(),
		"url": "https://linear.app/acme/issue/ENG-1234/slug",
	})
	return b
}

func issueData(team string, number int, id, title, status, stateType string, updated string) map[string]any {
	return map[string]any{
		"id": id, "number": number, "title": title, "updatedAt": updated, "priority": 2, "team": map[string]any{"key": team},
		"state": map[string]any{"name": status, "type": stateType}, "assignee": map[string]any{"name": "Anna"},
	}
}

// deliverLinear posts a webhook as Linear would: the raw body, signed with secret unless sig is given.
func (w *connectionsWorld) deliverLinear(t *testing.T, event, delivery string, body []byte, secret, sig string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, w.base+"/v1/webhooks/linear", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Linear-Event", event)
	req.Header.Set("Linear-Delivery", delivery)
	if sig == "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		sig = hex.EncodeToString(mac.Sum(nil))
	}
	req.Header.Set("Linear-Signature", sig)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

func (w *connectionsWorld) issueUpdate(t *testing.T, delivery, status, stateType, updated string) {
	t.Helper()
	body := linearBody("Issue", "update", issueData("ENG", 1234, "iss-1234", "Fix the login", status, stateType, updated), time.Now())
	if code, out := w.deliverLinear(t, "Issue", delivery, body, testLinearSecret, ""); code != http.StatusAccepted {
		t.Fatalf("issue delivery %s: %d %s", delivery, code, out)
	}
}

func (w *connectionsWorld) comment(t *testing.T, delivery, action, id, text string) {
	t.Helper()
	data := map[string]any{"id": id, "body": text, "issueId": "iss-1234", "user": map[string]any{"name": "Bob"}}
	if code, out := w.deliverLinear(t, "Comment", delivery, linearBody("Comment", action, data, time.Now()), testLinearSecret, ""); code != http.StatusAccepted {
		t.Fatalf("comment delivery %s: %d %s", delivery, code, out)
	}
}

// linearLines are the hub's Linear entries of a thread (external_event@1 cards of source linear), oldest first, with their card text.
func linearLines(t *testing.T, c *client.ClientWithResponses, thread string) []client.Message {
	t.Helper()
	var out []client.Message
	for _, m := range readThread(t, c, thread, client.GetThreadParams{}).Messages {
		for _, card := range ptrSlice(m.Cards) {
			if card.Type == "external_event" && strings.Contains(card.Text, "Linear ·") && m.DeletedAt == nil {
				out = append(out, m)
			}
		}
	}
	return out
}

func cardText(m client.Message) string {
	var out []string
	for _, c := range ptrSlice(m.Cards) {
		out = append(out, c.Text)
	}
	return strings.Join(out, "\n")
}

func waitForRef(t *testing.T, w *connectionsWorld, thread, label string) client.ThreadReference {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if ref, ok := overviewRefs(t, w.bob, thread)[label]; ok && ref.State != "unknown" {
			return ref
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never showed in the Overview: %+v", label, overviewRefs(t, w.bob, thread))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestLinearSetupChecksTheKeyAndSealsBothSecrets(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	if r := w.setupLinear(t, w.anna, "lin_api_wrong"); r.StatusCode() != http.StatusUnprocessableEntity || !strings.Contains(string(r.Body), "connection_unverified") {
		t.Fatalf("a key Linear refuses: %d %s", r.StatusCode(), r.Body)
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`) != 0 || w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.created'`) != 0 {
		t.Fatal("a refused key left something behind")
	}
	if r := w.setupLinear(t, w.bob, testLinearKey); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("a member set up the connection: %d", r.StatusCode())
	}
	if r := w.setupLinear(t, w.annasAgent, testLinearKey); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("an agent set up the connection: %d", r.StatusCode())
	}
	c := w.connectLinear(t)
	if c.Kind != "linear" || ptrValue(c.Workspace) != "acme" || fmt.Sprint(ptrSlice(c.Teams)) != "[ENG WEB]" || c.Status != "active" {
		t.Fatalf("%+v", c)
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets WHERE connection_id = $1`, c.Id) != 2 {
		t.Fatal("the key and the signing secret are not both stored")
	}
	// Neither secret is stored in the clear, or put in an event.
	if w.count(t, `SELECT count(*) FROM connection_secrets WHERE position($1::bytea in ciphertext) > 0 OR position($2::bytea in ciphertext) > 0`, testLinearKey, testLinearSecret) != 0 ||
		w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%'||$1||'%' OR payload::text LIKE '%'||$2||'%'`, testLinearKey, testLinearSecret) != 0 {
		t.Fatal("a secret was stored in the clear")
	}
	if r := w.setupLinear(t, w.anna, testLinearKey); r.StatusCode() != http.StatusConflict {
		t.Fatalf("a second Linear connection: %d", r.StatusCode())
	}
	// Revoking erases both.
	if r, err := w.anna.RevokeConnectionWithResponse(context.Background(), c.Id, &client.RevokeConnectionParams{IdempotencyKey: key()}); err != nil || r.StatusCode() != http.StatusOK {
		t.Fatalf("revoke: %v %d", err, r.StatusCode())
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`) != 0 {
		t.Fatal("revoking kept a secret")
	}
}

func TestWithoutALinearConnectionKeysStayPlainTextAndNothingChanges(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "In progress", "started", "Anna", 2, "2026-12-10T10:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234 today")
	body := linearBody("Issue", "update", issueData("ENG", 1234, "iss-1234", "Fix the login", "Done", "completed", "2026-12-10T10:00:00Z"), time.Now())
	if code, out := w.deliverLinear(t, "Issue", "d-1", body, testLinearSecret, ""); code != http.StatusNotFound || !strings.Contains(out, `"not_found"`) {
		t.Fatalf("the route without a connection: %d %s", code, out)
	}
	if r, err := w.anna.LinkThreadIssueWithResponse(context.Background(), root.Id, &client.LinkThreadIssueParams{IdempotencyKey: key()}, client.LinkThreadIssueRequest{Issue: "ENG-1234"}); err != nil || r.StatusCode() != http.StatusNotFound || !strings.Contains(string(r.Body), "no_linear_connection") {
		t.Fatalf("link without a connection: %v %d %s", err, r.StatusCode(), r.Body)
	}
	o := threadOverview(t, w.bob, root.Id).JSON200
	if len(o.References) != 0 || o.LiveEvents != nil || w.linear.reads.Load() != 0 || len(linearLines(t, w.bob, root.Id)) != 0 {
		t.Fatalf("overview without a connection: %+v, %d reads", o.References, w.linear.reads.Load())
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type LIKE 'connection.%' OR type = 'thread.linked_item_changed'`) != 0 {
		t.Fatal("an inert hub wrote events")
	}
}

func TestALinearDeliveryIsVerifiedFreshAndProcessedOnce(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	createChannel(t, w.anna, "dev")
	post(t, w.anna, "dev", "Working on ENG-1234")
	fresh := linearBody("Issue", "update", issueData("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "2026-12-10T10:00:00Z"), time.Now())

	if code, out := w.deliverLinear(t, "Issue", "d-bad", fresh, "not-the-secret-not-the-secret", ""); code != http.StatusUnauthorized || !strings.Contains(out, "invalid_signature") {
		t.Fatalf("a bad signature: %d %s", code, out)
	}
	if code, _ := w.deliverLinear(t, "Issue", "d-nosig", fresh, testLinearSecret, "zz"); code != http.StatusUnauthorized {
		t.Fatalf("a signature that is not hex: %d", code)
	}
	stale := linearBody("Issue", "update", issueData("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "2026-12-10T10:00:00Z"), time.Now().Add(-5*time.Minute))
	if code, out := w.deliverLinear(t, "Issue", "d-stale", stale, testLinearSecret, ""); code != http.StatusUnauthorized || !strings.Contains(out, "stale_delivery") {
		t.Fatalf("a stale timestamp: %d %s", code, out)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.event_received'`) != 0 {
		t.Fatal("a refused delivery was recorded")
	}
	if code, out := w.deliverLinear(t, "Issue", "d-1", fresh, testLinearSecret, ""); code != http.StatusAccepted {
		t.Fatalf("a valid delivery: %d %s", code, out)
	}
	if code, out := w.deliverLinear(t, "Issue", "d-1", fresh, testLinearSecret, ""); code != http.StatusConflict || !strings.Contains(out, "delivery_replayed") {
		t.Fatalf("a replay: %d %s", code, out)
	}
	if n := w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.event_received' AND payload->>'delivery_id' = 'd-1' AND scope = 'internal'`); n != 1 {
		t.Fatalf("the delivery was recorded %d times", n)
	}
	// Other event types are acknowledged and ignored; so is a team the connection doesn't cover; a body over the limit is refused.
	if code, _ := w.deliverLinear(t, "Project", "d-project", linearBody("Project", "update", map[string]any{"id": "p"}, time.Now()), testLinearSecret, ""); code != http.StatusAccepted {
		t.Fatalf("an event the hub ignores: %d", code)
	}
	other := linearBody("Issue", "update", issueData("OPS", 7, "iss-ops", "Rotate", "Todo", "unstarted", "2026-12-10T10:00:00Z"), time.Now())
	if code, _ := w.deliverLinear(t, "Issue", "d-ops", other, testLinearSecret, ""); code != http.StatusAccepted || w.count(t, `SELECT count(*) FROM linear_items WHERE team_key = 'OPS'`) != 0 {
		t.Fatalf("a team the connection doesn't cover: %d", code)
	}
	big := append([]byte(`{"pad":"`), bytes.Repeat([]byte("x"), 3<<20)...)
	if code, out := w.deliverLinear(t, "Issue", "d-big", big, testLinearSecret, ""); code != http.StatusUnprocessableEntity || !strings.Contains(out, "webhook_too_large") {
		t.Fatalf("an oversized body: %d %.100s", code, out)
	}
}

func TestAKeyInAMessageLinksTheThreadAndShowsTheIssueLive(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "In progress", "started", "Anna", 2, "2026-12-10T10:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234, not on OPS-9 or UTF-8")
	ref := waitForRef(t, w, root.Id, "ENG-1234")
	if ref.State != "open" || ref.Kind != "issue" || ptrValue(ref.Provider) != "linear" || ptrValue(ref.Status) != "In progress" || ptrValue(ref.Assignee) != "Anna" ||
		ptrValue(ref.Priority) != "High" || ptrValue(ref.Title) != "Fix the login" || ref.Repo != "ENG" || ref.Number != 1234 ||
		ptrValue(ref.Source) != "fetch" || ptrValue((*string)(ref.LinkedBy)) != "message" || !strings.HasPrefix(ref.Url, "https://linear.app/") {
		t.Fatalf("%+v", ref)
	}
	// Keys of teams the connection doesn't cover (and words that look like keys) stay plain text and are never fetched.
	if refs := overviewRefs(t, w.bob, root.Id); len(refs) != 1 || w.linear.reads.Load() != 1 {
		t.Fatalf("references %v, %d reads", refs, w.linear.reads.Load())
	}
	// First knowledge by a fetch is no change: no event line.
	if len(linearLines(t, w.bob, root.Id)) != 0 {
		t.Fatal("the first fetch posted a line")
	}
	// A Linear URL links as well.
	second := post(t, w.bob, "dev", "See https://linear.app/acme/issue/ENG-1234/fix-the-login")
	if ref := waitForRef(t, w, second.Id, "ENG-1234"); ptrValue(ref.Status) != "In progress" {
		t.Fatalf("%+v", ref)
	}
}

func TestAStatusChangeShowsInTheOverviewAndPostsOneLineThatWakesNobody(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234")
	waitForRef(t, w, root.Id, "ENG-1234")
	other := post(t, w.bob, "dev", "Unrelated")

	w.issueUpdate(t, "d-1", "In progress", "started", "2026-12-10T10:00:00Z")
	ref := overviewRefs(t, w.bob, root.Id)["ENG-1234"]
	if ptrValue(ref.Status) != "In progress" || ptrValue(ref.Source) != "webhook" || ref.State != "open" {
		t.Fatalf("%+v", ref)
	}
	// Another delivery that changes no status adds no line; a late one doesn't undo the newer state.
	w.issueUpdate(t, "d-2", "In progress", "started", "2026-12-10T10:05:00Z")
	w.issueUpdate(t, "d-late", "Todo", "unstarted", "2026-12-10T09:30:00Z")
	if ref := overviewRefs(t, w.bob, root.Id)["ENG-1234"]; ptrValue(ref.Status) != "In progress" {
		t.Fatalf("a late delivery changed the status: %+v", ref)
	}
	w.issueUpdate(t, "d-3", "Done", "completed", "2026-12-10T11:00:00Z")
	if ref := overviewRefs(t, w.bob, root.Id)["ENG-1234"]; ptrValue(ref.Status) != "Done" || ref.State != "closed" {
		t.Fatalf("%+v", ref)
	}
	lines := linearLines(t, w.bob, root.Id)
	if len(lines) != 2 {
		t.Fatalf("%d lines, want one per status change", len(lines))
	}
	for i, want := range []string{"Linear · issue ENG-1234 → In progress: Fix the login", "Linear · issue ENG-1234 → Done: Fix the login"} {
		if lines[i].Body != want || lines[i].Author.Handle != "hub" || lines[i].Author.Type != "system" {
			t.Errorf("line %d: %q by %+v, want %q by the hub", i, lines[i].Body, lines[i].Author, want)
		}
	}
	if len(linearLines(t, w.bob, other.Id)) != 0 || len(overviewRefs(t, w.bob, other.Id)) != 0 {
		t.Error("an unrelated thread got the issue")
	}
	if w.count(t, `SELECT count(*) FROM inbox_items`) != 0 || w.count(t, `SELECT count(*) FROM wake_requests`) != 0 {
		t.Error("an event line woke or notified somebody")
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'thread.linked_item_changed' AND payload->>'source' = 'linear'`) < 3 {
		t.Error("the thread's readers were not told of the changes")
	}
}

func TestACommentShowsInFullIsUpdatedWhenEditedAndRemovedWhenDeleted(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234")
	waitForRef(t, w, root.Id, "ENG-1234")

	w.comment(t, "c-1", "create", "cmt-1", "The redirect loops on Safari.\nSee the trace in the ticket.")
	lines := linearLines(t, w.bob, root.Id)
	if len(lines) != 1 || lines[0].Author.Type != "system" || !strings.Contains(lines[0].Body, "Bob commented on ENG-1234") ||
		!strings.Contains(cardText(lines[0]), "The redirect loops on Safari.\n  See the trace in the ticket.") {
		t.Fatalf("%+v", lines)
	}
	w.comment(t, "c-2", "update", "cmt-1", "The redirect loops on Safari 18 only.")
	lines = linearLines(t, w.bob, root.Id)
	if len(lines) != 1 || !strings.Contains(cardText(lines[0]), "Safari 18 only") || !strings.Contains(cardText(lines[0]), "(edited)") || strings.Contains(cardText(lines[0]), "trace") {
		t.Fatalf("after the edit: %+v", lines)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'message.posted' AND payload::text LIKE '%Safari.%'`) != 1 {
		t.Fatal("setup of the redaction check")
	}
	w.comment(t, "c-3", "remove", "cmt-1", "")
	if lines := linearLines(t, w.bob, root.Id); len(lines) != 0 {
		t.Fatalf("the deleted comment is still there: %+v", lines)
	}
	// What it said is gone from the log as well, as for any deleted message.
	if w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%Safari%'`) != 0 {
		t.Fatal("the deleted comment is still in the event log")
	}
	if w.count(t, `SELECT count(*) FROM inbox_items`) != 0 {
		t.Error("a comment notified somebody")
	}
	// A comment on an issue no thread is linked to is not kept at all.
	w.linear.setIssue("ENG", 99, "iss-99", "Elsewhere", "Todo", "unstarted", "", 0, "2026-12-10T09:00:00Z")
	data := map[string]any{"id": "cmt-9", "body": "nobody shows this", "issueId": "iss-99", "user": map[string]any{"name": "Bob"}}
	if code, _ := w.deliverLinear(t, "Comment", "c-9", linearBody("Comment", "create", data, time.Now()), testLinearSecret, ""); code != http.StatusAccepted ||
		w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%nobody shows this%'`) != 0 {
		t.Fatal("a comment on an unlinked issue was kept")
	}
}

func TestATextWithASecretIsWithheldEverywhere(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	fakeKey := "AKIA" + "Q3MZ7TBLKX4NR2WH"
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234")
	waitForRef(t, w, root.Id, "ENG-1234")

	body := linearBody("Issue", "update", issueData("ENG", 1234, "iss-1234", "rotate "+fakeKey, "In progress", "started", "2026-12-10T10:00:00Z"), time.Now())
	if code, _ := w.deliverLinear(t, "Issue", "d-1", body, testLinearSecret, ""); code != http.StatusAccepted {
		t.Fatal(code)
	}
	w.comment(t, "c-1", "create", "cmt-1", "use "+fakeKey+" for it")
	ref := overviewRefs(t, w.bob, root.Id)["ENG-1234"]
	if ptrValue(ref.Title) != "" || fmt.Sprint(ptrSlice(ref.Withheld)) != "[title]" {
		t.Fatalf("overview: %+v", ref)
	}
	lines := linearLines(t, w.bob, root.Id)
	if len(lines) != 2 || !strings.HasSuffix(lines[0].Body, "withheld: secret detected") || !strings.Contains(cardText(lines[1]), "withheld: secret detected") {
		t.Fatalf("lines: %+v", lines)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%'||$1||'%'`, fakeKey)+w.count(t, `SELECT count(*) FROM linear_items WHERE title LIKE '%rotate%'`) != 0 {
		t.Fatal("the secret was stored")
	}
}

func TestOnlyWhoCanReadTheThreadSeesItsLinearIssue(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	carol, _ := signIn(t, w.base, "carol@acme.test", "Carol", false)
	item := dmItem(t, w.bob, "anna/agent", w.annasAgent, "Please look at ENG-1234")
	waitForRef(t, w, item.ThreadId, "ENG-1234")
	w.issueUpdate(t, "d-1", "In progress", "started", "2026-12-10T10:00:00Z")
	w.comment(t, "c-1", "create", "cmt-1", "A private word")
	for name, c := range map[string]*client.ClientWithResponses{"bob": w.bob, "anna": w.anna} {
		if ref := overviewRefs(t, c, item.ThreadId)["ENG-1234"]; ptrValue(ref.Status) != "In progress" {
			t.Errorf("%s: %+v", name, ref)
		}
		if len(linearLines(t, c, item.ThreadId)) != 2 {
			t.Errorf("%s: %d entries in their direct conversation", name, len(linearLines(t, c, item.ThreadId)))
		}
	}
	if r := threadOverview(t, carol, item.ThreadId); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a stranger's overview: %d", r.StatusCode())
	}
	if r, err := carol.LinkThreadIssueWithResponse(context.Background(), item.ThreadId, &client.LinkThreadIssueParams{IdempotencyKey: key()}, client.LinkThreadIssueRequest{Issue: "ENG-1234"}); err != nil || r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a stranger links: %v %d", err, r.StatusCode())
	}
	// Every announcement carries the conversation's own scope, never the org's.
	if n := w.count(t, `SELECT count(*) FROM events WHERE (type = 'thread.linked_item_changed' OR payload::text LIKE '%A private word%') AND scope = 'org'`); n != 0 {
		t.Fatalf("%d events of a direct conversation's issue went to the org", n)
	}
}

func TestALinkByHandIsKeptAndAnUnlinkSuppressesAKeyInAMessage(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	w.linear.setIssue("WEB", 5, "iss-web5", "Sign-up copy", "Backlog", "backlog", "", 0, "2026-12-10T09:00:00Z")
	ctx := context.Background()
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Nothing about tickets here")
	link := func(c *client.ClientWithResponses, issue string) *client.LinkThreadIssueResponse {
		r, err := c.LinkThreadIssueWithResponse(ctx, root.Id, &client.LinkThreadIssueParams{IdempotencyKey: key()}, client.LinkThreadIssueRequest{Issue: issue})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	unlink := func(c *client.ClientWithResponses, issue string) *client.UnlinkThreadIssueResponse {
		r, err := c.UnlinkThreadIssueWithResponse(ctx, root.Id, issue, &client.UnlinkThreadIssueParams{IdempotencyKey: key()})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	if r := link(w.bob, "ENG-1234"); r.JSON200 == nil || !r.JSON200.Linked || r.JSON200.Issue != "ENG-1234" {
		t.Fatalf("link: %d %s", r.StatusCode(), r.Body)
	}
	ref := overviewRefs(t, w.anna, root.Id)["ENG-1234"]
	if ptrValue(ref.Status) != "Todo" || ptrValue((*string)(ref.LinkedBy)) != "link" {
		t.Fatalf("%+v", ref)
	}
	if r := link(w.bob, "https://linear.app/acme/issue/ENG-1234/x"); r.JSON200 == nil || w.count(t, `SELECT count(*) FROM events WHERE type = 'thread.issue_linked'`) != 1 {
		t.Fatalf("linking the linked: %d %s", r.StatusCode(), r.Body)
	}
	for issue, want := range map[string]string{"nonsense": "invalid_issue_key", "OPS-7": "linear_team_not_covered", "ENG-9999": "issue_not_found"} {
		if r := link(w.bob, issue); r.StatusCode() < 400 || !strings.Contains(string(r.Body), want) {
			t.Errorf("link %s: %d %s, want %s", issue, r.StatusCode(), r.Body, want)
		}
	}
	// An agent may link too (its owner's thread), and unlinking what isn't linked changes nothing.
	if r := link(w.annasAgent, "WEB-5"); r.JSON200 == nil {
		t.Fatalf("an agent links: %d %s", r.StatusCode(), r.Body)
	}
	if r := unlink(w.bob, "WEB-5"); r.JSON200 == nil || r.JSON200.Linked {
		t.Fatalf("unlink: %d %s", r.StatusCode(), r.Body)
	}
	if r := unlink(w.bob, "WEB-5"); r.JSON200 == nil || w.count(t, `SELECT count(*) FROM events WHERE type = 'thread.issue_unlinked'`) != 1 {
		t.Fatalf("unlinking the unlinked: %d %s", r.StatusCode(), r.Body)
	}
	if _, ok := overviewRefs(t, w.anna, root.Id)["WEB-5"]; ok {
		t.Fatal("an unlinked issue still shows")
	}

	// A key in a message links by itself; unlinking suppresses it, and a message that comes later doesn't bring it back.
	mentioned := post(t, w.anna, "dev", "WEB-5 is related")
	waitForRef(t, w, mentioned.Id, "WEB-5")
	if r, err := w.bob.UnlinkThreadIssueWithResponse(ctx, mentioned.Id, "WEB-5", &client.UnlinkThreadIssueParams{IdempotencyKey: key()}); err != nil || r.JSON200 == nil {
		t.Fatalf("unlink the automatic link: %v %d", err, r.StatusCode())
	}
	if _, ok := overviewRefs(t, w.anna, mentioned.Id)["WEB-5"]; ok {
		t.Fatal("the automatic link was not removed")
	}
	if _, err := w.bob.ReplyToThreadWithResponse(ctx, mentioned.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "still about WEB-5"}); err != nil {
		t.Fatal(err)
	}
	w.comment(t, "c-x", "create", "cmt-x", "must not appear") // iss-1234 is linked to root only
	if _, ok := overviewRefs(t, w.anna, mentioned.Id)["WEB-5"]; ok {
		t.Fatal("the removed link came back")
	}
	if r, err := w.bob.LinkThreadIssueWithResponse(ctx, mentioned.Id, &client.LinkThreadIssueParams{IdempotencyKey: key()}, client.LinkThreadIssueRequest{Issue: "WEB-5"}); err != nil || r.JSON200 == nil {
		t.Fatalf("link again: %v %d", err, r.StatusCode())
	}
	if _, ok := overviewRefs(t, w.anna, mentioned.Id)["WEB-5"]; !ok {
		t.Fatal("linking by hand did not win over the removal")
	}
}

func TestAPullRequestWhoseBranchHoldsTheKeyShowsInTheThreadsOfThatIssue(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234")
	waitForRef(t, w, root.Id, "ENG-1234")
	other := post(t, w.anna, "dev", "Mentions ENG-5 and nothing else")
	if status, out := w.deliver(t, "pull_request", "d-pr", prDelivery("opened", 812, "Fix the login", "open", false, false, "martijn/eng-1234-login", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("%d %s", status, out)
	}
	ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]
	if ref.State != "open" || ptrValue((*string)(ref.LinkedBy)) != "issue" || ref.Kind != "pull_request" {
		t.Fatalf("%+v", ref)
	}
	if lines := eventLines(t, w.bob, root.Id); len(lines) != 1 || !strings.Contains(lines[0].Body, "#812 opened") {
		t.Fatalf("event lines: %+v", lines)
	}
	if _, ok := overviewRefs(t, w.bob, other.Id)["acme/web-app#812"]; ok {
		t.Fatal("the pull request showed in a thread of another issue")
	}
	// A title with the key does as well.
	if status, _ := w.deliver(t, "pull_request", "d-pr2", prDelivery("opened", 813, "ENG-1234: follow-up", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatal(status)
	}
	if ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#813"]; ref.State != "open" {
		t.Fatalf("by title: %+v", ref)
	}
}

func TestReconciliationFixesAMissedLinearWebhook(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	w.connectLinear(t)
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Todo", "unstarted", "Anna", 2, "2026-12-10T09:00:00Z")
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Working on ENG-1234")
	waitForRef(t, w, root.Id, "ENG-1234")
	w.issueUpdate(t, "d-1", "In progress", "started", "2026-12-10T10:00:00Z")
	// Linear finished it, but that delivery never reached the hub.
	w.linear.setIssue("ENG", 1234, "iss-1234", "Fix the login", "Done", "completed", "Anna", 2, "2026-12-10T11:00:00Z")

	if n := reconcileNow(t, w.base); n != 0 || ptrValue(overviewRefs(t, w.bob, root.Id)["ENG-1234"].Status) != "In progress" {
		t.Fatalf("reconciled %d with a recent delivery", n)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE connection_deliveries SET received_at = now() - interval '2 hours' WHERE NOT fetched`); err != nil {
		t.Fatal(err)
	}
	if n := reconcileNow(t, w.base); n != 1 {
		t.Fatalf("reconciled %d, want the status change", n)
	}
	ref := overviewRefs(t, w.bob, root.Id)["ENG-1234"]
	if ptrValue(ref.Status) != "Done" || ref.State != "closed" || ptrValue(ref.Source) != "fetch" {
		t.Fatalf("after reconciling: %+v", ref)
	}
	if lines := linearLines(t, w.bob, root.Id); len(lines) != 2 || !strings.Contains(lines[1].Body, "→ Done") {
		t.Fatalf("lines: %+v", lines)
	}
	// Closed: not checked again, and nothing changed since.
	if n := reconcileNow(t, w.base); n != 0 {
		t.Fatalf("a second pass: %d", n)
	}
}
