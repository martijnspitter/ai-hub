package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// MaxWebhookBody is the largest delivery the hub reads (GitHub caps its payloads at 25 MB; the events the hub records are far
// smaller). The body is read before it is verified, so the limit is what an unauthenticated caller can make the hub hold.
const MaxWebhookBody = 2 << 20

// Errors of the webhook receiver. A hub with no connection answers as for an unknown route (ADR-0037 decision 15).
var (
	ErrNoWebhookRoute = kernel.NotFound("not_found", "No operation for POST /v1/webhooks/github.", "See GET /v1/openapi.json for the available operations.")
	ErrBadSignature   = kernel.Unauthenticated("invalid_signature", "the signature of this delivery does not match",
		"The GitHub App's webhook secret must be the one the hub holds: set it again (hub admin connections revoke, then create) and in the App's settings.")
	ErrMissingDelivery = kernel.Invalid("missing_delivery_id", "the delivery has no X-GitHub-Delivery header",
		"GitHub sends X-GitHub-Delivery, X-GitHub-Event and X-Hub-Signature-256 with every delivery.")
	ErrBodyTooLarge = kernel.Invalid("webhook_too_large", "the delivery is larger than the hub reads", "GitHub's deliveries for pull requests and issues are far smaller than 2 MiB.")
)

// GitHubDelivery is one webhook call as GitHub sent it.
type GitHubDelivery struct {
	ID        string // X-GitHub-Delivery
	Event     string // X-GitHub-Event
	Signature string // X-Hub-Signature-256: "sha256=" and the hex HMAC of the raw body
	Body      []byte // the raw body, exactly as received
}

// ReceiveGitHub verifies a delivery and records it once (ADR-0037 decision 11): the signature is checked over the raw body in
// constant time with the connection's webhook secret, a repeated delivery id is refused (ErrDeliveryReplayed), event types the hub
// doesn't record are acknowledged and ignored, and every external text passes the secret guard before it is stored.
// It returns nil when the caller may answer 2xx. Without a connection it answers ErrNoWebhookRoute and does nothing else.
func (s *Service) ReceiveGitHub(ctx context.Context, d GitHubDelivery) error {
	conn, err := s.q.ActiveConnectionOfKind(ctx, domain.KindGitHub)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoWebhookRoute
	}
	if err != nil {
		return err
	}
	secret, err := s.secret(ctx, conn.ID, secretWebhookSecret)
	if err != nil {
		return err
	}
	if !validSignature(secret, d.Body, d.Signature) {
		s.noteRejection(ctx, conn.ID, ErrBadSignature)
		return ErrBadSignature
	}
	s.noteDelivery(ctx, conn.ID)
	if !domain.Recorded(d.Event) {
		return nil
	}
	if d.ID == "" || len(d.ID) > 200 {
		return ErrMissingDelivery
	}
	received, err := domain.ParseGitHub(d.Event, d.Body, holdsSecret)
	if err != nil {
		return err
	}
	received.DeliveryID = d.ID
	return s.record(ctx, conn.ID, "receive_github_webhook", received)
}

// record appends a received event for the connection once: under the append lock, a delivery id seen before is refused
// (ErrDeliveryReplayed). Its scope is internal (newEvents).
func (s *Service) record(ctx context.Context, connectionID, operation string, received domain.EventReceived) error {
	return s.recordWith(ctx, connectionID, operation, received, nil)
}

// extraEvents are further events the same command records with the delivery, and the redactions that go with them.
type extraEvents func(ctx context.Context, tx pgx.Tx) ([]eventstore.NewEvent, []eventstore.Redaction, error)

// Notices takes the hub's own entries out of threads, through another module's command transaction (messaging's).
type Notices interface {
	// DeleteNotice deletes one of the hub's own entries and returns the events and the redactions that blank what it said.
	DeleteNotice(ctx context.Context, tx pgx.Tx, messageID string) ([]eventstore.NewEvent, []eventstore.Redaction, error)
}

func (s *Service) recordWith(ctx context.Context, connectionID, operation string, received domain.EventReceived, extra extraEvents) error {
	_, err := eventstore.Execute(ctx, s.events, eventstore.Command{ActorID: eventstore.SystemActor, Operation: operation},
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[struct{}], error) {
			if err := eventstore.LockAppends(ctx, tx); err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			q := store.New(tx)
			c, err := q.ConnectionByID(ctx, connectionID)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[struct{}]{}, err
			}
			exists := err == nil
			seen, err := q.DeliverySeen(ctx, received.DeliveryID)
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			events, err := domain.Receive(domain.Connection{Exists: exists, ID: c.ID, Kind: c.Kind, Status: c.Status}, received, seen)
			if err != nil {
				return eventstore.Decision[struct{}]{}, err
			}
			out := newEvents(connectionID, events)
			var redactions []eventstore.Redaction
			if extra != nil {
				more, red, err := extra(ctx, tx)
				if err != nil {
					return eventstore.Decision[struct{}]{}, err
				}
				out, redactions = append(out, more...), red
			}
			return eventstore.Decision[struct{}]{Events: out, Redactions: redactions}, nil
		})
	return err
}

// validSignature checks GitHub's "sha256=<hex HMAC of the raw body>" in constant time.
func validSignature(secret, body []byte, header string) bool {
	hexSum, ok := strings.CutPrefix(header, "sha256=")
	if !ok {
		return false
	}
	got, err := hex.DecodeString(hexSum)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// holdsSecret reports whether an external text contains a credential (the secret guard of ADR-0012).
func holdsSecret(text string) bool { return len(secretguard.Scan(text)) > 0 }
