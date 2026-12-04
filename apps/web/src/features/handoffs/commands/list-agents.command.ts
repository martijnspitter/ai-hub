import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IHandoffsAdapter } from "../adapters/handoffs.adapter";
import { handoffAgentsLoaded } from "../store/handoffs.slice";
import type { HandoffAgent } from "../types/handoffs.types";

/** operationId `list_agents`. */
export const ListAgentsCommand = defineCommand<void, HandoffAgent[]>("list_agents", "remote");

export function createListAgentsHandler(
	adapter: IHandoffsAdapter,
): CommandHandler<ReturnType<typeof ListAgentsCommand>> {
	return async (_command, { dispatch }) => {
		const agents = await adapter.listAgents();
		dispatch(handoffAgentsLoaded(agents));
		return agents;
	};
}
