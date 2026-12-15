// The inbox (#27): what needs you, unread markers, jump to the thread, answer, mark done.

import type { components } from "../src/shared/api/schema.gen";
import { expect, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	inboxEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockCompleteInboxItem,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { readsSettled } from "./settle";

type InboxItem = components["schemas"]["InboxItem"];

const dev = channel("dev");
const mention = message(
	"msg_ask",
	"msg_ask",
	bob,
	"@anna can you review the migration?",
	"2026-12-01T10:05:00Z",
);
const item: InboxItem = {
	id: "inb_1",
	kind: "mention",
	state: "pending",
	recipient: anna,
	message_id: mention.id,
	thread_id: mention.thread_id,
	channel_id: mention.channel_id,
	message: mention,
	created_at: mention.created_at,
	updated_at: mention.created_at,
};

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(mention, 0, mention.created_at)]);
	await mockThread(page, thread(mention, 0, mention.created_at), [mention]);
});

test("answer a mention from the inbox: jump to the thread, reply, and it's done", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockInbox(page, [item]);
	const done = await mockCompleteInboxItem(page);
	const reads = await mockMarkThreadRead(page);
	const replies = await mockPost(page, "/v1/threads/msg_ask/replies", ({ body }) =>
		message("msg_answer", "msg_ask", anna, body, "2026-12-01T10:07:00Z"),
	);

	await page.goto("/inbox");
	await expect(
		page.getByRole("link", { name: /Inbox/ }).getByLabel("Items that need you"),
	).toHaveText("1");
	const conversations = page.getByRole("navigation", { name: "Conversations" });
	await expect(
		conversations.getByRole("link", { name: "#dev" }).getByLabel("1 unread"),
	).toBeVisible();
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(entry).toContainText("Mention");
	await expect(entry).toContainText("Bob");
	await expect(entry).toContainText("#dev");
	await expect(entry.locator("[data-mention]")).toHaveText("@anna");

	await entry.getByRole("link", { name: "Open" }).click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_ask$/);
	const composer = page.getByRole("combobox", { name: "Reply in thread" });
	await composer.fill("Looks good, merging.");
	await composer.press("Enter");

	await expect.poll(() => replies.length).toBe(1);
	expect(replies[0]?.postDataJSON()).toEqual({ body: "Looks good, merging." });
	// Opening the thread already read it (#238): the item is done there, so replying completes nothing by hand.
	expect(reads).toHaveLength(1);
	expect(done).toHaveLength(0);
	await expect(
		conversations.getByRole("link", { name: "#dev" }).getByLabel("1 unread"),
	).toHaveCount(0);

	// Its done event changes nothing more; a new item in another thread arrives live (one in the open thread is read).
	stream.publish(
		inboxEvent(1, "inbox.item_done", { item_id: "inb_1", recipient_id: anna.id }),
		inboxEvent(2, "inbox.item_created", {
			item_id: "inb_2",
			recipient_id: anna.id,
			kind: "reply",
			message_id: "msg_more",
			thread_id: "msg_other",
			space_id: "spc_dev",
		}),
	);
	await expect(
		page.getByRole("link", { name: /Inbox/ }).getByLabel("Items that need you"),
	).toHaveText("1");
});

test("mark an item done from the inbox", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockInbox(page, [item]);
	const done = await mockCompleteInboxItem(page);

	await page.goto("/inbox");
	await page.getByRole("list", { name: "Inbox" }).getByRole("button", { name: "Done" }).click();

	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
	await expect.poll(() => done.length).toBe(1);
});

test("o opens the focused item's thread and e marks it done: the same actions as the buttons (#220)", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockInbox(page, [item]);
	const done = await mockCompleteInboxItem(page);
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	const open = entry.getByRole("link", { name: "Open" });
	// An item of a space not yet read as a channel links to a direct conversation, so `o` waits for the channel's page.
	const ready = async () => {
		await expect(open).toHaveAttribute("href", "/channels/dev/threads/msg_ask");
		// The inbox is read twice (the sidebar's and the page's): an answer that lands after `e` would bring the item back.
		await readsSettled(page);
	};

	// Without focus on an item the keys do nothing.
	await page.goto("/inbox");
	await ready();
	await page.keyboard.press("e");
	await page.keyboard.press("o");
	await expect(page).toHaveURL(/\/inbox$/);
	expect(done).toHaveLength(0);

	// Focus selects the item; its keys work once it is the selected one.
	await entry.getByRole("button", { name: "Done" }).focus();
	await expect(entry).toHaveAttribute("data-selected", "true");
	await page.keyboard.press("e");
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
	await expect.poll(() => done.length).toBe(1);

	await page.goto("/inbox");
	await mockMarkThreadRead(page);
	await ready();
	await open.focus();
	await expect(entry).toHaveAttribute("data-selected", "true");
	await page.keyboard.press("o");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_ask$/);
});

