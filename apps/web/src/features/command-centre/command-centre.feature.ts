import type { ActionRegistry } from "@/core/actions/action-registry";
import { CommandViewRegistryToken } from "@/core/actions/command-view";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ActionServiceToken } from "@/core/services/action.service";
import { commandCentreActions } from "./actions/command-centre.action";
import {
	ChangeCommandCentreCommand,
	createChangeCommandCentreHandler,
} from "./commands/change-command-centre.command";
import { createOpenCommandViewHandler } from "./commands/open-command-view.command";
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
	const stamp = {
		now: () => Date.now(),
		resumable: () =>
			container
				.resolve(CommandViewRegistryToken)
				.all()
				.filter((view) => view.resumable === true)
				.map((view) => view.id),
	};
	bus
		.register(ChangeCommandCentreCommand, createChangeCommandCentreHandler(stamp))
		.register(RememberRecentCommand, rememberRecentHandler)
		.register(OpenCommandViewCommand, createOpenCommandViewHandler(stamp));
}

/** The feature, as `app/features.ts` lists it. */
export const commandCentreFeature = defineFeature({
	name: "command-centre",
	reducers: { commandCentre: commandCentreReducer },
	actions: [...commandCentreActions],
	register: ({ container, bus, registry }) =>
		registerCommandCentreFeature(container, bus, registry),
});
