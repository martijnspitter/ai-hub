package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// prDelivery is a pull_request delivery of acme/web-app#<number>.
func prDelivery(action string, number int, title, state string, merged, draft bool, head, updated string) []byte {
	b, _ := json.Marshal(map[string]any{
		"action": action, "number": number,
		"pull_request": map[string]any{
			"number": number, "title": title, "state": state, "merged": merged, "draft": draft, "updated_at": updated,
			"html_url": fmt.Sprintf("https://github.com/acme/web-app/pull/%d", number), "user": map[string]any{"login": "anna"},
			"requested_reviewers": []any{map[string]any{"login": "bob"}},
			"head":                map[string]any{"ref": head}, "base": map[string]any{"ref": "main"},
		},
		"repository": map[string]any{"full_name": "acme/web-app"}, "sender": map[string]any{"login": "bob"},
	})
	return b
}

// eventLines are the hub's event lines of a thread (external_event@1 cards), oldest first.
func eventLines(t *testing.T, c *client.ClientWithResponses, thread string) []client.Message {
	t.Helper()
	var out []client.Message
	for _, m := range readThread(t, c, thread, client.GetThreadParams{}).Messages {
		for _, card := range ptrSlice(m.Cards) {
			if card.Type == "external_event" {
				out = append(out, m)
			}
		}
	}
	return out
}

func overviewRefs(t *testing.T, c *client.ClientWithResponses, thread string) map[string]client.ThreadReference {
	t.Helper()
	r := threadOverview(t, c, thread)
	if r.JSON200 == nil {
		t.Fatalf("get_thread_overview: %d %s", r.StatusCode(), r.Body)
	}
	out := map[string]client.ThreadReference{}
	for _, ref := range r.JSON200.References {
		out[ref.Label] = ref
	}
	return out
}

func TestSignedWebhooksMoveAReferencedPullRequestFromOpenToMerged(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Fixing the login in acme/web-app#812, and #7 is not it")
	deliver := func(id string, body []byte) {
		t.Helper()
		if status, out := w.deliver(t, "pull_request", id, body, testWebhookSecret, ""); status != http.StatusAccepted {
			t.Fatalf("delivery %s: %d %s", id, status, out)
		}
	}

	// Before any news: connected, no live events, state unknown. Nothing in the thread but the message.
	o := threadOverview(t, w.bob, root.Id).JSON200
	if ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]; ref.State != "unknown" || ref.Source != nil || o.LiveEvents == nil || *o.LiveEvents {
		t.Fatalf("before a delivery: %+v live_events %v", ref, o.LiveEvents)
	}

	deliver("d-open", prDelivery("opened", 812, "Fix the login", "open", false, false, "eng-1234-login", "2026-12-10T10:00:00Z"))
	ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]
	if ref.State != "open" || ref.Source == nil || *ref.Source != "webhook" || ptrValue(ref.Title) != "Fix the login" || ptrValue(ref.Author) != "anna" ||
		fmt.Sprint(ptrSlice(ref.Reviewers)) != "[bob]" || ref.Kind != "pull_request" || ptrValue((*string)(ref.LinkedBy)) != "message" {
		t.Fatalf("opened: %+v", ref)
	}
	if o := threadOverview(t, w.bob, root.Id).JSON200; o.LiveEvents == nil || !*o.LiveEvents {
		t.Fatalf("live_events after a delivery: %v", o.LiveEvents)
	}

	// An edit and a push change nothing the thread is told as a line.
	deliver("d-sync", prDelivery("synchronize", 812, "Fix the login", "open", false, false, "eng-1234-login", "2026-12-10T10:05:00Z"))
	deliver("d-merge", prDelivery("closed", 812, "Fix the login", "closed", true, false, "eng-1234-login", "2026-12-10T10:30:00Z"))
	if ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]; ref.State != "merged" {
		t.Fatalf("merged: %+v", ref)
	}
	// An old delivery that arrives late doesn't undo it.
	deliver("d-late", prDelivery("edited", 812, "Fix the login", "open", false, false, "eng-1234-login", "2026-12-10T10:10:00Z"))
	if ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]; ref.State != "merged" {
		t.Fatalf("a late delivery changed the state: %+v", ref)
	}
	// A replay is refused and adds nothing.
	if status, _ := w.deliver(t, "pull_request", "d-merge", prDelivery("closed", 812, "Fix the login", "closed", true, false, "x", "2026-12-10T10:30:00Z"), testWebhookSecret, ""); status != http.StatusConflict {
		t.Fatalf("replay: %d", status)
	}

	// The event lines: one per state change, from the hub, with the source marked, never a message by a person.
	lines := eventLines(t, w.bob, root.Id)
	if len(lines) != 2 {
		t.Fatalf("event lines: %d, want opened and merged once each", len(lines))
	}
	for i, want := range []string{"GitHub · pull request acme/web-app#812 opened: Fix the login", "GitHub · pull request acme/web-app#812 merged: Fix the login"} {
		if lines[i].Body != want || lines[i].Author.Handle != "hub" || lines[i].Author.Type != "system" {
			t.Errorf("line %d: %q by %+v, want %q by the hub", i, lines[i].Body, lines[i].Author, want)
		}
	}
	if w.count(t, `SELECT count(*) FROM inbox_items`) != 0 {
		t.Error("an event line woke or notified somebody")
	}
	// A bare #7 in a thread without a repo is no reference (#267), so no state is shown for it.
	if _, ok := overviewRefs(t, w.bob, root.Id)["acme/web-app#7"]; ok {
		t.Error("a bare #7 in a thread without a repo is a reference")
	}
}

