import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { runnersLoaded } from "../store/agent.slice";
import type { Runner } from "../types/agent.types";

/** operationId `list_runners`. */
export const ListRunnersCommand = defineCommand<void, Runner[]>("list_runners", "remote");

export function createListRunnersHandler(
	adapter: IAgentAdapter,
): CommandHandler<ReturnType<typeof ListRunnersCommand>> {
	return async (_command, { dispatch }) => {
		const runners = await adapter.listRunners();
		dispatch(runnersLoaded(runners));
		return runners;
	};
}
