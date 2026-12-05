import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IUsageAdapter } from "../adapters/usage.adapter";
import { usageLoaded } from "../store/usage.slice";
import type { Usage } from "../types/usage.types";

/** operationId `get_usage`: what your agent's sessions used, per day, session and swarm. */
export const GetUsageCommand = defineCommand<void, Usage>("get_usage", "remote");

export function createGetUsageHandler(
	adapter: IUsageAdapter,
): CommandHandler<ReturnType<typeof GetUsageCommand>> {
	return async (_command, { dispatch }) => {
		const usage = await adapter.getUsage();
		dispatch(usageLoaded(usage));
		return usage;
	};
}
