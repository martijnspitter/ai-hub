import { defineAction } from "@/core/actions/action";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import { NavigateCommand } from "@/core/commands/navigate.command";

/**
 * While a list is on screen (#222): the list publishes `listScope` (the view scope that owns its selection), `listIds`
 * (its items in the order shown, comma separated) and, with an item selected, `openPath` (where `enter` goes) and
 * `previewPath` (where `space` goes: the item's details in the side panel, #232). The
 * item's own actions (`inbox.done`, `subAgent.stop`) apply to the selected item through their own contexts.
 */
function move(how: "next" | "previous" | "first" | "last") {
	return ({ data }: { data: Readonly<Record<string, string>> }) =>
		data.listScope && data.listIds
			? ChangeSelectionCommand({
					scope: data.listScope,
					move: how,
					ids: data.listIds.split(","),
				})
			: null;
}

export const listActions = [
	defineAction({
		id: "list.next",
		group: "navigation",
		label: "actions.list.next",
		where: "list",
		keybinding: "j",
		command: move("next"),
	}),
	defineAction({
		id: "list.previous",
		group: "navigation",
		label: "actions.list.previous",
		where: "list",
		keybinding: "k",
		command: move("previous"),
	}),
	defineAction({
		id: "list.first",
		group: "navigation",
		label: "actions.list.first",
		where: "list",
		keybinding: "g g",
		command: move("first"),
	}),
	defineAction({
		id: "list.last",
		group: "navigation",
		label: "actions.list.last",
		where: "list",
		keybinding: "shift+g",
		command: move("last"),
	}),
	defineAction({
		id: "list.open",
		group: "navigation",
		label: "actions.list.open",
		where: "list",
		keybinding: "enter",
		command: ({ data }) => (data.openPath ? NavigateCommand({ path: data.openPath }) : null),
	}),
	// Only a list whose items have a side panel publishes `previewPath` (the agents directory).
	defineAction({
		id: "list.preview",
		group: "navigation",
		label: "actions.list.preview",
		where: "list-preview",
		keybinding: "space",
		command: ({ data }) => (data.previewPath ? NavigateCommand({ path: data.previewPath }) : null),
	}),
];
