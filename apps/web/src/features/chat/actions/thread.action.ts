import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { ToggleThreadListCommand } from "../commands/toggle-thread-list.command";

/** While a thread is open: the chat publishes `closePath` (its space) and `listScope` (its view scope). */
export const threadActions = [
	defineAction({
		id: "thread.close",
		label: "actions.thread.close",
		where: "thread",
		keybinding: "escape",
		command: ({ data }) => (data.closePath ? NavigateCommand({ path: data.closePath }) : null),
	}),
	defineAction({
		id: "thread.toggleList",
		label: "actions.thread.toggleList",
		where: "thread",
		keybinding: "[",
		command: ({ data }) => (data.listScope ? ToggleThreadListCommand(data.listScope) : null),
	}),
];
