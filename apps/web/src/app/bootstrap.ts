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
import { createSignOutHooks, SignOutHooksToken } from "@/core/adapters/sign-out-hooks.adapter";
import { createStorageAdapter, StorageAdapterToken } from "@/core/adapters/storage.adapter";
import { createUiPrefsAdapter, UiPrefsAdapterToken } from "@/core/adapters/ui-prefs.adapter";
import {
	startViewportAdapter,
	startVisibleHeightAdapter,
	startWideViewportAdapter,
} from "@/core/adapters/viewport.adapter";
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
import { StartRequestCommand, startRequestHandler } from "@/core/commands/start-request.command";
import {
	createThenOpenMiddleware,
	ThenOpenRegistry,
	ThenOpenRegistryToken,
} from "@/core/commands/then-open";
import {
	createLoadUiPrefsHandler,
	createShowChannelThreadsHandler,
	createToggleSectionHandler,
	createToggleStarHandler,
	LoadUiPrefsCommand,
	ShowChannelThreadsCommand,
	ToggleSectionCommand,
	ToggleStarCommand,
} from "@/core/commands/ui-prefs.command";
import { Container } from "@/core/di/container";
import type { FeatureContext } from "@/core/di/feature";
import { createCommandLogMiddleware } from "@/core/middleware/command-log.middleware";
import { createIdempotencyMiddleware } from "@/core/middleware/idempotency.middleware";
import { createProblemMiddleware } from "@/core/middleware/problem.middleware";
import { createSettleMiddleware } from "@/core/middleware/settle.middleware";
import { ActionService, ActionServiceToken } from "@/core/services/action.service";
import { SelectionService, SelectionServiceToken } from "@/core/services/selection.service";
import { UiPrefsService, UiPrefsServiceToken } from "@/core/services/ui-prefs.service";
import { ViewScopeService, ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { features } from "./features";
import { createAppRouter } from "./router";
import { createAppStore } from "./store";

export function bootstrapApp() {
	const store = createAppStore();
	const router = createAppRouter();
	// Whether the person is looking at the app (an open thread reads what arrives only while they are).
	startAppViewAdapter(store.dispatch);
	// Whether the viewport is narrow (a phone): the shell swaps its sidebar for a drawer (docs/design/04 §10a).
	startViewportAdapter(store.dispatch);
	// Whether a side panel fits beside the page (`xl`): its toggle hides it there and opens a sheet below.
	startWideViewportAdapter(store.dispatch);
	startVisibleHeightAdapter(document.documentElement.style);
	// Every action, registered once: a duplicate id or two actions on the same keys throw here, at startup.
	const registry = new ActionRegistry().register(
		...features.flatMap((feature) => feature.actions ?? []),
	);

	// Every view of the command centre's drill-down (#403), registered once by the feature that owns it.
	const commandViews = new CommandViewRegistry().register(
		...features.flatMap((feature) => feature.commandViews ?? []),
	);

	// Where "run this command, then open the result" leads, filled by the features (`core/commands/then-open.ts`).
	const thenOpen = new ThenOpenRegistry();
	const middleware: Middleware[] = [
		createIdempotencyMiddleware(),
		createSettleMiddleware(
			store.dispatch,
			Object.assign({}, ...features.map((feature) => feature.settlers ?? {})),
		),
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
				eventTypes: features.flatMap((feature) => feature.eventTypes ?? []),
			}),
		)
		.register(StorageAdapterToken, () => createStorageAdapter())
		.register(SignOutHooksToken, () => createSignOutHooks())
		.register(UiPrefsAdapterToken, (c) => createUiPrefsAdapter(c.resolve(StorageAdapterToken)))
		.register(UiPrefsServiceToken, (c) => new UiPrefsService(c.resolve(CommandBusToken)))
		.register(SelectionServiceToken, (c) => new SelectionService(c.resolve(CommandBusToken)))
		.register(ViewScopeServiceToken, (c) => new ViewScopeService(c.resolve(CommandBusToken)));
	bus
		.register(StartRequestCommand, startRequestHandler)
		.register(SettleRequestCommand, settleRequestHandler)
		.register(EndViewScopeCommand, endViewScopeHandler)
		.register(PublishActionContextCommand, publishActionContextHandler)
		.register(ChangeSelectionCommand, changeSelectionHandler)
		.register(ChangeDrawerCommand, changeDrawerHandler)
		.register(LoadUiPrefsCommand, createLoadUiPrefsHandler(container.resolve(UiPrefsAdapterToken)))
		.register(ToggleStarCommand, createToggleStarHandler(container.resolve(UiPrefsAdapterToken)))
		.register(
			ToggleSectionCommand,
			createToggleSectionHandler(container.resolve(UiPrefsAdapterToken)),
		)
		.register(
			ShowChannelThreadsCommand,
			createShowChannelThreadsHandler(container.resolve(UiPrefsAdapterToken)),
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

	// Every feature wires itself, in the order of `features.ts` (where order matters it says so there).
	const context: FeatureContext = {
		container,
		bus,
		registry,
		thenOpen,
		currentPath: () => router.state.location.href,
		// A clicked notification opens its thread like any link does: through the nav.open action.
		openPath: (path) =>
			void container.resolve(ActionServiceToken).runById("nav.open", contextOf({ path })),
	};
	for (const feature of features) {
		feature.register?.(context);
	}
	// The workshop's drill-down demos, where the workshop is (the dev server and the e2e build), loaded with it.
	if (import.meta.env.DEV || import.meta.env.VITE_WORKSHOP) {
		void import("@/features/workshop").then(({ registerWorkshopFeature, workshopCommandViews }) => {
			registerWorkshopFeature(container);
			commandViews.register(...workshopCommandViews);
		});
	}
	return { store, container, router };
}
