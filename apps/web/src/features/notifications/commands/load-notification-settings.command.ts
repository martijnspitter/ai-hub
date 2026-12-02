import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { INotifierAdapter } from "../adapters/notifier.adapter";
import { notificationSettingsChanged } from "../store/notifications.slice";

/** Local command: reads the stored opt-in and the browser's permission. */
export const LoadNotificationSettingsCommand = defineCommand<void, void>(
	"load_notification_settings",
	"local",
);

export function createLoadNotificationSettingsHandler(
	notifier: INotifierAdapter,
): CommandHandler<ReturnType<typeof LoadNotificationSettingsCommand>> {
	return (_command, { dispatch }) => {
		dispatch(notificationSettingsChanged(notifier.settings()));
	};
}
