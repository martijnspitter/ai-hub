import type { ICommandBus } from "../commands/command-bus";
import { LoadSidebarPrefsCommand } from "../commands/sidebar.command";
import { createToken } from "../di/container";

/** The sidebar's preferences (a `load*`: toggling a star or a section is an action). */
export interface ISidebarService {
	/** Reads this browser's stars and folds into the store. */
	loadPrefs(): Promise<void>;
}

export const SidebarServiceToken = createToken<ISidebarService>("SidebarService");

export class SidebarService implements ISidebarService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async loadPrefs(): Promise<void> {
		await this.#bus.execute(LoadSidebarPrefsCommand());
	}
}