func TestAnUnreferencedPullRequestShowsNowhere(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Nothing about pull requests here")
	if status, out := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 900, "Secret roadmap", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("%d %s", status, out)
	}
	if len(overviewRefs(t, w.bob, root.Id)) != 0 || len(eventLines(t, w.bob, root.Id)) != 0 {
		t.Fatal("an unreferenced pull request showed in a thread")
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'thread.linked_item_changed'`) != 0 {
		t.Fatal("a change was announced to a thread that doesn't reference it")
	}
}

func TestOnlyWhoCanReadTheThreadSeesItsItems(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	carol, _ := signIn(t, w.base, "carol@acme.test", "Carol", false)
	item := dmItem(t, w.bob, "anna/agent", w.annasAgent, "Please look at acme/web-app#812")
	if status, out := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 812, "Fix the login", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("%d %s", status, out)
	}
	for name, c := range map[string]*client.ClientWithResponses{"bob": w.bob, "anna": w.anna} {
		if ref := overviewRefs(t, c, item.ThreadId)["acme/web-app#812"]; ref.State != "open" {
			t.Errorf("%s: %+v", name, ref)
		}
		if len(eventLines(t, c, item.ThreadId)) != 1 {
			t.Errorf("%s: no event line in their direct conversation", name)
		}
	}
	if r := threadOverview(t, carol, item.ThreadId); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a stranger's overview: %d %s", r.StatusCode(), r.Body)
	}
	// The announcement carries the thread's own scope: the direct conversation's, not the org's.
	if n := w.count(t, `SELECT count(*) FROM events WHERE type = 'thread.linked_item_changed' AND scope = 'org'`); n != 0 {
		t.Fatalf("%d announcements of a direct conversation's items went to the org", n)
	}
	if n := w.count(t, `SELECT count(*) FROM events WHERE type = 'thread.linked_item_changed' AND scope LIKE 'space:%'`); n != 1 {
		t.Fatalf("announcements in the conversation's scope: %d", n)
	}
}

func TestSeveralThreadsThatMatchAllShowTheItem(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	first := post(t, w.anna, "dev", "Reviewing https://github.com/acme/web-app/pull/812")
	second := post(t, w.bob, "dev", "I also touch acme/web-app#812")
	other := post(t, w.bob, "dev", "Something else entirely")
	if status, _ := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 812, "Fix the login", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatal(status)
	}
	for _, thread := range []string{first.Id, second.Id} {
		if ref := overviewRefs(t, w.anna, thread)["acme/web-app#812"]; ref.State != "open" || len(eventLines(t, w.anna, thread)) != 1 {
			t.Errorf("thread %s: %+v", thread, ref)
		}
	}
	if len(overviewRefs(t, w.anna, other.Id)) != 0 || len(eventLines(t, w.anna, other.Id)) != 0 {
		t.Error("an unrelated thread got the item")
	}
}

func TestAPullRequestOnTheAgentBranchOfAThreadLinksToIt(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Work on the login, no link anywhere")
	branch := "agent/" + root.Id[len(root.Id)-8:]
	if status, _ := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 55, "Login work", "open", false, true, branch, "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatal(status)
	}
	ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#55"]
	if ref.State != "draft" || ref.LinkedBy == nil || *ref.LinkedBy != "branch" || ref.Kind != "pull_request" {
		t.Fatalf("branch-linked: %+v", ref)
	}
	if lines := eventLines(t, w.bob, root.Id); len(lines) != 1 || !strings.Contains(lines[0].Body, "#55 opened") {
		t.Fatalf("event lines: %+v", lines)
	}
}

func TestATitleWithASecretIsWithheldInTheOverviewAndTheEventLine(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "see acme/web-app#812")
	fakeKey := "AKIA" + "Q3MZ7TBLKX4NR2WH"
	if status, _ := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 812, "rotate "+fakeKey, "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatal(status)
	}
	ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]
	if ptrValue(ref.Title) != "" || fmt.Sprint(ptrSlice(ref.Withheld)) != "[title]" {
		t.Fatalf("overview: %+v", ref)
	}
	lines := eventLines(t, w.bob, root.Id)
	if len(lines) != 1 || !strings.HasSuffix(lines[0].Body, "withheld: secret detected") || strings.Contains(lines[0].Body, "rotate") {
		t.Fatalf("event line: %+v", lines)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%'||$1||'%'`, fakeKey)+w.count(t, `SELECT count(*) FROM github_items WHERE title LIKE '%rotate%'`) != 0 {
		t.Fatal("the secret was stored")
	}
}

