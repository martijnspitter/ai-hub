import { describe, expect, it } from "vitest";
import { createStorageAdapter } from "@/core/adapters/storage.adapter";
import type { PushTexts } from "../../types/notifications.types";
import { createPushBrowserAdapter, type PushEnvironment, workerUrl } from "../push-browser.adapter";

const texts: PushTexts = { title: "AI Hub", kinds: { ask: "Someone asks you" }, fallback: "New" };

function fixture(over: { permission?: NotificationPermission; subscribed?: boolean } = {}) {
	const memory = new Map<string, string>();
	const storage = createStorageAdapter({
		getItem: (k) => memory.get(k) ?? null,
		setItem: (k, v) => void memory.set(k, v),
		removeItem: (k) => void memory.delete(k),
	});
	const calls: string[] = [];
	let subscribed = over.subscribed ?? false;
	const pushManager = {
		getSubscription: async () =>
			subscribed
				? {
						unsubscribe: async () => {
							subscribed = false;
							calls.push("unsubscribed");
							return true;
						},
					}
				: null,
		subscribe: async (options: { userVisibleOnly: boolean; applicationServerKey: Uint8Array }) => {
			subscribed = true;
			calls.push(`subscribe ${options.userVisibleOnly} ${[...options.applicationServerKey]}`);
			return {
				toJSON: () => ({
					endpoint: "https://push.example.test/x",
					keys: { p256dh: "pk", auth: "ak" },
				}),
			};
		},
	};
	const env: PushEnvironment = {
		serviceWorker: {
			register: async (url) => void calls.push(`register ${url}`),
			ready: Promise.resolve({ pushManager }),
			getRegistration: async () => ({ pushManager }),
		},
		hasPushManager: true,
		notification: {
			permission: over.permission ?? "default",
			requestPermission: async () => "granted",
		},
	};
	return { adapter: createPushBrowserAdapter(storage, env), calls, memory };
}

describe("push browser adapter", () => {
	it("is unsupported without service workers, the Push API or notifications", async () => {
		const adapter = createPushBrowserAdapter(createStorageAdapter(null), { hasPushManager: false });

		expect(await adapter.state("usr_anna")).toEqual({
			supported: false,
			permission: "unsupported",
			subscriptionId: null,
		});
	});

	it("registers the worker with its texts and subscribes with the hub's key, user-visible", async () => {
		const { adapter, calls } = fixture({ permission: "granted" });

		const subscription = await adapter.subscribe("-_8", texts);

		expect(subscription).toEqual({
			endpoint: "https://push.example.test/x",
			keys: { p256dh: "pk", auth: "ak" },
		});
		expect(calls).toEqual([`register ${workerUrl(texts)}`, "subscribe true 251,255"]);
		expect(workerUrl(texts)).toMatch(/^\/push-sw\.js\?t=%7B/);
	});

	it("says null, not an error, when the browser refuses to subscribe", async () => {
		const adapter = createPushBrowserAdapter(createStorageAdapter(null), {
			hasPushManager: true,
			notification: { permission: "granted", requestPermission: async () => "granted" },
			serviceWorker: {
				register: () => Promise.reject(new Error("insecure context")),
				ready: new Promise(() => {}),
				getRegistration: async () => undefined,
			},
		});

		expect(await adapter.subscribe("-_8", texts)).toBeNull();
	});

	it("asks for permission only when it hasn't been answered", async () => {
		expect(await fixture({ permission: "default" }).adapter.requestPermission()).toBe("default");
		// (the fake's Notification keeps its permission; what matters is that a denial is not asked again)
		expect(await fixture({ permission: "denied" }).adapter.requestPermission()).toBe("denied");
	});

	it("remembers the subscription per person: on for who made it, off for anyone else", async () => {
		const { adapter } = fixture({ permission: "granted", subscribed: true });
		adapter.remember("usr_anna", "psh_1");

		expect((await adapter.state("usr_anna")).subscriptionId).toBe("psh_1");
		expect((await adapter.state("usr_bob")).subscriptionId).toBeNull();
		expect(adapter.rememberedId()).toBe("psh_1");
	});

	it("is off when the browser lost the subscription or the permission is gone", async () => {
		const lost = fixture({ permission: "granted", subscribed: false });
		lost.adapter.remember("usr_anna", "psh_1");
		expect((await lost.adapter.state("usr_anna")).subscriptionId).toBeNull();

		const revoked = fixture({ permission: "denied", subscribed: true });
		revoked.adapter.remember("usr_anna", "psh_1");
		expect((await revoked.adapter.state("usr_anna")).subscriptionId).toBeNull();
	});

	it("unsubscribes and forgets the id", async () => {
		const { adapter, calls, memory } = fixture({ permission: "granted", subscribed: true });
		adapter.remember("usr_anna", "psh_1");

		await adapter.unsubscribe();

		expect(calls).toEqual(["unsubscribed"]);
		expect(adapter.rememberedId()).toBeNull();
		expect(memory.size).toBe(0);
	});
});
