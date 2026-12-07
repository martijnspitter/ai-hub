import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { SignOutHooksToken } from "@/core/adapters/sign-out-hooks.adapter";
import { StorageAdapterToken } from "@/core/adapters/storage.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { INBOX_ITEM_CREATED, INBOX_ITEM_DISMISSED, INBOX_ITEM_DONE } from "@/features/inbox";
import { notificationsActions } from "./actions/notifications.action";
import { pushActions } from "./actions/push.action";
import { createBrowserNotifierAdapter, NotifierAdapterToken } from "./adapters/notifier.adapter";
import { createPushBrowserAdapter, PushBrowserAdapterToken } from "./adapters/push-browser.adapter";
import { createPushHubAdapter, PushHubAdapterToken } from "./adapters/push-hub.adapter";
import {
	AddPushSubscriptionCommand,
	createAddPushSubscriptionHandler,
} from "./commands/add-push-subscription.command";
import {
	CloseThreadNotificationsCommand,
	createCloseThreadNotificationsHandler,
} from "./commands/close-thread-notifications.command";
import {
	createDisableNotificationsHandler,
	DisableNotificationsCommand,
} from "./commands/disable-notifications.command";
import {
	createEnableNotificationsHandler,
	EnableNotificationsCommand,
} from "./commands/enable-notifications.command";
import {
	createGetPushConfigHandler,
	GetPushConfigCommand,
} from "./commands/get-push-config.command";
import {
	createLoadNotificationSettingsHandler,
	LoadNotificationSettingsCommand,
} from "./commands/load-notification-settings.command";
import {
	createRemovePushSubscriptionHandler,
	RemovePushSubscriptionCommand,
} from "./commands/remove-push-subscription.command";
import {
	createShowInboxNotificationHandler,
	ShowInboxNotificationCommand,
} from "./commands/show-inbox-notification.command";
import { NotificationsService, NotificationsServiceToken } from "./services/notifications.service";
import { notificationsReducer } from "./store/notifications.slice";
import { pushReducer } from "./store/push.slice";

/**
 * Wires the feature's notifier, service and command handlers into the app container and bus. `openPath` navigates
 * the app to a route (clicking a notification opens its thread).
 */
function registerNotificationsFeature(
	container: Container,
	bus: CommandBus,
	openPath: (path: string) => void,
): void {
	container
		.register(NotifierAdapterToken, (c) =>
			createBrowserNotifierAdapter(c.resolve(StorageAdapterToken)),
		)
		.register(PushHubAdapterToken, (c) => createPushHubAdapter(c.resolve(HubApiClientToken)))
		.register(PushBrowserAdapterToken, (c) =>
			createPushBrowserAdapter(c.resolve(StorageAdapterToken)),
		)
		.register(
			NotificationsServiceToken,
			(c) => new NotificationsService(c.resolve(CommandBusToken)),
		);
	const notifier = container.resolve(NotifierAdapterToken);
	const pushHub = container.resolve(PushHubAdapterToken);
	const pushBrowser = container.resolve(PushBrowserAdapterToken);
	// Signing out removes this browser's push subscription first, while the session can still authorize it: the next
	// person on a shared computer must not get your pushes.
	container.resolve(SignOutHooksToken).add(async () => {
		const id = pushBrowser.rememberedId();
		try {
			if (id) {
				await pushHub.removeSubscription(id);
			}
		} finally {
			await pushBrowser.unsubscribe();
		}
	});
	bus
		.register(LoadNotificationSettingsCommand, createLoadNotificationSettingsHandler(notifier))
		.register(EnableNotificationsCommand, createEnableNotificationsHandler(notifier))
		.register(CloseThreadNotificationsCommand, createCloseThreadNotificationsHandler(notifier))
		.register(DisableNotificationsCommand, createDisableNotificationsHandler(notifier))
		.register(GetPushConfigCommand, createGetPushConfigHandler(pushHub, pushBrowser))
		.register(AddPushSubscriptionCommand, createAddPushSubscriptionHandler(pushHub, pushBrowser))
		.register(
			RemovePushSubscriptionCommand,
			createRemovePushSubscriptionHandler(pushHub, pushBrowser),
		)
		.register(ShowInboxNotificationCommand, createShowInboxNotificationHandler(notifier, openPath));
}

/** The feature, as `app/features.ts` lists it. */
export const notificationsFeature = defineFeature({
	name: "notifications",
	// Queues new inbox items and clears the handled ones: subscribed here too, so it doesn't rely on the inbox feature.
	eventTypes: [INBOX_ITEM_CREATED, INBOX_ITEM_DONE, INBOX_ITEM_DISMISSED],
	reducers: { notifications: notificationsReducer, push: pushReducer },
	actions: [...notificationsActions, ...pushActions],
	register: ({ container, bus, openPath }) =>
		registerNotificationsFeature(container, bus, openPath),
});
