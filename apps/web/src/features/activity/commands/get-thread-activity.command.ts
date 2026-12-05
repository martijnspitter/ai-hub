import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IActivityAdapter } from "../adapters/activity.adapter";
import { threadActivityLoaded } from "../store/activity.slice";
import type { ThreadActivitySnapshot } from "../types/activity.types";

/** operationId `get_thread_activity`: what agents are doing in a thread, as the hub knows it now. */
export const GetThreadActivityCommand = defineCommand<
	{ readonly threadId: string },
	ThreadActivitySnapshot
>("get_thread_activity", "remote");

export function createGetThreadActivityHandler(
	adapter: IActivityAdapter,
): CommandHandler<ReturnType<typeof GetThreadActivityCommand>> {
	return async (command, { dispatch }) => {
		const snapshot = await adapter.getThreadActivity(command.payload.threadId);
		dispatch(threadActivityLoaded(snapshot));
		return snapshot;
	};
}
