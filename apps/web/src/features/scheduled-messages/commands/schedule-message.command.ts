import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";
import { scheduledMessageSaved } from "../store/scheduled-messages.slice";
import type { ScheduledMessage, ScheduleInput } from "../types/scheduled-message.types";

/**
 * Holds a message for later (#309): the hub's `post_message` / `reply_to_thread` with `send_at`, which answers 202 with the
 * scheduled message. Resolves to it.
 */
export const ScheduleMessageCommand = defineCommand<ScheduleInput, ScheduledMessage>(
	"schedule_message",
	"remote",
);

export function createScheduleMessageHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof ScheduleMessageCommand>> {
	return async (command, { dispatch }) => {
		const scheduled = await adapter.schedule(command.payload, idempotencyKeyOf(command));
		dispatch(scheduledMessageSaved(scheduled));
		return scheduled;
	};
}
