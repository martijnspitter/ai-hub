import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetUsageCommand } from "../commands/get-usage.command";
import type { Usage } from "../types/usage.types";

export interface IUsageService {
	/** Reads what your agent's sessions used; a failure shows in the view, with no notice. */
	loadUsage(): Promise<CommandResult<Usage>>;
}

export const UsageServiceToken = createToken<IUsageService>("UsageService");

export class UsageService implements IUsageService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadUsage(): Promise<CommandResult<Usage>> {
		return this.#bus.execute(withQuietFailure(GetUsageCommand()));
	}
}
