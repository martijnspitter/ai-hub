import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetAskCommand } from "../commands/get-ask.command";

export interface IAsksService {
	/** Reads an ask by id, for what it carries (`get_ask`). */
	loadAsk(askId: string): Promise<CommandResult<void>>;
}

export const AsksServiceToken = createToken<IAsksService>("AsksService");

export class AsksService implements IAsksService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadAsk(askId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(GetAskCommand({ askId }));
	}
}
