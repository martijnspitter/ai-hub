import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { channelThreadsLoaded } from "../store/snapshots";

/** operationId `list_threads` (with the channel itself): seeds a channel view; `message.posted` keeps it live. */
export const ListThreadsCommand = defineCommand<{ channel: string }, void>(
	"list_threads",
	"remote",
);

export function createListThreadsHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof ListThreadsCommand>> {
	return async (command, { dispatch }) => {
		dispatch(channelThreadsLoaded(await adapter.listThreads(command.payload.channel)));
	};
}
