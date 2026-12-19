// Search as a command-centre view (#403, #314): ⌘K → "Search threads and messages for …" pushes the search view with the text, results
// come from the hub's `search` (debounced), the query's operators are chips, one dropdown says where, a detail pane shows
// the best matching message on a wide screen, `↵` opens the thread at it, `Esc` goes back and then closes, and
// `/search?q=` is a deep link into the view.

import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	channel,
	message,
	mockAskAgentAbout,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockSearch,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type SearchHit = components["schemas"]["SearchHit"];

const dev = channel("dev", "Building the hub with the hub");
const ops = channel("ops", "Keeping it running");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"Which migration do we run first?",
	"2026-12-01T10:00:00Z",
);
// A thread long enough that its end and its middle are not on screen together.
const replies = Array.from({ length: 40 }, (_, index) =>
	message(
		`msg_r${index}`,
		"msg_root",
		anna,
		`Reply number ${index}. ${"A line of discussion that fills the screen. ".repeat(6)}`,
		`2026-12-01T10:${String(index + 1).padStart(2, "0")}:00Z`,
	),
);
const found = replies[12];
const hit: SearchHit = {
	thread_id: "msg_root",
	space: { id: "spc_dev", kind: "channel", name: "dev" },
	title: "Which migration do we run first?",
	state: "open",
	last_activity_at: "2026-12-01T10:40:00Z",
	reply_count: 40,
	match_count: 2,
	message_id: found?.id ?? "",
	snippet: "We decided the <mark>migration</mark> goes out <b>on</b> Friday",
};
const directHit: SearchHit = {
	thread_id: "msg_direct",
	space: { id: "spc_direct", kind: "direct" },
	title: "A quiet word about the migration",
	state: "open",
	last_activity_at: "2026-12-01T09:00:00Z",
	reply_count: 1,
	match_count: 1,
	message_id: "msg_direct",
	snippet: "a quiet word about the <mark>migration</mark>",
};
const query = "migration in:#dev";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev, ops]);
	await mockChannelThreads(page, dev, [thread(root, 40, "2026-12-01T10:40:00Z")]);
	await mockThread(page, thread(root, 40, "2026-12-01T10:40:00Z"), [root, ...replies]);
	// The detail pane of the direct hit reads its thread around the match.
	const directRoot = message(
		"msg_direct",
		"msg_direct",
		anna,
		"A quiet word about the migration",
		"2026-12-01T09:00:00Z",
	);
	await mockThread(page, thread(directRoot, 0, directRoot.created_at), [directRoot]);
});

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const box = (page: Page) =>
	palette(page).getByRole("combobox", { name: "Search actions and places" });
const results = (page: Page) => palette(page).getByRole("listbox");
const resultRow = (page: Page) =>
	results(page).getByRole("option", { name: /Which migration do we run first/ });
const breadcrumb = (page: Page) => palette(page).getByText("Search", { exact: true });

async function openPalette(page: Page) {
	await page.goto("/channels/dev");
	await expect(page.getByRole("link", { name: "#dev" }).first()).toBeVisible();
	await page.keyboard.press("Control+k");
	await expect(box(page)).toBeFocused();
}

/** ⌘K, type, and drill into the search view with Search threads and messages for …. */
async function pushSearch(page: Page, text: string) {
	await openPalette(page);
	await page.keyboard.type(text);
	await palette(page)
		.getByRole("option", { name: /Search threads and messages for/ })
		.click();
	await expect(breadcrumb(page)).toBeVisible();
}

test("⌘K → type → Search threads and messages for … pushes the search view with the text, and results come after a pause", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [hit, directHit] }));
	await pushSearch(page, query);

	await expect(box(page)).toHaveValue(query);
	await expect(box(page)).toBeFocused();
	await expect(resultRow(page)).toBeVisible();
	await expect(resultRow(page)).toContainText("#dev");
	await expect(resultRow(page)).toContainText("2 matches");
	expect(asked).toEqual([query]);
	await page.screenshot({ path: screenshotPath("403-search-view.png") });
});

