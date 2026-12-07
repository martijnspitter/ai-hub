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

/** What the hub says about Web Push (`get_push_config`): on only when it has VAPID keys. */
export interface PushConfig {
	readonly enabled: boolean;
	/** The VAPID public key (base64url) a browser subscribes with; empty when push is off. */
	readonly publicKey: string;
}

/** A browser's push subscription as `PushSubscription.toJSON()` gives it: secrets, only ever sent to the hub. */
export interface PushSubscriptionJson {
	readonly endpoint: string;
	readonly keys: { readonly p256dh: string; readonly auth: string };
}

/** What this browser knows: whether it can receive pushes, its permission, and the hub's id of its subscription. */
export interface PushBrowserState {
	readonly supported: boolean;
	readonly permission: NotificationPermissionState;
	/** The id (`psh_…`) the hub gave this browser's subscription for the person signed in, or null. */
	readonly subscriptionId: string | null;
}

/** The hub's config and this browser's state together: what Settings → Notifications shows. */
export interface PushState extends PushBrowserState {
	/** False until the config is read: nothing shows before then. */
	readonly loaded: boolean;
	readonly enabled: boolean;
	readonly publicKey: string;
}

/** The words of a notification, translated by the app and handed to the service worker (`push-sw.js`). */
export interface PushTexts {
	readonly title: string;
	/** By the kind of inbox item the hub pushes. */
	readonly kinds: Readonly<Record<string, string>>;
	/** For a kind this app doesn't know. */
	readonly fallback: string;
}
