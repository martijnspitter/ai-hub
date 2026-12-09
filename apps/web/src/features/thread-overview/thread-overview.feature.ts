import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { UiPrefsAdapterToken } from "@/core/adapters/ui-prefs.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { overviewActions } from "./actions/overview.action";
import {
	createThreadOverviewAdapter,
	ThreadOverviewAdapterToken,
} from "./adapters/thread-overview.adapter";
import {
	ChangeActivityLimitCommand,
	createChangeActivityLimitHandler,
} from "./commands/change-activity-limit.command";
import { GetThreadOverviewCommand } from "./commands/get-thread-overview.command";
import {
	createToggleOverviewSectionsHandler,
	ToggleOverviewSectionsCommand,
} from "./commands/toggle-overview-sections.command";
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
		GetThreadOverviewCommand.handler(container.resolve(ThreadOverviewAdapterToken)),
	);
	bus.register(ChangeActivityLimitCommand, createChangeActivityLimitHandler());
	bus.register(
		ToggleOverviewSectionsCommand,
		createToggleOverviewSectionsHandler(container.resolve(UiPrefsAdapterToken)),
	);
}

/** The feature, as `app/features.ts` lists it. */
export const threadOverviewFeature = defineFeature({
	name: "thread-overview",
	actions: [...overviewActions],
	reducers: { threadOverview: threadOverviewReducer },
	eventTypes: [...threadOverviewEventTypes, "thread.linked_item_changed", "thread.issue_unlinked"],
	register: ({ container, bus }) => registerThreadOverviewFeature(container, bus),
});
