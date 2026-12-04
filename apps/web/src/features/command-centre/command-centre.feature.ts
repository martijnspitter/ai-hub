import type { ActionRegistry } from "@/core/actions/action-registry";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { ActionServiceToken } from "@/core/services/action.service";
import {
	ChangeCommandCentreCommand,
	changeCommandCentreHandler,
} from "./commands/change-command-centre.command";
import { RememberRecentCommand, rememberRecentHandler } from "./commands/remember-recent.command";
import { CommandCentreService, CommandCentreServiceToken } from "./services/command-centre.service";

/** Wires the feature's service and command handlers into the app container and bus. */
export function registerCommandCentreFeature(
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
		.register(RememberRecentCommand, rememberRecentHandler);
}
