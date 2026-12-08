import { defineReadCommand } from "@/core/commands/read-command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { wakeGrantsLoaded } from "../store/agent.slice";

/** operationId `list_wake_grants`. */
export const ListWakeGrantsCommand = defineReadCommand({
	type: "list_wake_grants",
	read: (a: IAgentAdapter) => a.listWakeGrants(),
	store: wakeGrantsLoaded,
	returns: true,
});
