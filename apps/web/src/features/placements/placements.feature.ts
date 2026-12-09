import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { placementActions } from "./actions/placement.action";
import { createPlacementsAdapter, PlacementsAdapterToken } from "./adapters/placements.adapter";
import {
	ChangePlacementDraftCommand,
	changePlacementDraftHandler,
} from "./commands/change-placement-draft.command";
import { ListRunnerPlacementsCommand } from "./commands/list-runner-placements.command";
import {
	createSetRunnerPlacementHandler,
	SetRunnerPlacementCommand,
} from "./commands/set-runner-placement.command";
import { PlacementsService, PlacementsServiceToken } from "./services/placements.service";
import { placementsReducer } from "./store/placements.slice";
import { placementEventTypes } from "./store/placements-events";

/** Wires the placements feature (Settings → My agent → "Where your agent works") into the app container and bus. */
function registerPlacementsFeature(container: Container, bus: CommandBus): void {
	container
		.register(PlacementsAdapterToken, (c) => createPlacementsAdapter(c.resolve(HubApiClientToken)))
		.register(PlacementsServiceToken, (c) => new PlacementsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(PlacementsAdapterToken);
	bus.register(ListRunnerPlacementsCommand, ListRunnerPlacementsCommand.handler(adapter));
	bus.register(SetRunnerPlacementCommand, createSetRunnerPlacementHandler(adapter));
	bus.register(ChangePlacementDraftCommand, changePlacementDraftHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const placementsFeature = defineFeature({
	name: "placements",
	reducers: { placements: placementsReducer },
	eventTypes: placementEventTypes,
	actions: [...placementActions],
	register: ({ container, bus }) => registerPlacementsFeature(container, bus),
});
