import { useEffect, useRef } from "react";
import { useInjected } from "@/core/di/use-injected";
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
	const { enabled, permission } = useNotificationSettingsRepository();
	const arrivals = useInboxArrivalsRepository();
	const notified = useRef(new Set<string>());

	useEffect(() => {
		void service.loadSettings();
	}, [service]);

	useEffect(() => {
		for (const record of arrivals) {
			// The message usually arrives in the same batch; until it does there is nothing to show yet.
			if (record.message && !notified.current.has(record.arrival.itemId)) {
				notified.current.add(record.arrival.itemId);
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
			onEnable: () => void service.enable(),
			onDisable: () => void service.disable(),
		},
	};
}