test("arrows move through the results, and the detail pane shows the match with its neighbours", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit, directHit] }));
	await pushSearch(page, "migration");
	const detail = palette(page).getByRole("region", { name: "The best matching message" });

	await expect(resultRow(page)).toHaveAttribute("data-highlighted", "");
	await expect(detail).toContainText("Which migration do we run first?");
	// The best matching message, its matches highlighted, with one message before and after it.
	await expect(detail.locator("mark")).toHaveText("migration");
	await expect(detail).toContainText("<b>on</b>");
	await expect(detail.locator("b")).toHaveCount(0);
	await expect(detail).toContainText("Reply number 11.");
	await expect(detail).toContainText("Reply number 13.");

	await page.keyboard.press("ArrowDown");
	const second = results(page).getByRole("option", { name: /A quiet word/ });
	await expect(second).toHaveAttribute("data-highlighted", "");
	await expect(detail).toContainText("A quiet word about the migration");
	await page.keyboard.press("ArrowUp");
	await expect(resultRow(page)).toHaveAttribute("data-highlighted", "");
});

test("the query's operators show as chips that take themselves out", async ({ page }) => {
	const asked = await mockSearch(page, () => ({ data: [hit] }));
	await pushSearch(page, query);

	const chips = palette(page).getByRole("list", { name: "Filters in this search" });
	await expect(chips.getByText("in:#dev")).toBeVisible();
	await palette(page).getByRole("button", { name: "Remove in:#dev" }).click();
	await expect(box(page)).toHaveValue("migration");
	await expect(chips).toBeHidden();
	await expect.poll(() => asked.at(-1)).toBe("migration");
});

test("the where dropdown narrows to a channel, or to direct conversations", async ({ page }) => {
	const asked = await mockSearch(page, () => ({ data: [hit, directHit] }));
	await pushSearch(page, "migration");
	await expect(resultRow(page)).toBeVisible();
	await expect(results(page).getByRole("option")).toHaveCount(2);

	const where = palette(page).getByRole("combobox", { name: "Where" });
	await where.click();
	await page.getByRole("option", { name: "#ops" }).click();
	// The channel narrows what is asked of the hub.
	await expect.poll(() => asked.at(-1)).toBe("migration in:#ops");

	await where.click();
	await page.getByRole("option", { name: "Direct conversations" }).click();
	await expect.poll(() => asked.at(-1)).toBe("migration");
	await expect(results(page).getByRole("option")).toHaveCount(1);
	await expect(results(page).getByRole("option", { name: /A quiet word/ })).toBeVisible();
	await page.screenshot({ path: screenshotPath("403-search-view-where.png") });
});

test("Enter opens the thread at the message and closes the command centre", async ({ page }) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await pushSearch(page, "migration");
	await expect(resultRow(page)).toBeVisible();
	await page.keyboard.press("Enter");

	await expect(palette(page)).toBeHidden();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root\?message=msg_r12$/);
	const focused = page.locator('[data-focus-id="msg_r12"]');
	await expect(focused).toHaveAttribute("data-focused", "true");
	await expect(focused).toBeInViewport();
	// Not at the end: the newest reply is below the fold.
	await expect(page.locator('[data-focus-id="msg_r39"]')).not.toBeInViewport();
});

