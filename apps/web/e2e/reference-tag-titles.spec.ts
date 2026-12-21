// The title in a reference tag (#835). A tag draws the item's title after its label, on one line, cut with an ellipsis at
// a max width (`--reference-title-max`, 24ch) and by the room the line has; the title gives way first, then the repo,
// never the number, the state or CI. Its full text is the tag's tooltip and in its accessible name. No title (the hub
// doesn't know it) or a withheld one leaves the tag as it was. A rename moves live (`thread.linked_item_changed`).
// Messages, the Overview's Links and, on a phone, both.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";

const dev = channel("dev", "Building the hub with the hub");
const prUrl = "https://github.com/acme/web-app/pull/812";
const shortUrl = "https://github.com/acme/web-app/pull/813";
const noneUrl = "https://github.com/acme/web-app/pull/814";
const secretUrl = "https://github.com/acme/web-app/pull/815";
const issueUrl = "https://github.com/acme/web-app/issues/826";

const longTitle = "Retry flaky uploads with a backoff that survives a slow network and resumes";
const issueTitle = "Login redirect loops after the session expires on a second tab";

const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	`Fix is up in ${prUrl} and ${shortUrl}, which needs ${noneUrl} and ${secretUrl}, for ${issueUrl}.`,
	"2026-12-01T10:00:00Z",
);

type Reference = components["schemas"]["ThreadReference"];

const base: Reference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 812,
	url: prUrl,
	label: "acme/web-app#812",
	title: longTitle,
	state: "open",
	source: "webhook",
	provider: "github",
	linked_by: "message",
	ci: { state: "failed", done: 5, total: 5, failed: 2 },
};

/** A pull request the hub knows no title or CI of. */
const { title: _title, ci: _ci, ...bare } = base;

const references: Reference[] = [
	base,
	{ ...bare, number: 813, url: shortUrl, label: "acme/web-app#813", title: "Fix typo" },
	{ ...bare, number: 814, url: noneUrl, label: "acme/web-app#814" },
	{
		...bare,
		number: 815,
		url: secretUrl,
		label: "acme/web-app#815",
		withheld: ["title"],
	},
	{
		kind: "issue",
		repo: "acme/web-app",
		number: 826,
		url: issueUrl,
		label: "acme/web-app#826",
		title: issueTitle,
		state: "open",
		source: "webhook",
		provider: "github",
		status: "In progress",
		state_type: "started",
		linked_by: "message",
	},
];

async function open(page: Page, viewport = { width: 1440, height: 900 }) {
	const stream = await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const t = thread(root, 0, root.created_at);
	await mockChannelThreads(page, dev, [t]);
	await mockThread(page, t, [root]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { references, live_events: true }),
	);
	await page.setViewportSize(viewport);
	await page.goto("/channels/dev/threads/msg_root");
	return stream;
}

const messages = (page: Page) => page.getByRole("list", { name: "Messages" });
const panel = (page: Page) => page.getByRole("complementary", { name: "Overview" });

/** A tag by its full name, wherever it is drawn. */
const tagIn = (area: Locator, page: Page, name: string) =>
	area
		.locator("[data-reference-tag]")
		.filter({ has: page.getByRole("link", { name, exact: true }) });

/** What the title shows against what it holds, and the max width the design says. */
const titleOf = (tag: Locator) =>
	tag.locator("[data-reference-title]").evaluate((el) => ({
		text: el.textContent,
		shown: el.clientWidth,
		whole: el.scrollWidth,
		max: Number.parseFloat(getComputedStyle(el).maxWidth),
	}));

const cut = (el: Element) => el.scrollWidth > el.clientWidth;

const longName = `acme/web-app#812 ${longTitle}, pull request on GitHub`;

