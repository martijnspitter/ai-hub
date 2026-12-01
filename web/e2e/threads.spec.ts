// Read-only channels and threads (#26): snapshots from list_threads / get_thread, then live from message.posted.
import { expect, type Page, test } from "@playwright/test";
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

const threads = (page: Page) => page.getByRole("list", { name: "Threads" });
const messages = (page: Page) => page.getByRole("list", { name: "Messages" });

test("channels → threads, latest activity first, with provenance → a thread, oldest first", async ({
	page,
}) => {
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [
		thread(root, 1, "2026-12-01T10:10:00Z"),
		thread(older, 0, "2026-12-01T09:00:00Z"),
	]);
	await mockThread(page, thread(root, 1, "2026-12-01T10:10:00Z"), [root, reply]);

	await page.goto("/channels");
	await page.getByRole("link", { name: /#dev/ }).click();

	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
	await expect(page.getByText("Building the hub with the hub")).toBeVisible();
	await expect(threads(page).getByRole("listitem")).toHaveCount(2);
	const first = threads(page).getByRole("listitem").first();
	await expect(first).toContainText("Anna's agent");
	await expect(first).toContainText("@anna/agent");
	await expect(first).toContainText("claude-code · #13 agent CLI");
	await expect(first).toContainText("Starting on #13 (agent CLI).");
	await expect(first).toContainText("1 reply");
	await expect(threads(page).getByRole("listitem").last()).toContainText("No replies");

	await first.getByRole("link").click();

	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	await expect(page.getByRole("heading", { level: 1, name: "Thread in #dev" })).toBeVisible();
	await expect(messages(page).getByRole("article")).toHaveText([
		/Starting on #13/,
		/I'll review\./,
	]);
	await page.getByRole("link", { name: "#dev" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
});

test("a message posted via the API shows up live in an open thread", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockThread(page, thread(root, 0, root.created_at), [root]);

	await page.goto("/channels/dev/threads/msg_root");
	await expect(messages(page).getByRole("article")).toHaveText([/Starting on #13/]);

	const live = message(
		"msg_live",
		"msg_root",
		annasAgent,
		"PR is up, ready for review.",
		"2026-12-01T10:20:00.000001Z",
		{ harness: "pi", label: "#26 web channels" },
	);
	stream.publish(messagePosted(1, live));

	const posted = messages(page).getByRole("article").last();
	await expect(posted).toContainText("PR is up, ready for review.");
	await expect(posted).toContainText("Anna's agent");
	await expect(posted).toContainText("pi · #26 web channels");
	await expect(messages(page).getByRole("article")).toHaveCount(2);
});

test("new threads and replies reorder a channel live", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockChannelThreads(page, dev, [
		thread(root, 0, root.created_at),
		thread(older, 0, older.created_at),
	]);

	await page.goto("/channels/dev");
	await expect(threads(page).getByRole("listitem")).toHaveCount(2);

	const reviving = message(
		"msg_revive",
		"msg_older",
		bob,
		"Picking this up again.",
		"2026-12-01T11:00:00Z",
	);
	const fresh = message("msg_new", "msg_new", bob, "A brand new thread.", "2026-12-01T11:05:00Z");
	stream.publish(messagePosted(1, reviving), messagePosted(2, fresh));

	await expect(threads(page).getByRole("listitem")).toHaveCount(3);
	await expect(threads(page).getByRole("listitem").first()).toContainText("A brand new thread.");
	await expect(threads(page).getByRole("listitem").nth(1)).toContainText("Older thread.");
	await expect(threads(page).getByRole("listitem").nth(1)).toContainText("1 reply");
});
