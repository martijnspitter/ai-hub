import { shallowEqual, useSelector } from "react-redux";
import { selectNotificationSettings } from "../store/notifications.slice";
import type { NotificationSettings } from "../types/notifications.types";

export function useNotificationSettingsRepository(): NotificationSettings {
	return useSelector(selectNotificationSettings, shallowEqual);
}
