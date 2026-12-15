// An inbox item for a scheduled message the hub could not post (#309): why, where it was going, what it said, and a link to
// the Scheduled list. It is about no message, so it marks no thread unread.

import type { components } from "../src/shared/api/schema.gen";
import { expect, test } from "./fixtures";
import {
	anna,
	channel,
	hubEvent,
	inboxEvent,
	mockChannels,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type InboxItem = components["schemas"]["InboxItem"];
type ScheduledMessage = components["schemas"]["ScheduledMessage"];

const dev = channel("dev");
const scheduled = (
	id: string,
	kind: ScheduledMessage["kind"],
	body: string,
	failure: NonNullable<ScheduledMessage["failure"]>,
): ScheduledMessage => ({
	id,
	message_id: `msg_${id}`,
	kind,
	state: "failed",
	channel_id: dev.id,
	thread_id: kind === "reply" ? "msg_root" : `msg_${id}`,
	body,
	send_at: "2026-12-02T09:00:00Z",
	version: 1,
	created_at: "2026-12-01T10:05:00Z",
	failure,
});
const failedItem = (id: string, sch: ScheduledMessage): InboxItem => ({
	id,
	kind: "scheduled_message_failed",
	state: "pending",
	recipient: anna,
	message_id: sch.message_id,
	thread_id: sch.thread_id,
	channel_id: sch.channel_id,
	// What clients that don't know the kind get: a stand-in message by you with the text.
	message: {
		id: sch.message_id,
		thread_id: sch.thread_id,
		channel_id: sch.channel_id,
		author: anna,
		body: sch.body,
		version: 1,
		created_at: sch.created_at,
	},
	scheduled_message: sch,
	created_at: "2026-12-02T09:00:15Z",
	updated_at: "2026-12-02T09:00:15Z",
});

const reply = scheduled("sch_reply", "reply", "Checking on the PR, is CI green yet?", {
	code: "thread_not_found",
	message: "no thread with this id is visible to you",
});
const overdue = scheduled(
	"sch_late",
	"new_thread",
	"Usage limit is reset: restart the swarm on #309.",
	{
		code: "schedule_overdue",
		message: "the hub was down",
	},
);

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

test("the row says why it wasn't posted, where it was going and what it said, and opens Scheduled", async ({
	page,
}) => {
	await mockLiveEventStream(page);
	await mockInbox(page, [failedItem("inb_a", overdue), failedItem("inb_b", reply)]);

	await page.goto("/inbox");
	const rows = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(rows).toHaveCount(2);
	const late = rows.filter({ hasText: "restart the swarm" });
	await expect(late).toContainText("Couldn't send your scheduled message");
	await expect(late).toContainText("New thread in #dev");
	await expect(late).toContainText("more than 24 hours late");
	await expect(late).toContainText("Usage limit is reset");
	await expect(late.getByRole("link", { name: "Open scheduled messages" })).toHaveAttribute(
		"href",
		"/scheduled",
	);
	const replied = rows.filter({ hasText: "is CI green yet" });
	await expect(replied).toContainText("Reply in #dev");
	await expect(replied).toContainText(
		"The thread isn't there any more, or you can no longer see it.",
	);
	// It is about no message in #dev: no unread marker, and the inbox count still counts both.
	const conversations = page.getByRole("navigation", { name: "Conversations" });
	await expect(
		conversations.getByRole("link", { name: "#dev" }).getByLabel("1 unread"),
	).toHaveCount(0);
	await expect(
		page.getByRole("link", { name: /Inbox/ }).getByLabel("Items that need you"),
	).toHaveText("2");
});

test("one that arrives live shows the text and the reason from the author's own events, and leaves when cancelled", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockInbox(page, []);
	await page.goto("/inbox");
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();

	stream.publish(
		hubEvent(1, "message.scheduled", "thread:msg_sch_new", {
			scheduled_id: "sch_new",
			message_id: "msg_sch_new",
			thread_id: "msg_sch_new",
			space_id: dev.id,
			author_id: anna.id,
			body: "Morning! The release is out.",
			send_at: "2026-12-02T09:00:00Z",
		}),
		hubEvent(2, "message.schedule_failed", "thread:msg_sch_new", {
			scheduled_id: "sch_new",
			message_id: "msg_sch_new",
			thread_id: "msg_sch_new",
			code: "agent_loop_limit",
			message: "the loop guard",
		}),
		inboxEvent(3, "inbox.item_created", {
			item_id: "inb_new",
			recipient_id: anna.id,
			kind: "scheduled_message_failed",
			message_id: "msg_sch_new",
			thread_id: "msg_sch_new",
			space_id: dev.id,
			scheduled_id: "sch_new",
		}),
	);
	const row = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(row).toContainText("Couldn't send your scheduled message");
	await expect(row).toContainText("Morning! The release is out.");
	await expect(row).toContainText("reached its limit of replies in a row");

	stream.publish(
		hubEvent(4, "message.schedule_cancelled", "thread:msg_sch_new", {
			scheduled_id: "sch_new",
			message_id: "msg_sch_new",
			thread_id: "msg_sch_new",
		}),
		inboxEvent(5, "inbox.item_done", { item_id: "inb_new", recipient_id: anna.id }),
	);
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`a scheduled message that wasn't posted in the inbox, ${theme} (#309)`, async ({ page }) => {
		await mockLiveEventStream(page);
		await mockInbox(page, [failedItem("inb_a", overdue), failedItem("inb_b", reply)]);
		await page.goto("/inbox");
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await expect(page.getByRole("list", { name: "Inbox" }).getByRole("listitem")).toHaveCount(2);
		await page.screenshot({
			path: screenshotPath(`309-inbox-scheduled-failed-${theme}.png`),
			fullPage: true,
		});
	});
}
