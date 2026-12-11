import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";

/** While a channel's thread list is on screen the chat publishes `togglePath`: where the "Archived" filter goes (#287). */
export const channelListActions = [
	// `g c`, the root row, the sidebar's "+" and the onboarding step: the command centre in the view of channels.
	defineAction({
		id: "channel.browse",
		group: "navigation",
		label: "actions.channel.browse",
		where: "global",
		keybinding: "g c",
		command: () => OpenCommandViewCommand({ view: "chat.channels" }),
	}),
	defineAction({
		id: "channel.toggleArchived",
		group: "channel",
		label: "actions.channel.toggleArchived",
		where: "channel",
		command: ({ data }) => (data.togglePath ? NavigateCommand({ path: data.togglePath }) : null),
	}),
];
