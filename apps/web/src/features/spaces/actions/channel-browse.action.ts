import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";

export const channelBrowseActions = [
	// `g c`, the root row, the sidebar's "+" and the onboarding step: the command centre in the view of channels.
	defineAction({
		id: "channel.browse",
		group: "navigation",
		label: "actions.channel.browse",
		where: "global",
		keybinding: "g c",
		command: () => OpenCommandViewCommand({ view: "chat.channels" }),
	}),
];
