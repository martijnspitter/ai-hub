import { defineAction } from "@/core/actions/action";
import { SendAnswerAskNowCommand } from "../commands/send-answer-ask-now.command";
import { UndoAnswerAskCommand } from "../commands/undo-answer-ask.command";

export const pendingAnswerActions = [
	// The toast's Undo, and `mod+z` while a toast shows (the toast publishes the `pending-answer` context).
	defineAction({
		id: "ask.undo",
		group: "inbox",
		label: "actions.ask.undo",
		where: "pending-answer",
		keybinding: "mod+z",
		command: ({ data }) => UndoAnswerAskCommand({ askId: data.undoAskId || null }),
	}),
	// Closing the toast sends the waiting answer now.
	defineAction({
		id: "ask.sendNow",
		group: "inbox",
		label: "actions.ask.sendNow",
		where: "global",
		command: ({ data }) => (data.askId ? SendAnswerAskNowCommand({ askId: data.askId }) : null),
	}),
];
