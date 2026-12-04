// The browser notifier: the Notification API while a tab is open (ADR-0009: notifiers are adapters). The opt-in is
// remembered per browser through the storage adapter.
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createToken } from "@/core/di/container";
import type {
	NotificationPermissionState,
	NotificationSettings,
} from "../types/notifications.types";

export interface INotifierAdapter {
	/** The stored opt-in and the browser's permission. On only when both say yes. */
	settings(): NotificationSettings;
	/** Asks the browser for permission (if it hasn't been answered) and stores the opt-in when granted. */
	enable(): Promise<NotificationSettings>;
	disable(): NotificationSettings;
	/** Whether the person is looking at the app: the tab is visible and the window has focus. */
	isAppInView(): boolean;
	show(notification: {
		readonly title: string;
		readonly body: string;
		/** One notification per tag: an item shown twice replaces itself. */
		readonly tag: string;
		/** The thread it is about, so reading the thread can close it. */
		readonly threadId: string;
		readonly onClick: () => void;
	}): void;
	/** Closes the notifications still on screen for a thread (you read it). */
	closeThread(threadId: string): void;
}

export const NotifierAdapterToken = createToken<INotifierAdapter>("NotifierAdapter");

/** The parts of the Notification API the adapter uses. */
export interface NotificationApi {
	readonly permission: NotificationPermission;
	requestPermission(): Promise<NotificationPermission>;
	new (
		title: string,
		options?: NotificationOptions,
	): {
		onclick: ((event: Event) => void) | null;
		close(): void;
	};
}

/** The parts of the page the adapter reads and focuses. */
export interface PageLike {
	readonly visibilityState: DocumentVisibilityState;
	hasFocus(): boolean;
	focus(): void;
}

const enabledKey = "notifications.enabled";

export function createBrowserNotifierAdapter(
	storage: IStorageAdapter,
	api: NotificationApi | undefined = globalThis.Notification,
	page: PageLike = {
		get visibilityState() {
			return document.visibilityState;
		},
		hasFocus: () => document.hasFocus(),
		focus: () => window.focus(),
	},
): INotifierAdapter {
	// The notifications this tab has shown that may still be on screen, by thread.
	const shown = new Map<string, { close(): void }[]>();
	const permission = (): NotificationPermissionState => api?.permission ?? "unsupported";
	const settings = (): NotificationSettings => ({
		enabled: permission() === "granted" && storage.get(enabledKey) === "true",
		permission: permission(),
	});
	return {
		settings,
		async enable() {
			if (api && api.permission === "default") {
				await api.requestPermission();
			}
			if (permission() === "granted") {
				storage.set(enabledKey, "true");
			}
			return settings();
		},
		disable() {
			storage.remove(enabledKey);
			return settings();
		},
		isAppInView: () => page.visibilityState === "visible" && page.hasFocus(),
		show({ title, body, tag, threadId, onClick }) {
			if (api?.permission !== "granted") {
				return;
			}
			const notification = new api(title, { body, tag });
			shown.set(threadId, [...(shown.get(threadId) ?? []), notification]);
			notification.onclick = () => {
				page.focus();
				onClick();
				notification.close();
			};
		},
		closeThread(threadId) {
			for (const notification of shown.get(threadId) ?? []) {
				notification.close();
			}
			shown.delete(threadId);
		},
	};
}
