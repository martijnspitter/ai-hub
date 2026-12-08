import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import {
	archivedThreadsLoaded,
	channelThreadsLoaded,
	olderThreadsLoaded,
	sidebarThreadsLoaded,
} from "../store/snapshots";

/**
 * operationId `list_threads`. Without `after`: the channel (by id or name) and its latest threads, which seed a
 * channel view; `message.posted` keeps it live. With `after` (a cursor): the next page of older threads of the
 * channel (by id). With `archived`: the channel's (by id or name) archived threads, which the "Archived" filter shows.
 */
export const ListThreadsCommand = defineCommand<
	{
		readonly channel: string;
		readonly after?: string;
		readonly archived?: boolean;
		readonly sidebar?: boolean;
	},
	void
>("list_threads", "remote");

export function createListThreadsHandler(
	adapter: IChannelsAdapter,
): CommandHandler<ReturnType<typeof ListThreadsCommand>> {
	return async ({ payload: { channel, after, archived, sidebar } }, { dispatch }) => {
		if (sidebar) {
			dispatch(
				sidebarThreadsLoaded({
					channelId: channel,
					...(await adapter.listSidebarThreads(channel)),
				}),
			);
			return;
		}
		if (archived) {
			dispatch(archivedThreadsLoaded({ threads: await adapter.listArchivedThreads(channel) }));
			return;
		}
		dispatch(
			after === undefined
				? channelThreadsLoaded(await adapter.listThreads(channel))
				: olderThreadsLoaded(await adapter.listOlderThreads(channel, after)),
		);
	};
}
