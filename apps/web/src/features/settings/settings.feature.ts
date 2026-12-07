import type { CommandBus } from "@/core/commands/command-bus";
import type { ThenOpenRegistry } from "@/core/commands/then-open";
import { defineFeature } from "@/core/di/feature";
import { settingsActions } from "./actions/settings.action";
import {
	createOpenSettingsHandler,
	OpenSettingsCommand,
	settingsPathOf,
} from "./commands/open-settings.command";
import { settingsReducer } from "./store/settings.slice";

/** Wires the open-settings handler; `currentPath` is the router's. A section opens through `withThenOpen`. */
function registerSettingsFeature(
	bus: CommandBus,
	thenOpen: ThenOpenRegistry,
	currentPath: () => string,
): void {
	thenOpen.register(OpenSettingsCommand, (payload) => settingsPathOf(payload.section));
	bus.register(OpenSettingsCommand, createOpenSettingsHandler(currentPath));
}

/** The feature, as `app/features.ts` lists it. */
export const settingsFeature = defineFeature({
	name: "settings",
	reducers: { settings: settingsReducer },
	actions: [...settingsActions],
	register: ({ bus, thenOpen, currentPath }) => registerSettingsFeature(bus, thenOpen, currentPath),
});