test("a message's tag shows the title, a long one cut at the max width, the full one on hover and for a screen reader", async ({
	page,
}) => {
	await open(page);
	const tag = tagIn(messages(page), page, longName);
	await expect(tag).toHaveCount(1);
	// The accessible name and the tooltip are the whole title; the visible one is cut with an ellipsis.
	await expect(tag.locator("[data-reference-label]")).toHaveAttribute("title", longName);
	const title = await titleOf(tag);
	expect(title.text).toBe(longTitle);
	expect(title.max).toBeGreaterThan(100); // 24ch is a real width
	expect(title.shown).toBeLessThanOrEqual(Math.ceil(title.max));
	expect(title.shown).toBeLessThan(title.whole);
	// Everything else is whole: the number, the state and CI; and the tag is one line.
	await expect(tag.locator("[data-reference-number]")).toHaveText("#812");
	expect(await tag.locator("[data-reference-number]").evaluate(cut)).toBe(false);
	await expect(tag.locator('[data-reference-state="acme/web-app#812"]')).toHaveText("Open");
	await expect(tag.locator('[data-reference-tag-ci="failed"]')).toContainText("2/5");
	expect((await tag.boundingBox())?.height).toBeLessThanOrEqual(24);
	// The title is the link's too: a click on it opens the pull request.
	await expect(tag.getByRole("link", { name: longName, exact: true })).toHaveAttribute(
		"href",
		prUrl,
	);
	expect(await tag.locator("[data-reference-title]").evaluate((el) => !!el.closest("a"))).toBe(
		true,
	);
});

test("a short title is shown whole, and an issue's rail has its title after the label too", async ({
	page,
}) => {
	await open(page);
	const short = tagIn(messages(page), page, "acme/web-app#813 Fix typo, pull request on GitHub");
	const title = await titleOf(short);
	expect(title).toMatchObject({ text: "Fix typo" });
	expect(title.shown).toBe(title.whole);

	const rail = tagIn(messages(page), page, `acme/web-app#826 ${issueTitle}, issue on GitHub`);
	await expect(rail).toHaveAttribute("data-reference-tag", "rail");
	expect((await titleOf(rail)).text).toBe(issueTitle);
	// After the label, before the state.
	const order = await rail.evaluate((el) =>
		["[data-reference-number]", "[data-reference-title]", "[data-reference-state]"].map(
			(selector) => el.querySelector(selector)?.getBoundingClientRect().left ?? -1,
		),
	);
	expect(order).toEqual([...order].sort((a, b) => a - b));
	expect(order.every((left) => left >= 0)).toBe(true);
	await expect(rail.locator("[data-reference-state]")).toHaveText("In progress");
});

test("without a title, or with one withheld, the tag is as it was: no title part, no gap", async ({
	page,
}) => {
	await open(page);
	for (const number of [814, 815]) {
		const name = `acme/web-app#${number}, pull request on GitHub`;
		const tag = tagIn(messages(page), page, name);
		await expect(tag).toHaveCount(1);
		await expect(tag.locator("[data-reference-title]")).toHaveCount(0);
		await expect(tag.locator("[data-reference-label]")).toHaveAttribute("title", name);
		// The tag's own end is its state: nothing between the number and it but the part's padding.
		const gap = await tag.evaluate((el) => {
			const number = el.querySelector("[data-reference-number]")?.getBoundingClientRect();
			const state = el.querySelector("[data-reference-state]")?.getBoundingClientRect();
			return number && state ? state.left - number.right : -1;
		});
		expect(gap).toBeGreaterThanOrEqual(0);
		expect(gap).toBeLessThanOrEqual(12);
	}
});

test("the Overview's Links have the title in the tag once, and no second copy beside it", async ({
	page,
}) => {
	await open(page);
	const rows = panel(page).getByTestId("reference-row");
	const row = rows.filter({ has: page.getByRole("link", { name: longName, exact: true }) });
	await expect(row).toHaveCount(1);
	const tag = row.locator("[data-reference-tag]");
	expect((await titleOf(tag)).text).toBe(longTitle);
	// The side panel is narrow: the container cuts the title further than the max width.
	const narrow = await titleOf(tag);
	expect(narrow.shown).toBeLessThan(narrow.max);
	// The row says what kind it is, and the title is not written again beside the tag (once, in the tag).
	await expect(row).toContainText("Pull request");
	await expect(row.getByText(longTitle, { exact: true })).toHaveCount(1);
	const side = await panel(page).boundingBox();
	const box = await tag.boundingBox();
	expect(box && side && box.x + box.width <= side.x + side.width).toBe(true);
	// The repo is cut only after the title has gone as far as it can; the number is whole.
	expect(await tag.locator("[data-reference-number]").evaluate(cut)).toBe(false);
});

