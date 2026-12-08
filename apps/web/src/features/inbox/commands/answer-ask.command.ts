import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { askAnswering } from "../store/pending-answers.slice";

/**
 * operationId `answer_ask`: the request itself (#292: an answer that can be undone gets here through
 * `queue_answer_ask` after its undo window; one that can't be undone is confirmed and sent at once). Answered from an
 * inbox item, the item leaves the list at once (optimistic); `ask.answered` and the item's `inbox.item_done` confirm
 * it. A choice or approve ask takes a `note` with its answer (#406). The answer shows as sending until that event. From an approval card (#90, `itemId` null) the card changes when
 * `message.card_updated` arrives. Only the people asked may answer, never an agent:
 * the hub decides (ADR-0027).
 */
export const AnswerAskCommand = defineCommand<
	{
		readonly itemId: string | null;
		readonly askId: string;
		readonly answer: string;
		readonly note?: string;
	},
	void
>("answer_ask", "remote");

export function createAnswerAskHandler(
	adapter: IInboxAdapter,
): CommandHandler<ReturnType<typeof AnswerAskCommand>> {
	return (command, { dispatch }) => {
		dispatch(askAnswering({ itemId: command.payload.itemId, askId: command.payload.askId }));
		return adapter.answerAsk(
			command.payload.askId,
			command.payload.answer,
			idempotencyKeyOf(command),
			command.payload.note,
		);
	};
}
