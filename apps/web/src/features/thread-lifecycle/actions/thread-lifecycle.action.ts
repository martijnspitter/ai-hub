import { type ActionContext, defineAction } from "@/core/actions/action";
import { ArchiveThreadCommand } from "../commands/archive-thread.command";
import { ChangeCloseConfirmationCommand } from "../commands/change-close-confirmation.command";
import { CloseThreadCommand } from "../commands/close-thread.command";

// The command centre adds `origin: command-centre` to what it runs: a refusal because of open asks is then asked there too.
const originOf = ({ data }: ActionContext) =>
	data.origin === "command-centre" ? { origin: "command-centre" as const } : {};

const close = (context: ActionContext) =>
	context.data.threadId && context.data.threadState === "open"
		? CloseThreadCommand({ threadId: context.data.threadId, ...originOf(context) })
		: null;

const archive = (context: ActionContext) =>
	context.data.threadId && context.data.threadState !== "archived"
		? ArchiveThreadCommand({ threadId: context.data.threadId, ...originOf(context) })
		: null;

/**
 * Closing and archiving a thread (#287, #545, #584). The chat publishes the `thread` context with `threadId` and
 * `threadState` (`open`, `closed`, `archived`), and a list of threads publishes `thread-row` with the same for the
 * selected one, so `x` and `shift+E` work on either. The hub decides who may, and refuses while asks are open for you
 * (`thread.confirm`, "close anyway", repeats the call and cancels them; `thread.keepOpen` leaves it).
 */
export const threadLifecycleActions = [
	defineAction({
		id: "thread.close",
		group: "thread",
		label: "actions.thread.closeThread",
		where: "thread",
		keybinding: "x",
		command: close,
	}),
	defineAction({
		id: "thread.archive",
		group: "thread",
		label: "actions.thread.archive",
		where: "thread",
		keybinding: "shift+e",
		command: archive,
	}),
	defineAction({
		id: "thread.closeSelected",
		group: "thread",
		label: "actions.thread.closeSelected",
		where: "thread-row",
		keybinding: "x",
		command: close,
	}),
	defineAction({
		id: "thread.archiveSelected",
		group: "thread",
		label: "actions.thread.archiveSelected",
		where: "thread-row",
		keybinding: "shift+e",
		command: archive,
	}),
	// "Close anyway" / "Archive anyway": the call again, cancelling the asks open for you.
	defineAction({
		id: "thread.confirm",
		group: "thread",
		label: "actions.thread.confirmClose",
		where: "global",
		command: ({ data }) =>
			!data.threadId
				? null
				: data.intent === "archive"
					? ArchiveThreadCommand({ threadId: data.threadId, anyway: true })
					: CloseThreadCommand({ threadId: data.threadId, anyway: true }),
	}),
	defineAction({
		id: "thread.keepOpen",
		group: "thread",
		label: "actions.thread.keepOpen",
		where: "global",
		command: ({ data }) =>
			data.threadId
				? ChangeCloseConfirmationCommand({ threadId: data.threadId, change: "dismiss" })
				: null,
	}),
	// The command centre showed the confirmation; the thread shows it from now on.
	defineAction({
		id: "thread.confirmShown",
		group: "thread",
		label: "actions.thread.confirmShown",
		where: "global",
		command: ({ data }) =>
			data.threadId
				? ChangeCloseConfirmationCommand({ threadId: data.threadId, change: "shown" })
				: null,
	}),
];
