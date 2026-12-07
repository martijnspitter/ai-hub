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

	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	activityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/httpapi"
	activitystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/store"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	askshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/httpapi"
	asksstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identitydomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google"
	identityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/httpapi"
	identitystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	inboxhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/httpapi"
	inboxstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	memoryapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/app"
	memoryhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/httpapi"
	memorystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/store"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messaginghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/httpapi"
	messagingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	onboardingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
	onboardinghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/httpapi"
	onboardingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/store"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	overviewhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/httpapi"
	pushapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/app"
	pushhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/httpapi"
	pushstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/store"
	sessionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/app"
	sessionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/httpapi"
	sessionsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	swarmsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	swarmshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/httpapi"
	swarmsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/store"
	tasksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/app"
	taskshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/httpapi"
	tasksstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/tasks/store"
	workapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/app"
	workhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/httpapi"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/webembed"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
)

// askExpiryInterval is how often the hub expires asks whose deadline passed.
const askExpiryInterval = 30 * time.Second

// runnerSweepInterval is how often the hub marks runners offline that stopped without saying so (#11).
const runnerSweepInterval = 30 * time.Second

// taskLeaseSweepInterval is how often the hub opens tasks whose lease ended (#174).
const taskLeaseSweepInterval = 30 * time.Second

// sessionIdleSweepInterval is how often the hub looks for idle sessions past HUB_SESSION_IDLE_END (#286).
const sessionIdleSweepInterval = 10 * time.Minute

// threadTimerInterval is how often the hub looks for threads to close (HUB_THREAD_INACTIVE_CLOSE) and archive
// (HUB_THREAD_ARCHIVE_AFTER, #287).
const threadTimerInterval = 10 * time.Minute

// cleanUpInterval is how often the hub forgets what it no longer needs (#139): idempotency keys past their
// retention and runner tokens long expired.
const cleanUpInterval = time.Hour

// Server is a fully wired hub server.
type Server struct {
	cfg    config.Config
	logger *slog.Logger
	pool   *pgxpool.Pool
	http   *httpserver.Server
	events *eventstore.Store
	wake   *eventstore.Listener
	runner *eventstore.Runner
	asks   *asksapp.Service
	// tasks opens tasks whose lease ended in the background.
	tasks    *tasksapp.Service
	sessions *sessionsapp.Service
	// messaging closes quiet threads and archives closed ones in the background (#287).
	messaging *messagingapp.Service
	// identity marks stale runners offline in the background.
	identity *identityapp.Service

	// InstanceID identifies this hub installation.
	InstanceID string

	obs *observability
}

// Option changes how New builds the server; only tests use them, to reach what a real hub reaches over the network.
type Option func(*options)

type options struct {
	pushClient  *http.Client
	pushRetries []time.Duration
}

// WithPushClient makes the push reactor send through c instead of the guarded client that refuses non-public
// addresses, and wait retries between attempts (nil: the default waits), so that a test can push to a fake service.
func WithPushClient(c *http.Client, retries []time.Duration) Option {
	return func(o *options) { o.pushClient, o.pushRetries = c, retries }
}

