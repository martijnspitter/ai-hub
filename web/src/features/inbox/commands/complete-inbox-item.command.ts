import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxItemCompleting } from "../store/inbox.slice";

/** operationId `complete_inbox_item`: the item leaves the list at once (optimistic); `inbox.item_done` confirms. */
export const CompleteInboxItemCommand = defineCommand<{ readonly itemId: string }, void>(
	"complete_inbox_item",
	"remote",
);

export function createCompleteInboxItemHandler(
	adapter: IInboxAdapter,
): CommandHandler<ReturnType<typeof CompleteInboxItemCommand>> {
	return (command, { dispatch }) => {
		dispatch(inboxItemCompleting(command.payload.itemId));
		return adapter.completeInboxItem(command.payload.itemId, idempotencyKeyOf(command));
	};
}
