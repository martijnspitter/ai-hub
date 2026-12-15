import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";

/**
 * operationId `cancel_scheduled_message`: it will not be posted, and its text is gone everywhere. It leaves the list with
 * `message.schedule_cancelled`, so nothing is dispatched here.
 */
export const CancelScheduledMessageCommand = defineCommand<{ readonly id: string }, void>(
	"cancel_scheduled_message",
	"remote",
);

export function createCancelScheduledMessageHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof CancelScheduledMessageCommand>> {
	return async (command) => {
		await adapter.cancel(command.payload.id);
	};
}
