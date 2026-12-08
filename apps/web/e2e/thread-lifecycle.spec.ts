// Close and Archive of a thread (#584, web part of #545): in the thread's header, with the keys and in the command
// centre, on the open thread and on the one selected in a list; asking first when questions for you are still open
// ("close anyway" repeats the call with `open_asks: cancel`); and live: the inbox marker goes on close, an archived
// thread leaves the channel's list at once. The hub decides; the page changes when the events arrive.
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
const closedThread = { ...quiet, state: "closed" as const, closed_at: "2026-12-02T10:00:00Z" };

const ids = { thread_id: "msg_root", space_id: "spc_dev" };
const closedEvent = (seq: number) =>
	hubEvent(seq, "thread.closed", "thread:msg_root", { ...ids, reason: "manual" });
const archivedEvent = (seq: number) =>
	hubEvent(seq, "thread.archived", "thread:msg_root", { ...ids, reason: "manual" });

const panel = (page: Page) => page.getByRole("region", { name: "Thread", exact: true });
const threadList = (page: Page) => page.getByRole("navigation", { name: "Threads" });
const timeline = (page: Page) => page.getByRole("list", { name: "Messages" });
const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const confirmation = (page: Page) => page.getByRole("alert", { name: "Open questions" });

interface Hub {
	/** The bodies of the calls to close_thread and archive_thread, in order. */
	readonly calls: { readonly path: string; readonly body: unknown }[];
}

/**
 * The hub as the page sees it: the channel's threads (an archived thread is left out, like the hub's list), and
 * close and archive that answer 409 `thread_has_open_asks` to `refuse` while `openAsks` is true.
 */
async function mockHub(
	page: Page,
	options: { open: typeof quiet; openAsks?: boolean; archived?: () => boolean },
): Promise<Hub> {
	const calls: Hub["calls"][number][] = [];
	await mockChannelThreads(page, dev, [options.open]);
	await page.route(
		(url) =>
			url.pathname === "/v1/channels/dev/threads" && url.searchParams.get("archived") !== "true",
		(route) =>
			route.fulfill({
				json: { data: options.archived?.() ? [] : [options.open], next_cursor: null },
			}),
	);
	await mockThread(page, options.open, [root]);
	for (const operation of ["close", "archive"]) {
		await page.route(
			(url) => url.pathname === `/v1/threads/msg_root/${operation}`,
			(route) => {
				const body = route.request().postDataJSON() as { open_asks?: string } | null;
				calls.push({ path: operation, body });
				if (options.openAsks && body?.open_asks === "refuse") {
					return route.fulfill({
						status: 409,
						contentType: "application/problem+json",
						json: {
							type: "about:blank",
							title: "Questions are still open",
							status: 409,
							code: "thread_has_open_asks",
							hint: "Answer it, or close anyway.",
							errors: [{ field: "ask_1", code: "open", detail: "May I deploy to staging?" }],
						},
					});
				}
				return route.fulfill({ json: options.open });
			},
		);
	}
	return { calls };
}

const mention: InboxItem = {
	id: "inb_1",
	kind: "mention",
	state: "pending",
	recipient: anna,
	message_id: "msg_root",
	thread_id: "msg_root",
	channel_id: root.channel_id,
	message: { ...root, author: bob },
	created_at: root.created_at,
	updated_at: root.created_at,
};

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

