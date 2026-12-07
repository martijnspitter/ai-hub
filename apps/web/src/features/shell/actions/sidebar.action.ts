import { defineAction } from "@/core/actions/action";
import { ToggleSectionCommand, ToggleStarCommand } from "@/core/commands/ui-prefs.command";

/** What the sidebar remembers per browser (docs/design/05): star a space, fold a section. */
export const sidebarActions = [
	defineAction({
		id: "sidebar.toggleStar",
		label: "actions.sidebar.toggleStar",
		where: "global",
		command: ({ data }) => (data.spaceId ? ToggleStarCommand({ spaceId: data.spaceId }) : null),
	}),
	defineAction({
		id: "sidebar.toggleSection",
		label: "actions.sidebar.toggleSection",
		where: "global",
		command: ({ data }) => (data.section ? ToggleSectionCommand({ section: data.section }) : null),
	}),
];