// New connects to the database, applies migrations and builds the HTTP server.
func New(ctx context.Context, cfg config.Config, logger *slog.Logger, opts ...Option) (*Server, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	pool, err := db.Open(ctx, cfg.Database.URL)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, pool, logger); err != nil {
		pool.Close()
		return nil, err
	}
	instanceID, err := db.InstanceID(ctx, pool)
	if err != nil {
		pool.Close()
		return nil, err
	}

	obs := newObservability()
	obs.collectFromDatabase(pool)
	h := httpserver.New(logger)
	h.Observe(obs.observeRequest)
	h.AddReadinessCheck("database", func(ctx context.Context) error { return pool.Ping(ctx) })

	// Modules register their projectors, policies and reactors here as they land.
	events := eventstore.New(pool, eventstore.Options{
		Guard: secretguard.Guard{},
		Projectors: append(append(append(append(append(append(append(append(append(append(identitystore.Projectors(), messagingstore.Projectors()...), inboxstore.Projectors()...),
			asksstore.Projectors()...), sessionsstore.Projectors()...), memorystore.Projectors()...), tasksstore.Projectors()...), swarmsstore.Projectors()...), onboardingstore.Projectors()...), activitystore.Projectors()...), pushstore.Projectors()...),
		// A posted message creates inbox items for whoever it needs (#10), an ask's question for the people asked (#12).
		// Deleting an ask's question cancels the ask (#117). An item in an agent's inbox gets its wake decision (#155).
		Policies: []eventstore.Policy{
			inboxapp.NewPolicy(messagingapp.TxThreads{}, identityapp.TxActors{}, asksapp.TxAsks{}),
			asksapp.NewPolicy(asksapp.TxDeps{Threads: messagingapp.TxThreads{}, Items: inboxapp.TxItems{}, Actors: identityapp.TxActors{}}),
			// Every change of what an agent does in a thread is announced to the thread's own scope (#279).
			activityapp.NewPolicy(messagingapp.TxThreads{}, identityapp.TxActors{}),
			// A new message reopens a closed or archived thread (#287).
			messagingapp.ReopenPolicy{},
		},
		Upcasters: inboxstore.Upcasters(),
		Logger:    logger,
		OnAppend:  func(n int) { obs.appended.Add(float64(n)) },
	})
	if err := backfillOnboarding(ctx, pool, events); err != nil {
		pool.Close()
		return nil, err
	}
	// A session token dies with its session (ADR-0034 decision 8): identity asks sessions (and swarms, for a sub-agent's
	// token) on every request whether it still lives. Both are built after identity, so the check is bound late.
	var sessions *sessionsapp.Service
	identity := identityapp.New(events, pool, nil,
		identityapp.WithDev(cfg.Dev),
		identityapp.WithAllowList(identitydomain.AllowList{Domains: cfg.Auth.AllowedDomains, Emails: cfg.Auth.AllowedEmails}),
		identityapp.WithInstanceID(instanceID),
		identityapp.WithSessionLiveness(func(ctx context.Context, ref auth.SessionRef) (bool, error) { return sessions.TokenLive(ctx, ref) }))
	// Messages say the mode of the session they are written from (#184): messaging asks sessions, built right after it.
	var inbox *inboxapp.Service
	var asks *asksapp.Service
	messaging := messagingapp.New(events, pool, identity, identity, asksapp.TxAsks{}, messagingapp.WithLimits(asksapp.TxAsks{}), messagingapp.WithAskReplies(asksapp.TxAsks{}),
		messagingapp.WithKnownRepos(identityapp.TxRepos{}),
		// What is open in a thread (#287): a live session, an open ask or handoff, an open task keeps it from closing by itself.
		messagingapp.WithOpenWork(openWork(sessionsapp.ThreadsWithOpenWork), openWork(asksapp.ThreadsWithOpenWork), openWork(tasksapp.ThreadsWithOpenWork)), messagingapp.WithSessionModes(sessionModes{func() *sessionsapp.Service { return sessions }}),
		messagingapp.WithSeenSeqs(func() messagingapp.SeenSeqs { return inbox }),
		messagingapp.WithNotifyModes(func() messagingapp.NotifyModes { return inbox }))
	wake := eventstore.NewListener(pool, logger)
	swarms := swarmsapp.New(events, pool, identity, swarmChannels{messaging}, cfg.Limits.MaxSubAgents)
	// The session's mode and the scope of its token come from the hub's wake and handoff records (asks): bound late,
	// asks is built after the services it reads through.
	sessions = sessionsapp.New(events, pool, identity, identity, threadRoot(messaging), nil,
		sessionsapp.WithSessionTokens(sessionTriggers{func() *asksapp.Service { return asks }}, identity, swarms),
		// A new thread goes to the runner that has its repo (#291): the thread's, else its channel's, else the one the
		// agent's owner prefers.
		sessionsapp.WithRepoCascade(sessionsapp.RepoCascade{ThreadRepos: messaging.ThreadRepos, PreferredRepo: func(ctx context.Context, agentID string) (string, error) {
			p, err := identity.AgentProfile(ctx, agentID)
			return p.Agent.PreferredRepo, err
		}}))
	memory := memoryapp.New(events, pool, identity)
	// Web Push (#104): off without VAPID keys (ADR-0009). Browsers register through the API; the notifier below is a
	// reactor, the only place that talks to push services.
	push := pushapp.New(events, pool, cfg.Push.VAPIDPublicKey)
	onboarding := onboardingapp.New(events, pool, identity, onboardingConfig(cfg))
	tasks := tasksapp.New(events, pool, identity, threadOf(messaging), nil)
	inbox = inboxapp.New(events, pool, identity, wake, nil, inboxapp.WithWaiters(func(d int) { obs.waiters.Add(float64(d)) }), inboxapp.WithThreadsOfOtherRunners(sessions.ThreadsOfOtherRunners), inboxapp.WithThreadsForOtherRunners(sessions.ThreadsForOtherRunners),
		inboxapp.WithThreadReads(inboxapp.ThreadReads{ThreadID: threadRoot(messaging), ChannelID: channelID(messaging), MessageSeqs: messagingapp.TxThreads{}.MessageSeqs}))

	system, err := newSystemHandlers(instanceID, cfg.Dev)
	if err != nil {
		pool.Close()
		return nil, err
	}
	doc, err := apispec.Document()
	if err != nil {
		pool.Close()
		return nil, err
	}
	// Asks are as visible as the thread they are asked in.
	asks = asksapp.New(events, pool, asksapp.Deps{
		Directory: identity, Visibility: anyScope(messaging.CanSeeScope), Threads: messagingapp.TxThreads{}, Items: inboxapp.TxItems{},
		Mentions: messaging.Mentions, Actors: identityapp.TxActors{}, Wake: wake,
		ThreadOf: handoffThreadOf(messaging), Isolation: identity, Holds: sessions, ScopeTargets: messaging,
	})
	activity := activityapp.New(pool, messaging, identity)
	asksHandlers := askshttp.New(asks)
	// Direct conversations (scope space:<id>) are visible to their participants' units (ADR-0007), inbox items and
	// wake requests (scope actor:<id>) to their recipient's unit (ADR-0005), an agent's policy only to its owner
	// (scope owner:<id>, ADR-0027).
	var visibility auth.Visibility = anyScope(messaging.CanSeeScope, inbox.CanSeeScope, asks.CanSeeScope)
	stream := &eventHandlers{events: events, wake: wake, identity: identity, messaging: messaging, inbox: inbox, visibility: visibility, logger: logger, onStream: func(d int) { obs.streams.Add(float64(d)) }}

	messagingHandlers := messaginghttp.New(messaging)
	handlers := apiHandlers{
		systemHandlers: system, Identity: identityhttp.New(identity, loginConfig(cfg, logger)), Messaging: messagingHandlers, eventHandlers: stream,
		Inbox:         inboxhttp.New(inbox, messagingHandlers.MessagesByID, asksHandlers.AsksByMessage, asksHandlers.WakesByItem),
		Asks:          asksHandlers,
		adminHandlers: &adminHandlers{events: events, identity: identity},
		// Thread sessions (#14): which harness session answers a thread for an agent. Their events have the agent's
		// unit as scope (actor:<id>), which inbox.CanSeeScope already lets the unit see.
		Sessions: sessionshttp.New(sessions),
		// Agent memory (#84): events scoped actor:<agent id>, so the agent's unit sees them like its sessions.
		Memory: memoryhttp.New(memory),
		// The "Get started" checklist (#260): a read model of facts other modules' events already hold; the person's
		// own only (events scoped actor:<user id>).
		Onboarding: onboardinghttp.New(onboarding),
		// Web Push (#104): a person's browsers, events scoped actor:<user id> (they hold the endpoint and keys).
		Push: pushhttp.New(push),
		// Tasks (#174, ADR-0010): a thread with state, claimed with a lease. Org-visible, like channels.
		Tasks: taskshttp.New(tasks),
		// Swarms (#175): events scoped actor:<agent id>, so the agent's unit sees them like its sessions.
		Swarms: swarmshttp.New(swarms),
		// Work in progress at a glance (#176): derived from sessions, asks, handoffs and thread summaries; no state of its own.
		// What agents are doing in a thread (#279): a read model of wake, ask, session and message events, announced
		// with the thread's own scope.
		Activity: activityhttp.New(activity),
		// Where a thread stands (#364): composed on request from messaging, activity, asks and tasks; no state of its own.
		Overview: overviewhttp.New(overviewapp.New(overviewSources(messaging, activity, asks, tasks))),
		Work:     workhttp.New(workapp.New(workSources(identity, sessions, asks, messaging), nil)),
	}
	mountAPI(h, logger, handlers, identity, operationRulesOf(doc), system.info, newAgentRateLimiter(cfg.Limits.AgentWritesPerMinute), previousVersionAdapters(), &sessionGuard{messaging: messaging, swarms: swarms, scopes: asks})
	h.Handle("/", webApp(webembed.Assets()))

	var reactors []eventstore.Reactor
	if cfg.Push.Enabled() {
		// An inbox item that notifies a person also reaches their subscribed browsers, with a pointer and no content.
		reactors = append(reactors, pushapp.NewNotifier(push, pool, cfg.Push.VAPIDPrivateKey, pushapp.Options{PublicURL: cfg.HTTP.PublicURL, Logger: logger, HTTPClient: o.pushClient, Retries: o.pushRetries}))
	}
	runner := eventstore.NewRunner(events, reactors, eventstore.RunnerOptions{Wake: wake, Logger: logger})

	return &Server{cfg: cfg, logger: logger, pool: pool, http: h, events: events, wake: wake, runner: runner, asks: asks, tasks: tasks, sessions: sessions, messaging: messaging, identity: identity, InstanceID: instanceID, obs: obs}, nil
}

