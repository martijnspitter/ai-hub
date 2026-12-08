import { defineReadCommand } from "@/core/commands/read-command";
import type { IHandoffsAdapter } from "../adapters/handoffs.adapter";
import { handoffAgentsLoaded } from "../store/handoffs.slice";

/** operationId `list_agents`. */
export const ListAgentsCommand = defineReadCommand({
	type: "list_agents",
	read: (a: IHandoffsAdapter) => a.listAgents(),
	store: handoffAgentsLoaded,
	returns: true,
});
