import { defineAction } from "@/core/actions/action";
import { ToggleOverviewSectionsCommand } from "../commands/toggle-overview-sections.command";

/**
 * While a thread is open: fold the details panel's sections all at once, or open them all when they are all folded
 * (#549). One section folds with its header button (`sidebar.toggleSection`); this is the key for the whole panel.
 */
export const overviewActions = [
	defineAction({
		id: "overview.toggleSections",
		group: "thread",
		label: "actions.overview.toggleSections",
		where: "thread",
		keybinding: "shift+o",
		command: () => ToggleOverviewSectionsCommand(),
	}),
];
