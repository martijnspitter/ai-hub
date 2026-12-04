import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { INotifierAdapter } from "../adapters/notifier.adapter";

/** Local command: you read a thread, so the browser notifications still on screen for it close. */
export const CloseThreadNotificationsCommand = defineCommand<{ readonly threadId: string }, void>(
	"close_thread_notifications",
	"local",
);

export function createCloseThreadNotificationsHandler(
	notifier: INotifierAdapter,
): CommandHandler<ReturnType<typeof CloseThreadNotificationsCommand>> {
	return ({ payload }) => {
		notifier.closeThread(payload.threadId);
	};
}
