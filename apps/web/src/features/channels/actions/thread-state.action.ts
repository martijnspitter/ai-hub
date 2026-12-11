import { defineAction } from "@/core/actions/action";
import { ReopenThreadCommand } from "../commands/reopen-thread.command";

/**
 * Reopening the open thread (closing is the thread-lifecycle feature's) (#287). The chat publishes the `thread` context with its `threadId` and
 * `threadState` (`open`, `closed`, `archived`); the hub decides who may.
 */
export const threadStateActions = [
	defineAction({
		id: "thread.reopen",
		group: "thread",
		label: "actions.thread.reopen",
		where: "thread",
		keybinding: "shift+r",
		command: ({ data }) =>
			data.threadId && (data.threadState === "closed" || data.threadState === "archived")
				? ReopenThreadCommand({ threadId: data.threadId })
				: null,
	}),
];
