// Package app implements the connections use cases (ADR-0037, #423): an admin sets up, reads and revokes the org's
// connection to GitHub, and the hub receives the provider's webhooks through it. With no connection the module is inert:
// no webhook is accepted and nothing is fetched (ADR-0037 decision 15).
package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Admins says who may manage connections (identity implements it).
type Admins interface {
	RequireAdmin(ctx context.Context, a auth.Actor) error
}

// Names of a GitHub connection's secrets.
const (
	secretPrivateKey    = "private_key"
	secretWebhookSecret = "webhook_secret"
)

// Limits on what an admin submits.
const (
	maxPrivateKeyBytes    = 16 << 10
	maxWebhookSecretLen   = 256
	minWebhookSecretLen   = 16
	defaultConnectionsMax = 50
)

// Service is the connections module's application service.
type Service struct {
	events *eventstore.Store
	pool   *pgxpool.Pool
	q      *store.Queries
	admins Admins
	keys   secretbox.Keyring
	github GitHubAuth
	linear LinearAPI
	logger *slog.Logger

	notices Notices
	place   Place

	threads       Threads
	now           func() time.Time
	webhookRecent time.Duration
	maxReconciled int
}

// Options are what New takes besides the stores.
type Options struct {
	// Keyring seals the connections' secrets; with none (or a disabled one) setting up a connection is refused.
	Keyring secretbox.Keyring
	// GitHub verifies credentials against GitHub; the real client when nil.
	GitHub GitHubAuth
	Logger *slog.Logger
	// Linear reads Linear with the org's API key; the real client when nil.
	Linear LinearAPI
	// Notices takes the hub's own entries out of threads (a deleted Linear comment's); without it a deletion removes nothing.
	Notices Notices
	// Place resolves a thread a member names, for linking it to a Linear issue; without it linking is refused.
	Place Place
	// Threads says which repo a thread has, for the bare #12 a message mentions; without it only named references are fetched.
	Threads Threads
	// Now is the clock; time.Now when nil.
	Now func() time.Time
	// WebhookRecent is how recent a delivery has to be for Reconcile to hold back; WebhookRecent (15 minutes) when 0, never when negative.
	WebhookRecent time.Duration
	// MaxReconciled is how many GitHub items one pass fetches at most; MaxReconciled (100) when 0.
	MaxReconciled int
}

