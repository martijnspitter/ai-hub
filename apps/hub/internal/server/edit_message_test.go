package server_test

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func editMessage(c *client.ClientWithResponses, id, ifMatch string, req client.EditMessageRequest) *client.EditMessageResponse {
	r, _ := c.EditMessageWithResponse(context.Background(), id, &client.EditMessageParams{IfMatch: ifMatch, IdempotencyKey: key()}, req)
	return r
}

// TestAStatusCardIsUpdatedInPlace covers #87: an agent posts a status card and moves it from working to done with
// edit_message; the edit is one message that changes (message.edited on the stream, a new version), notifies
// nobody and doesn't move the thread; stale or foreign edits fail; deleting the message redacts its edits too.
func TestAStatusCardIsUpdatedInPlace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	bobToken := devToken(t, base, "bob@acme.test", "Bob")
	bob := api(t, base, client.Credentials{Token: bobToken})
	bobsAgent := api(t, base, client.Credentials{Token: agentToken(t, base, bobToken)})
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)

	createChannel(t, anna, "dev")
	working := []client.CardInput{cardInput(t, "status", 1, `{"title":"#87 edit messages","state":"working","steps":[{"title":"Spec","state":"done"},{"title":"Web","state":"working"}]}`)}
	posted, _ := bobsAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Working on #87", Cards: &working})
	if posted.JSON201 == nil || posted.JSON201.Version != 1 || posted.JSON201.EditedAt != nil {
		t.Fatalf("post_message: %s", posted.Body)
	}
	msg := posted.JSON201
	later := post(t, anna, "dev", "Another thread, active later")
	live := follow(t, carol, bootstrapSeq(t, carol))
	carolsItems := len(inbox(t, carol))

	got, _ := carol.GetMessageWithResponse(ctx, msg.Id)
	if got.JSON200 == nil || got.JSON200.Version != 1 || got.JSON200.Cards == nil || !strings.HasPrefix((*got.JSON200.Cards)[0].Text, "working · #87") {
		t.Fatalf("get_message: %s", got.Body)
	}

	// The agent moves the card to done, mentioning Carol: one message that changes.
	done := []client.CardInput{cardInput(t, "status", 1, `{"title":"#87 edit messages","state":"done","link":{"label":"PR #92","url":"https://github.com/acme/web-app/pull/92"}}`)}
	body := "Done with #87, @carol"
	edited := editMessage(bobsAgent, msg.Id, `"1"`, client.EditMessageRequest{Body: &body, Cards: &done})
	if e := edited.JSON200; e == nil || e.Id != msg.Id || e.Version != 2 || e.EditedAt == nil || e.Body != body || e.Cards == nil ||
		(*e.Cards)[0].Text != "done · #87 edit messages\n  PR #92 (https://github.com/acme/web-app/pull/92)" ||
		e.Mentions == nil || (*e.Mentions)[0].Handle != "carol" || !e.CreatedAt.Equal(msg.CreatedAt) {
		t.Fatalf("edit_message: %d %s", edited.StatusCode(), edited.Body)
	}
	for {
		e := next(t, live)
		if e.Type == "message.edited" {
			if e.Payload["message_id"] != msg.Id || e.Payload["version"] != float64(2) || e.Payload["body"] != body || e.Actor.Handle != "bob/agent" {
				t.Fatalf("message.edited: %+v", e)
			}
			break
		}
	}
	// The thread shows it in place, the thread didn't move, and nobody was notified.
	thread, _ := carol.GetThreadWithResponse(ctx, msg.Id, &client.GetThreadParams{})
	if thread.JSON200 == nil || thread.JSON200.Thread.Root.Version != 2 || thread.JSON200.Thread.Root.Body != body ||
		!thread.JSON200.Thread.LastActivityAt.Equal(msg.CreatedAt) {
		t.Fatalf("get_thread after the edit: %s", thread.Body)
	}
	threads, _ := carol.ListThreadsWithResponse(ctx, "dev", &client.ListThreadsParams{})
	if threads.JSON200 == nil || len(threads.JSON200.Data) != 2 || threads.JSON200.Data[0].Id != later.Id {
		t.Fatalf("an edit moved the thread: %s", threads.Body)
	}
	if n := len(inbox(t, carol)); n != carolsItems {
		t.Fatalf("an edit notified Carol: %d items, had %d", n, carolsItems)
	}

	// A stale version, someone else (not even the agent's owner), and invalid content fail; nothing changes.
	again := "Done again"
	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	bad := []client.CardInput{cardInput(t, "status", 1, `{"title":"#87","state":"paused"}`)}
	for _, tc := range []struct {
		name    string
		c       *client.ClientWithResponses
		ifMatch string
		req     client.EditMessageRequest
		status  int
		code    string
	}{
		{"stale version", bobsAgent, `"1"`, client.EditMessageRequest{Body: &again}, http.StatusPreconditionFailed, "message_version_mismatch"},
		{"not a version", bobsAgent, `"two"`, client.EditMessageRequest{Body: &again}, http.StatusUnprocessableEntity, "invalid_if_match"},
		{"the agent's owner", bob, `"2"`, client.EditMessageRequest{Body: &again}, http.StatusForbidden, "message_edit_forbidden"},
		{"someone else", carol, `"2"`, client.EditMessageRequest{Body: &again}, http.StatusForbidden, "message_edit_forbidden"},
		{"invalid card", bobsAgent, `"2"`, client.EditMessageRequest{Cards: &bad}, http.StatusUnprocessableEntity, "invalid_card"},
		{"a secret", bobsAgent, `"2"`, client.EditMessageRequest{Body: ptr("use " + secret)}, http.StatusUnprocessableEntity, "secret_detected"},
		{"nothing to edit", bobsAgent, `"2"`, client.EditMessageRequest{}, http.StatusUnprocessableEntity, "nothing_to_edit"},
	} {
		r := editMessage(tc.c, msg.Id, tc.ifMatch, tc.req)
		if r.StatusCode() != tc.status || problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != tc.code {
			t.Errorf("%s: %d %s", tc.name, r.StatusCode(), r.Body)
		}
	}
	if r, _ := bobsAgent.EditMessageWithResponse(ctx, msg.Id, &client.EditMessageParams{IdempotencyKey: key()}, client.EditMessageRequest{Body: &again}); r.StatusCode() != http.StatusBadRequest {
		t.Fatalf("without If-Match: %d %s", r.StatusCode(), r.Body)
	}
	if got, _ := carol.GetMessageWithResponse(ctx, msg.Id); got.JSON200 == nil || got.JSON200.Version != 2 || got.JSON200.Body != body {
		t.Fatalf("a failed edit changed the message: %s", got.Body)
	}

	// Deleting with a stale If-Match fails; with the current one it deletes, and the edit's content goes too.
	if r, _ := bobsAgent.DeleteMessageWithResponse(ctx, msg.Id, &client.DeleteMessageParams{IfMatch: ptr(`"1"`), IdempotencyKey: key()}); r.StatusCode() != http.StatusPreconditionFailed {
		t.Fatalf("a stale delete: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bobsAgent.DeleteMessageWithResponse(ctx, msg.Id, &client.DeleteMessageParams{IfMatch: ptr(`"2"`), IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.DeletedAt == nil {
		t.Fatalf("delete_message: %d %s", r.StatusCode(), r.Body)
	}
	if r := editMessage(bobsAgent, msg.Id, `"2"`, client.EditMessageRequest{Body: &again}); r.StatusCode() != http.StatusConflict ||
		problem(r.StatusCode(), r.ApplicationproblemJSONDefault) != "message_deleted" {
		t.Fatalf("editing a deleted message: %d %s", r.StatusCode(), r.Body)
	}
	noContent := func(when string) {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%#87%'`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d events still hold the deleted message's content (%v)", when, n, err)
		}
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'message.edited' AND redacted_by IS NOT NULL`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: the edit isn't marked redacted: %d %v", when, n, err)
		}
		for table, data := range readModels(t, pool) {
			if strings.Contains(data, "#87") {
				t.Fatalf("%s: %s still holds the deleted message's content", when, table)
			}
		}
	}
	noContent("after the deletion")
	before := readModels(t, pool)
	if r := rebuild(t, anna, "all"); r.JSON200 == nil {
		t.Fatalf("rebuild: %s", r.Body)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("a rebuild changed the read models:\nbefore %v\nafter  %v", before, after)
	}
	noContent("after a rebuild")
}

func TestGetMessageHidesDirectConversationsYouCantSee(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	item := dmItem(t, anna, "bob", bob, "Just between us")
	if r, _ := bob.GetMessageWithResponse(ctx, item.MessageId); r.JSON200 == nil || r.JSON200.Body != "Just between us" {
		t.Fatalf("a participant: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := carol.GetMessageWithResponse(ctx, item.MessageId); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("someone else: %d %s", r.StatusCode(), r.Body)
	}
}