func TestAReferenceThatFirstAppearsIsFetchedAtOnce(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	w.github.setItem("/repos/acme/web-app/pulls/812", `{"number":812,"title":"Fix the login","state":"open","merged":false,"draft":false,"updated_at":"2026-12-10T10:00:00Z",
		"html_url":"https://github.com/acme/web-app/pull/812","user":{"login":"anna"},"requested_reviewers":[{"login":"bob"}],"head":{"ref":"feature"},"base":{"ref":"main"}}`)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Look at acme/web-app#812")
	deadline := time.Now().Add(10 * time.Second)
	for {
		ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]
		if ref.State == "open" {
			if ref.Source == nil || *ref.Source != "fetch" || ptrValue(ref.Author) != "anna" {
				t.Fatalf("fetched: %+v", ref)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the reference was not fetched: %+v (reads %d)", ref, w.github.reads.Load())
		}
		time.Sleep(50 * time.Millisecond)
	}
	// First knowledge by a fetch is no change: no event line.
	if len(eventLines(t, w.bob, root.Id)) != 0 {
		t.Fatal("a fetch of an item the hub didn't know posted an event line")
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.event_received' AND scope = 'internal' AND payload->>'fetched' = 'true'`) != 1 {
		t.Fatal("the fetch is the same event as a delivery, once")
	}
}

func ptrValue[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func TestWithoutAConnectionReferencesStayAsTheyAre(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Look at acme/web-app#812")
	o := threadOverview(t, w.bob, root.Id).JSON200
	ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]
	if o.LiveEvents != nil || ref.State != "unknown" || ref.Source != nil || ref.Author != nil || w.github.reads.Load() != 0 {
		t.Fatalf("overview without a connection: live_events %v, %+v", o.LiveEvents, ref)
	}
}

func reconcileNow(t *testing.T, base string) int {
	t.Helper()
	s, ok := servers.Load(base)
	if !ok {
		t.Fatalf("no server at %s", base)
	}
	n, err := s.(*server.Server).ReconcileLinkedItems(context.Background())
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	return n
}

// A test server runs no background reconciliation, so that reconcileNow is the only reconciler: a tick between a test's
// setup and its own pass would take what the pass expects to find (#745).
func TestReconciliationRunsOnlyByHandInTestServers(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	s, ok := servers.Load(base)
	if !ok {
		t.Fatalf("no server at %s", base)
	}
	if s.(*server.Server).ReconcilesInBackground() {
		t.Fatal("the test server reconciles linked items in the background")
	}
}

