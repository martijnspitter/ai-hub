package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/pushtest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

type pushWorld struct {
	base                  string
	anna, bob, carol      *client.ClientWithResponses
	annasAgent            *client.ClientWithResponses
	push                  *pushtest.Service
	publicKey, privateKey string
	annaToken, bobToken   string
}

func vapidKeys(t *testing.T) (private, public string) {
	t.Helper()
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	return private, public
}

// newPushWorld starts a hub with VAPID keys whose push client reaches a fake push service.
func newPushWorld(t *testing.T) *pushWorld {
	t.Helper()
	w := &pushWorld{push: pushtest.New(t)}
	w.privateKey, w.publicKey = vapidKeys(t)
	w.base, _ = startServerOptions(t, true, testpg.Database(t), func(c *config.Config) {
		c.Push.VAPIDPublicKey, c.Push.VAPIDPrivateKey = w.publicKey, w.privateKey
	}, server.WithPushClient(w.push.Client(), []time.Duration{10 * time.Millisecond, 10 * time.Millisecond}))
	w.annaToken, _ = devUser(t, w.base, "anna@acme.test", "Anna")
	w.bobToken, _ = devUser(t, w.base, "bob@acme.test", "Bob")
	carolToken, _ := devUser(t, w.base, "carol@acme.test", "Carol")
	w.anna, w.bob, w.carol = api(t, w.base, client.Credentials{Token: w.annaToken}), api(t, w.base, client.Credentials{Token: w.bobToken}), api(t, w.base, client.Credentials{Token: carolToken})
	w.annasAgent = api(t, w.base, client.Credentials{Token: agentToken(t, w.base, w.annaToken)})
	createChannel(t, w.anna, "dev")
	return w
}

func subscribe(t *testing.T, c *client.ClientWithResponses, b *pushtest.Browser) *client.AddPushSubscriptionResponse {
	t.Helper()
	body := client.AddPushSubscriptionRequest{Endpoint: b.Endpoint}
	body.Keys.P256dh, body.Keys.Auth = b.P256dh, b.Auth
	r, err := c.AddPushSubscriptionWithResponse(context.Background(), &client.AddPushSubscriptionParams{IdempotencyKey: key()}, body)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func pushProblem(p *client.Problem) string {
	if p == nil {
		return ""
	}
	return p.Code
}

func TestPushIsOffWithoutKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, _ := startServerOn(t, true, testpg.Database(t))
	token, _ := devUser(t, base, "anna@acme.test", "Anna")
	anna := api(t, base, client.Credentials{Token: token})
	r, err := anna.GetPushConfigWithResponse(ctx)
	if err != nil || r.JSON200 == nil || r.JSON200.Enabled || r.JSON200.PublicKey != "" {
		t.Fatalf("get_push_config: %v %s", err, r.Body)
	}
	b := pushtest.New(t).Subscribe(t, "/anna")
	if r := subscribe(t, anna, b); r.StatusCode() != http.StatusConflict || pushProblem(r.ApplicationproblemJSONDefault) != "push_not_configured" || r.ApplicationproblemJSONDefault.Hint == nil {
		t.Fatalf("subscribing without keys: %d %s", r.StatusCode(), r.Body)
	}
}

func TestPushConfigNeverRevealsThePrivateKey(t *testing.T) {
	t.Parallel()
	w := newPushWorld(t)
	r, err := w.bob.GetPushConfigWithResponse(context.Background())
	if err != nil || r.JSON200 == nil || !r.JSON200.Enabled || r.JSON200.PublicKey != w.publicKey {
		t.Fatalf("get_push_config: %v %s", err, r.Body)
	}
	if strings.Contains(string(r.Body), w.privateKey) {
		t.Fatalf("the private key is in the response: %s", r.Body)
	}
}

