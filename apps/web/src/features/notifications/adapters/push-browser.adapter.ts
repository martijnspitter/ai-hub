// This browser's side of Web Push (#104): the service worker, the permission and the push subscription. The id the
// hub gave the subscription is remembered per browser (local storage: it is an id, not a secret) together with who
// it was made for, so someone else signing in on this browser doesn't see a subscription that isn't theirs.
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createToken } from "@/core/di/container";
import { base64UrlToBytes } from "@/shared/lib/base64url";
import type {
	NotificationPermissionState,
	PushBrowserState,
	PushSubscriptionJson,
	PushTexts,
} from "../types/notifications.types";

export interface IPushBrowserAdapter {
	/** Whether this browser can receive pushes, its permission, and the subscription id kept for `userId`. */
	state(userId: string): Promise<PushBrowserState>;
	/** Asks for permission when it hasn't been answered; the permission after. */
	requestPermission(): Promise<NotificationPermissionState>;
	/** Registers the worker (with its texts) and subscribes with the hub's public key; null when the browser refuses. */
	subscribe(publicKey: string, texts: PushTexts): Promise<PushSubscriptionJson | null>;
	/** Remembers the id the hub gave this browser's subscription, for `userId`. */
	remember(userId: string, subscriptionId: string): void;
	/** The id kept for this browser, whoever it was for (what signing out removes). */
	rememberedId(): string | null;
	/** Drops the browser's subscription and the remembered id. Never throws: there is nothing more to do about a failure. */
	unsubscribe(): Promise<void>;
}

export const PushBrowserAdapterToken = createToken<IPushBrowserAdapter>("PushBrowserAdapter");

interface PushManagerLike {
	getSubscription(): Promise<{ unsubscribe(): Promise<boolean> } | null>;
	subscribe(options: {
		userVisibleOnly: boolean;
		applicationServerKey: Uint8Array<ArrayBuffer>;
	}): Promise<{ toJSON(): unknown }>;
}

interface ServiceWorkerLike {
	register(url: string, options: { scope: string }): Promise<unknown>;
	readonly ready: Promise<{ readonly pushManager: PushManagerLike }>;
	getRegistration(scope?: string): Promise<{ readonly pushManager: PushManagerLike } | undefined>;
}

/** The parts of the browser the adapter uses. */
export interface PushEnvironment {
	readonly serviceWorker?: ServiceWorkerLike | undefined;
	readonly hasPushManager: boolean;
	readonly notification?:
		| {
				readonly permission: NotificationPermission;
				requestPermission(): Promise<NotificationPermission>;
		  }
		| undefined;
}

const storedKey = "push.subscription";
const workerPath = "/push-sw.js";

function browserEnvironment(): PushEnvironment {
	return {
		...(typeof navigator !== "undefined" && navigator.serviceWorker
			? { serviceWorker: navigator.serviceWorker as unknown as ServiceWorkerLike }
			: {}),
		hasPushManager: typeof window !== "undefined" && "PushManager" in window,
		...(typeof Notification !== "undefined" ? { notification: Notification } : {}),
	};
}

/** The worker's URL: its texts travel in the query, so another language is another worker the browser updates. */
export function workerUrl(texts: PushTexts): string {
	return `${workerPath}?t=${encodeURIComponent(JSON.stringify(texts))}`;
}

function remembered(storage: IStorageAdapter): { id: string; userId: string } | null {
	try {
		const value: unknown = JSON.parse(storage.get(storedKey) ?? "null");
		if (value && typeof value === "object" && "id" in value && "userId" in value) {
			const { id, userId } = value;
			if (typeof id === "string" && typeof userId === "string" && id !== "") {
				return { id, userId };
			}
		}
	} catch {
		// Not ours: treated as nothing remembered.
	}
	return null;
}

export function createPushBrowserAdapter(
	storage: IStorageAdapter,
	env: PushEnvironment = browserEnvironment(),
): IPushBrowserAdapter {
	const supported =
		env.serviceWorker !== undefined && env.hasPushManager && env.notification !== undefined;
	const permission = (): NotificationPermissionState =>
		env.notification?.permission ?? "unsupported";
	const current = async () => {
		try {
			const registration = await env.serviceWorker?.getRegistration("/");
			return (await registration?.pushManager.getSubscription()) ?? null;
		} catch {
			return null;
		}
	};
	return {
		async state(userId) {
			if (!supported) {
				return { supported: false, permission: permission(), subscriptionId: null };
			}
			const kept = remembered(storage);
			// Kept for someone else, or the browser lost the subscription (cleared site data, revoked permission).
			const live =
				kept?.userId === userId && permission() === "granted" && (await current()) !== null;
			return {
				supported: true,
				permission: permission(),
				subscriptionId: live && kept ? kept.id : null,
			};
		},
		async requestPermission() {
			if (env.notification?.permission === "default") {
				await env.notification.requestPermission();
			}
			return permission();
		},
		async subscribe(publicKey, texts) {
			if (!env.serviceWorker) {
				return null;
			}
			try {
				await env.serviceWorker.register(workerUrl(texts), { scope: "/" });
				const registration = await env.serviceWorker.ready;
				const subscription = await registration.pushManager.subscribe({
					userVisibleOnly: true,
					applicationServerKey: base64UrlToBytes(publicKey),
				});
				const { endpoint, keys } = subscription.toJSON() as Partial<PushSubscriptionJson>;
				return endpoint && keys?.p256dh && keys.auth
					? { endpoint, keys: { p256dh: keys.p256dh, auth: keys.auth } }
					: null;
			} catch {
				// The worker didn't register, or the push service or the key was refused: this browser can't subscribe.
				return null;
			}
		},
		remember(userId, subscriptionId) {
			storage.set(storedKey, JSON.stringify({ id: subscriptionId, userId }));
		},
		rememberedId: () => remembered(storage)?.id ?? null,
		async unsubscribe() {
			storage.remove(storedKey);
			try {
				await (await current())?.unsubscribe();
			} catch {
				// The push service is gone or the browser refuses: the hub drops what it can't reach (410).
			}
		},
	};
}
