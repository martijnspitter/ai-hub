import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { threadLoaded } from "../store/snapshots";

/** operationId `get_thread`: seeds a thread view; `message.posted` keeps it live. */
export const GetThreadCommand = defineCommand<{ threadId: string }, void>("get_thread", "remote");

export function createGetThreadHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof GetThreadCommand>> {
	return async (command, { dispatch }) => {
		dispatch(threadLoaded(await adapter.getThread(command.payload.threadId)));
	};
}