test("⌘↵ opens the thread in the side panel and stays in the search; ⌘K lists every action", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await pushSearch(page, "migration");
	await expect(resultRow(page)).toBeVisible();

	await page.keyboard.press("Control+Enter");
	await expect(page).toHaveURL(
		/\/channels\/dev\/threads\/msg_root\?message=msg_r12&panel=overview$/,
	);
	await expect(palette(page)).toBeVisible();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(resultRow(page)).toBeVisible();

	// ⌘K inside a view lists the actions of the highlighted result instead of reopening the command centre.
	await page.keyboard.press("Control+k");
	const actions = page.getByRole("menu", { name: "Actions for this result" });
	await expect(actions).toBeVisible();
	await expect(actions.getByRole("menuitem")).toHaveText([
		/Open the thread at the message/,
		/Open the thread with its Overview/,
		/Ask my agent about this/,
		/Copy the link to the message/,
	]);
	await expect(actions).toHaveCSS("opacity", "1");
	await page.screenshot({
		path: screenshotPath("403-search-view-actions.png"),
		animations: "disabled",
	});
	await actions.getByRole("menuitem", { name: /Copy the link/ }).click();
	await expect(actions).toBeHidden();
	// Back in the box: typing reaches it again.
	await expect(box(page)).toBeFocused();
	await expect(breadcrumb(page)).toBeVisible();
});

test("'Ask my agent about this' on a result asks your own agent about the message that matched, then opens its thread (#444)", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	const asked = await mockAskAgentAbout(page);
	await pushSearch(page, "migration");
	await expect(resultRow(page)).toBeVisible();

	await page.keyboard.press("Control+k");
	const actions = page.getByRole("menu", { name: "Actions for this result" });
	await actions.getByRole("menuitem", { name: "Ask my agent about this" }).click();

	await expect.poll(() => asked.length).toBe(1);
	// One command for a diff line, a message and a result: here the message, your own agent (no `to`), no words (explain).
	expect(asked[0]?.postDataJSON()).toEqual({ subject: { kind: "message", message_id: "msg_r12" } });
	await expect(palette(page)).toBeHidden();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
});

test("Esc goes back to the root, which gets back the text it had, and Esc again closes", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await pushSearch(page, "migration");
	await page.keyboard.type(" plan");

	await page.keyboard.press("Escape");
	await expect(breadcrumb(page)).toBeHidden();
	await expect(palette(page)).toBeVisible();
	await expect(box(page)).toHaveValue("migration");
	await expect(box(page)).toBeFocused();
	await expect(
		palette(page).getByRole("option", { name: /Search threads and messages for/ }),
	).toBeVisible();

	await page.keyboard.press("Escape");
	await expect(palette(page)).toBeHidden();
});

// #687: every view has the root under it, and there is always a way back.
const backButton = (page: Page) => palette(page).getByRole("button", { name: "Back" });
/** The row `↵` runs: the list highlights its first row. */
const highlighted = (page: Page) => palette(page).locator('[role="option"][data-highlighted]');

/** The root, as `Esc`, `⌫` or the back button leave it: no breadcrumb or back button, search as the first row. */
async function expectRoot(page: Page) {
	await expect(palette(page)).toBeVisible();
	await expect(breadcrumb(page)).toBeHidden();
	await expect(backButton(page)).toHaveCount(0);
	await expect(box(page)).toHaveValue("");
	await expect(box(page)).toBeFocused();
	await expect(highlighted(page)).toHaveText(/^Search threads and messages/);
}

async function slash(page: Page) {
	await page.goto("/channels/dev");
	await expect(
		page.getByRole("navigation", { name: "Conversations" }).getByRole("link", { name: "#dev" }),
	).toBeVisible();
	await page.keyboard.press("/");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toBeFocused();
}

test("/ opens search on top of the root: Esc goes back to the root, then closes (#687)", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await slash(page);
	await page.keyboard.press("Escape");
	await expectRoot(page);
	await page.keyboard.press("Escape");
	await expect(palette(page)).toBeHidden();
});

test("/ then Backspace: text is deleted first, an empty box goes back to the root (#687)", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await slash(page);
	await page.keyboard.type("mi");
	await page.keyboard.press("Backspace");
	await expect(box(page)).toHaveValue("m");
	await page.keyboard.press("Backspace");
	await expect(box(page)).toHaveValue("");
	await expect(breadcrumb(page)).toBeVisible();

	await page.keyboard.press("Backspace");
	await expectRoot(page);
	// At the root Backspace in an empty box does nothing.
	await page.keyboard.press("Backspace");
	await expectRoot(page);
});

