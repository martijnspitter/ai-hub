import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";
import type { EditScheduledInput } from "../types/scheduled-message.types";

/**
 * operationId `edit_scheduled_message`: changes the text, the time (a reschedule) or both, at the version it was read at
 * (`If-Match`). The change arrives as `message.schedule_edited`, so nothing is dispatched here.
 */
export const EditScheduledMessageCommand = defineCommand<EditScheduledInput, void>(
	"edit_scheduled_message",
	"remote",
);

export function createEditScheduledMessageHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof EditScheduledMessageCommand>> {
	return async (command) => {
		await adapter.edit(command.payload, idempotencyKeyOf(command));
	};
}
