import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IProfilesAdapter } from "../adapters/profiles.adapter";
import { agentDirectoryLoaded } from "../store/profiles.slice";
import type { AgentFilter, AgentProfile } from "../types/profiles.types";

/** Reads the agents directory with `list_agents` (the handoffs feature owns that command type), optionally narrowed by expertise or repo. */
export const ListAgentDirectoryCommand = defineCommand<AgentFilter, AgentProfile[]>(
	"list_agent_directory",
	"remote",
);

export function createListAgentDirectoryHandler(
	adapter: IProfilesAdapter,
): CommandHandler<ReturnType<typeof ListAgentDirectoryCommand>> {
	return async (command, { dispatch }) => {
		const agents = await adapter.listAgents(command.payload);
		dispatch(agentDirectoryLoaded({ filter: command.payload, agents }));
		return agents;
	};
}