test("the root starts with Search threads and messages, and Enter on it opens search (#687)", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await openPalette(page);
	await expect(highlighted(page)).toHaveText(/^Search threads and messages/);
	await expect(highlighted(page).locator("kbd")).toHaveText(["/"]);
	await page.keyboard.press("Enter");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toHaveValue("");
	await expect(box(page)).toBeFocused();
	await page.keyboard.press("Escape");
	await expectRoot(page);
});

test("a deep link /search?q= has the root under it too (#687)", async ({ page }) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/search?q=migration");
	await expect(resultRow(page)).toBeVisible();
	await page.keyboard.press("Escape");
	await expectRoot(page);
});

test("closed by clicking outside and reopened, search resumes and Esc still reaches the root (#687, #648)", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await slash(page);
	await page.keyboard.type("migration");
	await expect(resultRow(page)).toBeVisible();

	await page.mouse.click(5, 5);
	await expect(palette(page)).toBeHidden();
	await page.keyboard.press("Control+k");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toHaveValue("migration");

	await page.keyboard.press("Escape");
	await expectRoot(page);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the back button sits before the breadcrumb and goes back one level, ${theme} (#687)`, async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await mockSearch(page, () => ({ data: [hit] }));
		await page.goto("/search?q=migration");
		await expect(resultRow(page)).toBeVisible();
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		const back = await backButton(page).boundingBox();
		const crumb = await breadcrumb(page).boundingBox();
		expect(back?.width).toBe(32);
		expect((back?.x ?? 0) + (back?.width ?? 0)).toBeLessThanOrEqual(crumb?.x ?? 0);
		await backButton(page).hover();
		await expect(page.getByText("Back · Esc", { exact: true })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`687-back-button-${theme}.png`) });

		await backButton(page).click();
		await expectRoot(page);
		await page.screenshot({ path: screenshotPath(`687-root-search-first-${theme}.png`) });
	});
}

test("on a phone the back button sits left of the box, 44px, and Cancel still closes (#687)", async ({
	page,
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/search?q=migration");
	await expect(resultRow(page)).toBeVisible();
	const back = await backButton(page).boundingBox();
	const field = await box(page).boundingBox();
	expect(back?.width).toBe(44);
	expect((back?.x ?? 0) + (back?.width ?? 0)).toBeLessThanOrEqual(field?.x ?? 0);
	await page.screenshot({ path: screenshotPath("687-back-button-phone.png") });

	await backButton(page).click();
	await expect(breadcrumb(page)).toBeHidden();
	await expect(highlighted(page)).toHaveText(/^Search threads and messages/);
	await page.screenshot({ path: screenshotPath("687-root-phone.png") });
	await palette(page).getByRole("button", { name: "Close the command centre" }).click();
	await expect(palette(page)).toBeHidden();
});

test("Search threads and messages for … at the root pushes the search view with the root's text, and the root lists no hits", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [hit] }));
	await openPalette(page);
	await page.keyboard.type("migration");
	await expect(palette(page).getByRole("option")).toHaveText([
		/Search threads and messages for “migration”/,
	]);
	await page.keyboard.press("Enter");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toHaveValue("migration");
	await expect(resultRow(page)).toBeVisible();
	expect(asked).toEqual(["migration"]);
});

test("/search?q=… is a deep link: the command centre opens in the search view with the query", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/search?q=migration%20in%3A%23dev");

	await expect(palette(page)).toBeVisible();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toHaveValue(query);
	await expect(resultRow(page)).toBeVisible();
	expect(asked).toEqual([query]);

	// A plain /search opens it empty, with the query syntax as help.
	await page.goto("/search");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toHaveValue("");
	await expect(palette(page).getByText("Type what you remember.")).toBeVisible();
	await expect(palette(page).getByText("in:#dev: only that channel.")).toBeVisible();
});

