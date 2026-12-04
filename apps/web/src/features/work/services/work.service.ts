import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetWorkStatusCommand } from "../commands/get-work-status.command";
import type { WorkStatus } from "../types/work.types";

export interface IWorkService {
	/** Reads the work in progress. */
	loadStatus(): Promise<CommandResult<WorkStatus>>;
}

export const WorkServiceToken = createToken<IWorkService>("WorkService");

export class WorkService implements IWorkService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadStatus(): Promise<CommandResult<WorkStatus>> {
		return this.#bus.execute(GetWorkStatusCommand());
	}
}