func TestReconciliationFixesAMissedWebhook(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	// The delivery first, so the hub knows the pull request when the root mentions it: an unknown item is fetched in the
	// background, which would race the merge set below (#773). So the thread has no "opened" line, only the merge's.
	if status, _ := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 812, "Fix the login", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatal(status)
	}
	root := post(t, w.anna, "dev", "Reviewing acme/web-app#812")
	// GitHub merged it, but that delivery never reached the hub.
	w.github.setItem("/repos/acme/web-app/pulls/812", `{"number":812,"title":"Fix the login","state":"closed","merged":true,"draft":false,"updated_at":"2026-12-10T11:00:00Z",
		"html_url":"https://github.com/acme/web-app/pull/812","user":{"login":"anna"},"requested_reviewers":[],"head":{"ref":"feature"},"base":{"ref":"main"}}`)

	// While deliveries arrive, the hub trusts them and fetches nothing.
	if n := reconcileNow(t, w.base); n != 0 || overviewRefs(t, w.bob, root.Id)["acme/web-app#812"].State != "open" {
		t.Fatalf("reconciled %d with a recent delivery", n)
	}
	// The last one was a while ago: the slow fetch finds the merge.
	if _, err := w.pool.Exec(ctx, `UPDATE connection_deliveries SET received_at = now() - interval '2 hours'`); err != nil {
		t.Fatal(err)
	}
	if n := reconcileNow(t, w.base); n != 1 {
		t.Fatalf("reconciled %d, want the merge", n)
	}
	ref := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]
	if ref.State != "merged" || ref.Source == nil || *ref.Source != "fetch" {
		t.Fatalf("after reconciling: %+v", ref)
	}
	if o := threadOverview(t, w.bob, root.Id).JSON200; o.LiveEvents == nil || !*o.LiveEvents {
		t.Fatalf("a delivery two hours ago still counts as live events: %v", o.LiveEvents)
	}
	lines := eventLines(t, w.bob, root.Id)
	if len(lines) != 1 || !strings.Contains(lines[0].Body, "#812 merged") {
		t.Fatalf("event lines: %+v", lines)
	}
	// Nothing changed since: the next pass fetches nothing (a merged item isn't checked again) and records nothing.
	if n := reconcileNow(t, w.base); n != 0 || len(eventLines(t, w.bob, root.Id)) != 1 {
		t.Fatalf("a second pass: %d", n)
	}
}

// #714: live webhooks skip only the re-fetch of known items; one the hub never fetched is fetched on every pass.
func TestRecentDeliveriesSkipKnownItemsButNotUnknownOnes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	createChannel(t, w.anna, "dev")
	// Named before the connection exists: nothing fetched them.
	root := post(t, w.anna, "dev", "Reviewing acme/web-app#812 and acme/web-app#813")
	w.connect(t)
	if status, _ := w.deliver(t, "pull_request", "d-1", prDelivery("opened", 812, "Fix the login", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatal(status)
	}
	// GitHub says #812 merged (a re-fetch would show it) and knows #813.
	w.github.setItem("/repos/acme/web-app/pulls/812", `{"number":812,"title":"Fix the login","state":"closed","merged":true,"draft":false,"updated_at":"2026-12-10T11:00:00Z",
		"html_url":"https://github.com/acme/web-app/pull/812","user":{"login":"anna"},"requested_reviewers":[],"head":{"ref":"feature"},"base":{"ref":"main"}}`)
	w.github.setItem("/repos/acme/web-app/pulls/813", `{"number":813,"title":"Fix the logout","state":"open","merged":false,"draft":false,"updated_at":"2026-12-10T10:30:00Z",
		"html_url":"https://github.com/acme/web-app/pull/813","user":{"login":"anna"},"requested_reviewers":[],"head":{"ref":"other"},"base":{"ref":"main"}}`)

	if n := reconcileNow(t, w.base); n != 1 {
		t.Fatalf("reconciled %d with a recent delivery, want the unknown item only", n)
	}
	refs := overviewRefs(t, w.bob, root.Id)
	if refs["acme/web-app#812"].State != "open" || refs["acme/web-app#813"].State != "open" {
		t.Fatalf("after a pass with a recent delivery: %+v", refs)
	}
	// Without a recent delivery both are fetched, as before: the known one is found merged.
	if _, err := w.pool.Exec(ctx, `UPDATE connection_deliveries SET received_at = now() - interval '2 hours'`); err != nil {
		t.Fatal(err)
	}
	if n := reconcileNow(t, w.base); n != 1 || overviewRefs(t, w.bob, root.Id)["acme/web-app#812"].State != "merged" {
		t.Fatalf("reconciled %d without a recent delivery", n)
	}
}

