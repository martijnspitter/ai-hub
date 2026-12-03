import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetAgentPresenceCommand } from "../commands/get-agent-presence.command";
import { ListRunnersCommand } from "../commands/list-runners.command";
import { ListThreadSessionsCommand } from "../commands/list-thread-sessions.command";
import { ListWakeGrantsCommand } from "../commands/list-wake-grants.command";
import { RevokeWakeGrantCommand } from "../commands/revoke-wake-grant.command";
import type { AgentPresence, AgentSession, Runner, WakeGrant } from "../types/agent.types";

export interface IAgentService {
	/** Reads an agent's presence. */
	loadPresence(agentId: string): Promise<CommandResult<AgentPresence>>;
	/** Reads your agent's runners. */
	loadRunners(): Promise<CommandResult<Runner[]>>;
	/** Reads your agent's thread sessions. */
	loadSessions(): Promise<CommandResult<AgentSession[]>>;
	/** Reads your thread grants (#156). */
	loadGrants(): Promise<CommandResult<WakeGrant[]>>;
	/** Revokes one of your thread grants: the sender's next follow-up asks you again. */
	revokeGrant(grantId: string): Promise<CommandResult<void>>;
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

	loadGrants(): Promise<CommandResult<WakeGrant[]>> {
		return this.#bus.execute(ListWakeGrantsCommand());
	}

	revokeGrant(grantId: string): Promise<CommandResult<void>> {
		return this.#bus.execute(RevokeWakeGrantCommand({ grantId }));
	}
}