func TestPushSubscriptionsArePersonOnlyAndPrivate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newPushWorld(t)
	annas := w.push.Subscribe(t, "/anna")

	// An agent token, even its owner's, gets 403 person_only on both operations (ADR-0027).
	if r := subscribe(t, w.annasAgent, annas); r.StatusCode() != http.StatusForbidden || pushProblem(r.ApplicationproblemJSONDefault) != "person_only" {
		t.Fatalf("add with an agent token: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.annasAgent.RemovePushSubscriptionWithResponse(ctx, "psh_anything"); r.StatusCode() != http.StatusForbidden || pushProblem(r.ApplicationproblemJSONDefault) != "person_only" {
		t.Fatalf("remove with an agent token: %d %s", r.StatusCode(), r.Body)
	}

	added := subscribe(t, w.anna, annas)
	if added.JSON201 == nil || !strings.HasPrefix(added.JSON201.Id, "psh_") {
		t.Fatalf("add: %d %s", added.StatusCode(), added.Body)
	}
	if strings.Contains(string(added.Body), annas.Endpoint) || strings.Contains(string(added.Body), annas.Auth) {
		t.Fatalf("the endpoint or a key is echoed: %s", added.Body)
	}
	// The same browser again is the same subscription.
	if again := subscribe(t, w.anna, annas); again.JSON201 == nil || again.JSON201.Id != added.JSON201.Id {
		t.Fatalf("add again: %d %s", again.StatusCode(), again.Body)
	}

	// Bob can't remove Anna's subscription, and can't tell it from one that doesn't exist.
	for _, id := range []string{added.JSON201.Id, "psh_nope"} {
		if r, _ := w.bob.RemovePushSubscriptionWithResponse(ctx, id); r.StatusCode() != http.StatusNotFound || pushProblem(r.ApplicationproblemJSONDefault) != "push_subscription_not_found" {
			t.Fatalf("bob removes %s: %d %s", id, r.StatusCode(), r.Body)
		}
	}
	if r, _ := w.anna.RemovePushSubscriptionWithResponse(ctx, added.JSON201.Id); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("anna removes her own: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.anna.RemovePushSubscriptionWithResponse(ctx, added.JSON201.Id); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("removing twice: %d %s", r.StatusCode(), r.Body)
	}

	for name, body := range map[string]client.AddPushSubscriptionRequest{
		"http endpoint": {Endpoint: "http://push.example.test/x"},
	} {
		body.Keys.P256dh, body.Keys.Auth = annas.P256dh, annas.Auth
		r, _ := w.anna.AddPushSubscriptionWithResponse(ctx, &client.AddPushSubscriptionParams{IdempotencyKey: key()}, body)
		if r.StatusCode() != http.StatusUnprocessableEntity || pushProblem(r.ApplicationproblemJSONDefault) != "invalid_push_subscription" {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
}

// pointer is what a push carries after decryption.
type pointer struct {
	V        int    `json:"v"`
	Type     string `json:"type"`
	ThreadID string `json:"thread_id"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
}

func decrypt(t *testing.T, b *pushtest.Browser, r pushtest.Request) (pointer, string) {
	t.Helper()
	plain, err := b.Decrypt(r.Body)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	var p pointer
	if err := json.Unmarshal(plain, &p); err != nil {
		t.Fatalf("payload %q: %v", plain, err)
	}
	return p, string(plain)
}

func TestAMentionPushesAPointerAndNothingElse(t *testing.T) {
	t.Parallel()
	w := newPushWorld(t)
	bobs := w.push.Subscribe(t, "/bob")
	carols := w.push.Subscribe(t, "/carol")
	if r := subscribe(t, w.bob, bobs); r.JSON201 == nil {
		t.Fatalf("bob subscribes: %s", r.Body)
	}
	if r := subscribe(t, w.carol, carols); r.JSON201 == nil {
		t.Fatalf("carol subscribes: %s", r.Body)
	}

	const secretBody = "@bob the staging password rotation is at noon"
	m := post(t, w.anna, "dev", secretBody)
	got := w.push.WaitFor(t, "/bob", 1)[0]
	p, plain := decrypt(t, bobs, got)
	if p.V != 1 || p.Type != "inbox_item" || p.ThreadID != m.ThreadId || p.Kind != "mention" || p.Title == "" {
		t.Fatalf("payload: %s (thread %s)", plain, m.ThreadId)
	}
	if strings.Contains(plain, "password") || strings.Contains(plain, "noon") || strings.Contains(string(got.Body), "password") {
		t.Fatalf("message content leaked into the push: %s", plain)
	}
	// Signed for this hub's VAPID key, and Content-Encoding says what a browser expects.
	if pushtest.VAPIDKey(got.Authorization) != w.publicKey || got.Encoding != "aes128gcm" {
		t.Fatalf("headers: %+v", got)
	}
	// Carol was not mentioned: nothing arrives at her browser (the message is in a channel she doesn't follow).
	if n := len(w.push.To("/carol")); n != 0 {
		t.Fatalf("carol got %d pushes", n)
	}
}

func TestMutedThreadsDoNotPushButMentionsAndFollowsDo(t *testing.T) {
	t.Parallel()
	w := newPushWorld(t)
	bobs := w.push.Subscribe(t, "/bob")
	if r := subscribe(t, w.bob, bobs); r.JSON201 == nil {
		t.Fatalf("bob subscribes: %s", r.Body)
	}
	// Bob has posted in the thread, so replies reach him.
	root := post(t, w.bob, "dev", "Kicking off the migration plan.")
	reply(t, w.anna, root.ThreadId, "reply while normal")
	first := w.push.WaitFor(t, "/bob", 1)
	if p, _ := decrypt(t, bobs, first[0]); p.Kind != "reply" || p.ThreadID != root.ThreadId {
		t.Fatalf("a reply pushes: %+v", p)
	}

	// Muted: a reply creates no inbox item, so nothing is pushed. A mention afterwards does push, and since reactors
	// work in order, its arrival proves the muted reply did not.
	if r := setThreadNotify(t, w.bob, root.ThreadId, client.SetNotifyRequestModeMuted); r.JSON200 == nil {
		t.Fatalf("mute: %s", r.Body)
	}
	reply(t, w.anna, root.ThreadId, "reply while muted")
	reply(t, w.anna, root.ThreadId, "@bob still need you")
	all := w.push.WaitFor(t, "/bob", 2)
	if len(all) != 2 {
		t.Fatalf("expected exactly the reply and the mention, got %d", len(all))
	}
	if p, _ := decrypt(t, bobs, all[1]); p.Kind != "mention" {
		t.Fatalf("after the mute only the mention pushes: %+v", p)
	}

	// Following a thread pushes every message in it.
	other := post(t, w.carol, "dev", "A thread Bob never posted in")
	if r := setThreadNotify(t, w.bob, other.ThreadId, client.SetNotifyRequestModeFollowing); r.JSON200 == nil {
		t.Fatalf("follow: %s", r.Body)
	}
	reply(t, w.anna, other.ThreadId, "news in the followed thread")
	all = w.push.WaitFor(t, "/bob", 3)
	if p, _ := decrypt(t, bobs, all[2]); p.Kind != "follow" || p.ThreadID != other.ThreadId {
		t.Fatalf("a followed thread pushes: %+v", p)
	}
}

func TestAGonePushServiceRemovesTheSubscriptionAndATransientFailureIsRetried(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newPushWorld(t)
	gone := w.push.Subscribe(t, "/gone")
	flaky := w.push.Subscribe(t, "/flaky")
	w.push.Respond("/gone", http.StatusGone)
	w.push.Respond("/flaky", http.StatusInternalServerError, http.StatusBadGateway, http.StatusCreated)
	goneSub := subscribe(t, w.bob, gone)
	if goneSub.JSON201 == nil || subscribe(t, w.bob, flaky).JSON201 == nil {
		t.Fatalf("bob subscribes: %s", goneSub.Body)
	}

	post(t, w.anna, "dev", "@bob first")
	w.push.WaitFor(t, "/gone", 1)
	if n := len(w.push.WaitFor(t, "/flaky", 3)); n != 3 {
		t.Fatalf("flaky: two failures then a success: %d requests", n)
	}
	// 410: the hub forgets the subscription (an event) before it handles the next item, so the next push skips it.
	post(t, w.anna, "dev", "@bob second")
	w.push.WaitFor(t, "/flaky", 4)
	if n := len(w.push.To("/gone")); n != 1 {
		t.Fatalf("a removed subscription must not be pushed to again: %d requests", n)
	}
	if r, _ := w.bob.RemovePushSubscriptionWithResponse(ctx, goneSub.JSON201.Id); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("the gone subscription is removed: %d %s", r.StatusCode(), r.Body)
	}
}
