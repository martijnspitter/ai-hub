import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { CompleteInboxItemCommand } from "../commands/complete-inbox-item.command";

/** On the focused inbox item (the inbox publishes `itemId` and `path`): open its thread, mark it done. */
export const inboxActions = [
	defineAction({
		id: "inbox.open",
		label: "actions.inbox.open",
		where: "inbox-item",
		keybinding: "o",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
	defineAction({
		id: "inbox.done",
		label: "actions.inbox.done",
		where: "inbox-item",
		keybinding: "e",
		command: ({ data }) => (data.itemId ? CompleteInboxItemCommand({ itemId: data.itemId }) : null),
	}),
];
