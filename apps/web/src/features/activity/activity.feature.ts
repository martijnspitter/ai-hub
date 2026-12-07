import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ActivityAdapterToken, createActivityAdapter } from "./adapters/activity.adapter";
import {
	createGetThreadActivityHandler,
	GetThreadActivityCommand,
} from "./commands/get-thread-activity.command";
import { ActivityService, ActivityServiceToken } from "./services/activity.service";
import { activityReducer } from "./store/activity.slice";
import { activityEventTypes } from "./store/activity-events";

/** Wires the activity feature (what agents are doing in a thread, #279) into the app container and bus. */
function registerActivityFeature(container: Container, bus: CommandBus): void {
	container
		.register(ActivityAdapterToken, (c) => createActivityAdapter(c.resolve(HubApiClientToken)))
		.register(ActivityServiceToken, (c) => new ActivityService(c.resolve(CommandBusToken)));
	bus.register(
		GetThreadActivityCommand,
		createGetThreadActivityHandler(container.resolve(ActivityAdapterToken)),
	);
}

/** The feature, as `app/features.ts` lists it. */
export const activityFeature = defineFeature({
	name: "activity",
	reducers: { activity: activityReducer },
	eventTypes: activityEventTypes,
	register: ({ container, bus }) => registerActivityFeature(container, bus),
});
