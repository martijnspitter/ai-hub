import { defineAction } from "@/core/actions/action";
import { AnswerAskCommand } from "../commands/answer-ask.command";
import { ChangeAskConfirmationCommand } from "../commands/change-ask-confirmation.command";
import { QueueAnswerAskCommand } from "../commands/queue-answer-ask.command";
import { SendAnswerAskNowCommand } from "../commands/send-answer-ask-now.command";
import { UndoAnswerAskCommand } from "../commands/undo-answer-ask.command";

/**
 * `answer` is a button's way (an answer that waits a few seconds for Undo, #292, or its confirmation first when it
 * can't be undone; `now` is a confirmed answer, sent at once). The rest apply to the
 * selected ask (the inbox publishes it while an item has focus): `approve` is `confirm` when the answer can't
 * be undone (it waits for its confirmation, like the button) or `answer`; `deny` is `answer`. Absent: not an option.
 */
export const askActions = [
	defineAction({
		id: "ask.answer",
		label: "actions.ask.answer",
		where: "ask",
		command: ({ data }) =>
			!data.askId || !data.answer
				? null
				: data.confirm === "true"
					? ChangeAskConfirmationCommand({
							scope: data.scope ?? "",
							confirmation: {
								itemId: data.itemId || null,
								askId: data.askId,
								answer: data.answer,
							},
						})
					: data.now === "true"
						? AnswerAskCommand({
								itemId: data.itemId || null,
								askId: data.askId,
								answer: data.answer,
							})
						: QueueAnswerAskCommand({
								itemId: data.itemId || null,
								askId: data.askId,
								answer: data.answer,
							}),
	}),
	defineAction({
		id: "ask.approve",
		label: "actions.ask.approve",
		where: "ask",
		keybinding: "a",
		command: ({ data }) =>
			data.approve === "answer"
				? QueueAnswerAskCommand({
						itemId: data.itemId ?? null,
						askId: data.askId ?? "",
						answer: "approve",
					})
				: data.approve === "confirm"
					? ChangeAskConfirmationCommand({
							scope: data.scope ?? "",
							confirmation: {
								itemId: data.itemId ?? null,
								askId: data.askId ?? "",
								answer: "approve",
							},
						})
					: null,
	}),
	defineAction({
		id: "ask.deny",
		label: "actions.ask.deny",
		where: "ask",
		keybinding: "d",
		command: ({ data }) =>
			data.deny === "answer"
				? QueueAnswerAskCommand({
						itemId: data.itemId ?? null,
						askId: data.askId ?? "",
						answer: "deny",
					})
				: null,
	}),
	// The toast's Undo, and `mod+z` while a toast shows (the toast publishes the `pending-answer` context).
	defineAction({
		id: "ask.undo",
		label: "actions.ask.undo",
		where: "pending-answer",
		keybinding: "mod+z",
		command: ({ data }) => UndoAnswerAskCommand({ askId: data.undoAskId || null }),
	}),
	// Closing the toast sends the waiting answer now.
	defineAction({
		id: "ask.sendNow",
		label: "actions.ask.sendNow",
		where: "global",
		command: ({ data }) => (data.askId ? SendAnswerAskNowCommand({ askId: data.askId }) : null),
	}),
];
