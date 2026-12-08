// A channel in the sidebar unfolds into its last threads (#553, docs/design/05-information-architecture.md §6): your
// unit's threads newest first (else the channel's most active), their unread markers, the working mark and "Closed",
// "More in #channel", live through the event stream, the fold state kept per channel, and the keyboard. Every `/v1` call
// is mocked: the hub's answer to `list_threads` (`participant=me`, `limit=5`) is what the specs choose.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	activityChanged,
	anna,
	annasAgent,
	bob,
	channel,
	hubEvent,
	message,
	messagePosted,
	mockChannels,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockSidebarThreads,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Thread = components["schemas"]["Thread"];
type InboxItem = components["schemas"]["InboxItem"];

const dev = channel("dev", "Building the hub with the hub");
const ops = channel("ops");

/** A thread in #dev: its title is the first line of its root message. */
function devThread(
	id: string,
	title: string,
	at: string,
	over: Partial<Thread> = {},
	author = bob,
): Thread {
	return { ...thread(message(id, id, author, title, at), 1, at), ...over };
}

const review = devThread("msg_review", "Review the migration", "2026-12-01T14:00:00Z");
const build = devThread("msg_build", "Fix the build", "2026-12-01T13:00:00Z");
const docs = devThread("msg_docs", "Write the docs", "2026-12-01T12:00:00Z");
const deploy = devThread("msg_deploy", "Plan the deploy", "2026-12-01T11:00:00Z");
const cache = devThread("msg_cache", "Cache the lookups", "2026-12-01T10:00:00Z");
const old = devThread("msg_old", "Old idea", "2026-11-30T10:00:00Z");
const busy = devThread("msg_busy", "Everything is on fire", "2026-12-01T15:00:00Z");

/** Your unit's threads in the order the hub gives them (by your latest activity, not the channel's). */
const mine = [docs, review, cache, build, deploy, old];
/** What others did in #dev, latest activity first: the "most active" the hub gives when you were in none. */
const active = [busy, review, build, docs, deploy, cache, old];

const sidebar = (page: Page) => page.getByRole("navigation", { name: "Conversations" });
const unfold = (page: Page) => sidebar(page).getByRole("button", { name: "Show threads in #dev" });
const list = (page: Page) => sidebar(page).getByRole("list", { name: "Threads in #dev" });
const titles = (...rows: string[]) => rows.map((row) => new RegExp(`^${row}`));

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev, ops]);
	await mockInbox(page, []);
});

test("a folded channel loads nothing; unfolding shows your 5 threads, in the order of your latest activity", async ({
	page,
}) => {
	const queries = await mockSidebarThreads(page, dev, () => ({ mine, active }));

	await page.goto("/");
	await expect(unfold(page)).toHaveAttribute("aria-expanded", "false");
	expect(queries).toHaveLength(0);

	await unfold(page).click();

	await expect(list(page).getByRole("listitem")).toHaveText(
		titles(
			"Write the docs",
			"Review the migration",
			"Cache the lookups",
			"Fix the build",
			"Plan the deploy",
		),
	);
	await expect(sidebar(page).getByRole("button", { name: "Hide threads in #dev" })).toHaveAttribute(
		"aria-expanded",
		"true",
	);
	expect(queries.map((query) => [query.get("participant"), query.get("limit")])).toEqual([
		["me", "5"],
	]);
	// The 6th is not shown, and the channel's own newest thread (not yours) is not either.
	await expect(list(page).getByText("Old idea")).toHaveCount(0);
	await expect(list(page).getByText("Everything is on fire")).toHaveCount(0);
});

test("a channel you never posted in shows its 5 most active threads", async ({ page }) => {
	const queries = await mockSidebarThreads(page, dev, () => ({ mine: [], active }));

	await page.goto("/");
	await unfold(page).click();

	await expect(list(page).getByRole("listitem")).toHaveText(
		titles(
			"Everything is on fire",
			"Review the migration",
			"Fix the build",
			"Write the docs",
			"Plan the deploy",
		),
	);
	expect(queries.map((query) => query.get("participant"))).toEqual(["me", null]);
});

test("a click on the channel's name still opens the channel, and only the chevron unfolds", async ({
	page,
}) => {
	await mockSidebarThreads(page, dev, () => ({ mine, active }));

	await page.goto("/");
	await sidebar(page).getByRole("link", { name: "#dev", exact: true }).click();

	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(unfold(page)).toHaveAttribute("aria-expanded", "false");
	await expect(list(page)).toHaveCount(0);
});

test("a thread's row opens it, and 'More in #dev' opens the channel", async ({ page }) => {
	await mockSidebarThreads(page, dev, () => ({ mine, active }));
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_review",
		(route) =>
			route.fulfill({
				json: { thread: review, messages: [review.root], next_cursor: null },
			}),
	);

	await page.goto("/");
	await unfold(page).click();
	await list(page)
		.getByRole("link", { name: /Review the migration/ })
		.click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_review$/);

	await sidebar(page).getByRole("link", { name: "More in #dev" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
});

