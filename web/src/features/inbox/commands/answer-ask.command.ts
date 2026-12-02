import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxItemCompleting } from "../store/inbox.slice";

/**
 * operationId `answer_ask`: the ask's item leaves the list at once (optimistic); `ask.answered` and the item's
 * `inbox.item_done` confirm it. Only the people asked may answer, never an agent: the hub decides (ADR-0027).
 */
export const AnswerAskCommand = defineCommand<
	{ readonly itemId: string; readonly askId: string; readonly answer: string },
	void
>("answer_ask", "remote");

export function createAnswerAskHandler(
	adapter: IInboxAdapter,
): CommandHandler<ReturnType<typeof AnswerAskCommand>> {
	return (command, { dispatch }) => {
		dispatch(inboxItemCompleting(command.payload.itemId));
		return adapter.answerAsk(
			command.payload.askId,
			command.payload.answer,
			idempotencyKeyOf(command),
		);
	};
}
