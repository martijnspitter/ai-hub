import { defineAction } from "@/core/actions/action";
import { ListThreadsCommand } from "../commands/list-threads.command";

/** `channelId` and the cursor `after` (from the page before) are in the context's data. */
export const channelActions = [
	defineAction({
		id: "channel.loadOlderThreads",
		label: "actions.channel.loadOlderThreads",
		where: "global",
		command: ({ data }) =>
			data.channelId && data.after
				? ListThreadsCommand({ channel: data.channelId, after: data.after })
				: null,
	}),
];
