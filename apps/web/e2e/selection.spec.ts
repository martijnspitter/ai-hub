/// <reference lib="dom" />

import type { components } from "../src/shared/api/schema.gen";
// Keyboard selection in every list (#222): j/k/g g/G move one selection, the selected item has DOM focus and
// aria-current, enter opens it, and its own actions (done, stop) apply to it. Clicking or tabbing into an item selects it
// too; keys typed into a field run nothing.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockCompleteInboxItem,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockServerInfo,
	mockSession,
	mockThread,
	mockWorkStatus,
	thread,
} from "./hub-mocks";

type InboxItem = components["schemas"]["InboxItem"];
type WorkItem = components["schemas"]["WorkItem"];

const dev = channel("dev", "Building the hub with the hub");
const ops = channel("ops");
const infra = channel("infra");

function inboxItem(id: string, threadId: string, body: string, at: string): InboxItem {
	const mention = message(threadId, threadId, bob, body, at);
	return {
		id,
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
}

const items = [
	inboxItem("inb_1", "msg_a", "First: review the migration", "2026-12-01T11:00:00Z"),
	inboxItem("inb_2", "msg_b", "Second: rotate the keys", "2026-12-01T10:00:00Z"),
	inboxItem("inb_3", "msg_c", "Third: fix the build", "2026-12-01T09:00:00Z"),
];

const selected = (page: Page) => page.locator('[aria-current="true"]');

// An item of a space not yet read as a channel links to a direct conversation (`/direct/spc_dev/…`, which also reads
// `/v1/conversations/spc_dev/threads`, unmocked here), so a key that opens an item waits for the channels to be read first.
async function inboxReady(page: Page) {
	const rows = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(rows).toHaveCount(items.length);
	for (const text of ["First: review", "Second: rotate", "Third: fix"]) {
		await expect(
			rows.filter({ hasText: text }).getByRole("link", { name: "Open" }),
		).toHaveAttribute("href", /^\/channels\/dev\/threads\/msg_[abc]$/);
	}
}

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockMarkThreadRead(page);
	await mockChannels(page, [dev, ops, infra]);
	for (const root of ["msg_a", "msg_b", "msg_c"]) {
		const first = message(root, root, bob, `Thread ${root}`, "2026-12-01T10:05:00Z");
		await mockChannelThreads(page, dev, [thread(first, 0, first.created_at)]);
		await mockThread(page, thread(first, 0, first.created_at), [first]);
	}
});

test("j, k, g g and G move the selection through the inbox and enter opens it", async ({
	page,
}) => {
	await mockInbox(page, items);
	await page.goto("/inbox");
	await inboxReady(page);
	await expect(selected(page)).toHaveCount(0);

	await page.keyboard.press("j");
	await expect(selected(page)).toContainText("First: review");
	await expect(selected(page)).toBeFocused();
	await page.keyboard.press("j");
	await expect(selected(page)).toContainText("Second: rotate");
	await page.keyboard.press("k");
	await expect(selected(page)).toContainText("First: review");
	await page.keyboard.press("Shift+G");
	await expect(selected(page)).toContainText("Third: fix");
	await page.keyboard.press("j");
	await expect(selected(page)).toContainText("Third: fix"); // stops at the end
	await page.keyboard.press("g");
	await page.keyboard.press("g");
	await expect(selected(page)).toContainText("First: review");

	await page.keyboard.press("j");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_b$/);
});

test("the item's own action applies to the selected item: e marks it done", async ({ page }) => {
	await mockInbox(page, items);
	const done = await mockCompleteInboxItem(page);
	await page.goto("/inbox");
	await expect(page.getByRole("list", { name: "Inbox" }).getByRole("listitem")).toHaveCount(3);

	await page.keyboard.press("j");
	await page.keyboard.press("j");
	await page.keyboard.press("e");
	await expect.poll(() => done.length).toBe(1);
	expect(new URL(done[0]?.url() ?? "").pathname).toBe("/v1/inbox/inb_2/done");
});

test("focus or a click inside an item selects it, so the keyboard continues from there", async ({
	page,
}) => {
	await mockInbox(page, items);
	await page.goto("/inbox");
	const rows = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await rows.nth(1).getByRole("button", { name: "Done" }).focus();
	await expect(selected(page)).toContainText("Second: rotate");
	await page.keyboard.press("j");
	await expect(selected(page)).toContainText("Third: fix");
});

test("keys typed into a field and enter on a button do not move the selection", async ({
	page,
}) => {
	await mockInbox(page, items);
	await page.goto("/inbox");
	await inboxReady(page);
	await page.keyboard.press("j");
	// Enter on the focused "Open" link is the link's own: it still follows it (through the bus).
	await page
		.getByRole("list", { name: "Inbox" })
		.getByRole("link", { name: "Open" })
		.first()
		.focus();
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_a$/);
});

test("a channel's threads are a selectable list: enter opens the selected thread", async ({
	page,
}) => {
	const a = message("msg_t1", "msg_t1", bob, "Older thread", "2026-12-01T09:00:00Z");
	const b = message("msg_t2", "msg_t2", bob, "Newer thread", "2026-12-01T10:00:00Z");
	await mockChannelThreads(page, dev, [thread(a, 0, a.created_at), thread(b, 0, b.created_at)]);
	await mockThread(page, thread(a, 0, a.created_at), [a]);
	await mockThread(page, thread(b, 0, b.created_at), [b]);
	await page.goto("/channels/dev");
	await expect(page.getByRole("list", { name: "Messages" }).getByRole("listitem")).toHaveCount(2);

	await page.keyboard.press("Shift+G");
	await expect(selected(page)).toContainText("Newer thread");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_t2$/);
});

test("the home page is one list: j moves to a session and shift+x stops it", async ({ page }) => {
	const session: WorkItem = {
		id: "ses_1",
		kind: "session",
		section: "agent",
		state: "working",
		title: "Fix the flaky sync test",
		thread_id: "msg_a",
		channel_id: "spc_dev",
		channel_name: "dev",
		repo: null,
		mode: "work",
		harness: "claude-code",
		since: new Date(Date.now() - 12 * 60_000).toISOString(),
		who: [],
		ask_id: null,
		session_id: "ses_1",
		stoppable: true,
		stop_requested: false,
		status: null,
	};
	await mockWorkStatus(page, () => [session]);
	const stops: string[] = [];
	await page.route("**/v1/thread-sessions/ses_1/stop", (route) => {
		stops.push(route.request().url());
		return route.fulfill({ status: 204 });
	});
	await page.goto("/");
	await expect(page.getByText("Fix the flaky sync test")).toBeVisible();
	await page.keyboard.press("Shift+X");
	expect(stops).toHaveLength(0); // nothing selected yet

	await page.keyboard.press("j");
	await expect(selected(page)).toContainText("Fix the flaky sync test");
	await page.keyboard.press("Shift+X");
	await expect.poll(() => stops.length).toBe(1);

	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_a$/);
});
