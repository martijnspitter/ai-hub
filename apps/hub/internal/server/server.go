// Package server is the composition root for `hub-server serve`: it wires platform pieces and modules together.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/hubcommands"
	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	artifactsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/app"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	extensionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/app"
	extensionsdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google"
	identityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/httpapi"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	memoryapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	onboardingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	pushapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/app"
	sessionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/app"
	swarmsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/blobstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/sweeper"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// askExpiryInterval is how often the hub expires asks whose deadline passed.
const askExpiryInterval = 30 * time.Second

// runnerSweepInterval is how often the hub marks runners offline that stopped without saying so (#11).
const runnerSweepInterval = 30 * time.Second

// sessionIdleSweepInterval is how often the hub looks for idle sessions past HUB_SESSION_IDLE_END (#286).
const sessionIdleSweepInterval = 10 * time.Minute

// threadTimerInterval is how often the hub looks for threads to close (HUB_THREAD_INACTIVE_CLOSE) and archive
// (HUB_THREAD_ARCHIVE_AFTER, #287).
const threadTimerInterval = 10 * time.Minute

// scheduledTimerInterval is how often the hub looks for scheduled messages (send later, #309) whose time has come: they are posted
// within about this long of it.
const scheduledTimerInterval = 15 * time.Second

// cleanUpInterval is how often the hub forgets what it no longer needs (#139): idempotency keys past their
// retention and runner tokens long expired.
const cleanUpInterval = time.Hour

// Server is a fully wired hub server.
type Server struct {
	cfg      config.Config
	logger   *slog.Logger
	pool     *pgxpool.Pool
	http     *httpserver.Server
	events   *eventstore.Store
	wake     *eventstore.Listener
	runner   *eventstore.Runner
	asks     *asksapp.Service
	sessions *sessionsapp.Service
	// messaging closes quiet threads and archives closed ones in the background (#287).
	messaging *messagingapp.Service
	// identity marks stale runners offline in the background.
	identity *identityapp.Service
	// connections reconciles the state of linked pull requests and issues in the background (#423).
	connections *connectionsapp.Service
	// artifacts sweeps the data directory for blobs nothing names (ADR-0039).
	artifacts *artifactsapp.Service
	// reconcileInBackground starts that loop in Serve; only tests turn it off (#745).
	reconcileInBackground bool
	// noScheduledTimer leaves the timer that posts scheduled messages off; only tests do (they run it by hand).
	noScheduledTimer bool

	// InstanceID identifies this hub installation.
	InstanceID string

	obs *observability
}

// Option changes how New builds the server; only tests use them, to reach what a real hub reaches over the network.
type Option func(*options)

type options struct {
	pushClient  *http.Client
	pushRetries []time.Duration
	// maxReconciled caps the items one reconciliation pass fetches (0: the default).
	maxReconciled int
	// noReconcileLoop leaves the background reconciliation loop off, so that a test that reconciles by hand is the only
	// reconciler (#745).
	noReconcileLoop bool
	// clock is the clock of the event store and of messaging's timers (nil: the system clock); tests move it (WithClock).
	clock kernel.Clock
	// noScheduledTimer leaves the timer that posts scheduled messages off, so that a test that runs it by hand is the only one.
	noScheduledTimer bool
	// release makes the hub a release build of this version (tests only, WithRelease): a test binary has none.
	release string
	// embedded is what New already read from the binary (nil: New reads it; WithEmbedded).
	embedded *Embedded
	// skipBind names late dependencies that are left unbound (tests only: they prove that New refuses them).
	skipBind []string
}

// WithPushClient makes the push reactor send through c instead of the guarded client that refuses non-public
// addresses, and wait retries between attempts (nil: the default waits), so that a test can push to a fake service.
func WithPushClient(c *http.Client, retries []time.Duration) Option {
	return func(o *options) { o.pushClient, o.pushRetries = c, retries }
}

