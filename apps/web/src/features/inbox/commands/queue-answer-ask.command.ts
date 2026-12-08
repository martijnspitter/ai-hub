import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type IPendingAnswerTimers, undoWindowMs } from "../adapters/pending-answer-timers.adapter";
import { answerQueued } from "../store/pending-answers.slice";

export interface QueuedAnswer {
	readonly itemId: string | null;
	readonly askId: string;
	readonly answer: string;
	/** The note that goes with the answer (#406), trimmed; absent without. */
	readonly note?: string;
}

/**
 * Local command (#292): the person answered an ask that can be undone. The answer waits in the store for a few
 * seconds (the toast offers Undo) and is then sent as `answer_ask`; nothing reaches the hub before that. Answers that
 * can't be undone are confirmed first and sent at once with `answer_ask`.
 */
export const QueueAnswerAskCommand = defineCommand<QueuedAnswer, void>("queue_answer_ask", "local");

/** `send` runs the answer's `answer_ask` when its window ends. */
export function createQueueAnswerAskHandler(
	timers: IPendingAnswerTimers,
	send: (answer: QueuedAnswer) => void,
): CommandHandler<ReturnType<typeof QueueAnswerAskCommand>> {
	return (command, { dispatch }) => {
		dispatch(answerQueued(command.payload));
		timers.schedule(command.payload.askId, undoWindowMs, () => send(command.payload));
	};
}
