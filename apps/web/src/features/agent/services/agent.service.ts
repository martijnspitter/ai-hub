import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetAgentPresenceCommand } from "../commands/get-agent-presence.command";
import { ListRunnersCommand } from "../commands/list-runners.command";
import { ListThreadSessionsCommand } from "../commands/list-thread-sessions.command";
import type { AgentPresence, AgentSession, Runner } from "../types/agent.types";

export interface IAgentService {
	/** Reads an agent's presence. */
	loadPresence(agentId: string): Promise<CommandResult<AgentPresence>>;
	/** Reads your agent's runners. */
	loadRunners(): Promise<CommandResult<Runner[]>>;
	/** Reads your agent's thread sessions. */
	loadSessions(): Promise<CommandResult<AgentSession[]>>;
}

export const AgentServiceToken = createToken<IAgentService>("AgentService");

export class AgentService implements IAgentService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadPresence(agentId: string): Promise<CommandResult<AgentPresence>> {
		return this.#bus.execute(GetAgentPresenceCommand({ agentId }));
	}

	loadRunners(): Promise<CommandResult<Runner[]>> {
		return this.#bus.execute(ListRunnersCommand());
	}

	loadSessions(): Promise<CommandResult<AgentSession[]>> {
		return this.#bus.execute(ListThreadSessionsCommand());
	}
}
