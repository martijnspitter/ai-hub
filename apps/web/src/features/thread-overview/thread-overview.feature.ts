import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	createThreadOverviewAdapter,
	ThreadOverviewAdapterToken,
} from "./adapters/thread-overview.adapter";
import {
	ChangeActivityLimitCommand,
	createChangeActivityLimitHandler,
} from "./commands/change-activity-limit.command";
import {
	createGetThreadOverviewHandler,
	GetThreadOverviewCommand,
} from "./commands/get-thread-overview.command";
import {
	ThreadOverviewService,
	ThreadOverviewServiceToken,
} from "./services/thread-overview.service";
import { threadOverviewReducer } from "./store/thread-overview.slice";
import { threadOverviewEventTypes } from "./store/thread-overview-events";

/** Wires the thread overview (what the thread panel shows, #390) into the app container and bus. */
function registerThreadOverviewFeature(container: Container, bus: CommandBus): void {
	container
		.register(ThreadOverviewAdapterToken, (c) =>
			createThreadOverviewAdapter(c.resolve(HubApiClientToken)),
		)
		.register(
			ThreadOverviewServiceToken,
			(c) =>
				new ThreadOverviewService(c.resolve(CommandBusToken), c.resolve(ViewScopeServiceToken)),
		);
	bus.register(
		GetThreadOverviewCommand,
		createGetThreadOverviewHandler(container.resolve(ThreadOverviewAdapterToken)),
	);
	bus.register(ChangeActivityLimitCommand, createChangeActivityLimitHandler());
}

/** The feature, as `app/features.ts` lists it. */
export const threadOverviewFeature = defineFeature({
	name: "thread-overview",
	reducers: { threadOverview: threadOverviewReducer },
	eventTypes: threadOverviewEventTypes,
	register: ({ container, bus }) => registerThreadOverviewFeature(container, bus),
});
