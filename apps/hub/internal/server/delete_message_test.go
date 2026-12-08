package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// mistake is what Bob's agent posts by mistake, with a card: both must vanish everywhere but the tombstone.
const mistake = "wrong channel, sorry @carol: zebra-mango-42 is the lunch order"

// TestADeletedMessageLeavesOnlyItsTombstone covers #99's acceptance: a deleted message's content is gone from the
// API, the stream replay and the database (read models, event log, idempotency records); only the tombstone and
// the audit fact remain, also after a rebuild.
func TestADeletedMessageLeavesOnlyItsTombstone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)

	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	bobToken := devToken(t, base, "bob@acme.test", "Bob")
	bob := api(t, base, client.Credentials{Token: bobToken})
	bobsAgentToken := agentToken(t, base, bobToken)
	bobsAgent := api(t, base, client.Credentials{Token: bobsAgentToken})
	carolToken := devToken(t, base, "carol@acme.test", "Carol")
	carol := api(t, base, client.Credentials{Token: carolToken})

	createChannel(t, anna, "dev")
	card := client.CardInput{Type: "facts", Version: 1}
	if err := card.Data.UnmarshalJSON([]byte(`{"title":"Order","rows":[{"label":"Code","value":"zebra-mango-42"}]}`)); err != nil {
		t.Fatal(err)
	}
	cards := []client.CardInput{card}
	posted, _ := bobsAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: "post-the-mistake"},
		client.PostMessageRequest{Body: mistake, Cards: &cards})
	if posted.JSON201 == nil || posted.JSON201.Cards == nil {
		t.Fatalf("post_message with a card: %s", posted.Body)
	}
	msg := posted.JSON201
	reply(t, carol, msg.Id, "what?")
	if items := inbox(t, carol); len(items) != 1 || items[0].MessageId != msg.Id {
		t.Fatalf("carol's inbox before the deletion: %v", summary(items))
	}
	live := follow(t, carol, bootstrapSeq(t, carol))

	// Carol may not delete Bob's agent's message, and an agent can't delete its owner's.
	if r, _ := carol.DeleteMessageWithResponse(ctx, msg.Id, &client.DeleteMessageParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusForbidden ||
		r.ApplicationproblemJSONDefault.Code != "message_delete_forbidden" {
		t.Fatalf("carol deleting: %d %s", r.StatusCode(), r.Body)
	}
	bobsOwn := post(t, bob, "dev", "mine")
	if r, _ := bobsAgent.DeleteMessageWithResponse(ctx, bobsOwn.Id, &client.DeleteMessageParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("an agent deleting its owner's message: %d %s", r.StatusCode(), r.Body)
	}

	// Bob's agent deletes its own message.
	deleted, _ := bobsAgent.DeleteMessageWithResponse(ctx, msg.Id, &client.DeleteMessageParams{IdempotencyKey: key()})
	if d := deleted.JSON200; d == nil || d.Body != "" || d.Mentions != nil || d.Cards != nil || d.DeletedAt == nil || d.DeletedBy == nil ||
		d.DeletedBy.Id != msg.Author.Id || d.Author.Id != msg.Author.Id {
		t.Fatalf("delete_message: %d %s", deleted.StatusCode(), deleted.Body)
	}
	// The stream shows it live.
	for {
		e := next(t, live)
		if e.Type == "message.deleted" {
			if e.Payload["message_id"] != msg.Id || e.Actor.Id != msg.Author.Id {
				t.Fatalf("message.deleted: %+v", e)
			}
			break
		}
	}
	// The thread keeps the tombstone in its place; the reply stays.
	thread, _ := anna.GetThreadWithResponse(ctx, msg.Id, &client.GetThreadParams{})
	if thread.JSON200 == nil || thread.JSON200.Thread.Root.DeletedAt == nil || thread.JSON200.Thread.Root.Body != "" ||
		len(thread.JSON200.Messages) != 2 || thread.JSON200.Messages[0].DeletedAt == nil || thread.JSON200.Messages[1].Body != "what?" {
		t.Fatalf("get_thread after the deletion: %s", thread.Body)
	}
	// Carol's item for it is dismissed.
	if items := inbox(t, carol); len(items) != 0 {
		t.Fatalf("carol's open items after the deletion: %v", summary(items))
	}
	if items := inbox(t, carol, client.InboxItemStateDismissed); len(items) != 1 || items[0].Message.DeletedAt == nil {
		t.Fatalf("carol's dismissed items: %v", summary(items))
	}
	// Deleting it again changes nothing; retrying the original post replays the tombstone instead of posting again.
	var events int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&events)
	if again, _ := bob.DeleteMessageWithResponse(ctx, msg.Id, &client.DeleteMessageParams{IdempotencyKey: key()}); again.JSON200 == nil ||
		!again.JSON200.DeletedAt.Equal(*deleted.JSON200.DeletedAt) {
		t.Fatalf("deleting again: %s", again.Body)
	}
	retry, _ := bobsAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: "post-the-mistake"},
		client.PostMessageRequest{Body: mistake, Cards: &cards})
	if retry.JSON201 == nil || retry.JSON201.Id != msg.Id || retry.JSON201.DeletedAt == nil {
		t.Fatalf("retrying the deleted post: %d %s", retry.StatusCode(), retry.Body)
	}
	if n := 0; pool.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&n) != nil || n != events {
		t.Fatalf("deleting again or retrying wrote %d events", n-events)
	}

	// The stream's replay never shows the content, but the tombstone and the audit fact.
	resp, frames := openStream(t, ctx, base, carolToken, "?after=0", "")
	defer func() { _ = resp.Body.Close() }()
	var types []string
	for len(types) == 0 || types[len(types)-1] != "message.deleted" {
		f := next(t, frames)
		raw, _ := json.Marshal(f.data)
		if strings.Contains(string(raw), "zebra") {
			t.Fatalf("the replay shows the deleted content: %s", raw)
		}
		types = append(types, f.event)
	}

	// Nor does the database, anywhere: read models, the event log, idempotency records.
	noContent := func(when string) {
		t.Helper()
		for table, data := range readModels(t, pool) {
			if strings.Contains(data, "zebra") {
				t.Fatalf("%s: %s still holds the deleted content", when, table)
			}
		}
		var redactedBy string
		if err := pool.QueryRow(ctx, `SELECT coalesce(redacted_by, '') FROM events WHERE type = 'message.posted' AND payload->>'message_id' = $1`,
			msg.Id).Scan(&redactedBy); err != nil || !strings.HasPrefix(redactedBy, "evt_") {
			t.Fatalf("%s: the posted event isn't marked redacted: %q %v", when, redactedBy, err)
		}
		var hash string
		if err := pool.QueryRow(ctx, `SELECT request_hash FROM idempotency_keys WHERE key = 'post-the-mistake'`).Scan(&hash); err != nil || hash != "redacted" {
			t.Fatalf("%s: the post's Idempotency-Key still holds a fingerprint of the content: %q %v", when, hash, err)
		}
		var audit int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE type = 'message.deleted' AND id = $1 AND actor_id = $2`,
			redactedBy, msg.Author.Id).Scan(&audit); err != nil || audit != 1 {
			t.Fatalf("%s: the audit fact: %d %v", when, audit, err)
		}
	}
	noContent("after the deletion")

	// A rebuild replays the redacted log into the same read models: the tombstone, not the content.
	before := readModels(t, pool)
	if r := rebuild(t, anna, "all"); r.JSON200 == nil {
		t.Fatalf("rebuild: %s", r.Body)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("a rebuild changed the read models:\nbefore %v\nafter  %v", before, after)
	}
	noContent("after a rebuild")
}

func TestWhoMayDeleteMessages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // admin
	bobToken := devToken(t, base, "bob@acme.test", "Bob")
	bob := api(t, base, client.Credentials{Token: bobToken})
	bobsAgent := api(t, base, client.Credentials{Token: agentToken(t, base, bobToken)})
	carol, _ := signIn(t, base, "carol@acme.test", "Carol", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	del := func(c *client.ClientWithResponses, id string) int {
		t.Helper()
		r, err := c.DeleteMessageWithResponse(ctx, id, &client.DeleteMessageParams{IdempotencyKey: key()})
		if err != nil {
			t.Fatal(err)
		}
		return r.StatusCode()
	}
	createChannel(t, anna, "dev")

	// The owner deletes their agent's message.
	if got := del(bob, post(t, bobsAgent, "dev", "agent's").Id); got != http.StatusOK {
		t.Fatalf("the owner deleting their agent's message: %d", got)
	}
	// An admin deletes anyone's message; the admin's agent doesn't administer.
	carols := post(t, carol, "dev", "carol's").Id
	if got := del(annasAgent, carols); got != http.StatusForbidden {
		t.Fatalf("the admin's agent deleting someone's message: %d", got)
	}
	if got := del(anna, carols); got != http.StatusOK {
		t.Fatalf("an admin deleting someone's message: %d", got)
	}
	// A message in a direct conversation Carol can't see doesn't exist for her.
	dm, _ := bob.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"anna"}})
	private, _ := bob.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "between us"})
	if got := del(carol, private.JSON201.Id); got != http.StatusNotFound {
		t.Fatalf("deleting a message in someone else's direct conversation: %d", got)
	}
	if got := del(bob, private.JSON201.Id); got != http.StatusOK {
		t.Fatalf("the author deleting their direct message: %d", got)
	}
	if got := del(bob, "msg_01h455vb4pex5vsknk084sn02q"); got != http.StatusNotFound {
		t.Fatalf("deleting an unknown message: %d", got)
	}
}
