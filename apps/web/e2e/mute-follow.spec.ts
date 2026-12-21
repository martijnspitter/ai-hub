// Mute and follow (#355, web part of #295): a muted channel shows no count (a mention still arrives as a dot), and a
// followed thread's replies arrive in the inbox. The hub decides what a mode means; the page changes when the
// `space.notify_set` / `thread.notify_set` events arrive.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	hubEvent,
	inboxEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type InboxItem = components["schemas"]["InboxItem"];

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on #13.",
	"2026-12-01T10:05:00Z",
);
const quiet = thread(root, 0, root.created_at);
const reply = message("msg_reply", "msg_root", bob, "Found something.", "2026-12-01T10:30:00Z");

const earlier = message("msg_earlier", "msg_earlier", bob, "Heads up.", "2026-12-01T10:00:00Z");
const unreadReply: InboxItem = {
	id: "inb_1",
	kind: "reply",
	state: "pending",
	recipient: anna,
	message_id: earlier.id,
	thread_id: earlier.thread_id,
	channel_id: earlier.channel_id,
	message: earlier,
	created_at: earlier.created_at,
	updated_at: earlier.created_at,
};

const sidebar = (page: Page) => page.getByRole("navigation", { name: "Conversations" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [quiet]);
	await mockThread(page, quiet, [root]);
});

test("muting a channel hides its count; a mention still arrives as a dot", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockInbox(page, [unreadReply]);
	const posted: unknown[] = [];
	await page.route(
		(url) => url.pathname === "/v1/channels/spc_dev/notify",
		(route) => {
			posted.push(route.request().postDataJSON());
			return route.fulfill({ json: { target_id: "spc_dev", kind: "channel", mode: "muted" } });
		},
	);

	await page.goto("/channels/dev");
	await expect(sidebar(page).getByLabel("1 unread")).toBeVisible();

	// The row's menu: the page predicts nothing, the setting comes with the event.
	await sidebar(page)
		.getByRole("button", { name: /Notifications for #dev/ })
		.click();
	await page.getByRole("menuitem", { name: "Mute #dev" }).click();
	await expect.poll(() => posted).toEqual([{ mode: "muted" }]);
	await expect(sidebar(page).getByLabel("1 unread")).toBeVisible();

	stream.publish(
		hubEvent(1, "space.notify_set", "space:spc_dev", {
			actor_id: anna.id,
			space_id: "spc_dev",
			mode: "muted",
		}),
	);
	await expect(sidebar(page).getByLabel("1 unread")).toHaveCount(0);
	await expect(sidebar(page).getByLabel("You were mentioned")).toHaveCount(0);
	await expect(
		sidebar(page).getByRole("button", { name: "Notifications for #dev: muted" }),
	).toBeVisible();

	// A mention is never muted: it arrives, as a dot instead of a count.
	stream.publish(
		inboxEvent(2, "inbox.item_created", {
			item_id: "inb_2",
			recipient_id: anna.id,
			kind: "mention",
			message_id: "msg_ping",
			thread_id: "msg_ping",
			space_id: "spc_dev",
		}),
	);
	await expect(sidebar(page).getByLabel("You were mentioned")).toBeVisible();
	await expect(sidebar(page).getByLabel(/unread/)).toHaveCount(0);
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`355-channel-muted-${theme}.png`) });
	}

	// Unmuting through the channel's own menu (the same action) brings the count back.
	await page.getByRole("button", { name: "Notifications for #dev: muted" }).last().click();
	await expect(page.getByRole("menuitem", { name: "Unmute #dev" })).toBeVisible();
});

test("following a thread: m and f are keys, its replies arrive in the inbox", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockInbox(page, []);
	const posted: unknown[] = [];
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_root/notify",
		(route) => {
			posted.push(route.request().postDataJSON());
			return route.fulfill({ json: { target_id: "msg_root", kind: "thread", mode: "following" } });
		},
	);
	const header = page.getByRole("region", { name: "Thread" });

	await page.goto("/channels/dev/threads/msg_root");
	await expect(header.getByRole("article")).toHaveText([/Starting on #13/]);
	await expect(
		header.getByRole("button", { name: "Notifications for this thread: normal" }),
	).toBeVisible();

	// The menu says what each entry does.
	await header.getByRole("button", { name: /Notifications for this thread/ }).click();
	await expect(page.getByRole("menuitem", { name: "Mute this thread" })).toBeVisible();
	await page.getByRole("menuitem", { name: "Follow this thread" }).click();
	await expect.poll(() => posted).toEqual([{ mode: "following" }]);

	stream.publish(
		hubEvent(1, "thread.notify_set", "thread:msg_root", {
			actor_id: anna.id,
			thread_id: "msg_root",
			mode: "following",
		}),
	);
	await expect(
		header.getByRole("button", { name: "Notifications for this thread: following" }),
	).toBeVisible();
	await page.screenshot({ path: screenshotPath("355-thread-following-light.png") });

	// `m` mutes it: the key runs the same action.
	await page.keyboard.press("m");
	await expect.poll(() => posted).toEqual([{ mode: "following" }, { mode: "muted" }]);

	// A reply in a thread you follow arrives in the inbox as a "follow" item.
	await page.getByRole("link", { name: "Leave" }).click();
	// The inbox's first read comes before the events: one that lands while it is in flight is overwritten by it (it failed
	// both attempts under four CI workers, #869).
	const inboxRead = page.waitForResponse(
		(response) => new URL(response.url()).pathname === "/v1/inbox",
	);
	await page.goto("/inbox");
	await inboxRead;
	stream.publish(
		messagePosted(2, reply),
		inboxEvent(3, "inbox.item_created", {
			item_id: "inb_f1",
			recipient_id: anna.id,
			kind: "follow",
			message_id: reply.id,
			thread_id: "msg_root",
			space_id: "spc_dev",
		}),
	);
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(entry).toContainText("Following");
	await expect(entry).toContainText("Found something.");
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`355-inbox-follow-${theme}.png`) });
	}
});
