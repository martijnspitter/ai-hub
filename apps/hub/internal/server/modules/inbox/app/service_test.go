package app_test

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identitydomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	identitystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// clock is a clock the test moves.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }

func (c *clock) advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }

// noAsks says no message is an ask's question.
type noAsks struct{}

func (noAsks) AskedFor(context.Context, pgx.Tx, string) ([]string, error) { return nil, nil }

type hub struct {
	inbox     *app.Service
	messaging *messagingapp.Service
	identity  *identityapp.Service
	clock     *clock
}

// setup wires identity, messaging and the inbox like the server does, with a clock the test moves.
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
	events := eventstore.New(pool, eventstore.Options{
		Projectors: append(append(identitystore.Projectors(), messagingstore.Projectors()...), store.Projectors()...),
		Policies:   []eventstore.Policy{app.NewPolicy(messagingapp.TxThreads{}, identityapp.TxActors{}, noAsks{})},
		Upcasters:  store.Upcasters(),
		Clock:      c,
	})
	identity := identityapp.New(events, pool, c)
	return hub{
		inbox: app.New(events, pool, identity, nil, c), messaging: messagingapp.New(events, pool, identity, identity, nil),
		identity: identity, clock: c,
	}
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

func (h hub) next(t *testing.T, a auth.Actor) (app.ItemView, bool) {
	t.Helper()
	v, ok, err := h.inbox.Next(context.Background(), a, app.Filter{}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	return v, ok
}

// An item whose taker never acks it (the client crashed, the response got lost) comes back once its lease expires
// (#61); an acked one never does.
func TestNextHandsOutAnUnackedItemAgainOnceItsLeaseExpires(t *testing.T) {
	ctx := context.Background()
	h := setup(t)
	anna, bob := h.person(t, "anna@acme.test", "Anna"), h.person(t, "bob@acme.test", "Bob")
	if _, err := h.messaging.CreateChannel(ctx, anna, "c1", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.messaging.Post(ctx, anna, "p1", "dev", "@bob can you review the migration?", nil, "", ""); err != nil {
		t.Fatal(err)
	}

	first, ok := h.next(t, bob)
	if !ok || first.Item.State != domain.StateDelivered || first.Item.LeaseExpiresAt == nil ||
		!first.Item.LeaseExpiresAt.Equal(h.clock.Now().Add(domain.DeliveryLease)) {
		t.Fatalf("next_inbox_item delivers the item under a lease: %+v", first.Item)
	}
	h.clock.advance(domain.DeliveryLease - time.Second)
	if v, ok := h.next(t, bob); ok {
		t.Fatalf("while the lease lasts nobody else gets the item: %+v", v.Item)
	}

	h.clock.advance(time.Second)
	again, ok := h.next(t, bob)
	if !ok || again.Item.ID != first.Item.ID || again.Item.State != domain.StateDelivered ||
		!again.Item.LeaseExpiresAt.Equal(h.clock.Now().Add(domain.DeliveryLease)) {
		t.Fatalf("an unacked item is handed out again under a new lease: %+v", again.Item)
	}

	acked, err := h.inbox.Ack(ctx, bob, "a1", again.Item.ID)
	if err != nil || acked.Item.State != domain.StateAcked || acked.Item.LeaseExpiresAt != nil {
		t.Fatalf("ack: %v %+v", err, acked.Item)
	}
	h.clock.advance(time.Hour)
	if v, ok := h.next(t, bob); ok {
		t.Fatalf("an acked item is never handed out again: %+v", v.Item)
	}
}
