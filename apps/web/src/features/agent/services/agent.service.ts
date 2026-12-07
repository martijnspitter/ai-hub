import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetAgentPresenceCommand } from "../commands/get-agent-presence.command";
import { ListRunnersCommand } from "../commands/list-runners.command";
import { ListThreadSessionsCommand } from "../commands/list-thread-sessions.command";
import { ListWakeGrantsCommand } from "../commands/list-wake-grants.command";
import type { AgentPresence, AgentSession, Runner, WakeGrant } from "../types/agent.types";

export interface IAgentService {
	/** Reads an agent's presence. */
	loadPresence(agentId: string): Promise<CommandResult<AgentPresence>>;
	/** Reads your agent's runners. */
	loadRunners(): Promise<CommandResult<Runner[]>>;
	/** Reads your agent's thread sessions. */
	loadSessions(): Promise<CommandResult<AgentSession[]>>;
	/**
	 * Reads your agent's thread sessions and runners for a view that only decorates its session lines with them
	 * ("Copy terminal command" needs the session's runner, #413): a failure raises no notice.
	 */
	loadSessionTailTargetsQuietly(): Promise<unknown>;
	/** Reads your thread grants (#156). */
	loadGrants(): Promise<CommandResult<WakeGrant[]>>;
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

	loadSessionTailTargetsQuietly(): Promise<unknown> {
		return Promise.all([
			this.#bus.execute(withQuietFailure(ListThreadSessionsCommand())),
			this.#bus.execute(withQuietFailure(ListRunnersCommand())),
		]);
	}

	loadGrants(): Promise<CommandResult<WakeGrant[]>> {
		return this.#bus.execute(ListWakeGrantsCommand());
	}
}
