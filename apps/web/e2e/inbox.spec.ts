// The inbox (#27): what needs you, unread markers, jump to the thread, answer, mark done.
import { expect, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	bob,
	channel,
	inboxEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockCompleteInboxItem,
	mockInbox,
	mockLiveEventStream,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";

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
	await expect.poll(() => done.length).toBe(1);
	expect(new URL(done[0]?.url() ?? "").pathname).toBe("/v1/inbox/inb_1/done");
	await expect(
		conversations.getByRole("link", { name: "#dev" }).getByLabel("1 unread"),
	).toHaveCount(0);

	// Its done event changes nothing more; a new item arrives live.
	stream.publish(
		inboxEvent(1, "inbox.item_done", { item_id: "inb_1", recipient_id: anna.id }),
		inboxEvent(2, "inbox.item_created", {
			item_id: "inb_2",
			recipient_id: anna.id,
			kind: "reply",
			message_id: "msg_more",
			thread_id: "msg_ask",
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

	// Without focus on an item the keys do nothing.
	await page.goto("/inbox");
	await expect(entry).toBeVisible();
	await page.keyboard.press("e");
	await page.keyboard.press("o");
	await expect(page).toHaveURL(/\/inbox$/);
	expect(done).toHaveLength(0);

	await entry.getByRole("button", { name: "Done" }).focus();
	await page.keyboard.press("e");
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
	await expect.poll(() => done.length).toBe(1);

	await page.goto("/inbox");
	await entry.getByRole("link", { name: "Open" }).focus();
	await page.keyboard.press("o");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_ask$/);
});
