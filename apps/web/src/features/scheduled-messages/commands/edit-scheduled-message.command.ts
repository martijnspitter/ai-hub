import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";
import { scheduledMessageSaved } from "../store/scheduled-messages.slice";
import type { EditScheduledInput, ScheduledMessage } from "../types/scheduled-message.types";

/** operationId `edit_scheduled_message`: changes the text, the time (a reschedule) or both. Resolves to the message as it is now. */
export const EditScheduledMessageCommand = defineCommand<EditScheduledInput, ScheduledMessage>(
	"edit_scheduled_message",
	"remote",
);

export function createEditScheduledMessageHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof EditScheduledMessageCommand>> {
	return async (command, { dispatch }) => {
		const edited = await adapter.edit(command.payload);
		dispatch(scheduledMessageSaved(edited));
		return edited;
	};
}