test("closing a thread clears its inbox marker, from the list with x", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	const hub = await mockHub(page, { open: quiet });
	await mockInbox(page, [mention]);

	await page.goto("/channels/dev");
	const marker = page
		.getByRole("navigation", { name: "Conversations" })
		.getByRole("link", { name: "#dev" })
		.getByLabel("1 unread");
	await expect(marker).toBeVisible();
	await expect(timeline(page).getByRole("article")).toHaveText([/Starting on #13/]);

	// Select the thread (j), close it (x): the hub is asked to refuse while questions are open, none are.
	await page.keyboard.press("j");
	await page.keyboard.press("x");
	await expect.poll(() => hub.calls).toEqual([{ path: "close", body: { open_asks: "refuse" } }]);
	await expect(marker).toBeVisible();

	// The hub settles your inbox in the same write as the close: the marker goes with the events.
	stream.publish(
		closedEvent(1),
		inboxEvent(2, "inbox.item_done", { item_id: "inb_1", recipient_id: anna.id }),
	);
	await expect(marker).toHaveCount(0);
	await expect(timeline(page).getByText("Closed", { exact: true })).toBeVisible();
});

test.describe("closing with a question still open for you", () => {
	test("the thread asks first; close anyway repeats the call with the asks cancelled", async ({
		page,
	}) => {
		const stream = await mockLiveEventStream(page);
		const hub = await mockHub(page, { open: quiet, openAsks: true });

		await page.goto("/channels/dev/threads/msg_root");
		await panel(page).getByRole("button", { name: "Close thread" }).click();

		await expect(confirmation(page)).toContainText(
			"1 question for you is still open: answer it, or close anyway",
		);
		await expect(confirmation(page)).toContainText("May I deploy to staging?");
		// The refusal is the confirmation, not a failure notice.
		await expect(
			page.getByRole("alert").filter({ hasText: "Questions are still open" }),
		).toHaveCount(0);
		expect(hub.calls).toEqual([{ path: "close", body: { open_asks: "refuse" } }]);
		for (const theme of ["light", "dark", "high-contrast"]) {
			await page.evaluate(
				(value) => document.documentElement.setAttribute("data-theme", value),
				theme,
			);
			await page.screenshot({ path: screenshotPath(`584-close-confirmation-${theme}.png`) });
		}

		await confirmation(page).getByRole("button", { name: "Close anyway" }).click();
		await expect
			.poll(() => hub.calls.at(-1))
			.toEqual({ path: "close", body: { open_asks: "cancel" } });
		stream.publish(closedEvent(1));
		await expect(confirmation(page)).toHaveCount(0);
		await expect(panel(page).getByText("Closed", { exact: true })).toBeVisible();
	});

	test("keeping it open leaves everything as it was", async ({ page }) => {
		await mockLiveEventStream(page);
		const hub = await mockHub(page, { open: quiet, openAsks: true });

		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page).getByRole("button", { name: "Close thread" })).toBeVisible();
		await page.keyboard.press("x");
		await expect(confirmation(page)).toBeVisible();

		await confirmation(page).getByRole("button", { name: "Keep it open" }).click();
		await expect(confirmation(page)).toHaveCount(0);
		expect(hub.calls).toHaveLength(1);
	});

	test("started in the command centre, it is asked there: close anyway sends cancel", async ({
		page,
	}) => {
		const stream = await mockLiveEventStream(page);
		const hub = await mockHub(page, { open: quiet, openAsks: true });

		await page.goto("/channels/dev/threads/msg_root");
		await expect(panel(page)).toBeVisible();
		await page.keyboard.press("Control+k");
		await page.keyboard.type("close the thread");
		await palette(page)
			.getByRole("option", { name: /Close the thread \(it is done\)/ })
			.click();

		await expect(palette(page).getByText("Open questions", { exact: true })).toBeVisible();
		const rows = palette(page).getByRole("option");
		await expect(rows).toHaveText([/Close anyway/, /Keep it open/]);
		await expect(palette(page).getByRole("region", { name: "What is still open" })).toContainText(
			"May I deploy to staging?",
		);
		await page.screenshot({ path: screenshotPath("584-close-confirmation-command-centre.png") });

		await rows.filter({ hasText: "Close anyway" }).click();
		await expect(palette(page)).toBeHidden();
		await expect
			.poll(() => hub.calls.at(-1))
			.toEqual({ path: "close", body: { open_asks: "cancel" } });
		stream.publish(closedEvent(1));
		await expect(panel(page).getByText("Closed", { exact: true })).toBeVisible();
	});

	test("archiving asks the same, and says archive", async ({ page }) => {
		await mockLiveEventStream(page);
		const hub = await mockHub(page, { open: quiet, openAsks: true });

		await page.goto("/channels/dev/threads/msg_root");
		await panel(page).getByRole("button", { name: "Archive thread" }).click();
		await expect(confirmation(page)).toContainText("or archive anyway");

		await confirmation(page).getByRole("button", { name: "Archive anyway" }).click();
		await expect
			.poll(() => hub.calls.at(-1))
			.toEqual({ path: "archive", body: { open_asks: "cancel" } });
	});
});