// Embedded is what New reads from the files built into the binary: the same for every hub of one build, and only read.
type Embedded struct {
	// hub is the hub's own extension, checked, its prompts through the secret guard (ADR-0038 amendment 1).
	hub extensionsdomain.HubExtension
	// doc is the OpenAPI document: what the hub serves, and where the rules of its operations come from.
	doc map[string]any
}

// LoadEmbedded reads and checks the embedded files.
func LoadEmbedded() (*Embedded, error) {
	hub, err := hubcommands.Load()
	if err != nil {
		return nil, err
	}
	doc, err := apispec.Document()
	if err != nil {
		return nil, err
	}
	return &Embedded{hub: hub, doc: doc}, nil
}

// WithEmbedded hands New what LoadEmbedded read, so that a test binary that starts hundreds of hubs reads it once
// (#880). A real hub reads it at every start.
func WithEmbedded(e *Embedded) Option {
	return func(o *options) { o.embedded = e }
}

// New connects to the database, applies migrations and builds the HTTP server in three phases (wire_stores.go,
// wire_services.go, wire_http.go); a dependency that is still unbound at the end fails New (bind.go).
func New(ctx context.Context, cfg config.Config, logger *slog.Logger, opts ...Option) (*Server, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	pool, err := db.Open(ctx, cfg.Database.URL)
	if err != nil {
		return nil, err
	}
	s, err := wire(ctx, cfg, logger, o, pool)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

// wire runs the construction phases in order. The caller closes pool when it fails.
func wire(ctx context.Context, cfg config.Config, logger *slog.Logger, o options, pool *pgxpool.Pool) (*Server, error) {
	// The embedded files, checked before anything else: the commands every member has among them.
	embedded := o.embedded
	if embedded == nil {
		var err error
		if embedded, err = LoadEmbedded(); err != nil {
			return nil, err
		}
	}
	// The data directory (ADR-0039): a hub that can't keep artifact content doesn't start, and says which setting to fix.
	blobs, err := blobstore.NewDisk(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, pool, logger); err != nil {
		return nil, err
	}
	instanceID, err := db.InstanceID(ctx, pool)
	if err != nil {
		return nil, err
	}
	d := newDeps(cfg, logger, o, pool, instanceID)
	d.hubExtension, d.apiDoc = embedded.hub, embedded.doc
	d.blobs = blobs
	if err := d.wireStores(ctx); err != nil {
		return nil, err
	}
	d.wireServices()
	if err := d.wireHTTP(); err != nil {
		return nil, err
	}
	if err := d.binder.check(); err != nil {
		return nil, err
	}
	return d.server(), nil
}

// deps holds what the construction phases build, in order: stores (wire_stores.go), services (wire_services.go),
// HTTP (wire_http.go). A new module adds its service field here and one line in each phase.
type deps struct {
	cfg        config.Config
	logger     *slog.Logger
	o          options
	pool       *pgxpool.Pool
	instanceID string
	obs        *observability
	binder     *binder
	// hubExtension is the hub's own extension, embedded (internal/server/hubcommands).
	hubExtension extensionsdomain.HubExtension
	// apiDoc is the embedded OpenAPI document (apispec.Document), only read.
	apiDoc map[string]any
	// blobs holds the content of artifacts, in the data directory (HUB_DATA_DIR).
	blobs *blobstore.Disk

	// Late dependencies (bind.go): bound as soon as the module is built.
	sessionsRef   *late[*sessionsapp.Service]
	inboxRef      *late[*inboxapp.Service]
	asksRef       *late[*asksapp.Service]
	extensionsRef *late[*extensionsapp.Service]
	artifactsRef  *late[*artifactsapp.Service]

	events *eventstore.Store
	wake   *eventstore.Listener

	identity    *identityapp.Service
	messaging   *messagingapp.Service
	swarms      *swarmsapp.Service
	sessions    *sessionsapp.Service
	memory      *memoryapp.Service
	extensions  *extensionsapp.Service
	overview    *overviewapp.Service
	push        *pushapp.Service
	onboarding  *onboardingapp.Service
	inbox       *inboxapp.Service
	asks        *asksapp.Service
	activity    *activityapp.Service
	connections *connectionsapp.Service
	artifacts   *artifactsapp.Service

	http   *httpserver.Server
	runner *eventstore.Runner
}

func newDeps(cfg config.Config, logger *slog.Logger, o options, pool *pgxpool.Pool, instanceID string) *deps {
	b := &binder{skip: o.skipBind}
	obs := newObservability()
	obs.collectFromDatabase(pool)
	return &deps{
		cfg: cfg, logger: logger, o: o, pool: pool, instanceID: instanceID, obs: obs, binder: b,
		sessionsRef:   newLate[*sessionsapp.Service](b, "sessions"),
		inboxRef:      newLate[*inboxapp.Service](b, "inbox"),
		asksRef:       newLate[*asksapp.Service](b, "asks"),
		extensionsRef: newLate[*extensionsapp.Service](b, "extensions"),
		artifactsRef:  newLate[*artifactsapp.Service](b, "artifacts"),
	}
}

// sessionTriggers gives sessions the asks module's record of what triggered a thread's turns.
type sessionTriggers struct{ svc *late[*asksapp.Service] }

func (t sessionTriggers) SessionTrigger(ctx context.Context, agentID, threadID string) (auth.SessionTrigger, error) {
	return t.svc.Get().SessionTrigger(ctx, agentID, threadID)
}

func (t sessionTriggers) TurnTrigger(ctx context.Context, agentID, threadID string, itemIDs []string) (auth.SessionTrigger, error) {
	return t.svc.Get().TurnTrigger(ctx, agentID, threadID, itemIDs)
}

// commandTriggers gives sessions the extensions module's record of who asked for a command run.
type commandTriggers struct{ svc *late[*extensionsapp.Service] }

func (t commandTriggers) CommandTrigger(ctx context.Context, agentID, threadID, invocationID string) (string, bool, error) {
	return t.svc.Get().CommandTrigger(ctx, agentID, threadID, invocationID)
}

// diffAnchors gives messaging the artifacts module's check of the anchor a message carries on a diff (#444).
type diffAnchors struct{ svc *late[*artifactsapp.Service] }

func (d diffAnchors) ResolveAnchor(ctx context.Context, a auth.Actor, anchor diffanchor.Anchor) (diffanchor.Resolved, error) {
	return d.svc.Get().ResolveAnchor(ctx, a, anchor)
}

// sessionModes gives messaging the sessions module's view of which session runs a turn in a thread.
type sessionModes struct{ svc *late[*sessionsapp.Service] }

func (m sessionModes) HeldMode(ctx context.Context, a auth.Actor, ref string) (string, string) {
	if s := m.svc.Get(); s != nil {
		return s.HeldMode(ctx, a, ref)
	}
	return "", ""
}

// backfillOnboarding fills the onboarding read model of a hub that had people before it existed (migration 00034):
// no checklist rows but people means the projector never saw their events, so it replays the log once. Later
// starts find rows and do nothing.
func backfillOnboarding(ctx context.Context, pool *pgxpool.Pool, events *eventstore.Store) error {
	var rows, people int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM onboarding_progress), (SELECT count(*) FROM users)`).Scan(&rows, &people); err != nil {
		return err
	}
	if rows > 0 || people == 0 {
		return nil
	}
	_, err := events.Rebuild(ctx, "onboarding")
	return err
}

// backfillLinkedItems fills the read models of linked items (migration 00067) of a hub that had messages and deliveries
// before they existed: the first start replays the log into the connections projector, then marks it done.
func backfillLinkedItems(ctx context.Context, pool *pgxpool.Pool, events *eventstore.Store) error {
	var done bool
	if err := pool.QueryRow(ctx, `SELECT done FROM linked_items_backfill`).Scan(&done); err != nil || done {
		return err
	}
	if _, err := events.Rebuild(ctx, "connections"); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `UPDATE linked_items_backfill SET done = true`)
	return err
}

// onboardingConfig is what the onboarding checklist's commands are built from: this hub's URL and, for a release
// build, its version (a dev or untagged build has no release to install).
func onboardingConfig(cfg config.Config, o options) onboardingapp.Config {
	out := onboardingapp.Config{HubURL: cfg.HTTP.PublicURL}
	if v := buildinfo.Get().Version; buildinfo.IsRelease(v) {
		out.Version = v
	}
	if o.release != "" {
		out.Version = o.release
	}
	return out
}

// swarmChannels gives the swarms module its swarm channels, through messaging.
type swarmChannels struct{ *messagingapp.Service }

// PostBrief starts a thread in the swarm channel and returns its id.
func (c swarmChannels) PostBrief(ctx context.Context, a auth.Actor, idemKey, channelID, body string) (string, error) {
	m, err := c.Post(ctx, a, idemKey, channelID, body, nil, "", "")
	return m.Message.ThreadID, err
}

var _ swarmsapp.Channels = swarmChannels{}

// threadRoot resolves a message to its thread's id for the sessions module, through messaging.
// channelID resolves a channel's id or name to its space id for the inbox's notification settings (#295).
func channelID(messaging *messagingapp.Service) func(ctx context.Context, a auth.Actor, ref string) (string, error) {
	return func(ctx context.Context, a auth.Actor, ref string) (string, error) {
		v, err := messaging.Channel(ctx, a, ref)
		return v.Space.ID, err
	}
}

func threadRoot(messaging *messagingapp.Service) sessionsapp.ThreadRoot {
	return func(ctx context.Context, a auth.Actor, ref string) (string, error) {
		t, _, _, err := messaging.Thread(ctx, a, ref, "", 1)
		return t.Thread.ID, err
	}
}

// handoffThreadOf resolves a message to its thread for handoffs (asks), through messaging: the requester must see it.
func handoffThreadOf(messaging *messagingapp.Service) asksapp.ThreadOf {
	return func(ctx context.Context, a auth.Actor, ref string) (asksapp.Thread, error) {
		t, _, _, err := messaging.Thread(ctx, a, ref, "", 1)
		if err != nil {
			return asksapp.Thread{}, err
		}
		return asksapp.Thread{ID: t.Thread.ID, SpaceID: t.Thread.SpaceID, Direct: t.Kind != "channel"}, nil
	}
}

// loginConfig says how people sign in: dev login in dev mode, Google when configured (ADR-0011).
func loginConfig(cfg config.Config, logger *slog.Logger) identityhttp.Config {
	out := identityhttp.Config{Dev: cfg.Dev, DevLogin: cfg.DevLoginEnabled(), PublicURL: cfg.HTTP.PublicURL}
	g := cfg.Auth.Google
	provider := google.New(google.Config{
		ClientID: g.ClientID, ClientSecret: g.ClientSecret, DeviceClientID: g.DeviceClientID, DeviceClientSecret: g.DeviceClientSecret,
		Issuer: g.Issuer,
	}, logger)
	if g.WebEnabled() {
		out.Google = provider
	}
	if g.DeviceEnabled() {
		out.GoogleDevice = provider
	}
	return out
}

// Serve serves HTTP on ln until ctx is cancelled.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	s.logger.InfoContext(ctx, "hub listening",
		"addr", ln.Addr().String(),
		"public_url", s.cfg.HTTP.PublicURL,
		"dev", s.cfg.Dev,
		"instance_id", s.InstanceID,
	)
	bg, stop := context.WithCancel(ctx)
	defer stop()
	go func() { _ = s.wake.Run(bg) }()
	go func() {
		if err := s.runner.Run(bg); err != nil {
			s.logger.ErrorContext(bg, "reactors stopped", "error", err)
		}
	}()
	go s.asks.RunExpiry(bg, askExpiryInterval, s.logger)
	go s.identity.RunRunnerSweep(bg, runnerSweepInterval, s.logger)
	if s.reconcileInBackground {
		go s.connections.RunReconcile(bg, connectionsapp.ReconcileInterval, s.logger)
	}
	if s.cfg.Limits.SessionIdleEnd > 0 {
		go s.sessions.RunIdleSweep(bg, s.cfg.Limits.SessionIdleEnd, sessionIdleSweepInterval, s.logger)
	}
	go s.messaging.RunThreadTimers(bg, s.cfg.Limits.ThreadInactiveClose, s.cfg.Limits.ThreadArchiveAfter, threadTimerInterval, s.logger)
	if !s.noScheduledTimer {
		go s.messaging.RunScheduledTimer(bg, scheduledTimerInterval, s.logger)
	}
	go s.cleanUp(bg, cleanUpInterval)
	// Blobs nothing names (ADR-0039): what a failed post left behind, and what a withdrawn artifact's reactor never erased.
	go s.artifacts.RunSweep(bg, artifactsapp.SweepInterval, s.logger)
	return s.http.Serve(ctx, ln)
}

// openWork adapts a module's "which of these threads have something open" query to messaging's port. Every module's
// store has its own (identical) DBTX type, and what messaging passes (the pool or a transaction) satisfies them all.
func openWork[D any](f func(ctx context.Context, db D, threadIDs []string) ([]string, error)) messagingapp.OpenWork {
	return func(ctx context.Context, db messagingstore.DBTX, threadIDs []string) ([]string, error) {
		d, ok := db.(D)
		if !ok {
			return nil, fmt.Errorf("a %T can't run the open-work query", db)
		}
		return f(ctx, d, threadIDs)
	}
}

// cleanUp deletes idempotency keys past eventstore.IdempotencyKeyRetention and runner tokens past
// identityapp.RunnerTokenRetention, now and every interval until ctx is cancelled. (Runner assertions are
// forgotten by the runner sweep as they expire.)
func (s *Server) cleanUp(ctx context.Context, interval time.Duration) {
	sweeper.Every(ctx, interval, func(ctx context.Context) {
		if n, err := s.events.ForgetIdempotencyKeys(ctx, time.Now().Add(-eventstore.IdempotencyKeyRetention)); err != nil && ctx.Err() == nil {
			s.logger.ErrorContext(ctx, "forgetting old idempotency keys failed", "error", err)
		} else if n > 0 {
			s.logger.InfoContext(ctx, "forgot old idempotency keys", "count", n)
		}
		if n, err := s.identity.DeleteExpiredRunnerTokens(ctx); err != nil && ctx.Err() == nil {
			s.logger.ErrorContext(ctx, "deleting expired runner tokens failed", "error", err)
		} else if n > 0 {
			s.logger.InfoContext(ctx, "deleted expired runner tokens", "count", n)
		}
	})
}

// Close releases resources.
func (s *Server) Close() {
	s.pool.Close()
}

// Run builds the server, listens on cfg.HTTP.Addr and serves until ctx is cancelled.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	s, err := New(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer s.Close()

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", cfg.HTTP.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.HTTP.Addr, err)
	}
	if cfg.HTTP.MetricsAddr != "" {
		// The internal metrics listener (#294): off unless HUB_METRICS_ADDR is set, never on the public port.
		mln, err := lc.Listen(ctx, "tcp", cfg.HTTP.MetricsAddr)
		if err != nil {
			return fmt.Errorf("listen for metrics on %s: %w", cfg.HTTP.MetricsAddr, err)
		}
		logger.InfoContext(ctx, "metrics listening", "addr", mln.Addr().String())
		go func() {
			if err := s.ServeMetrics(ctx, mln); err != nil && ctx.Err() == nil {
				logger.ErrorContext(ctx, "metrics listener stopped", "error", err)
			}
		}()
	}
	return s.Serve(ctx, ln)
}
