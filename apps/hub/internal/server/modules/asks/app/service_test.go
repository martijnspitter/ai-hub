package app_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	asksstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identitydomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	identitystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	inboxstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// clock is a clock the test moves.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }

func (c *clock) advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }

type hub struct {
	asks      *app.Service
	messaging *messagingapp.Service
	inbox     *inboxapp.Service
	identity  *identityapp.Service
	pool      *pgxpool.Pool
	events    *eventstore.Store
	clock     *clock
}

// setup wires the modules an ask touches (identity, messaging, inbox, asks) like the server does, with a clock the
// test moves.
func setup(t *testing.T) hub {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	c := &clock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	var projectors []eventstore.Projector
	for _, p := range [][]eventstore.Projector{identitystore.Projectors(), messagingstore.Projectors(), inboxstore.Projectors(), asksstore.Projectors()} {
		projectors = append(projectors, p...)
	}
	events := eventstore.New(pool, eventstore.Options{
		Projectors: projectors, Policies: []eventstore.Policy{inboxapp.NewPolicy(messagingapp.TxThreads{}, identityapp.TxActors{}, app.TxAsks{}), app.NewPolicy(app.TxDeps{Threads: messagingapp.TxThreads{}, Items: inboxapp.TxItems{}, Actors: identityapp.TxActors{}})}, Clock: c,
		Upcasters: inboxstore.Upcasters(),
	})
	identity := identityapp.New(events, pool, c)
	messaging := messagingapp.New(events, pool, identity, identity, app.TxAsks{}, messagingapp.WithLimits(app.TxAsks{}), messagingapp.WithAskReplies(app.TxAsks{}))
	asks := app.New(events, pool, app.Deps{
		Directory: identity, Visibility: visibility(messaging.CanSeeScope), Threads: messagingapp.TxThreads{},
		Items: inboxapp.TxItems{}, Mentions: messaging.Mentions, Actors: identityapp.TxActors{}, Clock: c,
	})
	return hub{asks: asks, messaging: messaging, inbox: inboxapp.New(events, pool, identity, nil, c), identity: identity, pool: pool, events: events, clock: c}
}

type visibility func(context.Context, auth.Actor, string) (bool, error)

func (v visibility) Visible(ctx context.Context, a auth.Actor, scope string) (bool, error) {
	return v(ctx, a, scope)
}

func (h hub) person(t *testing.T, email, name string) auth.Actor {
	t.Helper()
	u, err := h.identity.SignIn(context.Background(), identitydomain.ProviderIdentity{
		Provider: "dev", Subject: email, Email: email, EmailVerified: true, DisplayName: name,
	})
	if err != nil {
		t.Fatal(err)
	}
	return auth.Actor{Kind: auth.KindUser, ID: u.ID, UserID: u.ID, Credential: auth.CredentialPerson}
}