test("the view keeps its states: nothing found, a failure, and loading", async ({ page }) => {
	await mockSearch(page, (q) =>
		q === "nothing"
			? { data: [] }
			: {
					problem: {
						type: "about:blank",
						title: "Search is down",
						status: 500,
						code: "internal",
					},
				},
	);
	await page.goto("/search?q=nothing");
	await expect(palette(page).getByText("No threads match “nothing”.")).toBeVisible();

	await box(page).fill("migration");
	await expect(palette(page).getByRole("alert")).toHaveText("The search didn't work.");
	await page.screenshot({ path: screenshotPath("403-search-view-failed.png") });
});

test("a narrow screen has the view without the detail pane", async ({ page }) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/search?q=migration");

	await expect(breadcrumb(page)).toBeVisible();
	await expect(resultRow(page)).toBeVisible();
	await expect(
		palette(page).getByRole("region", { name: "The best matching message" }),
	).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("403-search-view-narrow.png") });

	await resultRow(page).click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root\?message=msg_r12$/);
});

test("on a phone the accessory has its own row and the query field keeps the width (#414)", async ({
	page,
}) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/search?q=migration");
	const where = palette(page).getByRole("combobox", { name: "Where" });
	await expect(where).toBeVisible();
	const field = await palette(page)
		.getByRole("combobox", { name: /Search/ })
		.first()
		.boundingBox();
	const popup = await palette(page).boundingBox();
	const whereBox = await where.boundingBox();
	expect(field?.width ?? 0).toBeGreaterThanOrEqual((popup?.width ?? 0) / 2);
	// The dropdown sits under the field, inside the bar's padding.
	expect(field && whereBox && whereBox.y >= field.y + field.height).toBe(true);
	expect(popup && whereBox && whereBox.x >= popup.x + 16).toBe(true);
	await page.screenshot({ path: screenshotPath("414-accessory-narrow.png") });
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`414-accessory-narrow-${theme}.png`) });
	}
});

test("on a wide screen the accessory keeps the bar's inner padding (#414)", async ({ page }) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/search?q=migration");
	const where = palette(page).getByRole("combobox", { name: "Where" });
	await expect(where).toBeVisible();
	const bar = await palette(page)
		.getByRole("combobox", { name: /Search/ })
		.first()
		.boundingBox();
	const popup = await palette(page).boundingBox();
	const whereBox = await where.boundingBox();
	expect(popup && whereBox && whereBox.x + whereBox.width <= popup.x + popup.width - 12).toBe(true);
	expect(bar).not.toBeNull();
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`414-accessory-wide-${theme}.png`) });
	}
});

test("a thread link without a message opens at its newest message, as before", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root");
	await expect(page.locator('[data-focus-id="msg_r39"]')).toBeInViewport();
	await expect(page.locator('[data-focused="true"]')).toHaveCount(0);
});

test("the search view reads in light, dark and high contrast", async ({ page }) => {
	await mockSearch(page, () => ({ data: [hit, directHit] }));
	await page.goto("/search?q=migration%20in%3A%23dev");
	await expect(resultRow(page)).toBeVisible();
	await expect(
		palette(page).getByRole("region", { name: "The best matching message" }).locator("mark"),
	).toBeVisible();
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`403-search-view-${theme}.png`) });
	}
});

// #451: with nothing typed the search view lists recent threads (newest first) above the query help.
const newer = message("msg_new", "msg_new", anna, "Release checklist", "2026-12-02T09:00:00Z");
const recent = (page: Page) => results(page).getByRole("option");
const help = (page: Page) => palette(page).getByText(/Type what you remember/);

async function recentThreads(page: Page) {
	await mockChannelThreads(page, dev, [
		thread(root, 40, "2026-12-01T10:40:00Z"),
		thread(newer, 0, "2026-12-02T09:00:00Z"),
	]);
	await mockThread(page, thread(newer, 0, "2026-12-02T09:00:00Z"), [newer]);
}

