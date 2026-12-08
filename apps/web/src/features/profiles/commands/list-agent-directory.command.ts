import { defineReadCommand } from "@/core/commands/read-command";
import type { IProfilesAdapter } from "../adapters/profiles.adapter";
import { agentDirectoryLoaded } from "../store/profiles.slice";
import type { AgentFilter } from "../types/profiles.types";

/** Reads the agents directory with `list_agents` (the handoffs feature owns that command type), optionally narrowed by expertise or repo. */
export const ListAgentDirectoryCommand = defineReadCommand({
	type: "list_agent_directory",
	read: (a: IProfilesAdapter, filter: AgentFilter) => a.listAgents(filter),
	store: (agents, filter) => agentDirectoryLoaded({ filter, agents }),
	returns: true,
});
