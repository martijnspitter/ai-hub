import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IPendingAnswerTimers } from "../adapters/pending-answer-timers.adapter";

/** Local command (#292): the person closed the toast, so the waiting answer is sent now instead of in a few seconds. */
export const SendAnswerAskNowCommand = defineCommand<{ readonly askId: string }, void>(
	"send_answer_ask_now",
	"local",
);

export function createSendAnswerAskNowHandler(
	timers: IPendingAnswerTimers,
): CommandHandler<ReturnType<typeof SendAnswerAskNowCommand>> {
	return (command) => {
		timers.flush(command.payload.askId);
	};
}
