import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { channelThreadsLoaded, olderThreadsLoaded } from "../store/snapshots";

/**
 * operationId `list_threads`. Without `after`: the channel (by id or name) and its latest threads, which seed a
 * channel view; `message.posted` keeps it live. With `after` (a cursor): the next page of older threads of the
 * channel (by id).
 */
export const ListThreadsCommand = defineCommand<
	{ readonly channel: string; readonly after?: string },
	void
>("list_threads", "remote");

export function createListThreadsHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof ListThreadsCommand>> {
	return async ({ payload: { channel, after } }, { dispatch }) => {
		dispatch(
			after === undefined
				? channelThreadsLoaded(await adapter.listThreads(channel))
				: olderThreadsLoaded(await adapter.listOlderThreads(channel, after)),
		);
	};
}
