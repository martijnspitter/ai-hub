import { defineAction } from "@/core/actions/action";
import { CreateChannelCommand } from "../commands/create-channel.command";
import { JoinChannelCommand } from "../commands/join-channel.command";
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
	defineAction({
		id: "channel.join",
		label: "actions.channel.join",
		where: "global",
		command: ({ data }) =>
			data.channel
				? JoinChannelCommand({
						channel: data.channel,
						...(data.open === "true" ? { open: true } : {}),
					})
				: null,
	}),
	defineAction({
		id: "channel.create",
		label: "actions.channel.create",
		where: "global",
		command: ({ data }) =>
			data.name
				? CreateChannelCommand({
						name: data.name,
						topic: data.topic ?? "",
						...(data.open === "true" ? { open: true } : {}),
					})
				: null,
	}),
];
