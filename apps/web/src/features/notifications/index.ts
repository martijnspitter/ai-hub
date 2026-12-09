// Public surface of the notifications feature: browser notifications for new inbox items (#100), opt-in per person.

export { notificationsFeature } from "./notifications.feature";
// The mute and follow menu of a channel or thread (#295), which the chat draws in its headers and sidebar.
export { toNotifyViewModel } from "./services/notify.mapper";
export type { NotifyViewModel } from "./types/notify.types";
export { NotificationDeliveryView } from "./views/notification-delivery.view";
export { NotificationsToggleView } from "./views/notifications-toggle.view";
export { NotifyMenuView } from "./views/notify-menu.view";
export { PushToggleView } from "./views/push-toggle.view";
