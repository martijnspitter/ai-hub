import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxItemCompleting } from "../store/inbox.slice";

/**
 * operationId `answer_ask`: answered from an inbox item, the item leaves the list at once (optimistic); `ask.answered`
 * and the item's `inbox.item_done` confirm it. Answered from an approval card (#90, `itemId` null) nothing is
 * predicted: the card changes when `message.card_updated` arrives. Only the people asked may answer, never an agent:
 * the hub decides (ADR-0027).
 */
export const AnswerAskCommand = defineCommand<
	{ readonly itemId: string | null; readonly askId: string; readonly answer: string },
	void
>("answer_ask", "remote");

export function createAnswerAskHandler(
	adapter: IInboxAdapter,
): CommandHandler<ReturnType<typeof AnswerAskCommand>> {
	return (command, { dispatch }) => {
		if (command.payload.itemId !== null) {
			dispatch(inboxItemCompleting(command.payload.itemId));
		}
		return adapter.answerAsk(
			command.payload.askId,
			command.payload.answer,
			idempotencyKeyOf(command),
		);
	};
}
