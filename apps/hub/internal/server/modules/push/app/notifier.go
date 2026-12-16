package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"sync"
	"syscall"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	inboxevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/events"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// Push is the only message that ever leaves the hub for a push service (a third party, ADR-0012): a pointer to the
// thread and the kind of item, never a message's content. The service worker opens the thread and says what happened
// in the person's own language.
type Push struct {
	Version  int    `json:"v"`
	Type     string `json:"type"`
	ThreadID string `json:"thread_id"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
}

const (
	payloadVersion = 1
	payloadType    = "inbox_item"
	payloadTitle   = "AI Hub"
)

// Options tune a Notifier.
type Options struct {
	// PublicURL is the hub's public URL: the VAPID subscriber (who the push service may contact about this hub).
	PublicURL string
	// EgressProxy says the hub reaches push services through an egress proxy (config), which then decides the addresses.
	EgressProxy bool
	// HTTPClient sends to push services. The default refuses non-public addresses and redirects (see GuardedClient);
	// tests pass a client for their fake push endpoint.
	HTTPClient *http.Client
	// Retries are the waits between attempts after a failure that may pass (a network error, 429 or 5xx). The default
	// is two retries, after 2s and 10s; a push that still fails is dropped (the item stays in the inbox).
	Retries []time.Duration
	// MaxAge is how old an item may be and still be pushed (default 10 minutes), so that a hub that was down, or push
	// that is switched on later, doesn't announce yesterday's items.
	MaxAge time.Duration
	Logger *slog.Logger
	Now    func() time.Time
}

// Notifier is the reactor that pushes: when an inbox item is created for a person, it sends their browsers a pointer.
type Notifier struct {
	svc        *Service
	q          *store.Queries
	publicKey  string
	privateKey string
	opts       Options
}

var _ eventstore.Reactor = (*Notifier)(nil)

// NewNotifier creates the reactor. privateKey is the VAPID private key: it is only handed to the push library and is
// never logged, returned or put in an error.
func NewNotifier(svc *Service, pool store.DBTX, privateKey string, opts Options) *Notifier {
	if opts.HTTPClient == nil {
		opts.HTTPClient = GuardedClient(opts.EgressProxy)
	}
	if opts.Retries == nil {
		opts.Retries = []time.Duration{2 * time.Second, 10 * time.Second}
	}
	if opts.MaxAge <= 0 {
		opts.MaxAge = 10 * time.Minute
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Notifier{svc: svc, q: store.New(pool), publicKey: svc.publicKey, privateKey: privateKey, opts: opts}
}

// Name implements eventstore.Reactor.
func (*Notifier) Name() string { return "push" }

// Handle implements eventstore.Reactor. It returns an error only when the database fails (the runner then retries the
// event): a push service that fails never blocks the queue.
func (n *Notifier) Handle(ctx context.Context, e eventstore.Recorded) error {
	if e.Type != inboxevents.TypeItemCreated || n.opts.Now().Sub(e.OccurredAt) > n.opts.MaxAge {
		return nil
	}
	// inbox.item_created says an actor needs attention: the inbox policy already applied mute, follow and the rest when it
	// decided to create the item, so push reuses that decision and makes no second one.
	var item inboxevents.ItemCreated
	if err := e.Decode(&item); err != nil {
		return err
	}
	if item.Kind == inboxevents.KindScheduledMessageFailed {
		return nil // its thread may not exist (a scheduled new thread): a notification would open nothing
	}
	subs, err := n.q.SubscriptionsOfUser(ctx, item.RecipientID) // only people have any
	if err != nil || len(subs) == 0 {
		return err
	}
	body, err := json.Marshal(Push{Version: payloadVersion, Type: payloadType, ThreadID: item.ThreadID, Kind: item.Kind, Title: payloadTitle})
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	gone := make(chan string, len(subs))
	for _, sub := range subs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if n.send(ctx, sub, body) == outcomeGone {
				gone <- sub.ID
			}
		}()
	}
	wg.Wait()
	close(gone)
	for id := range gone {
		if err := n.svc.forget(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

type outcome int

const (
	outcomeSent outcome = iota
	outcomeFailed
	outcomeGone // the push service says the subscription no longer exists: remove it
)

func (n *Notifier) send(ctx context.Context, sub store.PushSubscription, body []byte) outcome {
	log := n.opts.Logger.With("subscription_id", sub.ID) // never the endpoint: it is a capability
	for attempt := 0; ; attempt++ {
		status, err := n.post(ctx, sub, body)
		switch {
		case err == nil && status >= 200 && status < 300:
			return outcomeSent
		case err == nil && (status == http.StatusNotFound || status == http.StatusGone):
			log.InfoContext(ctx, "push subscription is gone, removing it", "status", status)
			return outcomeGone
		case err == nil && status != http.StatusTooManyRequests && status < 500:
			// Not transient (a rejected payload or VAPID key, say): retrying can't help.
			log.WarnContext(ctx, "push service refused the notification", "status", status)
			return outcomeFailed
		}
		if attempt >= len(n.opts.Retries) {
			log.WarnContext(ctx, "push failed, giving up", "status", status, "error", scrub(err))
			return outcomeFailed
		}
		select {
		case <-ctx.Done():
			return outcomeFailed
		case <-time.After(n.opts.Retries[attempt]):
		}
	}
}

func (n *Notifier) post(ctx context.Context, sub store.PushSubscription, body []byte) (int, error) {
	// The library builds its record in the message's own spare capacity: every send gets a private, clipped copy,
	// since the sends of one item run concurrently.
	resp, err := webpush.SendNotificationWithContext(ctx, slices.Clip(slices.Clone(body)), &webpush.Subscription{
		Endpoint: sub.Endpoint, Keys: webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		HTTPClient: n.opts.HTTPClient, Subscriber: subscriber(n.opts.PublicURL), TTL: 3600, Urgency: webpush.UrgencyNormal,
		VAPIDPublicKey: n.publicKey, VAPIDPrivateKey: n.privateKey,
	})
	if err != nil {
		return 0, err
	}
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}

// subscriber is the VAPID subscriber: the hub's https URL, else a placeholder a dev hub's push can't reach anyone with.
func subscriber(publicURL string) string {
	if u, err := url.Parse(publicURL); err == nil && u.Scheme == "https" && u.Host != "" {
		return publicURL
	}
	return "push@hub.invalid"
}

// scrub is err without the endpoint a *url.Error carries.
func scrub(err error) string {
	if err == nil {
		return ""
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Op + ": " + ue.Err.Error()
	}
	return err.Error()
}

// GuardedClient is the default client for push services: it dials public addresses only (a person registers the
// endpoint, so an endpoint on the hub's own network must not make the hub call into it), follows no redirects and
// times out. Behind an egress proxy (viaProxy) the proxy decides, as the dial goes to it.
func GuardedClient(viaProxy bool) *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	if !viaProxy {
		t.DialContext = (&net.Dialer{Timeout: 10 * time.Second, Control: refuseNonPublic}).DialContext
	}
	return &http.Client{
		Transport: t, Timeout: 20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// sharedAddressSpace is 100.64.0.0/10 (RFC 6598, carrier-grade NAT): not "private" to netip, but internal on many
// clusters and VPNs, so it is refused too.
var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")

// refuseNonPublic runs after DNS resolution, on the address about to be dialled.
func refuseNonPublic(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() ||
		sharedAddressSpace.Contains(ip) {
		return fmt.Errorf("refusing to push to a non-public address")
	}
	return nil
}
