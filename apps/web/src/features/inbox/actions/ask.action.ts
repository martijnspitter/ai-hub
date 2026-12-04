import { defineAction } from "@/core/actions/action";
import { AnswerAskCommand } from "../commands/answer-ask.command";
import { ChangeAskConfirmationCommand } from "../commands/change-ask-confirmation.command";

/**
 * On the selected ask (the inbox publishes it while an item has focus): `approve` is `confirm` when the answer can't
 * be undone (it waits for its confirmation, like the button) or `answer`; `deny` is `answer`. Absent: not an option.
 */
export const askActions = [
	defineAction({
		id: "ask.approve",
		label: "actions.ask.approve",
		where: "ask",
		keybinding: "a",
		command: ({ data }) =>
			data.approve === "answer"
				? AnswerAskCommand({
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
				? AnswerAskCommand({ itemId: data.itemId ?? null, askId: data.askId ?? "", answer: "deny" })
				: null,
	}),
];