test("a new reply of yours moves a thread up, a thread you start appears, and an archived one leaves, live", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	await mockSidebarThreads(page, dev, () => ({ mine, active }));

	await page.goto("/");
	await unfold(page).click();
	await expect(list(page).getByRole("listitem")).toHaveCount(5);

	// Your agent replies in the 4th: it moves to the top.
	stream.publish(
		messagePosted(10, message("msg_r1", "msg_build", annasAgent, "On it.", "2026-12-01T16:00:00Z")),
	);
	await expect(list(page).getByRole("listitem")).toHaveText(
		titles(
			"Fix the build",
			"Write the docs",
			"Review the migration",
			"Cache the lookups",
			"Plan the deploy",
		),
	);

	// You start a thread: it appears first and the last one makes room.
	stream.publish(
		messagePosted(
			11,
			message("msg_new", "msg_new", anna, "Let's talk about caching", "2026-12-01T16:30:00Z"),
		),
	);
	await expect(list(page).getByRole("listitem")).toHaveText(
		titles(
			"Let's talk about caching",
			"Fix the build",
			"Write the docs",
			"Review the migration",
			"Cache the lookups",
		),
	);

	// What Bob says in a thread of yours changes nothing: the order is by your activity.
	stream.publish(
		messagePosted(12, message("msg_r2", "msg_docs", bob, "Looks good.", "2026-12-01T17:00:00Z")),
	);
	// An archived thread leaves.
	stream.publish(
		hubEvent(13, "thread.archived", "thread:msg_build", {
			thread_id: "msg_build",
			space_id: "spc_dev",
			reason: "timer",
		}),
	);
	await expect(list(page).getByRole("listitem")).toHaveText(
		titles(
			"Let's talk about caching",
			"Write the docs",
			"Review the migration",
			"Cache the lookups",
			"Plan the deploy",
		),
	);
});

test("without threads of yours, a reply in any thread moves it up", async ({ page }) => {
	const stream = await mockLiveEventStream(page);
	await mockSidebarThreads(page, dev, () => ({ mine: [], active }));

	await page.goto("/");
	await unfold(page).click();
	await expect(
		list(page).getByRole("listitem").filter({ hasText: "Everything is on fire" }),
	).toBeVisible();

	stream.publish(
		messagePosted(10, message("msg_r1", "msg_docs", bob, "Update.", "2026-12-01T18:00:00Z")),
	);

	await expect(list(page).getByRole("listitem")).toHaveText(
		titles(
			"Write the docs",
			"Everything is on fire",
			"Review the migration",
			"Fix the build",
			"Plan the deploy",
		),
	);
});

const reply = (id: string, threadId: string, at: string): InboxItem => {
	const posted = message(`msg_in_${id}`, threadId, bob, "A reply", at);
	return {
		id: `inb_${id}`,
		kind: "reply",
		state: "pending",
		recipient: anna,
		message_id: posted.id,
		thread_id: threadId,
		channel_id: "spc_dev",
		message: posted,
		created_at: at,
		updated_at: at,
	};
};
const mention = (id: string, threadId: string, at: string): InboxItem => ({
	...reply(id, threadId, at),
	kind: "mention",
});

test("unread: a count, and for a muted thread a dot while a mention waits (mute and follow respected)", async ({
	page,
}) => {
	const muted = { ...review, notify: "muted" as const };
	await mockInbox(page, [
		reply("1", "msg_docs", "2026-12-01T12:10:00Z"),
		reply("2", "msg_docs", "2026-12-01T12:20:00Z"),
		reply("3", "msg_review", "2026-12-01T14:10:00Z"),
		mention("4", "msg_review", "2026-12-01T14:20:00Z"),
	]);
	await mockSidebarThreads(page, dev, () => ({ mine: [docs, muted, build], active }));

	await page.goto("/");
	await unfold(page).click();

	const rows = list(page).getByRole("listitem");
	await expect(rows.filter({ hasText: "Write the docs" }).getByLabel("2 unread")).toBeVisible();
	// The muted thread has no count, only the dot for the mention.
	await expect(rows.filter({ hasText: "Review the migration" }).getByLabel(/unread/)).toHaveCount(
		0,
	);
	await expect(
		rows
			.filter({ hasText: "Review the migration" })
			.getByRole("img", { name: "You were mentioned" }),
	).toBeVisible();
	// A thread nobody wrote in has no marker.
	await expect(
		rows.filter({ hasText: "Fix the build" }).getByLabel(/unread|mentioned/),
	).toHaveCount(0);
});

