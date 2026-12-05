import type { CommandBus } from "@/core/commands/command-bus";
import { createOpenSettingsHandler, OpenSettingsCommand } from "./commands/open-settings.command";

/** Wires the open-settings handler; `navigate` and `currentPath` are the router's. */
export function registerSettingsFeature(
	bus: CommandBus,
	navigate: (path: string) => void,
	currentPath: () => string,
): void {
	bus.register(OpenSettingsCommand, createOpenSettingsHandler(navigate, currentPath));
}
