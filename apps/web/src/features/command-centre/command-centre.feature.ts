import type { ActionRegistry } from "@/core/actions/action-registry";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ActionServiceToken } from "@/core/services/action.service";
import { commandCentreActions } from "./actions/command-centre.action";
import {
	ChangeCommandCentreCommand,
	changeCommandCentreHandler,
} from "./commands/change-command-centre.command";
import { openCommandViewHandler } from "./commands/open-command-view.command";
import { RememberRecentCommand, rememberRecentHandler } from "./commands/remember-recent.command";
import { CommandCentreService, CommandCentreServiceToken } from "./services/command-centre.service";
import { commandCentreReducer } from "./store/command-centre.slice";

/** Wires the feature's service and command handlers into the app container and bus. */
function registerCommandCentreFeature(
	container: Container,
	bus: CommandBus,
	registry: ActionRegistry,
): void {
	container.register(
		CommandCentreServiceToken,
		(c) =>
			new CommandCentreService(c.resolve(CommandBusToken), registry, c.resolve(ActionServiceToken)),
	);
	bus
		.register(ChangeCommandCentreCommand, changeCommandCentreHandler)
		.register(RememberRecentCommand, rememberRecentHandler)
		.register(OpenCommandViewCommand, openCommandViewHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const commandCentreFeature = defineFeature({
	name: "command-centre",
	reducers: { commandCentre: commandCentreReducer },
	actions: [...commandCentreActions],
	register: ({ container, bus, registry }) =>
		registerCommandCentreFeature(container, bus, registry),
});
