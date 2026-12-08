import { defineReadCommand } from "@/core/commands/read-command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { agentPresenceReceived } from "../store/agent.slice";

/** operationId `get_agent_presence`. */
export const GetAgentPresenceCommand = defineReadCommand({
	type: "get_agent_presence",
	read: (a: IAgentAdapter, { agentId }: { agentId: string }) => a.getAgentPresence(agentId),
	store: agentPresenceReceived,
	returns: true,
});