// sessionTriggers gives sessions the asks module's record of what triggered a thread's turns.
type sessionTriggers struct{ svc func() *asksapp.Service }

func (t sessionTriggers) SessionTrigger(ctx context.Context, agentID, threadID string) (auth.SessionTrigger, error) {
	return t.svc().SessionTrigger(ctx, agentID, threadID)
}

func (t sessionTriggers) TurnTrigger(ctx context.Context, agentID, threadID string, itemIDs []string) (auth.SessionTrigger, error) {
	return t.svc().TurnTrigger(ctx, agentID, threadID, itemIDs)
}

// sessionModes gives messaging the sessions module's view of which session runs a turn in a thread.
type sessionModes struct{ svc func() *sessionsapp.Service }

func (m sessionModes) HeldMode(ctx context.Context, a auth.Actor, ref string) (string, string) {
	if s := m.svc(); s != nil {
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

// onboardingConfig is what the onboarding checklist's commands are built from: this hub's URL and, for a release
// build, its version (a dev or untagged build has no release to install).
func onboardingConfig(cfg config.Config) onboardingapp.Config {
	out := onboardingapp.Config{HubURL: cfg.HTTP.PublicURL}
	if v := buildinfo.Get().Version; buildinfo.IsRelease(v) {
		out.Version = v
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

// threadOf resolves a message to its thread for the tasks module, through messaging.
func threadOf(messaging *messagingapp.Service) tasksapp.ThreadOf {
	return func(ctx context.Context, a auth.Actor, ref string) (tasksapp.Thread, error) {
		t, _, _, err := messaging.Thread(ctx, a, ref, "", 1)
		if err != nil {
			return tasksapp.Thread{}, err
		}
		return tasksapp.Thread{ID: t.Thread.ID, SpaceID: t.Thread.SpaceID, Channel: t.ChannelName, Direct: t.Kind != "channel"}, nil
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
	go s.tasks.RunLeaseSweep(bg, taskLeaseSweepInterval, s.logger)
	if s.cfg.Limits.SessionIdleEnd > 0 {
		go s.sessions.RunIdleSweep(bg, s.cfg.Limits.SessionIdleEnd, sessionIdleSweepInterval, s.logger)
	}
	go s.messaging.RunThreadTimers(bg, s.cfg.Limits.ThreadInactiveClose, s.cfg.Limits.ThreadArchiveAfter, threadTimerInterval, s.logger)
	go s.cleanUp(bg, cleanUpInterval)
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
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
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
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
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