test("/ with nothing typed lists recent threads, newest first, with the help below", async ({
	page,
}) => {
	await recentThreads(page);
	await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/channels/dev");
	await expect(page.getByRole("link", { name: "#dev" }).first()).toBeVisible();
	await page.keyboard.press("/");

	await expect(breadcrumb(page)).toBeVisible();
	await expect(recent(page)).toHaveCount(2);
	await expect(recent(page).first()).toContainText("Release checklist");
	await expect(recent(page).first()).toContainText("#dev");
	await expect(recent(page).nth(1)).toContainText("Which migration do we run first?");
	await expect(help(page)).toBeVisible();
	await expect(palette(page).getByText("in:#dev: only that channel.")).toBeVisible();
});

test("Enter opens a recent thread and closes; ⌘↵ opens it in the panel and stays", async ({
	page,
}) => {
	await recentThreads(page);
	await page.goto("/channels/dev");
	await expect(page.getByRole("link", { name: "#dev" }).first()).toBeVisible();
	await page.keyboard.press("/");
	await expect(recent(page).first()).toContainText("Release checklist");

	await page.keyboard.press("ArrowDown");
	await page.keyboard.press("Control+Enter");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root\?panel=overview/);
	await expect(palette(page)).toBeVisible();
	await expect(recent(page)).toHaveCount(2);

	await page.keyboard.press("ArrowUp");
	await page.keyboard.press("Enter");
	await expect(palette(page)).toBeHidden();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_new$/);
});

test("typing replaces the recents with results, clearing brings them back", async ({ page }) => {
	await recentThreads(page);
	await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/channels/dev");
	await expect(page.getByRole("link", { name: "#dev" }).first()).toBeVisible();
	await page.keyboard.press("/");
	await expect(recent(page)).toHaveCount(2);

	await box(page).fill("migration");
	await expect(recent(page)).toHaveCount(1);
	await expect(resultRow(page)).toContainText("2 matches");
	await expect(help(page)).toHaveCount(0);

	await box(page).fill("");
	await expect(recent(page)).toHaveCount(2);
	await expect(recent(page).first()).toContainText("Release checklist");
	await expect(help(page)).toBeVisible();
});

test("/ opened at desktop width straight away lists the recents, read once", async ({ page }) => {
	const asked = await mockSearch(page, () => ({ data: [hit, directHit] }));
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto("/");
	await expect(page.getByRole("link", { name: "Work in progress" })).toBeVisible();
	await page.keyboard.press("/");
	await expect(recent(page)).toHaveCount(2);
	await expect(help(page)).toBeVisible();
	expect(asked).toEqual(["is:open"]);
});

test("recent threads show on the home page (one quiet read) and on a phone, in every theme", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [hit, directHit] }));
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/");
	await expect(page.getByRole("heading", { name: "Inbox", level: 1 })).toBeVisible();
	await page.keyboard.press("/");
	await expect(recent(page)).toHaveCount(2);
	await expect(recent(page).first()).toContainText("Which migration do we run first?");
	await expect(recent(page).first()).toContainText("#dev");
	expect(asked).toEqual(["is:open"]);
	await expect(help(page)).toBeVisible();
	await expect(
		palette(page).getByRole("region", { name: "The best matching message" }),
	).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("451-recent-narrow.png") });

	await page.setViewportSize({ width: 1280, height: 800 });
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		// The recents survive the layout switch (#451): asserted before each picture, not only before the resize.
		await expect(recent(page)).toHaveCount(2);
		await expect(recent(page).first()).toContainText("Which migration do we run first?");
		await expect(help(page)).toBeVisible();
		expect(asked).toEqual(["is:open"]);
		await page.screenshot({ path: screenshotPath(`451-recent-${theme}.png`) });
	}
});
