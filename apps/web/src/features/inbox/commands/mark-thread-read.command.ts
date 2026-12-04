import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IInboxAdapter } from "../adapters/inbox.adapter";
import { inboxThreadReading } from "../store/inbox.slice";

/**
 * operationId `mark_thread_read`: your open mention, dm and reply items in the thread leave the list at once
 * (optimistic, never an ask); the `inbox.item_done` events confirm. Only up to `upToSeq`, the newest event you have
 * seen, so a message that arrives just after isn't swallowed.
 */
export const MarkThreadReadCommand = defineCommand<
	{ readonly threadId: string; readonly upToSeq: number },
	void
>("mark_thread_read", "remote");

export function createMarkThreadReadHandler(
	adapter: IInboxAdapter,
): CommandHandler<ReturnType<typeof MarkThreadReadCommand>> {
	return (command, { dispatch }) => {
		dispatch(inboxThreadReading(command.payload.threadId));
		return adapter.markThreadRead(
			command.payload.threadId,
			command.payload.upToSeq,
			idempotencyKeyOf(command),
		);
	};
}
