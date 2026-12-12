import { StorageAdapterToken } from "@/core/adapters/storage.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { themeActions } from "./actions/theme.action";
import { createThemeAdapter, ThemeAdapterToken } from "./adapters/theme.adapter";
import { startThemeSwitchAdapter } from "./adapters/theme-switch.adapter";
import { CycleThemeCommand, createCycleThemeHandler } from "./commands/cycle-theme.command";
import { createLoadThemeHandler, LoadThemeCommand } from "./commands/load-theme.command";
import { createSetThemeHandler, SetThemeCommand } from "./commands/set-theme.command";
import { ThemeService, ThemeServiceToken } from "./services/theme.service";
import { themeReducer } from "./store/theme.slice";

/** Wires the theme adapter, service and command handlers into the app container and bus. */
function registerThemeFeature(container: Container, bus: CommandBus): void {
	container
		.register(ThemeAdapterToken, (c) => createThemeAdapter(c.resolve(StorageAdapterToken)))
		.register(ThemeServiceToken, (c) => new ThemeService(c.resolve(CommandBusToken)));
	const theme = container.resolve(ThemeAdapterToken);
	bus
		.register(LoadThemeCommand, createLoadThemeHandler(theme))
		.register(SetThemeCommand, createSetThemeHandler(theme))
		.register(CycleThemeCommand, createCycleThemeHandler(theme));
	// A theme switch is instant: nothing fades from the old theme's colours (#692).
	startThemeSwitchAdapter();
}

/** The feature, as `app/features.ts` lists it. */
export const themeFeature = defineFeature({
	name: "theme",
	reducers: { theme: themeReducer },
	actions: [...themeActions],
	register: ({ container, bus }) => registerThemeFeature(container, bus),
});
