import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListKnownReposCommand } from "../commands/list-known-repos.command";

export interface IReposService {
	/** Reads the repos the hub knows. */
	loadKnownRepos(): Promise<CommandResult<string[]>>;
}

export const ReposServiceToken = createToken<IReposService>("ReposService");

export class ReposService implements IReposService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadKnownRepos(): Promise<CommandResult<string[]>> {
		return this.#bus.execute(ListKnownReposCommand());
	}
}