// New creates the service.
func New(events *eventstore.Store, pool *pgxpool.Pool, admins Admins, o Options) *Service {
	if o.Keyring == nil {
		o.Keyring, _ = secretbox.New()
	}
	if o.GitHub == nil {
		o.GitHub = &GitHubClient{}
	}
	if o.Linear == nil {
		o.Linear = &LinearClient{}
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	if o.WebhookRecent == 0 {
		o.WebhookRecent = WebhookRecent
	}
	if o.MaxReconciled <= 0 {
		o.MaxReconciled = MaxReconciled
	}
	return &Service{
		events: events, pool: pool, q: store.New(pool), admins: admins, keys: o.Keyring, github: o.GitHub, linear: o.Linear, logger: o.Logger, notices: o.Notices, place: o.Place,
		threads: o.Threads, now: o.Now, webhookRecent: o.WebhookRecent, maxReconciled: o.MaxReconciled,
	}
}

// Errors.
var (
	ErrNoMasterKey = kernel.Conflict("master_key_missing", "this hub has no master key, so it can't keep a connection's secrets",
		"Set HUB_MASTER_KEY (or HUB_MASTER_KEY_FILE) and restart the hub: hub-server init generates a key, deploy/README.md says how to keep it.")
	ErrUnverified = kernel.Invalid("connection_unverified", "GitHub did not accept these credentials",
		"Check the App id, the installation id and that the private key is the one GitHub generated for that App; the hub must reach api.github.com.")
	ErrInvalidPrivateKey = kernel.Invalid("invalid_private_key", "the private key is not a PEM-encoded RSA key of a GitHub App",
		"Pass the .pem file GitHub gave you when you generated the App's private key (-----BEGIN RSA PRIVATE KEY-----).")
	ErrInvalidWebhookSecret = kernel.Invalid("invalid_webhook_secret", "the webhook secret must be 16 to 256 characters",
		"Use a long random string: the same one you set as the GitHub App's webhook secret.")
)

// GitHubSetup is what an admin submits to connect the org to its GitHub App.
type GitHubSetup struct {
	AppID          int64
	InstallationID int64
	PrivateKey     []byte
	WebhookSecret  []byte
}

// CreateGitHub sets up the org's GitHub connection: admin only. The credentials are checked against GitHub, sealed with the
// master key and stored apart from the events, which say who set it up and nothing else.
func (s *Service) CreateGitHub(ctx context.Context, a auth.Actor, idemKey string, in GitHubSetup) (store.Connection, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return store.Connection{}, err
	}
	if !s.keys.Enabled() {
		return store.Connection{}, ErrNoMasterKey
	}
	if err := checkSetup(in); err != nil {
		return store.Connection{}, err
	}
	// Fail early, before anything is stored: the same check runs again inside the command, under the append lock.
	if _, err := domain.Create("con_check", domain.KindGitHub, in.AppID, in.InstallationID, s.kindActive(ctx, domain.KindGitHub)); err != nil {
		return store.Connection{}, err
	}
	creds := GitHubCredentials{AppID: in.AppID, InstallationID: in.InstallationID, PrivateKey: in.PrivateKey}
	if err := s.github.Verify(ctx, creds); err != nil {
		s.logger.WarnContext(ctx, "connection credentials refused", "kind", domain.KindGitHub, "reason", err.Error())
		return store.Connection{}, ErrUnverified
	}
	id := kernel.NewID("con")
	if err := s.storeSecrets(ctx, id, map[string][]byte{secretPrivateKey: in.PrivateKey, secretWebhookSecret: in.WebhookSecret}); err != nil {
		return store.Connection{}, err
	}
	// The request's fingerprint holds identifiers only: a hash of a secret would let a stolen log guess it.
	out, err := eventstore.Execute(ctx, s.events, a.Command("create_connection", idemKey, eventstore.HashRequest(domain.KindGitHub, in.AppID, in.InstallationID)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			if err := eventstore.LockAppends(ctx, tx); err != nil {
				return eventstore.Decision[string]{}, err
			}
			active, err := kindActive(ctx, store.New(tx), domain.KindGitHub)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Create(id, domain.KindGitHub, in.AppID, in.InstallationID, active)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: newEvents(id, events), Result: id}, nil
		})
	if err != nil || out.Result != id { // refused, or a retry that replayed an earlier command: these secrets belong to nothing
		s.eraseOrLog(ctx, id)
	}
	if err != nil {
		return store.Connection{}, err
	}
	return s.q.ConnectionByID(ctx, out.Result)
}

func checkSetup(in GitHubSetup) error {
	if in.AppID <= 0 || in.InstallationID <= 0 {
		return domain.ErrInvalidApp
	}
	if len(in.PrivateKey) == 0 || len(in.PrivateKey) > maxPrivateKeyBytes {
		return ErrInvalidPrivateKey
	}
	if _, err := ParsePrivateKey(in.PrivateKey); err != nil {
		return ErrInvalidPrivateKey
	}
	if n := len(in.WebhookSecret); n < minWebhookSecretLen || n > maxWebhookSecretLen {
		return ErrInvalidWebhookSecret
	}
	return nil
}

func (s *Service) kindActive(ctx context.Context, kind string) bool {
	active, err := kindActive(ctx, s.q, kind)
	return err == nil && active
}

