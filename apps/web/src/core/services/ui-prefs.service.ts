import type { ICommandBus } from "../commands/command-bus";
import { LoadUiPrefsCommand } from "../commands/ui-prefs.command";
import { createToken } from "../di/container";

/** The sidebar's preferences (a `load*`: toggling a star or a section is an action). */
export interface IUiPrefsService {
	/** Reads this browser's stars and folds into the store. */
	loadPrefs(): Promise<void>;
}

export const UiPrefsServiceToken = createToken<IUiPrefsService>("UiPrefsService");

export class UiPrefsService implements IUiPrefsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async loadPrefs(): Promise<void> {
		await this.#bus.execute(LoadUiPrefsCommand());
	}
}
