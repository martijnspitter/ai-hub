import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeFormCommand } from "../commands/change-form.command";
import { ListCommandsCommand } from "../commands/list-commands.command";
import type { FormDraft } from "../types/extensions.types";

export interface IExtensionsService {
	/** Reads the catalog; quietly, because the events keep it current after and the list just stays as it was. */
	loadCommands(): Promise<CommandResult<void>>;
	/** Records what was typed into an argument form, or the hub's refusal of its run. */
	changeDraft(scope: string, change: Partial<FormDraft>): Promise<CommandResult<void>>;
}

export const ExtensionsServiceToken = createToken<IExtensionsService>("ExtensionsService");

export class ExtensionsService implements IExtensionsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadCommands(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(ListCommandsCommand()));
	}

	changeDraft(scope: string, change: Partial<FormDraft>): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeFormCommand({ scope, change }));
	}
}
