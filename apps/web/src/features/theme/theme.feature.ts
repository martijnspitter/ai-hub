import { StorageAdapterToken } from "@/core/adapters/storage.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createThemeAdapter, ThemeAdapterToken } from "./adapters/theme.adapter";
import { CycleThemeCommand, createCycleThemeHandler } from "./commands/cycle-theme.command";
import { createLoadThemeHandler, LoadThemeCommand } from "./commands/load-theme.command";
import { createSetThemeHandler, SetThemeCommand } from "./commands/set-theme.command";
import { ThemeService, ThemeServiceToken } from "./services/theme.service";

/** Wires the theme adapter, service and command handlers into the app container and bus. */
export function registerThemeFeature(container: Container, bus: CommandBus): void {
	container
		.register(ThemeAdapterToken, (c) => createThemeAdapter(c.resolve(StorageAdapterToken)))
		.register(ThemeServiceToken, (c) => new ThemeService(c.resolve(CommandBusToken)));
	const theme = container.resolve(ThemeAdapterToken);
	bus
		.register(LoadThemeCommand, createLoadThemeHandler(theme))
		.register(SetThemeCommand, createSetThemeHandler(theme))
		.register(CycleThemeCommand, createCycleThemeHandler(theme));
}
