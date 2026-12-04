import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { LoadThemeCommand } from "../commands/load-theme.command";

export interface IThemeService {
	/** Reads this browser's stored theme into the store. */
	load(): Promise<CommandResult<void>>;
}

export const ThemeServiceToken = createToken<IThemeService>("ThemeService");

export class ThemeService implements IThemeService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	load(): Promise<CommandResult<void>> {
		return this.#bus.execute(LoadThemeCommand());
	}
}
