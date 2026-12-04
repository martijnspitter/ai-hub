import { describe, expect, it } from "vitest";
import { createStorageAdapter, type StorageLike } from "@/core/adapters/storage.adapter";
import {
	createBrowserNotifierAdapter,
	type NotificationApi,
	type PageLike,
} from "../notifier.adapter";

function memoryStorage(): StorageLike {
	const items = new Map<string, string>();
	return {
		getItem: (key) => items.get(key) ?? null,
		setItem: (key, value) => {
			items.set(key, value);
		},
		removeItem: (key) => {
			items.delete(key);
		},
	};
}

interface Shown {
	readonly title: string;
	readonly options: NotificationOptions | undefined;
	onclick: ((event: Event) => void) | null;
	closed: boolean;
}

/** A fake Notification API: `answer` is what the person picks when asked. */
function fakeApi(permission: NotificationPermission, answer: NotificationPermission = permission) {
	const shown: Shown[] = [];
	let asked = 0;
	const api = class {
		static permission = permission;
		static async requestPermission() {
			asked++;
			api.permission = answer;
			return answer;
		}
		onclick: ((event: Event) => void) | null = null;
		constructor(title: string, options?: NotificationOptions) {
			const record: Shown = { title, options, onclick: null, closed: false };
			shown.push(record);
			Object.defineProperty(this, "onclick", {
				set: (handler) => {
					record.onclick = handler;
				},
			});
			this.close = () => {
				record.closed = true;
			};
		}
		close() {}
	} satisfies NotificationApi;
	return { api, shown, asked: () => asked };
}

const page = (visible: boolean, focused: boolean): PageLike & { focused: number } => {
	const p = {
		focused: 0,
		visibilityState: visible ? ("visible" as const) : ("hidden" as const),
		hasFocus: () => focused,
		focus: () => {
			p.focused++;
		},
	};
	return p;
};

describe("browser notifier adapter", () => {
	it("is off by default, even when the browser already allows notifications", () => {
		const { api } = fakeApi("granted");
		const notifier = createBrowserNotifierAdapter(createStorageAdapter(memoryStorage()), api);

		expect(notifier.settings()).toEqual({ enabled: false, permission: "granted" });
	});

	it("asks for permission when turned on and remembers the opt-in only if granted", async () => {
		const storage = createStorageAdapter(memoryStorage());
		const granted = fakeApi("default", "granted");
		const notifier = createBrowserNotifierAdapter(storage, granted.api);

		await expect(notifier.enable()).resolves.toEqual({ enabled: true, permission: "granted" });
		expect(granted.asked()).toBe(1);
		expect(createBrowserNotifierAdapter(storage, granted.api).settings().enabled).toBe(true);
		expect(notifier.disable()).toEqual({ enabled: false, permission: "granted" });
		expect(notifier.settings().enabled).toBe(false);

		const denied = fakeApi("default", "denied");
		const refused = createBrowserNotifierAdapter(createStorageAdapter(memoryStorage()), denied.api);
		await expect(refused.enable()).resolves.toEqual({ enabled: false, permission: "denied" });
	});

	it("doesn't ask again once the browser has an answer", async () => {
		const denied = fakeApi("denied");
		const notifier = createBrowserNotifierAdapter(
			createStorageAdapter(memoryStorage()),
			denied.api,
		);

		await expect(notifier.enable()).resolves.toEqual({ enabled: false, permission: "denied" });
		expect(denied.asked()).toBe(0);
	});

	it("says unsupported without the Notification API", async () => {
		const notifier = createBrowserNotifierAdapter(createStorageAdapter(memoryStorage()), undefined);

		await expect(notifier.enable()).resolves.toEqual({ enabled: false, permission: "unsupported" });
	});

	it("knows when the person is looking at the app", () => {
		const storage = createStorageAdapter(memoryStorage());
		const { api } = fakeApi("granted");

		expect(createBrowserNotifierAdapter(storage, api, page(true, true)).isAppInView()).toBe(true);
		expect(createBrowserNotifierAdapter(storage, api, page(true, false)).isAppInView()).toBe(false);
		expect(createBrowserNotifierAdapter(storage, api, page(false, false)).isAppInView()).toBe(
			false,
		);
	});

	it("shows a notification; clicking focuses the app, runs onClick and closes it", () => {
		const { api, shown } = fakeApi("granted");
		const tab = page(false, false);
		const opened: string[] = [];
		const notifier = createBrowserNotifierAdapter(createStorageAdapter(memoryStorage()), api, tab);

		notifier.show({
			title: "Bob replied",
			body: "PR is up",
			tag: "inb_1",
			threadId: "msg_1",
			onClick: () => opened.push("thread"),
		});

		expect(shown).toMatchObject([
			{ title: "Bob replied", options: { body: "PR is up", tag: "inb_1" } },
		]);
		shown[0]?.onclick?.(new Event("click"));
		expect(opened).toEqual(["thread"]);
		expect(tab.focused).toBe(1);
		expect(shown[0]?.closed).toBe(true);
	});

	it("closes the notifications still on screen for a thread, and only that thread's", () => {
		const { api, shown } = fakeApi("granted");
		const notifier = createBrowserNotifierAdapter(
			createStorageAdapter(memoryStorage()),
			api,
			page(false, false),
		);
		const show = (tag: string, threadId: string) =>
			notifier.show({ title: "Bob replied", body: "", tag, threadId, onClick: () => {} });
		show("inb_1", "msg_1");
		show("inb_2", "msg_1");
		show("inb_3", "msg_9");

		notifier.closeThread("msg_1");

		expect(shown.map((notification) => notification.closed)).toEqual([true, true, false]);
	});
});
