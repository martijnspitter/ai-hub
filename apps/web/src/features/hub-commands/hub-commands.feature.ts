import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { hubCommandsActions } from "./actions/hub-commands.action";
import { createHubCommandsAdapter, HubCommandsAdapterToken } from "./adapters/hub-commands.adapter";
import {
	ChangeWithdrawalCommand,
	changeWithdrawalHandler,
} from "./commands/change-withdrawal.command";
import { ListHubExtensionPeopleCommand } from "./commands/list-hub-extension-people.command";
import { ListHubExtensionsCommand } from "./commands/list-hub-extensions.command";
import {
	createSetCommandEnabledHandler,
	SetCommandEnabledCommand,
} from "./commands/set-command-enabled.command";
import {
	createWithdrawExtensionHandler,
	WithdrawExtensionCommand,
} from "./commands/withdraw-extension.command";
import { HubCommandsService, HubCommandsServiceToken } from "./services/hub-commands.service";
import { hubCommandsReducer } from "./store/hub-commands.slice";
import { hubCommandsEventTypes } from "./store/hub-commands-events";

/** Wires the hub-commands feature (Settings → Hub → Commands, #738) into the app container and bus. */
function registerHubCommandsFeature(container: Container, bus: CommandBus): void {
	container
		.register(HubCommandsAdapterToken, (c) =>
			createHubCommandsAdapter(c.resolve(HubApiClientToken)),
		)
		.register(HubCommandsServiceToken, (c) => new HubCommandsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(HubCommandsAdapterToken);
	bus
		.register(ListHubExtensionsCommand, ListHubExtensionsCommand.handler(adapter))
		.register(ListHubExtensionPeopleCommand, ListHubExtensionPeopleCommand.handler(adapter))
		.register(SetCommandEnabledCommand, createSetCommandEnabledHandler(adapter))
		.register(WithdrawExtensionCommand, createWithdrawExtensionHandler(adapter))
		.register(ChangeWithdrawalCommand, changeWithdrawalHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const hubCommandsFeature = defineFeature({
	name: "hub-commands",
	reducers: { hubCommands: hubCommandsReducer },
	eventTypes: hubCommandsEventTypes,
	actions: [...hubCommandsActions],
	register: ({ container, bus }) => registerHubCommandsFeature(container, bus),
});