test("a renamed pull request changes its title live, in a message and in the Overview", async ({
	page,
}) => {
	const stream = await open(page);
	const renamed = "Retry uploads";
	// The thread and its Overview are read first: an event that lands before the Overview's read would be overwritten by
	// it (a flake on a busy runner).
	for (const area of [messages(page), panel(page)]) {
		await expect(tagIn(area, page, longName)).toHaveCount(1);
	}
	stream.publish(
		hubEvent(1, "thread.linked_item_changed", "thread:msg_root", {
			thread_id: "msg_root",
			source: "github",
			repository: "acme/web-app",
			number: 812,
			kind: "pull_request",
			title: renamed,
			state: "open",
			previous_state: "open",
			change: "edited",
			url: prUrl,
			author: "anna",
			reviewers: [],
			withheld: [],
		}),
	);
	const name = `acme/web-app#812 ${renamed}, pull request on GitHub`;
	for (const area of [messages(page), panel(page)]) {
		const tag = tagIn(area, page, name);
		await expect(tag).toHaveCount(1);
		await expect(tag.locator("[data-reference-title]")).toHaveText(renamed);
		await expect(tag.locator("[data-reference-label]")).toHaveAttribute("title", name);
	}
	await expect(tagIn(messages(page), page, longName)).toHaveCount(0);
});

test("a title held back later (a secret) leaves the tag without one, live", async ({ page }) => {
	const stream = await open(page);
	// The thread and its Overview are read first, as in the rename test: an event that lands before the Overview's read
	// would be overwritten by it (it failed twice on a busy runner, PR #862).
	await expect(
		tagIn(messages(page), page, "acme/web-app#813 Fix typo, pull request on GitHub"),
	).toHaveCount(1);
	stream.publish(
		hubEvent(1, "thread.linked_item_changed", "thread:msg_root", {
			thread_id: "msg_root",
			source: "github",
			repository: "acme/web-app",
			number: 813,
			kind: "pull_request",
			title: "",
			state: "open",
			previous_state: "open",
			change: "edited",
			url: shortUrl,
			author: "anna",
			reviewers: [],
			withheld: ["title"],
		}),
	);
	const tag = tagIn(messages(page), page, "acme/web-app#813, pull request on GitHub");
	await expect(tag).toHaveCount(1);
	await expect(tag.locator("[data-reference-title]")).toHaveCount(0);
});

test("on a phone the tags stay on the line: the container cuts the title further", async ({
	page,
}) => {
	await open(page, { width: 390, height: 844 });
	const tag = tagIn(messages(page), page, longName);
	await expect(tag).toHaveCount(1);
	const box = await tag.boundingBox();
	const viewport = page.viewportSize();
	expect(box && viewport && box.x + box.width <= viewport.width).toBe(true);
	expect(box?.height).toBeLessThanOrEqual(24); // one line
	const title = await titleOf(tag);
	expect(title.shown).toBeLessThan(title.whole);
	expect(title.shown).toBeLessThanOrEqual(Math.ceil(title.max));
	// Number, state and CI are never cut.
	expect(await tag.locator("[data-reference-number]").evaluate(cut)).toBe(false);
	await expect(tag.locator('[data-reference-state="acme/web-app#812"]')).toBeVisible();
	await expect(tag.locator('[data-reference-tag-ci="failed"]')).toBeVisible();
	// And no horizontal scroll for the page.
	expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
		true,
	);
});
