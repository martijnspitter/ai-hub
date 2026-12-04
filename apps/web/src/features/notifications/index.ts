// Public surface of the notifications feature: browser notifications for new inbox items (#100), opt-in per person.
export { notificationsActions } from "./actions/notifications.action";
export { registerNotificationsFeature } from "./notifications.feature";
export { type NotificationsRootState, notificationsReducer } from "./store/notifications.slice";
export { NotificationsToggleView } from "./views/notifications-toggle.view";
