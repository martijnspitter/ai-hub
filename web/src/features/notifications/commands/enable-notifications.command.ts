import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { INotifierAdapter } from "../adapters/notifier.adapter";
import { notificationSettingsChanged } from "../store/notifications.slice";
import type { NotificationSettings } from "../types/notifications.types";

/** Local command: opts in on this browser, asking for permission first. On only if the browser allows it. */
export const EnableNotificationsCommand = defineCommand<void, NotificationSettings>(
	"enable_notifications",
	"local",
);

export function createEnableNotificationsHandler(
	notifier: INotifierAdapter,
): CommandHandler<ReturnType<typeof EnableNotificationsCommand>> {
	return async (_command, { dispatch }) => {
		const settings = await notifier.enable();
		dispatch(notificationSettingsChanged(settings));
		return settings;
	};
}
