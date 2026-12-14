import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListHubExtensionPeopleCommand } from "../commands/list-hub-extension-people.command";
import { ListHubExtensionsCommand } from "../commands/list-hub-extensions.command";

export interface IHubCommandsService {
	/** Reads the hub's extensions with their switches (admins); a failure shows in the page, with no notice. */
	loadExtensions(): Promise<CommandResult<void>>;
	/** Reads the names of the people, to say who offered an extension; quietly, the date says enough without them. */
	loadPeople(): Promise<CommandResult<void>>;
}

export const HubCommandsServiceToken = createToken<IHubCommandsService>("HubCommandsService");

export class HubCommandsService implements IHubCommandsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadExtensions(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(ListHubExtensionsCommand()));
	}

	loadPeople(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(ListHubExtensionPeopleCommand()));
	}
}
