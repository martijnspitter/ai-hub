// Channels as chats (#26, #27): snapshots from list_threads / get_thread, then live from message.posted.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	bob,
	channel,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on #13 (agent CLI).",
	"2026-12-01T10:05:00Z",
	{ harness: "claude-code", label: "#13 agent CLI" },
);
const reply = message("msg_reply", "msg_root", bob, "I'll review.", "2026-12-01T10:10:00Z");
const older = message("msg_older", "msg_older", bob, "Older thread.", "2026-12-01T09:00:00Z");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
});

const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();
const panel = (page: Page) => page.getByRole("region", { name: "Thread" });
const threadList = (page: Page) => page.getByRole("navigation", { name: "Threads" });

test("a channel reads as a chat, oldest first with provenance; a thread opens beside it", async ({
	page,
}) => {
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [
		thread(root, 1, "2026-12-01T10:10:00Z"),
		thread(older, 0, "2026-12-01T09:00:00Z"),
	]);
	await mockThread(page, thread(root, 1, "2026-12-01T10:10:00Z"), [root, reply]);

	await page.goto("/me");
	await page
		.getByRole("navigation", { name: "Conversations" })
		.getByRole("link", { name: "#dev" })
		.click();

	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
	await expect(page.getByText("Building the hub with the hub")).toBeVisible();
	await expect(chat(page).getByRole("article")).toHaveText([/Older thread\./, /Starting on #13/]);
	const last = chat(page).getByRole("listitem").last();
	await expect(last).toContainText("Your agent");
	await expect(last).toContainText("claude-code · #13 agent CLI");
	await expect(last).toContainText("1 reply");
	// A channel is a list of threads (#769): no composer, a New thread button instead.
	await expect(page.getByRole("combobox", { name: "Message #dev" })).toHaveCount(0);
	await expect(page.getByRole("textbox")).toHaveCount(0);
	await expect(page.getByRole("button", { name: "New thread" })).toBeVisible();

	await last.getByRole("link", { name: "1 reply" }).click();

	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	await expect(panel(page).getByRole("article")).toHaveText([/Starting on #13/, /I'll review\./]);
	await panel(page).getByRole("link", { name: "Leave" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(panel(page)).toHaveCount(0);
});

test("a message posted via the API shows up live in an open thread", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);

	await page.goto("/channels/dev/threads/msg_root");
	await expect(panel(page).getByRole("article")).toHaveText([/Starting on #13/]);

	const live = message(
		"msg_live",
		"msg_root",
		annasAgent,
		"PR is up, ready for review.",
		"2026-12-01T10:20:00.000001Z",
		{ harness: "pi", label: "#26 web channels" },
	);
	stream.publish(messagePosted(1, live));

	const posted = panel(page).getByRole("article").last();
	await expect(posted).toContainText("PR is up, ready for review.");
	await expect(posted).toContainText("pi · #26 web channels");
	await expect(threadList(page).getByRole("link", { name: /Starting on #13/ })).toContainText(
		"1 reply",
	);
});

test("new threads arrive live at the bottom of the chat", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [
		thread(root, 0, root.created_at),
		thread(older, 0, older.created_at),
	]);

	await page.goto("/channels/dev");
	await expect(chat(page).getByRole("article")).toHaveCount(2);

	const fresh = message("msg_new", "msg_new", bob, "A brand new thread.", "2026-12-01T11:05:00Z");
	stream.publish(messagePosted(1, fresh));

	await expect(chat(page).getByRole("article")).toHaveText([
		/Older thread\./,
		/Starting on #13/,
		/A brand new thread\./,
	]);
});
