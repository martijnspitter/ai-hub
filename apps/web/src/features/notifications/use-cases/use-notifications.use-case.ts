import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { useInboxArrivalsRepository } from "../repositories/use-inbox-arrivals.repository";
import { useNotificationSettingsRepository } from "../repositories/use-notification-settings.repository";
import { NotificationsServiceToken } from "../services/notifications.service";

/** `unsupported`: this browser has no notifications. `blocked`: the person (or a policy) denied them here. */
export type NotificationsStatus = "unsupported" | "blocked" | "off" | "on";

/**
 * Browser notifications for new inbox items, opt-in per person on this browser: the toggle, and (while on) one
 * notification per item that arrives while the app is open but not in view. Clicking one opens its thread.
 */
export function useNotifications() {
	const service = useInjected(NotificationsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const { enabled, permission } = useNotificationSettingsRepository();
	const arrivals = useInboxArrivalsRepository();

	useEffect(() => {
		void service.loadSettings();
	}, [service]);

	useEffect(() => {
		// Showing one takes it out of the queue at once (show_inbox_notification is local), so each shows once. The
		// message usually arrives in the same batch; until it does there is nothing to show yet.
		for (const record of arrivals) {
			if (record.message) {
				void service.notify(record);
			}
		}
	}, [arrivals, service]);

	const status: NotificationsStatus =
		permission === "unsupported"
			? "unsupported"
			: permission === "denied"
				? "blocked"
				: enabled
					? "on"
					: "off";
	return {
		viewModel: { status },
		handlers: {
			onEnable: () => void actions.runById("notifications.enable", contextOf({})),
			onDisable: () => void actions.runById("notifications.disable", contextOf({})),
		},
	};
}
