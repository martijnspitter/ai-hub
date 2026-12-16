package server

import (
	"context"
	"slices"

	activityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/app"
	activitystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/store"
	artifactsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/store"
	asksapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/app"
	asksstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	connectionsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	extensionsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/store"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identitystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	inboxstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/store"
	memorystore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/store"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messagingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	onboardingstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/store"
	overviewstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/store"
	pushstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/store"
	sessionsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/store"
	swarmsstore "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
)

// Phase 1, stores: the event store with every module's projectors, in-transaction policies and upcasters. Nothing
// here needs a service; policies read other modules through their Tx* ports.

// projectors lists every module's projectors. A new module adds its store.Projectors() here.
func projectors() []eventstore.Projector {
	return slices.Concat(
		identitystore.Projectors(), messagingstore.Projectors(), inboxstore.Projectors(), asksstore.Projectors(),
		sessionsstore.Projectors(), memorystore.Projectors(), overviewstore.Projectors(), swarmsstore.Projectors(), onboardingstore.Projectors(),
		activitystore.Projectors(), pushstore.Projectors(), connectionsstore.Projectors(), extensionsstore.Projectors(), artifactsstore.Projectors(),
	)
}

// policies lists the in-transaction policies. A new module with a policy adds it here.
//
// A posted message creates inbox items for whoever it needs (#10), an ask's question for the people asked (#12).
// Deleting an ask's question cancels the ask (#117). An item in an agent's inbox gets its wake decision (#155).
func policies() []eventstore.Policy {
	return []eventstore.Policy{
		inboxapp.NewPolicy(messagingapp.TxThreads{}, identityapp.TxActors{}, asksapp.TxAsks{}),
		asksapp.NewPolicy(asksapp.TxDeps{Threads: messagingapp.TxThreads{}, Items: inboxapp.TxItems{}, Actors: identityapp.TxActors{}}),
		// Every change of what an agent does in a thread is announced to the thread's own scope (#279).
		activityapp.NewPolicy(messagingapp.TxThreads{}, identityapp.TxActors{}),
		// A new message reopens a closed or archived thread (#287).
		messagingapp.ReopenPolicy{},
		// What a delivery changes in a pull request or issue a thread references is told to the thread's readers, as an
		// event line and a change (ADR-0037, #423).
		connectionsapp.NewPolicy(messagingapp.TxThreads{}),
	}
}

func (d *deps) wireStores(ctx context.Context) error {
	d.events = eventstore.New(d.pool, eventstore.Options{
		Guard:      secretguard.Guard{},
		Clock:      d.o.clock,
		Projectors: projectors(),
		Policies:   policies(),
		Upcasters:  inboxstore.Upcasters(),
		Logger:     d.logger,
		OnAppend:   func(n int) { d.obs.appended.Add(float64(n)) },
	})
	if err := backfillOnboarding(ctx, d.pool, d.events); err != nil {
		return err
	}
	return backfillLinkedItems(ctx, d.pool, d.events)
}
