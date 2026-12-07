import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { CreateChannelCommand } from "../commands/create-channel.command";
import { JoinChannelCommand } from "../commands/join-channel.command";
import { ListThreadsCommand } from "../commands/list-threads.command";
import { SetChannelRepoCommand } from "../commands/set-channel-repo.command";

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
	// "Repo…" (#522): a channel's thread list publishes `channelId` and `channelRepo`; the choice is `channel.setRepo`.
	defineAction({
		id: "channel.chooseRepo",
		label: "actions.channel.chooseRepo",
		where: "channel",
		command: ({ data }) =>
			data.channelId ? OpenCommandViewCommand({ view: "repos.channel" }) : null,
	}),
	// The repo the channel's new threads work in (#522); `repo` is a normalised remote, or "" for none.
	defineAction({
		id: "channel.setRepo",
		label: "actions.channel.setRepo",
		where: "global",
		command: ({ data }) =>
			data.channelId && data.repo !== undefined
				? SetChannelRepoCommand({ channelId: data.channelId, repo: data.repo })
				: null,
	}),
];
