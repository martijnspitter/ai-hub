import { StorageAdapterToken } from "@/core/adapters/storage.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createBrowserNotifierAdapter, NotifierAdapterToken } from "./adapters/notifier.adapter";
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
	createLoadNotificationSettingsHandler,
	LoadNotificationSettingsCommand,
} from "./commands/load-notification-settings.command";
import {
	createShowInboxNotificationHandler,
	ShowInboxNotificationCommand,
} from "./commands/show-inbox-notification.command";
import { NotificationsService, NotificationsServiceToken } from "./services/notifications.service";

/**
 * Wires the feature's notifier, service and command handlers into the app container and bus. `openPath` navigates
 * the app to a route (clicking a notification opens its thread).
 */
export function registerNotificationsFeature(
	container: Container,
	bus: CommandBus,
	openPath: (path: string) => void,
): void {
	container
		.register(NotifierAdapterToken, (c) =>
			createBrowserNotifierAdapter(c.resolve(StorageAdapterToken)),
		)
		.register(
			NotificationsServiceToken,
			(c) => new NotificationsService(c.resolve(CommandBusToken)),
		);
	const notifier = container.resolve(NotifierAdapterToken);
	bus
		.register(LoadNotificationSettingsCommand, createLoadNotificationSettingsHandler(notifier))
		.register(EnableNotificationsCommand, createEnableNotificationsHandler(notifier))
		.register(CloseThreadNotificationsCommand, createCloseThreadNotificationsHandler(notifier))
		.register(DisableNotificationsCommand, createDisableNotificationsHandler(notifier))
		.register(ShowInboxNotificationCommand, createShowInboxNotificationHandler(notifier, openPath));
}
