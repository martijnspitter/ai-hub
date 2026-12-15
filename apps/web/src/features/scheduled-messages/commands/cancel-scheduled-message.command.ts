import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";
import { scheduledMessageRemoved } from "../store/scheduled-messages.slice";

/** operationId `cancel_scheduled_message`: it will not be posted, and its text is gone. */
export const CancelScheduledMessageCommand = defineCommand<{ readonly id: string }, void>(
	"cancel_scheduled_message",
	"remote",
);

export function createCancelScheduledMessageHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof CancelScheduledMessageCommand>> {
	return async (command, { dispatch }) => {
		await adapter.cancel(command.payload.id);
		dispatch(scheduledMessageRemoved(command.payload.id));
	};
}
