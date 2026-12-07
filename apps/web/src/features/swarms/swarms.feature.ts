import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { swarmSettingsActions } from "./actions/swarm-settings.action";
import { swarmTabActions } from "./actions/swarm-tabs.action";
import { createSwarmsAdapter, SwarmsAdapterToken } from "./adapters/swarms.adapter";
import {
	ChangeSwarmSettingsDraftCommand,
	changeSwarmSettingsDraftHandler,
} from "./commands/change-swarm-settings-draft.command";
import { createGetSwarmHandler, GetSwarmCommand } from "./commands/get-swarm.command";
import {
	createGetSwarmSettingsHandler,
	GetSwarmSettingsCommand,
} from "./commands/get-swarm-settings.command";
import { createListSwarmsHandler, ListSwarmsCommand } from "./commands/list-swarms.command";
import {
	createSetSwarmSettingsHandler,
	SetSwarmSettingsCommand,
} from "./commands/set-swarm-settings.command";
import { SwarmsService, SwarmsServiceToken } from "./services/swarms.service";
import { swarmsReducer } from "./store/swarms.slice";
import { swarmsEventTypes } from "./store/swarms-events";

/** Wires the swarms feature (watching a swarm channel, the agent's swarm settings, #191) into the app container and bus. */
function registerSwarmsFeature(container: Container, bus: CommandBus): void {
	container
		.register(SwarmsAdapterToken, (c) => createSwarmsAdapter(c.resolve(HubApiClientToken)))
		.register(SwarmsServiceToken, (c) => new SwarmsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(SwarmsAdapterToken);
	bus.register(GetSwarmCommand, createGetSwarmHandler(adapter));
	bus.register(ListSwarmsCommand, createListSwarmsHandler(adapter));
	bus.register(GetSwarmSettingsCommand, createGetSwarmSettingsHandler(adapter));
	bus.register(SetSwarmSettingsCommand, createSetSwarmSettingsHandler(adapter));
	bus.register(ChangeSwarmSettingsDraftCommand, changeSwarmSettingsDraftHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const swarmsFeature = defineFeature({
	name: "swarms",
	reducers: { swarms: swarmsReducer },
	eventTypes: swarmsEventTypes,
	actions: [...swarmSettingsActions, ...swarmTabActions],
	register: ({ container, bus }) => registerSwarmsFeature(container, bus),
});
