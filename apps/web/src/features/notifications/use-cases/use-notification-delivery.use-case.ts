import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useInboxArrivalsRepository } from "../repositories/use-inbox-arrivals.repository";
import { NotificationsServiceToken } from "../services/notifications.service";

/**
 * Delivers browser notifications for new inbox items: one per item that arrives while the app is open but not in view
 * (while the person has opted in). The app's frame renders it, so it runs on every page, Settings included.
 */
export function useNotificationDelivery() {
	const service = useInjected(NotificationsServiceToken);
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
}
