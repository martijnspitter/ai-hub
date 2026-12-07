// Web Push in the web app (#427, web part of #104): the opt-in in Settings → Notifications, per browser, shown only when
// the hub sends push; sign-out removes this browser's subscription; a push notification opens its thread. The browser's
// Notification, Push API and service worker are fakes the test controls (the worker's own behaviour is tested in
// lint/push-sw.test.ts, the real thing was tried by hand against a hub with keys).
import { expect, type Page, type Request, type Route, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockInbox,
	mockMarkThreadRead,
	mockServerInfo,
	mockSession,
	mockSignOut,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev");
const root = message(
	"msg_root",
	"msg_root",
	bob,
	"Starting the migration.",
	"2026-12-01T10:00:00Z",
);
const item = {
	id: "inb_1",
	kind: "reply" as const,
	state: "pending" as const,
	recipient: anna,
	message_id: root.id,
	thread_id: root.thread_id,
	channel_id: root.channel_id,
	message: root,
	created_at: root.created_at,
	updated_at: root.created_at,
};

// A key as the hub serves it: base64url. These bytes are 251, 255, 1, 2 (not a real key).
const publicKey = "-_8BAg";

interface FakeBrowser {
	/** What the person answers when asked for permission. */
	readonly answer: "granted" | "denied";
	/** A browser without service workers or the Push API (an insecure origin, an old Safari). */
	readonly unsupported?: boolean;
}

/**
 * Replaces the Notification API, the Push API and the service worker with fakes (as a script: e2e code has no DOM
 * types). `registered` lists the worker URLs, `subscribeKeys` the `applicationServerKey`s. The permission and the
 * subscription survive a reload, like a browser's.
 */
async function fakeBrowser(
	page: Page,
	initial: "default" | "granted" | "denied",
	fake: FakeBrowser,
) {
	await page.addInitScript({
		content: `(() => {
			const fake = ${JSON.stringify(fake)};
			globalThis.registered = [];
			globalThis.subscribeKeys = [];
			class FakeNotification {
				static permission = localStorage.getItem("test:permission") ?? ${JSON.stringify(initial)};
				static async requestPermission() {
					FakeNotification.permission = fake.answer;
					localStorage.setItem("test:permission", fake.answer);
					return fake.answer;
				}
			}
			globalThis.Notification = FakeNotification;
			if (fake.unsupported) {
				Object.defineProperty(navigator, "serviceWorker", { configurable: true, value: undefined });
				delete window.PushManager;
				return;
			}
			globalThis.PushManager = class PushManager {};
			const subscription = () => ({
				toJSON: () => ({
					endpoint: "https://push.example.test/send/abc123",
					expirationTime: null,
					keys: { p256dh: "BPubKeyBytes", auth: "AuthBytes" },
				}),
				unsubscribe: async () => {
					localStorage.removeItem("test:subscription");
					return true;
				},
			});
			const pushManager = {
				getSubscription: async () => (localStorage.getItem("test:subscription") ? subscription() : null),
				subscribe: async (options) => {
					globalThis.subscribeKeys.push(Array.from(options.applicationServerKey));
					localStorage.setItem("test:subscription", "1");
					return subscription();
				},
			};
			const registration = { pushManager };
			Object.defineProperty(navigator, "serviceWorker", {
				configurable: true,
				value: {
					register: async (url) => {
						globalThis.registered.push(url);
						return registration;
					},
					ready: Promise.resolve(registration),
					getRegistration: async () => registration,
				},
			});
		})();`,
	});
}

interface PushHub {
	/** `GET /me/push` answers. */
	enabled: boolean;
	/** The bodies of `POST /me/push/subscriptions`. */
	readonly added: unknown[];
	/** Every request that changed something, in order: `add`, `remove psh_1`, `sign-out`. */
	readonly calls: string[];
}

async function mockPush(page: Page, enabled: boolean): Promise<PushHub> {
	const hub: PushHub = { enabled, added: [], calls: [] };
	await page.route(
		(url) => url.pathname === "/v1/me/push",
		(route) =>
			route.fulfill({ json: { enabled: hub.enabled, public_key: hub.enabled ? publicKey : "" } }),
	);
	await page.route(
		(url) => url.pathname === "/v1/me/push/subscriptions",
		async (route: Route) => {
			const request: Request = route.request();
			hub.added.push(request.postDataJSON());
			hub.calls.push("add");
			await route.fulfill({
				status: 201,
				json: { id: "psh_1", created_at: "2026-12-01T10:00:00Z" },
			});
		},
	);
	await page.route(
		(url) => url.pathname.startsWith("/v1/me/push/subscriptions/"),
		(route) => {
			hub.calls.push(`remove ${route.request().url().split("/").pop()}`);
			return route.fulfill({ status: 204 });
		},
	);
	return hub;
}

const loginForm = (page: Page) => page.getByRole("region", { name: "Sign in" });
// The account menu is in the app's frame: Esc leaves Settings for the page before it.
const signOut = async (page: Page) => {
	await page.keyboard.press("Escape");
	await expect(page).not.toHaveURL(/\/settings\//);
	await page.getByRole("button", { name: "Account menu" }).click();
	await page.getByRole("menuitem", { name: "Sign out" }).click();
	await expect(loginForm(page)).toBeVisible();
};

const section = (page: Page) => page.getByRole("region", { name: "When AI Hub is closed" });
const inTab = (page: Page) => page.getByRole("region", { name: "Notifications", exact: true });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockInbox(page, [item]);
	await mockChannelThreads(page, dev, [thread(root, 1, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 1, "2026-12-01T10:05:00Z"), [root]);
});

test("there is nothing to turn on when the hub sends no push", async ({ page }) => {
	await fakeBrowser(page, "default", { answer: "granted" });
	await mockPush(page, false);
	await page.goto("/settings/notifications");

	await expect(inTab(page)).toBeVisible();
	await expect(section(page)).toHaveCount(0);
});

test("turn on subscribes with the hub's key and tells the hub; it is still on after a reload; turn off removes it", async ({
	page,
}) => {
	await fakeBrowser(page, "default", { answer: "granted" });
	const hub = await mockPush(page, true);
	await page.goto("/settings/notifications");
	await expect(section(page)).toContainText("Off.");

	await section(page).getByRole("button", { name: "Turn on" }).click();

	await expect(section(page)).toContainText("On in this browser");
	expect(hub.added).toEqual([
		{
			endpoint: "https://push.example.test/send/abc123",
			keys: { p256dh: "BPubKeyBytes", auth: "AuthBytes" },
		},
	]);
	expect(await page.evaluate("globalThis.subscribeKeys")).toEqual([[251, 255, 1, 2]]);
	// The service worker is the app's own file, with its translated texts in the query.
	const registered = (await page.evaluate("globalThis.registered")) as string[];
	expect(registered).toHaveLength(1);
	const url = new URL(registered[0] ?? "", "http://hub.example.test");
	expect(url.pathname).toBe("/push-sw.js");
	expect(JSON.parse(url.searchParams.get("t") ?? "{}")).toMatchObject({
		title: "AI Hub",
		kinds: { ask: "Someone asks you something" },
	});

	await page.reload();
	await expect(section(page)).toContainText("On in this browser");

	await section(page).getByRole("button", { name: "Turn off" }).click();
	await expect(section(page)).toContainText("Off.");
	expect(hub.calls).toEqual(["add", "remove psh_1"]);

	await page.reload();
	await expect(section(page)).toContainText("Off.");
});

test("denied permission says so, and nothing is sent to the hub", async ({ page }) => {
	await fakeBrowser(page, "default", { answer: "denied" });
	const hub = await mockPush(page, true);
	await page.goto("/settings/notifications");

	await section(page).getByRole("button", { name: "Turn on" }).click();

	await expect(section(page)).toContainText("Blocked in this browser.");
	await expect(section(page).getByRole("button")).toHaveCount(0);
	expect(hub.calls).toEqual([]);
});

test("a browser that can't receive pushes says so", async ({ page }) => {
	await fakeBrowser(page, "default", { answer: "granted", unsupported: true });
	await mockPush(page, true);
	await page.goto("/settings/notifications");

	await expect(section(page)).toContainText("can't receive notifications when AI Hub is closed");
	await expect(section(page).getByRole("button")).toHaveCount(0);
});

test("signing out removes this browser's subscription first", async ({ page }) => {
	await fakeBrowser(page, "default", { answer: "granted" });
	const hub = await mockPush(page, true);
	await page.route("**/v1/auth/session", (route) => {
		hub.calls.push("sign-out");
		return route.fulfill({ status: 204 });
	});
	await page.goto("/inbox");
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("n");
	await section(page).getByRole("button", { name: "Turn on" }).click();
	await expect(section(page)).toContainText("On in this browser");

	await signOut(page);
	expect(hub.calls).toEqual(["add", "remove psh_1", "sign-out"]);
	expect(await page.evaluate("localStorage.getItem('ai-hub:push.subscription')")).toBeNull();
	expect(await page.evaluate("localStorage.getItem('test:subscription')")).toBeNull();
});

test("signing out still works when the hub can't remove the subscription", async ({ page }) => {
	await fakeBrowser(page, "default", { answer: "granted" });
	const hub = await mockPush(page, true);
	const signOuts = await mockSignOut(page);
	await page.goto("/inbox");
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("n");
	await section(page).getByRole("button", { name: "Turn on" }).click();
	await expect(section(page)).toContainText("On in this browser");
	await page.route(
		(url) => url.pathname.startsWith("/v1/me/push/subscriptions/"),
		(route) => route.abort("connectionrefused"),
	);

	await signOut(page);
	expect(signOuts).toHaveLength(1);
	expect(await page.evaluate("localStorage.getItem('test:subscription')")).toBeNull();
	expect(hub.calls).toEqual(["add"]);
});

test("a push notification's link opens the thread, and replaces itself in the history", async ({
	page,
}) => {
	await mockMarkThreadRead(page);
	await page.goto("/inbox");
	await page.goto("/threads/msg_root");

	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	await expect(page.getByText("Starting the migration.").first()).toBeVisible();
	await page.goBack();
	await expect(page).toHaveURL(/\/inbox$/);
});

test("a thread with no open inbox item leads to the inbox", async ({ page }) => {
	await page.goto("/threads/msg_unknown");

	await expect(page).toHaveURL(/\/inbox$/);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`Settings → Notifications in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await fakeBrowser(page, "default", { answer: "granted" });
		await mockPush(page, true);
		await page.goto("/settings/notifications");
		await section(page).getByRole("button", { name: "Turn on" }).click();
		await expect(section(page)).toContainText("On in this browser");
		await page.screenshot({ path: screenshotPath(`427-push-on-${theme}.png`) });
	});
}
