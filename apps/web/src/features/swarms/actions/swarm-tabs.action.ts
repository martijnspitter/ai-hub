import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/**
 * While the swarms list is on screen (#232): its two tabs are places (`/swarms`, `/swarms?tab=archived`), so showing
 * one is a navigation. The tab itself, `1` and `2` and the command centre all run these.
 */
export const swarmTabActions = [
	defineAction({
		id: "swarms.live",
		group: "agent",
		label: "actions.swarms.live",
		where: "swarms",
		keybinding: "1",
		command: () => NavigateCommand({ path: "/swarms" }),
	}),
	defineAction({
		id: "swarms.archived",
		group: "agent",
		label: "actions.swarms.archived",
		where: "swarms",
		keybinding: "2",
		command: () => NavigateCommand({ path: "/swarms?tab=archived" }),
	}),
];