func kindActive(ctx context.Context, q *store.Queries, kind string) (bool, error) {
	_, err := q.ActiveConnectionOfKind(ctx, kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// storeSecrets seals each secret with the master key, bound to its connection and name, and stores it.
func (s *Service) storeSecrets(ctx context.Context, connectionID string, secrets map[string][]byte) error {
	for name, value := range secrets {
		sealed, err := s.keys.Seal(value, secretAAD(connectionID, name))
		if err != nil {
			return err
		}
		if err := s.q.PutSecret(ctx, store.PutSecretParams{ConnectionID: connectionID, Name: name, KeyID: sealed.KeyID, WrappedKey: sealed.WrappedKey, Ciphertext: sealed.Ciphertext}); err != nil {
			s.eraseOrLog(ctx, connectionID)
			return err
		}
	}
	return nil
}

// secret opens one of a connection's secrets.
func (s *Service) secret(ctx context.Context, connectionID, name string) ([]byte, error) {
	row, err := s.q.GetSecret(ctx, store.GetSecretParams{ConnectionID: connectionID, Name: name})
	if err != nil {
		return nil, err
	}
	return s.keys.Open(secretbox.Sealed{KeyID: row.KeyID, WrappedKey: row.WrappedKey, Ciphertext: row.Ciphertext}, secretAAD(connectionID, name))
}

func secretAAD(connectionID, name string) []byte { return []byte(connectionID + "/" + name) }

func (s *Service) eraseOrLog(ctx context.Context, connectionID string) {
	if err := s.q.EraseSecrets(context.WithoutCancel(ctx), connectionID); err != nil {
		s.logger.ErrorContext(ctx, "erase the secrets of a connection that was not created", "connection", connectionID, "error", err)
	}
}

// Get returns a connection: admin only. Secrets are never part of it.
func (s *Service) Get(ctx context.Context, a auth.Actor, id string) (Connection, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return Connection{}, err
	}
	c, err := s.q.ConnectionByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Connection{}, domain.ErrConnectionNotFound
	}
	if err != nil {
		return Connection{}, err
	}
	return s.oneWithHealth(ctx, c)
}

// ConnectedServices is the kinds of the active connections, sorted: what any signed-in caller may know about what the
// org has connected (never an id or a secret). Never nil, so it encodes as [].
func (s *Service) ConnectedServices(ctx context.Context) ([]string, error) {
	kinds, err := s.q.ActiveConnectionKinds(ctx)
	if kinds == nil {
		kinds = []string{}
	}
	return kinds, err
}

// List returns the connections, newest first, one page after the cursor: admin only.
func (s *Service) List(ctx context.Context, a auth.Actor, after string, limit int) ([]Connection, string, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return nil, "", err
	}
	if limit <= 0 {
		limit = defaultConnectionsMax
	}
	rows, err := s.q.ListConnections(ctx, store.ListConnectionsParams{Before: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	out, err := s.withHealth(ctx, rows)
	return out, next, err
}

// Revoke ends a connection and erases its secrets (the projector of connection.revoked): admin only. Revoking a revoked
// connection changes nothing.
func (s *Service) Revoke(ctx context.Context, a auth.Actor, idemKey, id string) (Connection, error) {
	if err := s.admins.RequireAdmin(ctx, a); err != nil {
		return Connection{}, err
	}
	_, err := eventstore.Execute(ctx, s.events, a.Command("revoke_connection", idemKey, eventstore.HashRequest(id)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			c, err := store.New(tx).ConnectionByID(ctx, id)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Revoke(domain.Connection{Exists: err == nil, ID: c.ID, Kind: c.Kind, Status: c.Status})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: newEvents(id, events), Result: id}, nil
		})
	if err != nil {
		return Connection{}, err
	}
	c, err := s.q.ConnectionByID(ctx, id)
	if err != nil {
		return Connection{}, err
	}
	return s.oneWithHealth(ctx, c)
}

// ScopeInternal is the scope of connection.event_received: no visibility hook answers for it, so no person or agent
// receives a raw delivery on the event stream. The log and the projectors still have it. Until items are routed to the
// threads that reference them (ADR-0037 decision 3: visibility follows the thread), a delivery may carry the titles of
// a private repository that no thread has linked.
const ScopeInternal = "internal"

func newEvents(connectionID string, events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		scope := "org"
		if e.EventType() == domain.TypeEventReceived {
			scope = ScopeInternal
		}
		out[i] = eventstore.NewEvent{Subject: "connection:" + connectionID, Scope: scope, Data: e}
	}
	return out
}