test("a thread where an agent works shows the working mark, a closed one says Closed", async ({
	page,
}) => {
	const stream = await mockLiveEventStream(page);
	const closed = { ...build, state: "closed" as const, closed_at: "2026-12-01T13:30:00Z" };
	await mockSidebarThreads(page, dev, () => ({ mine: [docs, closed], active }));

	await page.goto("/");
	await unfold(page).click();
	const rows = list(page).getByRole("listitem");
	await expect(rows.filter({ hasText: "Fix the build" }).getByText("Closed")).toBeVisible();
	await expect(rows.getByRole("img", { name: "An agent is working in this thread" })).toHaveCount(
		0,
	);

	stream.publish(activityChanged(10, "msg_docs", annasAgent, "working", "2026-12-01T17:00:00Z"));

	await expect(
		rows
			.filter({ hasText: "Write the docs" })
			.getByRole("img", { name: "An agent is working in this thread" }),
	).toBeVisible();

	stream.publish(activityChanged(11, "msg_docs", annasAgent, "idle", "2026-12-01T17:05:00Z"));
	await expect(rows.getByRole("img", { name: "An agent is working in this thread" })).toHaveCount(
		0,
	);
});

test("the fold state survives a reload, per channel", async ({ page }) => {
	await mockSidebarThreads(page, dev, () => ({ mine, active }));

	await page.goto("/");
	await unfold(page).click();
	await expect(list(page)).toBeVisible();

	await page.reload();

	await expect(list(page)).toBeVisible();
	await expect(list(page).getByRole("listitem")).toHaveCount(5);
	// #ops was never unfolded.
	await expect(sidebar(page).getByRole("button", { name: "Show threads in #ops" })).toHaveAttribute(
		"aria-expanded",
		"false",
	);

	await sidebar(page).getByRole("button", { name: "Hide threads in #dev" }).click();
	await page.reload();
	await expect(unfold(page)).toHaveAttribute("aria-expanded", "false");
	await expect(list(page)).toHaveCount(0);
});

test("keyboard: → unfolds the focused channel, ← folds it, j and k move through its threads and ↵ opens one", async ({
	page,
}) => {
	await mockSidebarThreads(page, dev, () => ({ mine, active }));
	await page.route(
		(url) => url.pathname === "/v1/threads/msg_review",
		(route) =>
			route.fulfill({
				json: { thread: review, messages: [review.root], next_cursor: null },
			}),
	);

	await page.goto("/");
	await sidebar(page).getByRole("link", { name: "#dev", exact: true }).focus();

	await page.keyboard.press("ArrowRight");
	await expect(list(page)).toBeVisible();
	await expect(list(page).getByRole("listitem")).toHaveCount(5);

	// j goes down into the channel's threads (the first, then the second), k back up.
	const rows = list(page).getByRole("listitem");
	await page.keyboard.press("j");
	await expect(rows.filter({ hasText: "Write the docs" })).toHaveAttribute("aria-current", "true");
	await page.keyboard.press("j");
	await expect(rows.filter({ hasText: "Review the migration" })).toHaveAttribute(
		"aria-current",
		"true",
	);
	await expect(rows.filter({ hasText: "Write the docs" })).not.toHaveAttribute(
		"aria-current",
		"true",
	);
	await page.keyboard.press("k");
	await expect(rows.filter({ hasText: "Write the docs" })).toHaveAttribute("aria-current", "true");
	await page.keyboard.press("j");

	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_review$/);

	// Back on the channel's row, ← folds it again.
	await sidebar(page).getByRole("link", { name: "#dev", exact: true }).focus();
	await page.keyboard.press("ArrowLeft");
	await expect(list(page)).toHaveCount(0);
	await expect(unfold(page)).toHaveAttribute("aria-expanded", "false");
});

test("the command centre unfolds and folds the open channel's threads", async ({ page }) => {
	await mockSidebarThreads(page, dev, () => ({ mine, active }));
	await page.goto("/channels/dev");
	const centre = page.getByRole("dialog", { name: "Command centre" });
	const search = centre.getByRole("combobox", { name: "Search actions, places and messages" });

	await expect(sidebar(page).getByRole("link", { name: "#dev", exact: true })).toBeVisible();
	await page.keyboard.press("Control+k");
	await expect(search).toBeFocused();
	await search.fill("Show the channel's threads");
	await centre.getByRole("option", { name: /Show the channel's threads in the sidebar/ }).click();

	await expect(list(page)).toBeVisible();
});

const themes = ["light", "dark", "high-contrast"] as const;
for (const theme of themes) {
	test(`the sidebar with an unfolded channel in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		const stream = await mockLiveEventStream(page);
		const closed = { ...build, state: "closed" as const };
		await mockInbox(page, [
			reply("1", "msg_docs", "2026-12-01T12:10:00Z"),
			reply("2", "msg_docs", "2026-12-01T12:20:00Z"),
			mention("4", "msg_cache", "2026-12-01T10:20:00Z"),
		]);
		await mockSidebarThreads(page, dev, () => ({
			mine: [docs, review, { ...cache, notify: "muted" as const }, closed, deploy],
			active,
		}));

		await page.goto("/");
		await unfold(page).click();
		await expect(list(page).getByRole("listitem")).toHaveCount(5);
		stream.publish(
			activityChanged(10, "msg_review", annasAgent, "working", "2026-12-01T17:00:00Z"),
		);
		await expect(
			list(page).getByRole("img", { name: "An agent is working in this thread" }),
		).toBeVisible();
		await page.screenshot({ path: screenshotPath(`553-sidebar-threads-${theme}.png`) });
	});
}
