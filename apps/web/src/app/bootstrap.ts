// Composition root: the one place that knows every adapter, middleware and feature. Wiring order matters: the store
// first (the bus and the event stream dispatch into it), then core registrations, then features.
import { contextOf } from "@/core/actions/action";
import { ActionRegistry, ActionRegistryToken } from "@/core/actions/action-registry";
import { CommandViewRegistry, CommandViewRegistryToken } from "@/core/actions/command-view";
import { startAppViewAdapter } from "@/core/adapters/app-view.adapter";
import { createClipboardAdapter } from "@/core/adapters/clipboard.adapter";
import {
	createSseEventStreamAdapter,
	EventStreamAdapterToken,
} from "@/core/adapters/event-stream.adapter";
import { createHubApiClient, HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { createReloadAdapter } from "@/core/adapters/reload.adapter";
import {
	createSidebarPrefsAdapter,
	SidebarPrefsAdapterToken,
} from "@/core/adapters/sidebar-prefs.adapter";
import { createSignOutHooks, SignOutHooksToken } from "@/core/adapters/sign-out-hooks.adapter";
import { createStorageAdapter, StorageAdapterToken } from "@/core/adapters/storage.adapter";
import { startViewportAdapter, startVisibleHeightAdapter } from "@/core/adapters/viewport.adapter";
import { createWindowAdapter } from "@/core/adapters/window.adapter";
import { ChangeDrawerCommand, changeDrawerHandler } from "@/core/commands/change-drawer.command";
import {
	ChangeSelectionCommand,
	changeSelectionHandler,
} from "@/core/commands/change-selection.command";
import { CommandBus, CommandBusToken, type Middleware } from "@/core/commands/command-bus";
import { CopyTextCommand, createCopyTextHandler } from "@/core/commands/copy-text.command";
import { EndViewScopeCommand, endViewScopeHandler } from "@/core/commands/end-view-scope.command";
import { createNavigateHandler, NavigateCommand } from "@/core/commands/navigate.command";
import { createOpenLinkHandler, OpenLinkCommand } from "@/core/commands/open-link.command";
import {
	PublishActionContextCommand,
	publishActionContextHandler,
} from "@/core/commands/publish-action-context.command";
import { createReloadAppHandler, ReloadAppCommand } from "@/core/commands/reload-app.command";
import { SettleRequestCommand, settleRequestHandler } from "@/core/commands/settle-request.command";
import {
	createLoadSidebarPrefsHandler,
	createToggleSectionHandler,
	createToggleStarHandler,
	LoadSidebarPrefsCommand,
	ToggleSectionCommand,
	ToggleStarCommand,
} from "@/core/commands/sidebar.command";
import { StartRequestCommand, startRequestHandler } from "@/core/commands/start-request.command";
import {
	createThenOpenMiddleware,
	ThenOpenRegistry,
	ThenOpenRegistryToken,
} from "@/core/commands/then-open";
import { Container } from "@/core/di/container";
import { createCommandLogMiddleware } from "@/core/middleware/command-log.middleware";
import { createIdempotencyMiddleware } from "@/core/middleware/idempotency.middleware";
import { createProblemMiddleware } from "@/core/middleware/problem.middleware";
import { createSettleMiddleware } from "@/core/middleware/settle.middleware";
import { ActionService, ActionServiceToken } from "@/core/services/action.service";
import { SelectionService, SelectionServiceToken } from "@/core/services/selection.service";
import { SidebarService, SidebarServiceToken } from "@/core/services/sidebar.service";
import { ViewScopeService, ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { activityEventTypes, registerActivityFeature } from "@/features/activity";
import {
	agentEventTypes,
	grantActions,
	grantsCommandView,
	registerAgentFeature,
	sessionTailActions,
} from "@/features/agent";
import { registerAuditFeature } from "@/features/audit";
import {
	channelActions,
	channelEventTypes,
	notifyActions,
	reactionActions,
	registerChannelsFeature,
	threadStateActions,
} from "@/features/channels";

import {
	channelListActions,
	channelsCommandView,
	chatEventTypes,
	composerActions,
	directCommandView,
	messageActions,
	pendingMessageSettlers,
	registerChatFeature,
	threadActions,
} from "@/features/chat";
import { commandCentreActions, registerCommandCentreFeature } from "@/features/command-centre";
import {
	handoffActions,
	handoffAgentCommandView,
	registerHandoffsFeature,
} from "@/features/handoffs";
import { askActions, inboxActions, inboxEventTypes, registerInboxFeature } from "@/features/inbox";
import { noticeActions, registerNoticesFeature } from "@/features/notices";
import {
	notificationsActions,
	pushActions,
	registerNotificationsFeature,
} from "@/features/notifications";
import {
	onboardingActions,
	onboardingEventTypes,
	registerOnboardingFeature,
} from "@/features/onboarding";
import {
	agentsActions,
	profileActions,
	profilesEventTypes,
	registerProfilesFeature,
} from "@/features/profiles";
import {
	channelRepoCommandView,
	composerRepoCommandView,
	registerReposFeature,
} from "@/features/repos";
import { registerSearchFeature, searchActions, searchCommandView } from "@/features/search";
import { registerServerInfoFeature } from "@/features/server-info";
import { accountActions, registerSessionFeature, sessionEventTypes } from "@/features/session";
import { registerSettingsFeature, settingsActions } from "@/features/settings";
import {
	appActions,
	clipboardActions,
	drawerActions,
	linkActions,
	listActions,
	navigationActions,
	sidebarActions,
} from "@/features/shell";
import {
	registerSwarmsFeature,
	swarmSettingsActions,
	swarmsEventTypes,
	swarmTabActions,
} from "@/features/swarms";
import { registerThemeFeature, themeActions } from "@/features/theme";
import {
	registerThreadOverviewFeature,
	threadOverviewEventTypes,
} from "@/features/thread-overview";
import { registerUsageFeature, usageEventTypes } from "@/features/usage";
import {
	registerWorkFeature,
	sessionsToStopCommandView,
	subAgentActions,
	subAgentsToStopCommandView,
	workEventTypes,
	workSessionActions,
} from "@/features/work";
import { createAppRouter } from "./router";
import { createAppStore } from "./store";

export function bootstrapApp() {
	const store = createAppStore();
	const router = createAppRouter();
	// Whether the person is looking at the app (an open thread reads what arrives only while they are).
	startAppViewAdapter(store.dispatch);
	// Whether the viewport is narrow (a phone): the shell swaps its sidebar for a drawer (docs/design/04 §10a).
	startViewportAdapter(store.dispatch);
	startVisibleHeightAdapter(document.documentElement.style);
	// Every action, registered once: a duplicate id or two actions on the same keys throw here, at startup.
	const registry = new ActionRegistry().register(
		...appActions,
		...navigationActions,
		...sidebarActions,
		...drawerActions,
		...clipboardActions,
		...linkActions,
		...channelActions,
		...composerActions,
		...messageActions,
		...handoffActions,
		...searchActions,
		...profileActions,
		...agentsActions,
		...swarmSettingsActions,
		...swarmTabActions,
		...grantActions,
		...sessionTailActions,
		...workSessionActions,
		...notificationsActions,
		...pushActions,
		...themeActions,
		...accountActions,
		...settingsActions,
		...noticeActions,
		...inboxActions,
		...commandCentreActions,
		...threadActions,
		...channelListActions,
		...threadStateActions,
		...reactionActions,
		...notifyActions,
		...listActions,
		...askActions,
		...onboardingActions,
		...subAgentActions,
	);

	// Every view of the command centre's drill-down (#403), registered once by the feature that owns it.
	const commandViews = new CommandViewRegistry().register(
		searchCommandView,
		directCommandView,
		channelsCommandView,
		handoffAgentCommandView,
		channelRepoCommandView,
		composerRepoCommandView,
		sessionsToStopCommandView,
		subAgentsToStopCommandView,
		grantsCommandView,
	);

	// Where "run this command, then open the result" leads, filled by the features (`core/commands/then-open.ts`).
	const thenOpen = new ThenOpenRegistry();
	const middleware: Middleware[] = [
		createIdempotencyMiddleware(),
		createSettleMiddleware(store.dispatch, pendingMessageSettlers),
		createThenOpenMiddleware(thenOpen, (command) => bus.execute(command)),
		createProblemMiddleware(store.dispatch),
	];
	if (import.meta.env.DEV) {
		middleware.unshift(createCommandLogMiddleware((entry) => console.debug("[command]", entry)));
	}
	if (import.meta.env.VITE_COMMAND_SPY) {
		// The e2e build records the type of every command that ran (never payloads) for tests to assert on.
		const spied: string[] = [];
		(window as unknown as { __hubCommands: string[] }).__hubCommands = spied;
		middleware.unshift(createCommandLogMiddleware((entry) => spied.push(entry.type)));
	}
	const bus: CommandBus = new CommandBus(store.dispatch, middleware);

	const container = new Container()
		.registerValue(CommandBusToken, bus)
		.registerValue(ThenOpenRegistryToken, thenOpen)
		.registerValue(ActionRegistryToken, registry)
		.registerValue(CommandViewRegistryToken, commandViews)
		.register(ActionServiceToken, (c) => new ActionService(c.resolve(CommandBusToken), registry))
		.register(HubApiClientToken, () => createHubApiClient({}))
		.register(EventStreamAdapterToken, () =>
			createSseEventStreamAdapter({
				dispatch: store.dispatch,
				eventTypes: [
					...channelEventTypes,
					...chatEventTypes,
					...inboxEventTypes,
					...agentEventTypes,
					...profilesEventTypes,
					...sessionEventTypes,
					...swarmsEventTypes,
					...activityEventTypes,
					...threadOverviewEventTypes,
					...onboardingEventTypes,
					...workEventTypes,
					...usageEventTypes,
				],
			}),
		)
		.register(StorageAdapterToken, () => createStorageAdapter())
		.register(SignOutHooksToken, () => createSignOutHooks())
		.register(SidebarPrefsAdapterToken, (c) =>
			createSidebarPrefsAdapter(c.resolve(StorageAdapterToken)),
		)
		.register(SidebarServiceToken, (c) => new SidebarService(c.resolve(CommandBusToken)))
		.register(SelectionServiceToken, (c) => new SelectionService(c.resolve(CommandBusToken)))
		.register(ViewScopeServiceToken, (c) => new ViewScopeService(c.resolve(CommandBusToken)));
	bus
		.register(StartRequestCommand, startRequestHandler)
		.register(SettleRequestCommand, settleRequestHandler)
		.register(EndViewScopeCommand, endViewScopeHandler)
		.register(PublishActionContextCommand, publishActionContextHandler)
		.register(ChangeSelectionCommand, changeSelectionHandler)
		.register(ChangeDrawerCommand, changeDrawerHandler)
		.register(
			LoadSidebarPrefsCommand,
			createLoadSidebarPrefsHandler(container.resolve(SidebarPrefsAdapterToken)),
		)
		.register(
			ToggleStarCommand,
			createToggleStarHandler(container.resolve(SidebarPrefsAdapterToken)),
		)
		.register(
			ToggleSectionCommand,
			createToggleSectionHandler(container.resolve(SidebarPrefsAdapterToken)),
		)
		.register(CopyTextCommand, createCopyTextHandler(createClipboardAdapter()))
		.register(OpenLinkCommand, createOpenLinkHandler(createWindowAdapter()))
		.register(ReloadAppCommand, createReloadAppHandler(createReloadAdapter()))
		.register(
			NavigateCommand,
			createNavigateHandler((path, replace) => void router.navigate({ href: path, replace })),
		);

	// A phone opens on the inbox, not on work in progress (#292): only the page it was opened on, never a later visit.
	if (store.getState().layout.narrow && window.location.pathname === "/") {
		void bus.execute(NavigateCommand({ path: "/inbox", replace: true }));
	}

	registerServerInfoFeature(container, bus);
	registerNoticesFeature(bus);
	// The session starts the event stream once bootstrap says where to resume (get_bootstrap → seq).
	registerSessionFeature(container, bus);
	registerChannelsFeature(container, bus);
	registerInboxFeature(container, bus);
	registerChatFeature(container, bus);
	registerAgentFeature(container, bus);
	registerProfilesFeature(container, bus);
	registerSwarmsFeature(container, bus);
	registerHandoffsFeature(container, bus);
	registerReposFeature(container, bus);
	registerSearchFeature(container, bus);
	registerActivityFeature(container, bus);
	registerThreadOverviewFeature(container, bus);
	registerUsageFeature(container, bus);
	registerAuditFeature(container, bus);
	registerWorkFeature(container, bus);
	registerOnboardingFeature(container, bus);
	registerThemeFeature(container, bus);
	registerSettingsFeature(bus, thenOpen, () => router.state.location.href);
	registerCommandCentreFeature(container, bus, registry);
	// The workshop's drill-down demos, where the workshop is (the dev server and the e2e build), loaded with it.
	if (import.meta.env.DEV || import.meta.env.VITE_WORKSHOP) {
		void import("@/features/workshop").then(({ registerWorkshopFeature, workshopCommandViews }) => {
			registerWorkshopFeature(container);
			commandViews.register(...workshopCommandViews);
		});
	}
	// A clicked notification opens its thread like any link does: through the nav.open action.
	const actions = container.resolve(ActionServiceToken);
	registerNotificationsFeature(
		container,
		bus,
		(path) => void actions.runById("nav.open", contextOf({ path })),
	);

	return { store, container, router };
}
