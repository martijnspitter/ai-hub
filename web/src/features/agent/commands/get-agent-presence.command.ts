import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { agentPresenceReceived } from "../store/agent.slice";
import type { AgentPresence } from "../types/agent.types";

/** operationId `get_agent_presence`. */
export const GetAgentPresenceCommand = defineCommand<{ agentId: string }, AgentPresence>(
	"get_agent_presence",
	"remote",
);

export function createGetAgentPresenceHandler(
	adapter: IAgentAdapter,
): CommandHandler<ReturnType<typeof GetAgentPresenceCommand>> {
	return async (command, { dispatch }) => {
		const presence = await adapter.getAgentPresence(command.payload.agentId);
		dispatch(agentPresenceReceived(presence));
		return presence;
	};
}
