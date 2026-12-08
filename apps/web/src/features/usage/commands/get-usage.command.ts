import { defineReadCommand } from "@/core/commands/read-command";
import type { IUsageAdapter } from "../adapters/usage.adapter";
import { usageLoaded } from "../store/usage.slice";

/** operationId `get_usage`: what your agent's sessions used, per day, session and swarm. */
export const GetUsageCommand = defineReadCommand({
	type: "get_usage",
	read: (a: IUsageAdapter) => a.getUsage(),
	store: usageLoaded,
	returns: true,
});
