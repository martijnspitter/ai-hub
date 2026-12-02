import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { type TranslationKey, translate } from "@/core/i18n/translate";
import type { InboxItemKind } from "@/features/inbox";
import { DisableNotificationsCommand } from "../commands/disable-notifications.command";
import { EnableNotificationsCommand } from "../commands/enable-notifications.command";
import { LoadNotificationSettingsCommand } from "../commands/load-notification-settings.command";
import { ShowInboxNotificationCommand } from "../commands/show-inbox-notification.command";
import type {
	InboxArrivalRecord,
	InboxNotification,
	NotificationSettings,
} from "../types/notifications.types";

export interface INotificationsService {
	loadSettings(): Promise<CommandResult<void>>;
	enable(): Promise<CommandResult<NotificationSettings>>;
	disable(): Promise<CommandResult<void>>;
	/** Shows a new inbox item (once its message is known). */
	notify(record: InboxArrivalRecord): Promise<CommandResult<void>>;
}

export const NotificationsServiceToken = createToken<INotificationsService>("NotificationsService");

const titles: Record<InboxItemKind, TranslationKey> = {
	mention: "notifications.kind.mention",
	dm: "notifications.kind.dm",
	reply: "notifications.kind.reply",
	ask: "notifications.kind.ask",
};

/** How much of the message a notification shows. */
const previewLength = 140;

/** The notification for an inbox item: who and why as the title, the start of the message, and its thread. */
export function toInboxNotification({
	arrival,
	message,
	channelName,
}: InboxArrivalRecord): InboxNotification {
	const text = (message?.body ?? "").replace(/\s+/g, " ").trim();
	return {
		itemId: arrival.itemId,
		title: translate(titles[arrival.kind], { author: message?.author.display_name ?? "" }),
		body: text.length > previewLength ? `${text.slice(0, previewLength - 1)}…` : text,
		path:
			channelName === null
				? `/direct/${encodeURIComponent(arrival.spaceId)}/threads/${encodeURIComponent(arrival.threadId)}`
				: `/channels/${encodeURIComponent(channelName)}/threads/${encodeURIComponent(arrival.threadId)}`,
	};
}

export class NotificationsService implements INotificationsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadSettings(): Promise<CommandResult<void>> {
		return this.#bus.execute(LoadNotificationSettingsCommand());
	}

	enable(): Promise<CommandResult<NotificationSettings>> {
		return this.#bus.execute(EnableNotificationsCommand());
	}

	disable(): Promise<CommandResult<void>> {
		return this.#bus.execute(DisableNotificationsCommand());
	}

	notify(record: InboxArrivalRecord): Promise<CommandResult<void>> {
		return this.#bus.execute(ShowInboxNotificationCommand(toInboxNotification(record)));
	}
}
