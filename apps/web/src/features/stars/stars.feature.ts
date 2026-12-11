import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { UiPrefsAdapterToken } from "@/core/adapters/ui-prefs.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { starActions } from "./actions/star.action";
import { createStarsAdapter, StarsAdapterToken } from "./adapters/stars.adapter";
import {
	createSetChannelStarHandler,
	SetChannelStarCommand,
} from "./commands/set-channel-star.command";
import {
	createSetDirectConversationStarHandler,
	SetDirectConversationStarCommand,
} from "./commands/set-direct-conversation-star.command";
import {
	createTakeLocalStarsHandler,
	TakeLocalStarsCommand,
} from "./commands/take-local-stars.command";
import { StarsService, StarsServiceToken } from "./services/stars.service";
import { starSettlers } from "./store/star-settlers";
import { starsReducer } from "./store/stars.slice";
import { starsEventTypes } from "./store/stars-events";

function registerStarsFeature(container: Container, bus: CommandBus): void {
	container
		.register(StarsAdapterToken, (c) => createStarsAdapter(c.resolve(HubApiClientToken)))
		.register(StarsServiceToken, (c) => new StarsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(StarsAdapterToken);
	bus
		.register(SetChannelStarCommand, createSetChannelStarHandler(adapter))
		.register(SetDirectConversationStarCommand, createSetDirectConversationStarHandler(adapter))
		.register(
			TakeLocalStarsCommand,
			createTakeLocalStarsHandler(container.resolve(UiPrefsAdapterToken)),
		);
}

/** The feature, as `app/features.ts` lists it. */
export const starsFeature = defineFeature({
	name: "stars",
	reducers: { stars: starsReducer },
	eventTypes: starsEventTypes,
	actions: [...starActions],
	settlers: starSettlers,
	register: ({ container, bus }) => registerStarsFeature(container, bus),
});
