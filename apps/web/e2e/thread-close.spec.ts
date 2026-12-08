// Closing and archiving threads (#352, web part of #287): the close action and its mark, the suggestion, the Archived
// filter, and a reply bringing an archived thread back. The hub decides; the page changes when the events arrive.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	bob,
	channel,
	hubEvent,
	message,
	messagePosted,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockWorkStatus,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Starting on #13.",
	"2026-12-01T10:05:00Z",
);
const quiet = thread(root, 0, root.created_at);
const reply = message("msg_reply", "msg_root", bob, "One more thing.", "2026-12-04T10:00:00Z");

const thread_ = { thread_id: "msg_root", space_id: "spc_dev" };
const lifecycle = {
	closed: (seq: number) =>
		hubEvent(seq, "thread.closed", "thread:msg_root", { ...thread_, reason: "manual" }),
	archived: (seq: number) => hubEvent(seq, "thread.archived", "thread:msg_root", thread_),
	unarchived: (seq: number) => hubEvent(seq, "thread.unarchived", "thread:msg_root", thread_),
	reopened: (seq: number, messageId: string) =>
		hubEvent(seq, "thread.reopened", "thread:msg_root", { ...thread_, message_id: messageId }),
};

const panel = (page: Page) => page.getByRole("region", { name: "Thread" });
const timeline = (page: Page) => page.getByRole("list", { name: "Messages" }).first();

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

test("closing a thread marks it closed, archiving puts it away, a reply brings it back", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockChannelThreads(page, dev, [quiet]);
	await mockThread(page, quiet, [root]);
	// Like the hub, the channel's threads leave out an archived thread: every read after the archive (the page
	// reads the list again when it opens the channel) must not bring it back with a stale open copy.
	let archived = false;
	await page.route(
		(url) =>
			url.pathname === "/v1/channels/dev/threads" && url.searchParams.get("archived") !== "true",
		(route) => route.fulfill({ json: { data: archived ? [] : [quiet], next_cursor: null } }),
	);
	// The Archived filter asks for archived threads only.
	await page.route(
		(url) =>
			url.pathname === "/v1/channels/dev/threads" && url.searchParams.get("archived") === "true",
		(route) =>
			route.fulfill({
				json: {
					data: [
						{
							...quiet,
							state: "archived",
							close_reason: "manual",
							closed_at: "2026-12-02T10:00:00Z",
							archived_at: "2026-12-04T10:00:00Z",
						},
					],
					next_cursor: null,
				},
			}),
	);
	const closed: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_root/close",
		(route) => {
			closed.push(route.request().method());
			return route.fulfill({ json: { ...quiet, state: "closed" } });
		},
	);

	await page.goto("/channels/dev/threads/msg_root");
	await expect(panel(page).getByRole("article")).toHaveText([/Starting on #13/]);
	await expect(panel(page).getByText("Closed", { exact: true })).toHaveCount(0);

	// Close it with the key: the page predicts nothing, the closed mark comes with the event.
	await page.keyboard.press("x");
	await expect.poll(() => closed).toEqual(["POST"]);
	await expect(panel(page).getByRole("button", { name: "Reopen thread" })).toHaveCount(0);
	stream.publish(lifecycle.closed(1));
	await expect(panel(page).getByText("Closed", { exact: true })).toBeVisible();
	await expect(panel(page).getByRole("button", { name: "Reopen thread" })).toBeVisible();

	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`352-thread-closed-${theme}.png`) });
	}

	// Archived: it leaves the channel's threads.
	archived = true;
	stream.publish(lifecycle.archived(2));
	await panel(page).getByRole("link", { name: "Leave" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(timeline(page).getByRole("article")).toHaveCount(0);

	// The Archived filter lists it, marked.
	await page.getByRole("link", { name: "Archived", exact: true }).click();
	await expect(page).toHaveURL(/\/channels\/dev\?archived=true$/);
	await expect(page.getByText("Archived threads")).toBeVisible();
	await expect(timeline(page).getByRole("article")).toHaveText([/Starting on #13/]);
	await expect(timeline(page).getByText("Archived", { exact: true })).toBeVisible();
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`352-channel-archived-${theme}.png`) });
	}

	// A reply brings it back: the hub unarchives and reopens it with the message.
	archived = false;
	stream.publish(
		messagePosted(3, reply),
		lifecycle.unarchived(4),
		lifecycle.reopened(5, "msg_reply"),
	);
	await expect(timeline(page).getByRole("article")).toHaveCount(0);
	await page.getByRole("link", { name: "Back to threads" }).click();
	await expect(timeline(page).getByRole("article")).toHaveText([/Starting on #13/]);
	await expect(timeline(page).getByText("Archived", { exact: true })).toHaveCount(0);
});

test("the hub's suggestion offers to close a thread with nothing open in it", async ({ page }) => {
	await mockLiveEventStream(page);
	const suggested = { ...quiet, nothing_open: true };
	await mockChannelThreads(page, dev, [suggested]);
	await mockThread(page, suggested, [root]);
	const closed: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_root/close",
		(route) => {
			closed.push(route.request().method());
			return route.fulfill({ json: { ...suggested, state: "closed", nothing_open: false } });
		},
	);

	await page.goto("/channels/dev/threads/msg_root");

	const line = panel(page).getByText("Nothing open here.");
	await expect(line).toBeVisible();
	await line.locator("..").getByRole("button", { name: "Close thread" }).click();
	await expect.poll(() => closed).toEqual(["POST"]);
});

test("an archived thread leaves Work in progress: the overview reads the work again", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const reads = await mockWorkStatus(page, () => []);

	await page.goto("/");
	await expect.poll(() => reads.count).toBeGreaterThan(0);
	const before = reads.count;

	stream.publish(lifecycle.archived(1));

	await expect.poll(() => reads.count).toBeGreaterThan(before);
});
