import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { useNotificationSettingsRepository } from "../repositories/use-notification-settings.repository";
import { NotificationsServiceToken } from "../services/notifications.service";

/** `unsupported`: this browser has no notifications. `blocked`: the person (or a policy) denied them here. */
export type NotificationsStatus = "unsupported" | "blocked" | "off" | "on";

/**
 * The opt-in for browser notifications of new inbox items, per person on this browser (Settings → Notifications).
 * Delivering them is `useNotificationDelivery`, which the app's frame runs.
 */
export function useNotifications() {
	const service = useInjected(NotificationsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const { enabled, permission } = useNotificationSettingsRepository();

	useEffect(() => {
		void service.loadSettings();
	}, [service]);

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
