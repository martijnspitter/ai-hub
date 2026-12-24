package server

import (
	"context"
	"slices"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/installscript"
	activityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/httpapi"
	artifactshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/httpapi"
	askshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/httpapi"
	connectionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/httpapi"
	extensionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/httpapi"
	identityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/httpapi"
	inboxhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/httpapi"
	memoryhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/httpapi"
	messaginghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/httpapi"
	onboardinghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/httpapi"
	overviewhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/httpapi"
	pushapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/app"
	pushhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/httpapi"
	sessionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/httpapi"
	swarmshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/httpapi"
	workapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/app"
	workhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/httpapi"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/webembed"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
)

// Phase 3, HTTP: handlers, routes and the reactor runner. Every service exists by now.

func (d *deps) wireHTTP() error {
	doc, err := apispec.Document()
	if err != nil {
		return err
	}
	system, err := newSystemHandlers(d.instanceID, d.cfg.Dev, onboardingConfig(d.cfg, d.o), doc)
	if err != nil {
		return err
	}
	h := httpserver.New(d.logger)
	h.Observe(d.obs.observeRequest)
	h.AddReadinessCheck("database", func(ctx context.Context) error { return d.pool.Ping(ctx) })
	// The data directory (ADR-0039): without it a design can't be kept or shown, so the hub isn't ready.
	h.AddReadinessCheck("data_directory", d.blobs.Check)
	d.http = h

	mountAPI(h, d.logger, d.handlers(system), d.identity, operationRulesOf(doc), system.info, newAgentRateLimiter(d.cfg.Limits.AgentWritesPerMinute), previousVersionAdapters(),
		&sessionGuard{messaging: d.messaging, swarms: d.swarms, scopes: d.asks, artifacts: d.artifacts})
	// The one setup command (#799): not an API operation, like / and /readyz.
	install, err := installscript.Handler(d.cfg.HTTP.PublicURL, system.info.Version)
	if err != nil {
		return err
	}
	h.Handle("GET /install", install)
	h.Handle("/", webApp(webembed.Assets()))

	d.runner = eventstore.NewRunner(d.events, d.reactors(), eventstore.RunnerOptions{Wake: d.wake, Logger: d.logger})
	return nil
}

// reactors lists the async reactors. A new module with a reactor adds it here.
func (d *deps) reactors() []eventstore.Reactor {
	return slices.Concat(d.pushReactors(), []eventstore.Reactor{d.connections.Fetcher(), d.artifacts.Eraser(), d.artifacts.PullRequestVersions(), d.extensions.RemovedRunnerRuns()})
}

// pushReactors: an inbox item that notifies a person also reaches their subscribed browsers, with a pointer and no content.
func (d *deps) pushReactors() []eventstore.Reactor {
	if !d.cfg.Push.Enabled() {
		return nil
	}
	return []eventstore.Reactor{pushapp.NewNotifier(d.push, d.pool, d.cfg.Push.VAPIDPrivateKey,
		pushapp.Options{PublicURL: d.cfg.HTTP.PublicURL, EgressProxy: d.cfg.Push.EgressProxy, Logger: d.logger, HTTPClient: d.o.pushClient, Retries: d.o.pushRetries})}
}

// handlers embeds every module's handlers. A new module adds its httpapi handlers here.
func (d *deps) handlers(system *systemHandlers) apiHandlers {
	// Direct conversations (scope space:<id>) are visible to their participants' units (ADR-0007), inbox items and
	// wake requests (scope actor:<id>) to their recipient's unit (ADR-0005), an agent's policy only to its owner
	// (scope owner:<id>, ADR-0027), the allow-list's change to admins with a person token (scope admins, #860).
	var visibility auth.Visibility = anyScope(d.messaging.CanSeeScope, d.inbox.CanSeeScope, d.asks.CanSeeScope, d.identity.CanSeeScope)
	stream := &eventHandlers{
		events: d.events, wake: d.wake, identity: d.identity, messaging: d.messaging, inbox: d.inbox, connected: d.connections, visibility: visibility, logger: d.logger,
		onStream: func(n int) { d.obs.streams.Add(float64(n)) },
	}
	asksHandlers := askshttp.New(d.asks)
	messagingHandlers := messaginghttp.New(d.messaging)
	return apiHandlers{
		systemHandlers: system, Identity: identityhttp.New(d.identity, loginConfig(d.cfg, d.logger)), Messaging: messagingHandlers, eventHandlers: stream,
		Inbox:         inboxhttp.New(d.inbox, messagingHandlers.MessagesByID, asksHandlers.AsksByMessage, asksHandlers.WakesByItem, messagingHandlers.ScheduledMessagesByID),
		Asks:          asksHandlers,
		adminHandlers: &adminHandlers{events: d.events, identity: d.identity},
		// Thread sessions (#14): which harness session answers a thread for an agent. Their events have the agent's
		// unit as scope (actor:<id>), which inbox.CanSeeScope already lets the unit see.
		Sessions: sessionshttp.New(d.sessions),
		// Agent memory (#84): events scoped actor:<agent id>, so the agent's unit sees them like its sessions.
		Memory: memoryhttp.New(d.memory),
		// Extensions and their commands (ADR-0038, #430): a person's declared catalog (events scoped actor:<user id>) and the queued
		// invocations of its commands (scoped like the thread they run in). The hub never reads or runs extension code.
		Extensions: extensionshttp.New(d.extensions, messagingHandlers.MessagesByID),
		// The "Get started" checklist (#260): a read model of facts other modules' events already hold; the person's
		// own only (events scoped actor:<user id>).
		Onboarding: onboardinghttp.New(d.onboarding),
		// Web Push (#104): a person's browsers, events scoped actor:<user id> (they hold the endpoint and keys).
		Push: pushhttp.New(d.push),
		// Swarms (#175): events scoped actor:<agent id>, so the agent's unit sees them like its sessions.
		Swarms: swarmshttp.New(d.swarms),
		// What agents are doing in a thread (#279): a read model of wake, ask, session and message events, announced
		// with the thread's own scope.
		Activity: activityhttp.New(d.activity),
		// Connections (ADR-0037, #423): the org's GitHub connection and its webhook; events scoped org, inert without a connection.
		Connections: connectionshttp.New(d.connections),
		// Artifacts (ADR-0039, #786): content a thread keeps beside its messages; events carry the metadata, the bytes are in the data directory.
		Artifacts: artifactshttp.New(d.artifacts),
		// Where a thread stands (#364): composed on request from messaging, activity, and asks; no state of its own.
		Overview: overviewhttp.New(d.overview),
		// Work in progress at a glance (#176): derived from sessions, asks, handoffs and thread summaries; no state of its own.
		Work: workhttp.New(workapp.New(workSources(d.identity, d.sessions, d.asks, d.messaging, d.overview), nil)),
	}
}

func (d *deps) server() *Server {
	return &Server{
		cfg: d.cfg, logger: d.logger, pool: d.pool, http: d.http, events: d.events, wake: d.wake, runner: d.runner, asks: d.asks, sessions: d.sessions,
		messaging: d.messaging, identity: d.identity, connections: d.connections, artifacts: d.artifacts, InstanceID: d.instanceID, obs: d.obs,
		reconcileInBackground: !d.o.noReconcileLoop, noScheduledTimer: d.o.noScheduledTimer,
	}
}
