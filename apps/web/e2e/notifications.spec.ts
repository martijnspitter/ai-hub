// Browser notifications (#100): opt-in per person, off by default; while on, a new inbox item raises a notification
// when the app isn't in view, and clicking it opens the thread.
import { expect, type Page, test } from "@playwright/test";
import {
	anna,
	bob,
	channel,
	inboxEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";

const dev = channel("dev");
const root = message(
	"msg_root",
	"msg_root",
	bob,
	"Starting the migration.",
	"2026-12-01T10:00:00Z",
);

type Permission = "default" | "granted" | "denied";

interface FakeNotifications {
	/** What the person answers when asked for permission. */
	readonly answer: Permission;
	/** Whether the tab is visible and focused. */
	readonly inView: boolean;
}

/**
 * Replaces the Notification API and the page's visibility with fakes the test controls (as a script: e2e code has no
 * DOM types). `shown` records every notification as `{ title, body, tag }`; `clickNotification(i)` clicks one. The
 * permission survives a reload, like a browser's.
 */
async function fakeNotifications(page: Page, initial: Permission, fake: FakeNotifications) {
	await page.addInitScript({
		content: `(() => {
			const fake = ${JSON.stringify(fake)};
			const shown = [];
			const instances = [];
			const closed = [];
			class FakeNotification {
				static permission = localStorage.getItem("test:permission") ?? ${JSON.stringify(initial)};
				static async requestPermission() {
					FakeNotification.permission = fake.answer;
					localStorage.setItem("test:permission", fake.answer);
					return fake.answer;
				}
				constructor(title, options = {}) {
					this.onclick = null;
					shown.push({ title, body: options.body, tag: options.tag });
					this.tag = options.tag;
					instances.push(this);
				}
				close() { closed.push(this.tag); }
			}
			globalThis.Notification = FakeNotification;
			globalThis.shown = shown;
			globalThis.closedTags = closed;
			globalThis.setInView = (inView) => {
				fake.inView = inView;
				window.dispatchEvent(new Event(inView ? "focus" : "blur"));
			};
			globalThis.clickNotification = (i) => instances[i]?.onclick?.();
			Object.defineProperty(document, "visibilityState", {
				get: () => (fake.inView ? "visible" : "hidden"),
			});
			document.hasFocus = () => fake.inView;
		})();`,
	});
}

const shown = (page: Page) => page.evaluate("globalThis.shown");
const toggle = (page: Page) => page.getByRole("region", { name: "Notifications" });
// The opt-in lives in Settings → Notifications (#283): `g n` opens it, `Esc` goes back to the page you were on.
const openSettings = async (page: Page) => {
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("n");
	await expect(page).toHaveURL(/\/settings\/notifications$/);
};
const backToApp = async (page: Page) => {
	await page.keyboard.press("Escape");
	await expect(page).not.toHaveURL(/\/settings\//);
};

/** Bob replies in Anna's thread: the message and the inbox item it creates for her. */
function bobReplies(seq: number, id: string, body: string) {
	const reply = message(id, "msg_root", bob, body, "2026-12-01T10:05:00Z");
	return [
		messagePosted(seq, reply),
		inboxEvent(seq + 1, "inbox.item_created", {
			item_id: `inb_${id}`,
			recipient_id: "usr_anna",
			kind: "reply",
			message_id: id,
			thread_id: "msg_root",
			space_id: dev.id,
		}),
	];
}

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockInbox(page, []);
	await mockChannelThreads(page, dev, [thread(root, 1, "2026-12-01T10:05:00Z")]);
	await mockThread(page, thread(root, 1, "2026-12-01T10:05:00Z"), [root]);
});

test("off by default; turned on, a reply in the background notifies and clicking opens the thread", async ({
	page,
}) => {
	await fakeNotifications(page, "default", { answer: "granted", inView: false });
	const stream = await mockLiveEventStream(page);
	await page.goto("/inbox");
	await openSettings(page);
	await expect(toggle(page)).toContainText("Off.");
	await backToApp(page);

	stream.publish(...bobReplies(1, "msg_r1", "Before you opted in."));
	await expect(page.getByRole("link", { name: /Inbox/ })).toContainText("1");
	expect(await shown(page)).toEqual([]);

	await openSettings(page);
	await toggle(page).getByRole("button", { name: "Turn on" }).click();
	await expect(toggle(page)).toContainText("On in this browser");
	await backToApp(page);

	stream.publish(...bobReplies(3, "msg_r2", "PR is up:\n\nhttps://example.test/pull/1"));
	await expect
		.poll(() => shown(page))
		.toEqual([
			{
				title: "Bob replied in your thread",
				body: "PR is up: https://example.test/pull/1",
				tag: "inb_msg_r2",
			},
		]);
	await page.evaluate("globalThis.clickNotification(0)");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
});