test.describe("opening a thread marks it read (#238)", () => {
	const unread = (page: import("@playwright/test").Page) =>
		page
			.getByRole("navigation", { name: "Conversations" })
			.getByRole("link", { name: "#dev" })
			.getByLabel("1 unread");
	const ask: InboxItem = {
		...item,
		id: "inb_ask",
		kind: "ask",
		ask: {
			id: "ask_1",
			kind: "approve",
			state: "open",
			question: mention.body,
			options: ["approve", "deny"],
			asked_by: bob,
			asked_for: [anna],
			message_id: mention.id,
			thread_id: mention.thread_id,
			channel_id: mention.channel_id,
			expires_at: "2026-12-02T10:05:00Z",
			answer: null,
			answered_at: null,
			created_at: mention.created_at,
		},
	};

	test("the marker is gone once the thread is open", async ({ page }) => {
		await mockLiveEventStream(page);
		await mockInbox(page, [item]);
		const reads = await mockMarkThreadRead(page);

		await page.goto("/channels/dev");
		await expect(unread(page)).toBeVisible();
		await page.getByRole("link", { name: "Reply" }).click();

		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_ask$/);
		await expect.poll(() => reads.length).toBe(1);
		expect(new URL(reads[0]?.url() ?? "").pathname).toBe("/v1/threads/msg_ask/read");
		expect(reads[0]?.postDataJSON()).toEqual({ up_to_seq: 0 });
		await expect(unread(page)).toHaveCount(0);
		await expect(
			page.getByRole("link", { name: /Inbox/ }).getByLabel("Items that need you"),
		).toHaveCount(0);
	});

	test("opening a space marks nothing read: only opening a thread clears its marker (#244)", async ({
		page,
	}) => {
		await mockLiveEventStream(page);
		const other: InboxItem = {
			...item,
			id: "inb_other",
			message_id: "msg_other",
			thread_id: "msg_other",
		};
		await mockInbox(page, [item, other]);
		const done = await mockCompleteInboxItem(page);
		const reads = await mockMarkThreadRead(page);
		const nav = page
			.getByRole("navigation", { name: "Conversations" })
			.getByRole("link", { name: "#dev" });

		await page.goto("/inbox");
		await expect(nav.getByLabel("2 unread")).toBeVisible();
		await nav.click();
		await expect(page).toHaveURL(/\/channels\/dev$/);
		await expect(nav.getByLabel("2 unread")).toBeVisible();
		expect(done).toHaveLength(0);
		expect(reads).toHaveLength(0);

		await page.getByRole("link", { name: "Reply" }).click();
		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_ask$/);
		await expect.poll(() => reads.length).toBe(1);
		await expect(nav.getByLabel("1 unread")).toBeVisible();
		expect(done).toHaveLength(0);
	});

	test("a reply that arrives while the thread is open leaves no marker", async ({ page }) => {
		const stream = await mockLiveEventStream(page);
		await mockInbox(page, []);
		const reads = await mockMarkThreadRead(page);

		await page.goto("/channels/dev/threads/msg_ask");
		await expect(page.getByText("@anna can you review the migration?").first()).toBeVisible();
		expect(reads).toHaveLength(0);

		const reply = message("msg_r1", "msg_ask", bob, "Any news?", "2026-12-01T10:08:00Z");
		stream.publish(
			messagePosted(7, reply),
			inboxEvent(8, "inbox.item_created", {
				item_id: "inb_r1",
				recipient_id: anna.id,
				kind: "reply",
				message_id: reply.id,
				thread_id: "msg_ask",
				space_id: "spc_dev",
			}),
		);

		await expect.poll(() => reads.length).toBe(1);
		expect(reads[0]?.postDataJSON()).toEqual({ up_to_seq: 8 });
		await expect(page.getByLabel("Items that need you")).toHaveCount(0);
		await expect(unread(page)).toHaveCount(0);
	});

	test("an ask stays: opening its thread doesn't answer it", async ({ page }) => {
		await mockLiveEventStream(page);
		await mockInbox(page, [item, ask]);
		const reads = await mockMarkThreadRead(page);

		await page.goto("/channels/dev/threads/msg_ask");

		await expect.poll(() => reads.length).toBe(1);
		await expect(
			page.getByRole("link", { name: /Inbox/ }).getByLabel("Items that need you"),
		).toHaveText("1");
	});
});

test("a failed read shows in place of the list with a retry, and the list follows (#233)", async ({
	page,
}) => {
	let fail = true;
	await page.route(
		(url) => url.pathname === "/v1/inbox",
		(route) =>
			fail
				? route.fulfill({
						status: 500,
						contentType: "application/problem+json",
						json: { type: "about:blank", title: "Server error", status: 500, code: "internal" },
					})
				: route.fulfill({ json: { data: [item], next_cursor: null } }),
	);
	await page.goto("/inbox");
	await expect(page.getByText("Couldn't load your inbox.")).toBeVisible();
	await expect(page.getByText("Loading your inbox…")).toHaveCount(0);

	fail = false;
	await page.getByRole("button", { name: "Try again" }).click();
	await expect(page.getByRole("list", { name: "Inbox" }).getByRole("listitem")).toContainText(
		"can you review the migration?",
	);
	await expect(page.getByText("Couldn't load your inbox.")).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the inbox as a list on hairlines, ${theme} (#233)`, async ({ page }) => {
		await mockInbox(page, [item, { ...item, id: "inb_2", message_id: "msg_ask" }]);
		await page.goto("/inbox");
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await expect(page.getByRole("list", { name: "Inbox" }).getByRole("listitem")).toHaveCount(2);
		await page.screenshot({ path: screenshotPath(`233-inbox-${theme}.png`), fullPage: true });
	});
}
