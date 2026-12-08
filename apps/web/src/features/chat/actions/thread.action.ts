import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { ToggleSectionCommand, threadPanelPref } from "@/core/commands/ui-prefs.command";
import { ToggleThreadListCommand } from "../commands/toggle-thread-list.command";

/**
 * While a thread is open: the chat publishes `closePath` (its space, or the thread itself while its details panel is
 * open, so `Esc` leaves the panel first), `panelPath` (the panel toggled), `listScope` (its view scope) and where moving
 * through the thread list goes (`previousPath`, `nextPath`, `firstPath`, `lastPath`; absent at the ends). Leaving a
 * thread (`Esc`) is not closing it: closing is the thread's state (#287, `thread.close` in the channels feature).
 */
export const threadActions = [
	defineAction({
		id: "thread.leave",
		label: "actions.thread.leave",
		where: "thread",
		keybinding: "escape",
		command: ({ data }) => (data.closePath ? NavigateCommand({ path: data.closePath }) : null),
	}),
	defineAction({
		id: "thread.next",
		label: "actions.thread.next",
		where: "thread",
		keybinding: "j",
		command: ({ data }) => (data.nextPath ? NavigateCommand({ path: data.nextPath }) : null),
	}),
	defineAction({
		id: "thread.previous",
		label: "actions.thread.previous",
		where: "thread",
		keybinding: "k",
		command: ({ data }) =>
			data.previousPath ? NavigateCommand({ path: data.previousPath }) : null,
	}),
	defineAction({
		id: "thread.first",
		label: "actions.thread.first",
		where: "thread",
		keybinding: "g g",
		command: ({ data }) => (data.firstPath ? NavigateCommand({ path: data.firstPath }) : null),
	}),
	defineAction({
		id: "thread.last",
		label: "actions.thread.last",
		where: "thread",
		keybinding: "shift+g",
		command: ({ data }) => (data.lastPath ? NavigateCommand({ path: data.lastPath }) : null),
	}),
	// From `xl` the panel is beside the thread: `]` hides or shows it, remembered per person (`panelWide`, #546). Below
	// that it is a sheet: `panelPath` is the open thread with its details panel shown, or without it while it is shown (`?panel=thread`).
	defineAction({
		id: "thread.panel",
		label: "actions.thread.panel",
		where: "thread",
		keybinding: "]",
		command: ({ data }) =>
			data.panelWide
				? ToggleSectionCommand({ section: threadPanelPref })
				: data.panelPath
					? NavigateCommand({ path: data.panelPath })
					: null,
	}),
	defineAction({
		id: "thread.toggleList",
		label: "actions.thread.toggleList",
		where: "thread",
		keybinding: "[",
		command: ({ data }) => (data.listScope ? ToggleThreadListCommand(data.listScope) : null),
	}),
];