test("the opt-in is remembered in this browser, and turning off stops notifications", async ({
	page,
}) => {
	await fakeNotifications(page, "default", { answer: "granted", inView: false });
	const stream = await mockLiveEventStream(page);
	await page.goto("/inbox");
	await openSettings(page);
	await toggle(page).getByRole("button", { name: "Turn on" }).click();
	await expect(toggle(page)).toContainText("On in this browser");

	await page.reload();
	await expect(toggle(page)).toContainText("On in this browser");

	await toggle(page).getByRole("button", { name: "Turn off" }).click();
	await expect(toggle(page)).toContainText("Off.");
	await backToApp(page);
	stream.publish(...bobReplies(1, "msg_r1", "Nobody hears this."));
	await expect(page.getByRole("link", { name: /Inbox/ })).toContainText("1");
	expect(await shown(page)).toEqual([]);
});

test("no notification while you are looking at the app", async ({ page }) => {
	await fakeNotifications(page, "granted", { answer: "granted", inView: true });
	const stream = await mockLiveEventStream(page);
	await page.goto("/inbox");
	await openSettings(page);
	await toggle(page).getByRole("button", { name: "Turn on" }).click();
	await expect(toggle(page)).toContainText("On in this browser");
	await backToApp(page);

	stream.publish(...bobReplies(1, "msg_r1", "You see this in the app."));
	await expect(page.getByRole("link", { name: /Inbox/ })).toContainText("1");
	expect(await shown(page)).toEqual([]);
});

test("a browser that blocks notifications says how to allow them", async ({ page }) => {
	await fakeNotifications(page, "denied", { answer: "denied", inView: false });
	await mockLiveEventStream(page);
	await page.goto("/inbox");
	await openSettings(page);

	await expect(toggle(page)).toContainText("Blocked in this browser.");
	await expect(toggle(page).getByRole("button")).toHaveCount(0);
});

test("reading the thread closes its notification that is still on screen (#238)", async ({
	page,
}) => {
	const reply = message("msg_r1", "msg_root", bob, "PR is up.", "2026-12-01T10:05:00Z");
	await mockInbox(page, [
		{
			id: "inb_msg_r1",
			kind: "reply",
			state: "pending",
			recipient: anna,
			message_id: reply.id,
			thread_id: reply.thread_id,
			channel_id: reply.channel_id,
			message: reply,
			created_at: reply.created_at,
			updated_at: reply.created_at,
		},
	]);
	await fakeNotifications(page, "granted", { answer: "granted", inView: false });
	const stream = await mockLiveEventStream(page);
	const reads = await mockMarkThreadRead(page);
	await page.goto("/inbox");
	await openSettings(page);
	await toggle(page).getByRole("button", { name: "Turn on" }).click();
	await expect(toggle(page)).toContainText("On in this browser");
	await backToApp(page);
	stream.publish(...bobReplies(1, "msg_r1", "PR is up."));
	await expect.poll(() => shown(page)).toHaveLength(1);

	// Opening the thread in a tab nobody looks at reads nothing; coming back to it does, and the notification closes.
	await page.getByRole("list", { name: "Inbox" }).getByRole("link", { name: "Open" }).click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	await expect(page.getByRole("heading", { name: "Starting the migration." })).toBeVisible();
	expect(reads).toHaveLength(0);
	expect(await page.evaluate("globalThis.closedTags")).toEqual([]);

	await page.evaluate("globalThis.setInView(true)");

	await expect.poll(() => reads.length).toBe(1);
	expect(reads[0]?.postDataJSON()).toEqual({ up_to_seq: 2 });
	await expect.poll(() => page.evaluate("globalThis.closedTags")).toEqual(["inb_msg_r1"]);
});