// #714: the cap counts what is fetched, not what is listed: an unknown item sorting last is not pushed out by known ones.
func TestAnUnknownItemPastTheCapIsStillFetched(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true, server.WithMaxReconciled(2))
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Reviewing acme/web-app#812, acme/web-app#813 and acme/web-app#900")
	w.connect(t)
	for i, n := range []int{812, 813} {
		if status, _ := w.deliver(t, "pull_request", fmt.Sprintf("d-%d", i), prDelivery("opened", n, "Fix", "open", false, false, "feature", "2026-12-10T10:00:00Z"), testWebhookSecret, ""); status != http.StatusAccepted {
			t.Fatal(status)
		}
	}
	w.github.setItem("/repos/acme/web-app/pulls/900", `{"number":900,"title":"Late","state":"open","merged":false,"draft":false,"updated_at":"2026-12-10T10:30:00Z",
		"html_url":"https://github.com/acme/web-app/pull/900","user":{"login":"anna"},"requested_reviewers":[],"head":{"ref":"late"},"base":{"ref":"main"}}`)
	for _, s := range []struct{ name, sql string }{{"with a recent delivery", ""}, {"without one", `UPDATE connection_deliveries SET received_at = now() - interval '2 hours'`}} {
		if s.sql != "" {
			if _, err := w.pool.Exec(ctx, s.sql); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := w.pool.Exec(ctx, `DELETE FROM github_items WHERE number = 900`); err != nil {
			t.Fatal(err)
		}
		reconcileNow(t, w.base)
		if got := overviewRefs(t, w.bob, root.Id)["acme/web-app#900"].State; got != "open" {
			t.Fatalf("%s: #900 is %q, want fetched", s.name, got)
		}
	}
}

func TestWithoutDeliveriesTheOverviewSaysNoLiveEvents(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	root := post(t, w.anna, "dev", "Reviewing acme/web-app#812")
	w.github.setItem("/repos/acme/web-app/pulls/812", `{"number":812,"title":"Fix the login","state":"open","merged":false,"draft":false,"updated_at":"2026-12-10T11:00:00Z",
		"html_url":"https://github.com/acme/web-app/pull/812","user":{"login":"anna"},"requested_reviewers":[],"head":{"ref":"feature"},"base":{"ref":"main"}}`)
	if n := reconcileNow(t, w.base); n < 0 {
		t.Fatal(n)
	}
	deadline := time.Now().Add(10 * time.Second)
	for overviewRefs(t, w.bob, root.Id)["acme/web-app#812"].State != "open" {
		if time.Now().After(deadline) {
			t.Fatal("the state was never fetched")
		}
		time.Sleep(50 * time.Millisecond)
	}
	o := threadOverview(t, w.bob, root.Id).JSON200
	if o.LiveEvents == nil || *o.LiveEvents {
		t.Fatalf("no delivery ever arrived, but live_events is %v", o.LiveEvents)
	}
	if got := overviewRefs(t, w.bob, root.Id)["acme/web-app#812"]; got.Source == nil || *got.Source != "fetch" {
		t.Fatalf("source: %+v", got)
	}
}

func TestAHubThatHadMessagesBeforeLinkedItemsReplaysThemOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	createChannel(t, w.anna, "dev")
	post(t, w.anna, "dev", "Look at acme/web-app#812 and https://github.com/acme/web-app/commit/4e1c9d2")
	if w.count(t, `SELECT count(*) FROM thread_references`) != 1 || w.count(t, `SELECT count(*) FROM thread_commit_references`) != 1 {
		t.Fatal("the message was not indexed")
	}
	// What an upgrade finds: the log has the message, the new tables don't.
	if _, err := w.pool.Exec(ctx, `DELETE FROM thread_references`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `DELETE FROM thread_commit_references`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE linked_items_backfill SET done = false`); err != nil {
		t.Fatal(err)
	}
	databaseURL := w.pool.Config().ConnString()
	startServerOptions(t, true, databaseURL, func(*config.Config) {})
	if w.count(t, `SELECT count(*) FROM thread_references`) != 1 || w.count(t, `SELECT count(*) FROM thread_commit_references`) != 1 ||
		w.count(t, `SELECT count(*) FROM linked_items_backfill WHERE done`) != 1 {
		t.Fatal("the first start did not replay the log into the new read models")
	}
}
