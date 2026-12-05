import { useNotificationDelivery } from "../use-cases/use-notification-delivery.use-case";

/** Draws nothing: keeps notifications of new inbox items running while the app is open. */
export function NotificationDeliveryView() {
	useNotificationDelivery();
	return null;
}