for (const state of ["open", "closed"] as const) {
	const found = state === "open" ? quiet : closedThread;

	test.describe(`archiving an ${state} thread`, () => {
		test("from the thread's header: it leaves the channel's list at once", async ({ page }) => {
			const stream = await mockLiveEventStream(page);
			let archived = false;
			const hub = await mockHub(page, { open: found, archived: () => archived });

			await page.goto("/channels/dev/threads/msg_root");
			await expect(threadList(page).getByRole("link", { name: /Starting on #13/ })).toBeVisible();
			await panel(page).getByRole("button", { name: "Archive thread" }).click();
			await expect
				.poll(() => hub.calls)
				.toEqual([{ path: "archive", body: { open_asks: "refuse" } }]);

			archived = true;
			stream.publish(
				...(state === "open" ? [closedEvent(1), archivedEvent(2)] : [archivedEvent(1)]),
			);
			await expect(threadList(page).getByRole("link", { name: /Starting on #13/ })).toHaveCount(0);
			await expect(panel(page).getByText("Archived", { exact: true })).toBeVisible();
			// Nothing left to archive.
			await expect(panel(page).getByRole("button", { name: "Archive thread" })).toHaveCount(0);
		});

		test("from the command centre: it leaves the channel's list at once", async ({ page }) => {
			const stream = await mockLiveEventStream(page);
			let archived = false;
			const hub = await mockHub(page, { open: found, archived: () => archived });

			await page.goto("/channels/dev/threads/msg_root");
			await expect(threadList(page).getByRole("link", { name: /Starting on #13/ })).toBeVisible();
			await page.keyboard.press("Control+k");
			await page.keyboard.type("archive the thread");
			await palette(page)
				.getByRole("option", { name: /Archive the thread \(put it away\)/ })
				.click();
			await expect(palette(page)).toBeHidden();
			await expect
				.poll(() => hub.calls)
				.toEqual([{ path: "archive", body: { open_asks: "refuse" } }]);

			archived = true;
			stream.publish(
				...(state === "open" ? [closedEvent(1), archivedEvent(2)] : [archivedEvent(1)]),
			);
			await expect(threadList(page).getByRole("link", { name: /Starting on #13/ })).toHaveCount(0);
		});

		test("the selected thread of the channel's list, with shift+E, leaves it at once", async ({
			page,
		}) => {
			const stream = await mockLiveEventStream(page);
			let archived = false;
			const hub = await mockHub(page, { open: found, archived: () => archived });

			await page.goto("/channels/dev");
			await expect(timeline(page).getByRole("article")).toHaveText([/Starting on #13/]);
			await page.keyboard.press("j");
			await page.keyboard.press("Shift+E");
			await expect
				.poll(() => hub.calls)
				.toEqual([{ path: "archive", body: { open_asks: "refuse" } }]);

			archived = true;
			stream.publish(
				...(state === "open" ? [closedEvent(1), archivedEvent(2)] : [archivedEvent(1)]),
			);
			await expect(timeline(page).getByRole("article")).toHaveCount(0);
		});
	});
}

test("the header still fits at 390 px with Close and Archive", async ({ page }) => {
	await mockLiveEventStream(page);
	await mockHub(page, { open: quiet });
	await page.setViewportSize({ width: 390, height: 800 });

	await page.goto("/channels/dev/threads/msg_root");
	const header = panel(page);
	await expect(header.getByRole("button", { name: "Archive thread" })).toBeVisible();
	await expect(header.getByRole("button", { name: "Close thread" })).toBeVisible();
	const overflow = await page.evaluate(
		() => document.documentElement.scrollWidth - document.documentElement.clientWidth,
	);
	expect(overflow).toBeLessThanOrEqual(0);
	await page.screenshot({ path: screenshotPath("584-thread-header-narrow.png") });
});
