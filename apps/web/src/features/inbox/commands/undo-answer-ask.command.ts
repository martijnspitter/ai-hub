import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IPendingAnswerTimers } from "../adapters/pending-answer-timers.adapter";
import { answerDiscarded } from "../store/pending-answers.slice";

/**
 * Local command (#292): Undo. The waiting answer is cancelled and never sent; the ask can be answered again. `askId`
 * null undoes the answer given last (the keybinding). Also how a failed send gives the ask back.
 */
export const UndoAnswerAskCommand = defineCommand<{ readonly askId: string | null }, void>(
	"undo_answer_ask",
	"local",
);

export function createUndoAnswerAskHandler(
	timers: IPendingAnswerTimers,
): CommandHandler<ReturnType<typeof UndoAnswerAskCommand>> {
	return (command, { dispatch }) => {
		const { askId } = command.payload;
		if (askId === null) {
			dispatch(answerDiscarded(timers.cancelLatest()));
			return;
		}
		timers.cancel(askId);
		dispatch(answerDiscarded(askId));
	};
}