// runner registers a runner for the person's agent: the hub asks them about wake-ups only then (#167).
func (h hub) runner(t *testing.T, owner auth.Actor, idemKey string) string {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := h.identity.RegisterRunner(context.Background(), owner, idemKey, "test runner", base64.RawURLEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	return r.Runner.ID
}

func code(err error) string {
	var ke *kernel.Error
	if errors.As(err, &ke) {
		return ke.Code
	}
	return ""
}

func TestAsksExpireAtTheirDeadline(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")

	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindText, Question: "Lunch?", For: []string{"anna"}, ExpiresIn: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if ask.Ask.ExpiresAt == nil || !ask.Ask.ExpiresAt.Equal(h.clock.Now().Add(time.Hour)) {
		t.Fatalf("deadline: %v", ask.Ask.ExpiresAt)
	}
	openItems := func() int {
		items, _, err := h.inbox.List(ctx, anna, nil, "", 50)
		if err != nil {
			t.Fatal(err)
		}
		return len(items)
	}
	if openItems() != 1 {
		t.Fatal("Anna has no ask item")
	}

	// Not before its deadline.
	h.clock.advance(59 * time.Minute)
	if n, err := h.asks.ExpireDue(ctx); err != nil || n != 0 {
		t.Fatalf("ExpireDue before the deadline: %d %v", n, err)
	}

	// At its deadline, nobody can answer any more, and the hub records the expiry once.
	h.clock.advance(time.Minute)
	if _, err := h.asks.Answer(ctx, anna, "k2", ask.Ask.ID, "after lunch"); code(err) != "ask_closed" {
		t.Fatalf("answering at the deadline: %v", err)
	}
	if n, err := h.asks.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatalf("ExpireDue: %d %v", n, err)
	}
	if n, err := h.asks.ExpireDue(ctx); err != nil || n != 0 {
		t.Fatalf("ExpireDue again: %d %v", n, err)
	}
	got, err := h.asks.Ask(ctx, bob, ask.Ask.ID)
	if err != nil || got.Ask.State != domain.StateExpired || got.Ask.Answer != nil {
		t.Fatalf("the expired ask: %+v %v", got.Ask, err)
	}
	if openItems() != 0 {
		t.Fatal("Anna's ask item stays open after the ask expired")
	}
	var actor string
	if err := h.pool.QueryRow(ctx, `SELECT actor_id FROM events WHERE type = 'ask.expired'`).Scan(&actor); err != nil || actor != eventstore.SystemActor {
		t.Fatalf("ask.expired is the hub's: %q %v", actor, err)
	}
}

