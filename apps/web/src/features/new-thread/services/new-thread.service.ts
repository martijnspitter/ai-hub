import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeNewThreadCommand } from "../commands/change-new-thread.command";
import type { NewThreadDraft } from "../types/new-thread.types";

export interface INewThreadService {
	/** Records what was typed into the New thread form of a channel, or that it opened, closed, or the hub refused it. */
	changeDraft(channel: string, change: Partial<NewThreadDraft>): Promise<CommandResult<void>>;
}

export const NewThreadServiceToken = createToken<INewThreadService>("NewThreadService");

export class NewThreadService implements INewThreadService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	changeDraft(channel: string, change: Partial<NewThreadDraft>): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeNewThreadCommand({ channel, change }));
	}
}
