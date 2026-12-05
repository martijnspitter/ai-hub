import { defineAction } from "@/core/actions/action";
import { ChangePickerCommand } from "@/core/commands/change-picker.command";
import { ToggleSectionCommand, ToggleStarCommand } from "@/core/commands/sidebar.command";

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
	defineAction({
		id: "picker.direct",
		label: "actions.picker.direct",
		where: "global",
		keybinding: "g d",
		command: () => ChangePickerCommand({ picker: "direct" }),
	}),
	defineAction({
		id: "picker.channels",
		label: "actions.picker.channels",
		where: "global",
		keybinding: "g c",
		command: () => ChangePickerCommand({ picker: "channels" }),
	}),
	defineAction({
		id: "picker.close",
		label: "actions.picker.close",
		where: "global",
		command: () => ChangePickerCommand({ picker: null }),
	}),
];
