import { defineReadCommand } from "@/core/commands/read-command";
import type { IScheduledMessagesAdapter } from "../adapters/scheduled-messages.adapter";
import { scheduledMessagesLoaded } from "../store/scheduled-messages.slice";

/** operationId `list_scheduled_messages`: your own pending messages. */
export const ListScheduledMessagesCommand = defineReadCommand({
	type: "list_scheduled_messages",
	read: (adapter: IScheduledMessagesAdapter) => adapter.list(),
	store: scheduledMessagesLoaded,
});
