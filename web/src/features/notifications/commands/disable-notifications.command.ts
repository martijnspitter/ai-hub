import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { INotifierAdapter } from "../adapters/notifier.adapter";
import { notificationSettingsChanged } from "../store/notifications.slice";

/** Local command: opts out on this browser. */
export const DisableNotificationsCommand = defineCommand<void, void>(
	"disable_notifications",
	"local",
);

export function createDisableNotificationsHandler(
	notifier: INotifierAdapter,
): CommandHandler<ReturnType<typeof DisableNotificationsCommand>> {
	return (_command, { dispatch }) => {
		dispatch(notificationSettingsChanged(notifier.disable()));
	};
}
