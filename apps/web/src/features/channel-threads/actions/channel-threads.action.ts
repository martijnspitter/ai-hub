import { defineAction } from "@/core/actions/action";
import { ShowChannelThreadsCommand } from "@/core/commands/ui-prefs.command";

/**
 * A channel in the sidebar unfolds into its threads (#553). The open channel (`channel` context) and a sidebar row
 * with focus (it publishes the same context for its channel) say which channel: `→` shows its threads under it, `←`
 * hides them again. `foldKey` (a sidebar row's own, #682) says which copy of a starred channel. The state is kept per row in this browser's UI preferences.
 */
export const channelThreadsActions = [
	defineAction({
		id: "channel.showThreads",
		group: "channel",
		label: "actions.channel.showThreads",
		where: "channel",
		keybinding: "arrowright",
		command: ({ data }) =>
			data.channelId
				? ShowChannelThreadsCommand({ channelId: data.foldKey ?? data.channelId, unfolded: true })
				: null,
	}),
	defineAction({
		id: "channel.hideThreads",
		group: "channel",
		label: "actions.channel.hideThreads",
		where: "channel",
		keybinding: "arrowleft",
		command: ({ data }) =>
			data.channelId
				? ShowChannelThreadsCommand({ channelId: data.foldKey ?? data.channelId, unfolded: false })
				: null,
	}),
];
