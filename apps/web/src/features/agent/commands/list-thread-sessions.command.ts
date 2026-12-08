import { defineReadCommand } from "@/core/commands/read-command";
import type { IAgentAdapter } from "../adapters/agent.adapter";
import { threadSessionsLoaded } from "../store/agent.slice";

/** operationId `list_thread_sessions`. */
export const ListThreadSessionsCommand = defineReadCommand({
	type: "list_thread_sessions",
	read: (a: IAgentAdapter) => a.listThreadSessions(),
	store: threadSessionsLoaded,
	returns: true,
});
