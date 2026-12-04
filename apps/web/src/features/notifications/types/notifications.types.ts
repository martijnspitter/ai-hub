import type { Message } from "@/features/channels";
import type { InboxItemKind } from "@/features/inbox";

/** Whether this browser may show notifications: the Notification API's permission, or `unsupported`. */
export type NotificationPermissionState = "default" | "granted" | "denied" | "unsupported";

/** Opt-in per person, on this browser: nothing notifies until they turn it on and the browser allows it. */
export interface NotificationSettings {
	readonly enabled: boolean;
	readonly permission: NotificationPermissionState;
}

/** An inbox item that arrived (as an event) while notifications were on, waiting to be shown. */
export interface InboxArrival {
	readonly itemId: string;
	readonly kind: InboxItemKind;
	readonly messageId: string;
	readonly threadId: string;
	readonly spaceId: string;
}

/** An arrival with what a notification shows: its message (once known) and the channel it is in. */
export interface InboxArrivalRecord {
	readonly arrival: InboxArrival;
	readonly message: Message | null;
	/** The channel's name; null for a direct conversation. */
	readonly channelName: string | null;
}

/** What the notifier shows: `path` is the app route that clicking opens. */
export interface InboxNotification {
	readonly itemId: string;
	readonly threadId: string;
	readonly title: string;
	readonly body: string;
	readonly path: string;
}
