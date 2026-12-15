import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";

/**
 * operationId `send_scheduled_message_now`: the hub posts it now, as you. It leaves the list with the `message.posted`
 * that carries its `scheduled_id`, so nothing is dispatched here.
 */
export const SendScheduledMessageNowCommand = defineCommand<{ readonly id: string }, void>(
	"send_scheduled_message_now",
	"remote",
);

export function createSendScheduledMessageNowHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof SendScheduledMessageNowCommand>> {
	return async (command) => {
		await adapter.sendNow(command.payload.id, idempotencyKeyOf(command));
	};
}
