import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetWorkStatusCommand } from "../commands/get-work-status.command";
import { StopSubAgentCommand } from "../commands/stop-sub-agent.command";
import { StopThreadSessionCommand } from "../commands/stop-thread-session.command";
import type { WorkStatus } from "../types/work.types";

export interface IWorkService {
	/** Reads the work in progress. */
	loadStatus(): Promise<CommandResult<WorkStatus>>;
	/** Asks for a session of your agent to stop (a running turn is asked to). */
	stopSession(sessionId: string): Promise<CommandResult<void>>;
	/** Stops one sub-agent of your agent's swarm. */
	stopSubAgent(swarmId: string, number: number): Promise<CommandResult<void>>;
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

	stopSession(sessionId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(StopThreadSessionCommand({ sessionId }));
	}

	stopSubAgent(swarmId: string, number: number): Promise<CommandResult<void>> {
		return this.#bus.execute(StopSubAgentCommand({ swarmId, number }));
	}
}
