import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";
import { scheduledMessageRemoved } from "../store/scheduled-messages.slice";

/** operationId `send_scheduled_message_now`: the hub posts it now, as you; it leaves the list. */
export const SendScheduledMessageNowCommand = defineCommand<{ readonly id: string }, void>(
	"send_scheduled_message_now",
	"remote",
);

export function createSendScheduledMessageNowHandler(
	adapter: IScheduledMessagesAdapter,
): CommandHandler<ReturnType<typeof SendScheduledMessageNowCommand>> {
	return async (command, { dispatch }) => {
		await adapter.sendNow(command.payload.id);
		dispatch(scheduledMessageRemoved(command.payload.id));
	};
}
