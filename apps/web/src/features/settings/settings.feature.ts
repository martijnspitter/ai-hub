import type { CommandBus } from "@/core/commands/command-bus";
import type { ThenOpenRegistry } from "@/core/commands/then-open";
import {
	createOpenSettingsHandler,
	OpenSettingsCommand,
	settingsPathOf,
} from "./commands/open-settings.command";

/** Wires the open-settings handler; `currentPath` is the router's. A section opens through `withThenOpen`. */
export function registerSettingsFeature(
	bus: CommandBus,
	thenOpen: ThenOpenRegistry,
	currentPath: () => string,
): void {
	thenOpen.register(OpenSettingsCommand, (payload) => settingsPathOf(payload.section));
	bus.register(OpenSettingsCommand, createOpenSettingsHandler(currentPath));
}
