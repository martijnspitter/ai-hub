import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { INotifierAdapter } from "../adapters/notifier.adapter";
import { inboxArrivalHandled } from "../store/notifications.slice";
import type { InboxNotification } from "../types/notifications.types";

/**
 * Local command: shows a new inbox item as a browser notification, unless the person is looking at the app (they see
 * it there). Clicking the notification opens the item's thread. Either way the arrival leaves the queue.
 */
export const ShowInboxNotificationCommand = defineCommand<InboxNotification, void>(
	"show_inbox_notification",
	"local",
);

export function createShowInboxNotificationHandler(
	notifier: INotifierAdapter,
	openPath: (path: string) => void,
): CommandHandler<ReturnType<typeof ShowInboxNotificationCommand>> {
	return ({ payload }, { dispatch }) => {
		if (!notifier.isAppInView()) {
			notifier.show({
				title: payload.title,
				body: payload.body,
				tag: payload.itemId,
				threadId: payload.threadId,
				onClick: () => openPath(payload.path),
			});
		}
		dispatch(inboxArrivalHandled(payload.itemId));
	};
}
