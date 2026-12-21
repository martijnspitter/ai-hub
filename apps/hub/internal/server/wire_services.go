package server

import (
	"context"

	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	artifactsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/app"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	extensionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/app"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identitydomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	memoryapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	onboardingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
	overviewapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/app"
	pushapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/app"
	sessionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/app"
	swarmsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

// Phase 2, services: one constructor per module, in an order that matters only for what a constructor takes as a
// value. What it needs from a module built later is a late dependency (bind.go), bound right after that module exists:
//
//	identity  ← sessions (is a session token's session alive?)
//	messaging ← sessions (mode of the session), inbox (seen seqs, notify modes)
//	sessions  ← asks (what triggered a thread's turns)
//
// Order: identity, messaging, swarms, sessions, memory, push, onboarding, inbox, asks, activity, overview. Messaging comes
// before sessions and sessions before inbox and asks because those take them by value.
func (d *deps) wireServices() {
	d.wireIdentity()
	d.wireMessaging()
	d.wake = eventstore.NewListener(d.pool, d.logger)
	d.swarms = swarmsapp.New(d.events, d.pool, d.identity, swarmChannels{d.messaging})
	d.wireSessions()
	d.memory = memoryapp.New(d.events, d.pool, d.identity)
	// Web Push (#104): off without VAPID keys (ADR-0009). Browsers register through the API; the notifier is a
	// reactor (wire_http.go), the only place that talks to push services.
	d.push = pushapp.New(d.events, d.pool, d.cfg.Push.VAPIDPublicKey)
	d.onboarding = onboardingapp.New(d.events, d.pool, d.identity, onboardingMachines{d.identity}, onboardingConfig(d.cfg, d.o))
	d.wireConnections()
	d.wireInbox()
	d.wireAsks()
	d.activity = activityapp.New(d.pool, d.messaging, d.identity)
	d.overview = overviewapp.New(d.events, d.pool, d.identity, overviewSources(d.messaging, d.activity, d.asks, d.connections, d.swarms, d.artifactsRef.Get))
	// Extensions (ADR-0038): a command runs in a thread its invoker may read, the same place an Overview update takes.
	// The hub's own commands (amendment 1) are everyone's, next to their linked ones; admins offer more and turn any off (#738).
	d.extensions = extensionsapp.New(d.events, d.pool, extensionsapp.Deps{
		Directory: d.identity, Admins: d.identity, Place: threadPlace(d.messaging), Runners: identityapp.TxActors{}, Hub: d.hubExtension,
		Refs: threadReferences(d.overview), Threads: messagingapp.TxThreads{}, MentionsTx: d.messaging.MentionsTx, Repos: identityapp.TxRepos{},
	})
	d.extensionsRef.Bind(d.extensions)
	// Artifacts (ADR-0039): kept by a thread, as visible as it is (messaging's ThreadPlace); the content lives in the data directory.
	d.artifacts = artifactsapp.New(d.events, d.pool, artifactsapp.Deps{
		Directory: d.identity, Admins: d.identity, Place: d.messaging.ThreadPlace, Blobs: d.blobs, Logger: d.logger,
		// The GitHub connection is a source of diffs (#445): a pull request a thread references, opened on demand, a version on a push.
		GitHub: githubDiffs{d.connections}, Scopes: messagingapp.TxThreads{},
	})
	d.artifactsRef.Bind(d.artifacts)
}

// A session token dies with its session (ADR-0034 decision 8): identity asks sessions on every request whether it
// still lives.
func (d *deps) wireIdentity() {
	hub := onboardingConfig(d.cfg, d.o) // this hub's URL and release: what a runner's health is judged against (#813)
	d.identity = identityapp.New(d.events, d.pool, nil,
		identityapp.WithDev(d.cfg.Dev),
		identityapp.WithAllowList(identitydomain.AllowList{Domains: d.cfg.Auth.AllowedDomains, Emails: d.cfg.Auth.AllowedEmails}),
		identityapp.WithInstanceID(d.instanceID),
		identityapp.WithHub(hub.HubURL, hub.Version),
		identityapp.WithSessionLiveness(func(ctx context.Context, ref auth.SessionRef) (bool, error) {
			return d.sessionsRef.Get().TokenLive(ctx, ref)
		}))
}

// Messages say the mode of the session they are written from (#184): messaging asks sessions, built after it.
// messagingClock makes messaging's timers read the clock a test moves; without one they read the system clock.
func (d *deps) messagingClock() messagingapp.Option {
	if d.o.clock == nil {
		return func(*messagingapp.Service) {}
	}
	return messagingapp.WithClock(d.o.clock)
}

func (d *deps) wireMessaging() {
	d.messaging = messagingapp.New(d.events, d.pool, d.identity, d.identity, asksapp.TxAsks{}, messagingapp.WithLimits(asksapp.TxAsks{}), messagingapp.WithAskReplies(asksapp.TxAsks{}), messagingapp.WithStatusCards(overviewapp.TxStatusCards{}), messagingapp.WithOpenAsks(asksapp.TxAsks{}),
		messagingapp.WithKnownRepos(identityapp.TxRepos{}), messagingapp.WithArtifactCards(artifactsapp.TxArtifacts{}), messagingapp.WithDiffAnchors(diffAnchors{d.artifactsRef}), messagingapp.WithRemovedRepos(d.identity),
		messagingapp.WithTxHandles(identityapp.TxActors{}), messagingapp.WithDeactivated(identityapp.TxActors{}), d.messagingClock(), messagingapp.WithLogger(d.logger),
		// What is open in a thread (#287): a live session, an open ask or handoff keeps it from closing by itself.
		messagingapp.WithOpenWork(openWork(sessionsapp.ThreadsWithOpenWork), openWork(asksapp.ThreadsWithOpenWork)),
		messagingapp.WithSessionModes(sessionModes{d.sessionsRef}),
		messagingapp.WithSeenSeqs(func() messagingapp.SeenSeqs { return d.inboxRef.Get() }),
		messagingapp.WithNotifyModes(func() messagingapp.NotifyModes { return d.inboxRef.Get() }))
}

// The session's mode and the scope of its token come from the hub's wake and handoff records (asks): bound late,
// asks is built after the services it reads through.
func (d *deps) wireSessions() {
	d.sessions = sessionsapp.New(d.events, d.pool, d.identity, d.identity, threadRoot(d.messaging), nil,
		sessionsapp.WithSessionTokens(sessionTriggers{d.asksRef}, d.identity, d.swarms),
		// A command run's turn mints its token from the invocation the extensions module recorded (ADR-0038).
		sessionsapp.WithInvocations(commandTriggers{d.extensionsRef}),
		// A new thread goes to the runner that has its repo (#291): the thread's, else its channel's, else the one the
		// agent's owner prefers.
		sessionsapp.WithRepoCascade(sessionsapp.RepoCascade{ThreadRepos: d.messaging.ThreadRepos, PreferredRepo: func(ctx context.Context, agentID string) (string, error) {
			p, err := d.identity.AgentProfile(ctx, agentID)
			return p.Agent.PreferredRepo, err
		}}))
	d.sessionsRef.Bind(d.sessions)
}

func (d *deps) wireInbox() {
	d.inbox = inboxapp.New(d.events, d.pool, d.identity, d.wake, nil, inboxapp.WithWaiters(func(n int) { d.obs.waiters.Add(float64(n)) }),
		inboxapp.WithThreadsOfOtherRunners(d.sessions.ThreadsOfOtherRunners), inboxapp.WithThreadsForOtherRunners(d.sessions.ThreadsForOtherRunners),
		inboxapp.WithThreadReads(inboxapp.ThreadReads{ThreadID: threadRoot(d.messaging), ChannelID: channelID(d.messaging), MessageSeqs: messagingapp.TxThreads{}.MessageSeqs}))
	d.inboxRef.Bind(d.inbox)
}

// Asks are as visible as the thread they are asked in.
func (d *deps) wireAsks() {
	d.asks = asksapp.New(d.events, d.pool, asksapp.Deps{
		Directory: d.identity, Visibility: anyScope(d.messaging.CanSeeScope), Threads: messagingapp.TxThreads{}, Items: inboxapp.TxItems{},
		Mentions: d.messaging.Mentions, Actors: identityapp.TxActors{}, Wake: d.wake,
		ThreadOf: handoffThreadOf(d.messaging), Isolation: d.identity, Holds: d.sessions, ScopeTargets: d.messaging,
	})
	d.asksRef.Bind(d.asks)
}

// Connections (ADR-0037): inert without one. The master key seals their secrets; without it setting one up is refused.
// An unreadable key was refused when the configuration loaded, so a failure here is a bug.
func (d *deps) wireConnections() {
	keys, err := d.cfg.Secrets.Keys()
	if err != nil {
		d.logger.Error("master key", "error", err)
	}
	ring, err := secretbox.New(keys...)
	if err != nil {
		d.logger.Error("master key", "error", err)
		ring, _ = secretbox.New()
	}
	d.connections = connectionsapp.New(d.events, d.pool, d.identity, connectionsapp.Options{
		Keyring: ring, GitHub: &connectionsapp.GitHubClient{BaseURL: d.cfg.Secrets.GitHubAPIURL}, Logger: d.logger,
		Linear:  &connectionsapp.LinearClient{URL: d.cfg.Secrets.LinearAPIURL},
		Threads: d.messaging, Notices: messagingapp.TxThreads{}, Place: threadPlace(d.messaging),
		MaxReconciled: d.o.maxReconciled,
	})
}
