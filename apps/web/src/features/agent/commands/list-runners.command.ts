import { defineReadCommand } from "@/core/commands/read-command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { runnersLoaded } from "../store/agent.slice";

/** operationId `list_runners`. */
export const ListRunnersCommand = defineReadCommand({
	type: "list_runners",
	read: (a: IAgentAdapter) => a.listRunners(),
	store: runnersLoaded,
	returns: true,
});
