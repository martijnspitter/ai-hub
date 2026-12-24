import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/** While a channel's thread list is on screen the chat publishes `togglePath`: where the "Archived" filter goes (#287). */
export const channelListActions = [
	defineAction({
		id: "channel.toggleArchived",
		group: "channel",
		label: "actions.channel.toggleArchived",
		where: "channel",
		command: ({ data }) => (data.togglePath ? NavigateCommand({ path: data.togglePath }) : null),
	}),
];