// An expired ask's approval card says so (#90): the hub updates it in place, as the hub (no edited time).
func TestAnExpiredAsksCardSaysSo(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	h.person(t, "anna@acme.test", "Anna")
	bob := h.person(t, "bob@acme.test", "Bob")

	ask, err := h.asks.Create(ctx, bob, "k1", app.CreateAsk{Kind: domain.KindApprove, Question: "Ship it?", For: []string{"anna"}, ExpiresIn: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	h.clock.advance(time.Hour)
	if n, err := h.asks.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatalf("ExpireDue: %d %v", n, err)
	}
	var state, actor string
	var version int
	var edited *time.Time
	if err := h.pool.QueryRow(ctx, `SELECT m.cards->0->'data'->>'state', m.version, m.edited_at, e.actor_id FROM messages m
		JOIN events e ON e.type = 'message.card_updated' AND e.payload->>'message_id' = m.id WHERE m.id = $1`, ask.Ask.MessageID).
		Scan(&state, &version, &edited, &actor); err != nil {
		t.Fatal(err)
	}
	if state != "expired" || version != 2 || edited != nil || actor != eventstore.SystemActor {
		t.Fatalf("the card after expiry: %s v%d edited %v by %s", state, version, edited, actor)
	}
}

// TestAnExpiredWakeAskDeclinesTheWakeUp covers #155: the hub asks the owner as the item arrives, and a wake ask
// nobody answers within a day declines the wake-up.
func TestAnExpiredWakeAskDeclinesTheWakeUp(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	bob := h.person(t, "bob@acme.test", "Bob")
	h.runner(t, h.person(t, "anna@acme.test", "Anna"), "run1")

	direct, _, err := h.messaging.StartDirect(ctx, bob, "k1", []string{"anna/agent"})
	if err != nil {
		t.Fatal(err)
	}
	posted, err := h.messaging.PostDirect(ctx, bob, "k2", direct.Space.ID, "Can you look at the flaky test?", nil, "", "", []string{"anna/agent"})
	if err != nil {
		t.Fatal(err)
	}
	var itemID string
	if err := h.pool.QueryRow(ctx, `SELECT id FROM inbox_items WHERE message_id = $1`, posted.Message.ID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	wakes, err := h.asks.WakesOfItems(ctx, []string{itemID})
	if err != nil || wakes[itemID].State != domain.WakePending || wakes[itemID].AskID == nil {
		t.Fatalf("the item's wake decision: %+v %v", wakes, err)
	}
	var expiresAt time.Time
	if err := h.pool.QueryRow(ctx, `SELECT expires_at FROM asks WHERE id = $1`, *wakes[itemID].AskID).Scan(&expiresAt); err != nil ||
		!expiresAt.Equal(h.clock.Now().Add(app.WakeAskExpiry)) {
		t.Fatalf("the wake ask's deadline: %v %v", expiresAt, err)
	}

	h.clock.advance(app.WakeAskExpiry)
	// Past its deadline nobody approves the wake-up any more, before the hub records the expiry and after.
	owner := h.person(t, "anna@acme.test", "Anna")
	if _, err := h.asks.Answer(ctx, owner, "late1", *wakes[itemID].AskID, "approve"); code(err) != "ask_closed" {
		t.Fatalf("approving an expired wake ask: %v", err)
	}
	if n, err := h.asks.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatalf("ExpireDue: %d %v", n, err)
	}
	if _, err := h.asks.Answer(ctx, owner, "late2", *wakes[itemID].AskID, "approve"); code(err) != "ask_closed" {
		t.Fatalf("approving an expired wake ask after the expiry: %v", err)
	}
	if wakes, err := h.asks.WakesOfItems(ctx, []string{itemID}); err != nil || wakes[itemID].State != domain.WakeDeclined {
		t.Fatalf("after the wake ask expired: %+v %v", wakes, err)
	}
}

// TestAThreadGrantLastsADay covers #156: the grant that approve_thread makes lets the sender's follow-ups wake the
// agent for 24 hours; then they ask the owner again, and the grant is no longer listed.
func TestAThreadGrantLastsADay(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	bob := h.person(t, "bob@acme.test", "Bob")
	anna := h.person(t, "anna@acme.test", "Anna")
	h.runner(t, anna, "run1")
	direct, _, err := h.messaging.StartDirect(ctx, bob, "k1", []string{"anna/agent"})
	if err != nil {
		t.Fatal(err)
	}
	wakeOf := func(key, body, ref string) app.ItemWake {
		t.Helper()
		var posted messagingapp.MessageView
		if ref == "" {
			posted, err = h.messaging.PostDirect(ctx, bob, key, direct.Space.ID, body, nil, "", "", []string{"anna/agent"})
		} else {
			posted, err = h.messaging.Reply(ctx, bob, key, ref, body, nil, "", "")
		}
		if err != nil {
			t.Fatal(err)
		}
		var itemID string
		if err := h.pool.QueryRow(ctx, `SELECT id FROM inbox_items WHERE message_id = $1`, posted.Message.ID).Scan(&itemID); err != nil {
			t.Fatal(err)
		}
		wakes, err := h.asks.WakesOfItems(ctx, []string{itemID})
		if err != nil {
			t.Fatal(err)
		}
		return wakes[itemID]
	}
	first := wakeOf("k2", "Can you look at the flaky test?", "")
	if first.State != domain.WakePending {
		t.Fatalf("the first message: %+v", first)
	}
	var thread string
	if err := h.pool.QueryRow(ctx, `SELECT wake_thread_id FROM asks WHERE id = $1`, *first.AskID).Scan(&thread); err != nil {
		t.Fatal(err)
	}
	if _, err := h.asks.Answer(ctx, anna, "k3", *first.AskID, "approve-thread"); err != nil {
		t.Fatal(err)
	}

	h.clock.advance(domain.GrantDuration - time.Minute)
	if got := wakeOf("k4", "@anna/agent The logs are in CI.", thread); got.State != domain.WakeApproved || got.AskID != nil {
		t.Fatalf("a follow-up within the day: %+v", got)
	}
	if grants, _, err := h.asks.Grants(ctx, anna, "", 50); err != nil || len(grants) != 1 {
		t.Fatalf("Anna's grants within the day: %+v %v", grants, err)
	}
	h.clock.advance(time.Minute)
	if got := wakeOf("k5", "@anna/agent One more thing.", thread); got.State != domain.WakePending {
		t.Fatalf("a follow-up after the day: %+v", got)
	}
	if grants, _, err := h.asks.Grants(ctx, anna, "", 50); err != nil || len(grants) != 0 {
		t.Fatalf("an expired grant is listed: %+v %v", grants, err)
	}
}
