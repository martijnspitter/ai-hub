import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { CompleteInboxItemCommand } from "../commands/complete-inbox-item.command";
import { MarkThreadReadCommand } from "../commands/mark-thread-read.command";

/**
 * On the focused inbox item (the inbox publishes `itemId` and `path`): open its thread, mark it done. And
 * `thread.markRead`, which an open thread runs itself (never a view) with `threadId` and `upToSeq` (the newest event
 * seq seen, as a string): your open mention, dm and reply items in it become done, asks stay.
 */
export const inboxActions = [
	defineAction({
		id: "inbox.open",
		group: "inbox",
		label: "actions.inbox.open",
		where: "inbox-item",
		keybinding: "o",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
	defineAction({
		id: "inbox.done",
		group: "inbox",
		label: "actions.inbox.done",
		where: "inbox-item",
		keybinding: "e",
		command: ({ data }) => (data.itemId ? CompleteInboxItemCommand({ itemId: data.itemId }) : null),
	}),
	defineAction({
		id: "thread.markRead",
		group: "inbox",
		label: "actions.thread.markRead",
		where: "global",
		command: ({ data }) =>
			data.threadId && data.upToSeq
				? MarkThreadReadCommand({ threadId: data.threadId, upToSeq: Number(data.upToSeq) })
				: null,
	}),
];
