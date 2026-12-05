import { defineAction } from "@/core/actions/action";
import { CloseThreadCommand } from "../commands/close-thread.command";
import { ReopenThreadCommand } from "../commands/reopen-thread.command";

/**
 * Closing and reopening the open thread (#287). The chat publishes the `thread` context with its `threadId` and
 * `threadState` (`open`, `closed`, `archived`); the hub decides who may.
 */
export const threadStateActions = [
	defineAction({
		id: "thread.close",
		label: "actions.thread.closeThread",
		where: "thread",
		keybinding: "x",
		command: ({ data }) =>
			data.threadId && data.threadState === "open"
				? CloseThreadCommand({ threadId: data.threadId })
				: null,
	}),
	defineAction({
		id: "thread.reopen",
		label: "actions.thread.reopen",
		where: "thread",
		keybinding: "shift+r",
		command: ({ data }) =>
			data.threadId && (data.threadState === "closed" || data.threadState === "archived")
				? ReopenThreadCommand({ threadId: data.threadId })
				: null,
	}),
];
