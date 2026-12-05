// Search (#314): ⌘K finds messages through the hub's `search` (after a pause in typing, local matches first), Enter shows
// all of them on /search with the filters as chips, and a result opens its thread scrolled to the matching message.
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	channel,
	message,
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
const query = "migration in:#dev";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 40, "2026-12-01T10:40:00Z")]);
	await mockThread(page, thread(root, 40, "2026-12-01T10:40:00Z"), [root, ...replies]);
});

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });

async function openPalette(page: Page) {
	await page.goto("/channels/dev");
	await expect(page.getByRole("link", { name: "#dev" }).first()).toBeVisible();
	await page.keyboard.press("Control+k");
	await expect(
		palette(page).getByRole("combobox", { name: "Search actions, places and messages" }),
	).toBeFocused();
}

test("⌘K lists local matches first, then the hub's messages after a pause, and a result opens at its message", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [hit] }));
	await openPalette(page);

	await page.keyboard.type(query);
	// "Search messages" is there at once; the hub is asked once, for the whole query, once typing paused.
	const everything = palette(page).getByRole("option", { name: /Search messages for/ });
	await expect(everything).toBeVisible();
	const result = palette(page).getByRole("option", { name: /Which migration do we run first/ });
	await expect(result).toBeVisible();
	await expect(result).toContainText("#dev");
	expect(asked).toEqual([query]);
	await page.screenshot({ path: screenshotPath("314-command-centre-messages.png") });

	await result.click();
	await expect(palette(page)).toBeHidden();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root\?message=msg_r12$/);
	const focused = page.locator('[data-focus-id="msg_r12"]');
	await expect(focused).toHaveAttribute("data-focused", "true");
	await expect(focused).toBeInViewport();
	// Not at the end: the newest reply is below the fold.
	await expect(page.locator('[data-focus-id="msg_r39"]')).not.toBeInViewport();
});

test("Enter on Search messages opens /search with the query, its filters as chips and the results", async ({
	page,
}) => {
	const asked = await mockSearch(page, () => ({ data: [hit] }));
	await openPalette(page);
	await page.keyboard.type(query);
	await expect(palette(page).getByRole("option", { name: /Search messages for/ })).toBeVisible();
	await page.keyboard.press("Enter");

	await expect(page).toHaveURL(/\/search\?q=migration(\+|%20)in%3A%23dev$/);
	await expect(page.getByRole("heading", { name: "Search", level: 1 })).toBeVisible();
	await expect(page.getByRole("searchbox", { name: "Search messages" })).toHaveValue(query);
	await expect(
		page.getByRole("list", { name: "Filters in this search" }).getByText("in:#dev"),
	).toBeVisible();
	const results = page.getByRole("list", { name: "Threads that match" });
	await expect(
		results.getByRole("link", { name: "Which migration do we run first?" }),
	).toBeVisible();
	// The match is a <mark>; other markup in the server's text stays text.
	await expect(results.locator("mark")).toHaveText("migration");
	await expect(results).toContainText("<b>on</b>");
	await expect(results.locator("b")).toHaveCount(0);
	expect(asked.at(-1)).toBe(query);
	await page.screenshot({ path: screenshotPath("314-search-page.png") });

	// A chip takes itself out and searches again.
	await page.getByRole("button", { name: "Remove in:#dev" }).click();
	await expect(page).toHaveURL(/\/search\?q=migration$/);
	await expect(page.getByRole("list", { name: "Filters in this search" })).toBeHidden();
	await expect.poll(() => asked.at(-1)).toBe("migration");

	// A result opens its thread at the message; the page survives a reload.
	await page.reload();
	await expect(
		results.getByRole("link", { name: "Which migration do we run first?" }),
	).toBeVisible();
	await results.getByRole("link", { name: "Which migration do we run first?" }).click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root\?message=msg_r12$/);
	await expect(page.locator('[data-focus-id="msg_r12"]')).toBeInViewport();
});

test("the search page keeps its states: nothing typed, nothing found, a failure that can be tried again", async ({
	page,
}) => {
	let failing = true;
	await mockSearch(page, (q) =>
		q === "nothing"
			? { data: [] }
			: failing
				? {
						problem: {
							type: "about:blank",
							title: "Search is down",
							status: 500,
							code: "internal",
						},
					}
				: { data: [hit] },
	);

	await page.goto("/search");
	await expect(page.getByText("Type what you remember.")).toBeVisible();
	await expect(page.getByText("in:#dev: only that channel.")).toBeVisible();

	await page.getByRole("searchbox", { name: "Search messages" }).fill("nothing");
	await page.keyboard.press("Enter");
	await expect(page.getByText("No threads match “nothing”.")).toBeVisible();

	await page.getByRole("searchbox", { name: "Search messages" }).fill("migration");
	await page.keyboard.press("Enter");
	await expect(page.getByText("The search didn't work.")).toBeVisible();
	failing = false;
	await page.getByRole("button", { name: "Try again" }).click();
	await expect(page.getByRole("link", { name: "Which migration do we run first?" })).toBeVisible();
});

test("a thread link without a message opens at its newest message, as before", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_root");
	await expect(page.locator('[data-focus-id="msg_r39"]')).toBeInViewport();
	await expect(page.locator('[data-focused="true"]')).toHaveCount(0);
});

test("the search page reads in light, dark and high contrast", async ({ page }) => {
	await mockSearch(page, () => ({ data: [hit] }));
	await page.goto("/search?q=migration%20in%3A%23dev");
	await expect(page.getByRole("list", { name: "Threads that match" })).toBeVisible();
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		await page.screenshot({ path: screenshotPath(`314-search-page-${theme}.png`) });
	}
});
