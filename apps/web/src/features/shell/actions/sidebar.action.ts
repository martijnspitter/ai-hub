import { defineAction } from "@/core/actions/action";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { ToggleSectionCommand, ToggleStarCommand } from "@/core/commands/ui-prefs.command";

/** `j`/`k` through the sidebar's rows while one has focus (#553); `sidebar-row` publishes the rows and the selected one. */
function moveRow(how: "next" | "previous") {
	return ({ data }: { data: Readonly<Record<string, string>> }) =>
		data.sidebarScope && data.sidebarIds
			? ChangeSelectionCommand({
					scope: data.sidebarScope,
					move: how,
					ids: data.sidebarIds.split(","),
				})
			: null;
}

/** What the sidebar remembers per browser (docs/design/05): star a space, fold a section; and its keyboard rows. */
export const sidebarActions = [
	defineAction({
		id: "sidebar.toggleStar",
		group: "navigation",
		label: "actions.sidebar.toggleStar",
		where: "global",
		command: ({ data }) => (data.spaceId ? ToggleStarCommand({ spaceId: data.spaceId }) : null),
	}),
	defineAction({
		id: "sidebar.toggleSection",
		group: "navigation",
		label: "actions.sidebar.toggleSection",
		where: "global",
		command: ({ data }) => (data.section ? ToggleSectionCommand({ section: data.section }) : null),
	}),
	// Registered before the list actions: while a sidebar row has focus, these keys are the sidebar's (action-contexts.ts).
	defineAction({
		id: "sidebar.next",
		group: "navigation",
		label: "actions.sidebar.next",
		where: "sidebar-row",
		keybinding: "j",
		command: moveRow("next"),
	}),
	defineAction({
		id: "sidebar.previous",
		group: "navigation",
		label: "actions.sidebar.previous",
		where: "sidebar-row",
		keybinding: "k",
		command: moveRow("previous"),
	}),
	defineAction({
		id: "sidebar.open",
		group: "navigation",
		label: "actions.sidebar.open",
		where: "sidebar-row",
		keybinding: "enter",
		command: ({ data }) => (data.openPath ? NavigateCommand({ path: data.openPath }) : null),
	}),
];
