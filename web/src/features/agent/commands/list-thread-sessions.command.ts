import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { threadSessionsLoaded } from "../store/agent.slice";
import type { AgentSession } from "../types/agent.types";

/** operationId `list_thread_sessions`. */
export const ListThreadSessionsCommand = defineCommand<void, AgentSession[]>(
	"list_thread_sessions",
	"remote",
);

export function createListThreadSessionsHandler(
	adapter: IAgentAdapter,
): CommandHandler<ReturnType<typeof ListThreadSessionsCommand>> {
	return async (_command, { dispatch }) => {
		const sessions = await adapter.listThreadSessions();
		dispatch(threadSessionsLoaded(sessions));
		return sessions;
	};
}
