// Composition root: the one place that knows every adapter, middleware and feature. Wiring order matters: the store
// first (the bus and the event stream dispatch into it), then core registrations, then features.
import { ActionRegistry, ActionRegistryToken } from "@/core/actions/action-registry";
import {
	createSseEventStreamAdapter,
	EventStreamAdapterToken,
} from "@/core/adapters/event-stream.adapter";
import { createHubApiClient, HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { createStorageAdapter, StorageAdapterToken } from "@/core/adapters/storage.adapter";
import { CommandBus, CommandBusToken, type Middleware } from "@/core/commands/command-bus";
import { EndViewScopeCommand, endViewScopeHandler } from "@/core/commands/end-view-scope.command";
import { createNavigateHandler, NavigateCommand } from "@/core/commands/navigate.command";
import {
	PublishActionContextCommand,
	publishActionContextHandler,
} from "@/core/commands/publish-action-context.command";
import { SettleRequestCommand, settleRequestHandler } from "@/core/commands/settle-request.command";
import { StartRequestCommand, startRequestHandler } from "@/core/commands/start-request.command";
import { Container } from "@/core/di/container";
import { createCommandLogMiddleware } from "@/core/middleware/command-log.middleware";
import { createIdempotencyMiddleware } from "@/core/middleware/idempotency.middleware";
import { createProblemMiddleware } from "@/core/middleware/problem.middleware";
import { ActionService, ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeService, ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { agentEventTypes, registerAgentFeature } from "@/features/agent";
import { channelEventTypes, registerChannelsFeature } from "@/features/channels";
import { chatEventTypes, registerChatFeature, threadActions } from "@/features/chat";
import { commandCentreActions, registerCommandCentreFeature } from "@/features/command-centre";
import { registerHandoffsFeature } from "@/features/handoffs";
import { askActions, inboxEventTypes, registerInboxFeature } from "@/features/inbox";
import { registerNoticesFeature } from "@/features/notices";
import { registerNotificationsFeature } from "@/features/notifications";
import { profilesEventTypes, registerProfilesFeature } from "@/features/profiles";
import { registerServerInfoFeature } from "@/features/server-info";
import { registerSessionFeature } from "@/features/session";
import { navigationActions } from "@/features/shell";
import { registerSwarmsFeature, swarmsEventTypes } from "@/features/swarms";
import { registerTasksFeature, tasksEventTypes } from "@/features/tasks";
import { registerWorkFeature, subAgentActions, workEventTypes } from "@/features/work";
import { createAppRouter } from "./router";
import { createAppStore } from "./store";

export function bootstrapApp() {
	const store = createAppStore();
	const router = createAppRouter();
	// Every action, registered once: a duplicate id or two actions on the same keys throw here, at startup.
	const registry = new ActionRegistry().register(
		...navigationActions,
		...commandCentreActions,
		...threadActions,
		...askActions,
		...subAgentActions,
	);

	const middleware: Middleware[] = [
		createIdempotencyMiddleware(),
		createProblemMiddleware(store.dispatch),
	];
	if (import.meta.env.DEV) {
		middleware.unshift(createCommandLogMiddleware((entry) => console.debug("[command]", entry)));
	}
	const bus = new CommandBus(store.dispatch, middleware);

	const container = new Container()
		.registerValue(CommandBusToken, bus)
		.registerValue(ActionRegistryToken, registry)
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
					...swarmsEventTypes,
					...tasksEventTypes,
					...workEventTypes,
				],
			}),
		)
		.register(StorageAdapterToken, () => createStorageAdapter())
		.register(ViewScopeServiceToken, (c) => new ViewScopeService(c.resolve(CommandBusToken)));
	bus
		.register(StartRequestCommand, startRequestHandler)
		.register(SettleRequestCommand, settleRequestHandler)
		.register(EndViewScopeCommand, endViewScopeHandler)
		.register(PublishActionContextCommand, publishActionContextHandler)
		.register(
			NavigateCommand,
			createNavigateHandler((path) => void router.navigate({ href: path })),
		);

	registerServerInfoFeature(container, bus);
	registerNoticesFeature(container, bus);
	// The session starts the event stream once bootstrap says where to resume (get_bootstrap → seq).
	registerSessionFeature(container, bus);
	registerChannelsFeature(container, bus);
	registerInboxFeature(container, bus);
	registerChatFeature(container, bus);
	registerAgentFeature(container, bus);
	registerProfilesFeature(container, bus);
	registerSwarmsFeature(container, bus);
	registerHandoffsFeature(container, bus);
	registerTasksFeature(container, bus);
	registerWorkFeature(container, bus);
	registerCommandCentreFeature(container, bus, registry);
	registerNotificationsFeature(container, bus, (path) => void router.navigate({ href: path }));

	return { store, container, router };
}
