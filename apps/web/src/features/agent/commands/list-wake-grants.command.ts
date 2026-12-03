import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { wakeGrantsLoaded } from "../store/agent.slice";
import type { WakeGrant } from "../types/agent.types";

/** operationId `list_wake_grants`. */
export const ListWakeGrantsCommand = defineCommand<void, WakeGrant[]>("list_wake_grants", "remote");

export function createListWakeGrantsHandler(
	adapter: IAgentAdapter,
): CommandHandler<ReturnType<typeof ListWakeGrantsCommand>> {
	return async (_command, { dispatch }) => {
		const grants = await adapter.listWakeGrants();
		dispatch(wakeGrantsLoaded(grants));
		return grants;
	};
}
