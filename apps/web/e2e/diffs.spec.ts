// The diff view (#443, ADR-0036, docs/design/diff-view.md): a diff of a thread read beside it (`?panel=diff:<id>`) or full
// width (`/threads/$threadId/diff/$diffId`), layout A "Tree and stream": a file tree and every file in one scroll with
// sticky headers, windowed by file; unified or split; viewed files folded; collapsed files as notes; versions by the
// artifact's chain. The hub is mocked (`mockDiffs`): `get_artifact` and `get_artifact_content` answer with the fixtures'
// own JSON (`DiffContentV1`, the same the workshop draws), and the `diff@1` card (`DiffCardV1`) is the one this spec
// mocks into the thread.
import { diffCard, mockDiffs } from "./diffs-mocks";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone, quietPeriod } from "./settle";

const dev = channel("dev");
const themes = ["light", "dark", "high-contrast"] as const;

const small = "art_fixture_small_2";
const large = "art_fixture_large";
const pageUrl = (id: string, search = "") => `/threads/msg_root/diff/${id}${search}`;

const rootMessage = () => ({
	...message(
		"msg_root",
		"msg_root",
		annasAgent,
		"The retry change is in a worktree, six files.",
		"2026-12-18T10:41:00Z",
	),
	cards: [diffCard(small)],
});

async function openThread(page: Page, search = "") {
	const root = rootMessage();
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockMarkThreadRead(page);
	await page.goto(`/channels/dev/threads/msg_root${search}`);
}

test.use({ viewport: { width: 1440, height: 900 } });

test.beforeEach(async ({ page }) => {
	await mockDiffs(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockInbox(page, []);
	// A diff's page reads its thread too: the comments on its lines are messages of it (#444).
	await mockThread(page, thread(rootMessage(), 0, "2026-12-18T10:41:00Z"), [rootMessage()]);
});

/** The panel beside the thread (not the card, which is a region of its own). */
const panel = (page: Page) => page.getByRole("complementary", { name: "Diff" });
const stream = (page: Page) => page.getByRole("region", { name: "Changed files" });
const tree = (page: Page) => page.getByRole("navigation", { name: "Files" });
const current = (page: Page) => page.locator('[data-diff-file][data-current="true"]');
/** Shiki has coloured every hunk that is drawn (a grammar loads lazily, so the first paint is plain). */
const highlighted = (page: Page) =>
	expect(page.locator('table[data-highlighted="false"]')).toHaveCount(0);
const file = (page: Page, path: string) => page.locator(`[data-diff-file="${path}"]`);
const header = (page: Page, path: string) => file(page, path).getByRole("heading", { level: 3 });
const treeRow = (page: Page, name: string | RegExp) => tree(page).getByRole("link", { name });

test("the card summarises the diff and opens it in the panel beside the thread", async ({
	page,
}) => {
	await openThread(page);

	const card = page.getByRole("region", { name: "Diff" });
	await expect(card).toContainText("Diff · worktree of acme/web-app");
	await expect(card).toContainText("Retry with capped backoff");
	await expect(card.getByRole("listitem").filter({ hasText: "src/jobs/retry.ts" })).toContainText(
		"+12 −0",
	);
	await expect(card).toContainText("+ 3 more files, 2 collapsed");
	await expect(card).toContainText("6 files · +455 −391 · base main@4e1c9d2");

	await card.getByRole("button", { name: "Open diff" }).click();
	await expect(page).toHaveURL(
		/\/channels\/dev\/threads\/msg_root\?panel=diff(%3A|:)art_fixture_small_2/,
	);
	await expect(panel(page).getByRole("heading", { name: "Diff", level: 2 })).toBeVisible();
	await expect(panel(page)).toContainText("6 files · +");
	// The panel is about 560px, beside the thread; the Overview made room for it.
	await expect.poll(async () => (await panel(page).boundingBox())?.width).toBe(560);
	await expect(page.getByRole("complementary", { name: "Overview" })).toBeHidden();
});

test("the panel folds the tree into a file switcher above one scroll of every file", async ({
	page,
}) => {
	await openThread(page, "?panel=diff%3Aart_fixture_small_2");

	await expect(
		panel(page).getByRole("navigation", { name: "Jump to a file" }).getByRole("link"),
	).toHaveText(["jobs.md", "export-job.test.ts", "export-job.ts", "retry.ts", "+2 collapsed"]);
	await expect(stream(page).getByRole("heading", { level: 3 })).toHaveText([
		"docs/jobs.md",
		"src/jobs/export-job.test.ts",
		"src/jobs/export-job.ts",
		"src/jobs/retry.ts",
		"src/api/client.gen.ts",
		"pnpm-lock.yaml",
	]);
	await expect(panel(page).getByRole("group", { name: "Layout" })).toHaveCount(0);

	// An added line has its + in the gutter and a removed one its −, so no line is told apart by colour alone.
	await highlighted(page);
	const test = file(page, "src/jobs/export-job.test.ts");
	const added = test.locator("tr", { has: page.locator('[data-diff-line="added"]') });
	await expect(added.getByRole("cell", { name: "+", exact: true })).toHaveCount(7);
	const removed = test.locator("tr", { has: page.locator('[data-diff-line="removed"]') });
	await expect(removed.getByRole("cell", { name: "−", exact: true })).toHaveCount(1);
	// Coloured by the grammar: a keyword is not the colour of its line.
	await expect(test.locator('span[style*="color"]').first()).toBeAttached();
});

test("a lock, generated or binary file is a note with its count, and has no rows to show", async ({
	page,
}) => {
	await openThread(page, "?panel=diff%3Aart_fixture_small_2");

	const lock = file(page, "pnpm-lock.yaml");
	await expect(lock).toContainText("Lock file · 800 lines not shown");
	await expect(lock.locator("table")).toHaveCount(0);
	await expect(file(page, "src/api/client.gen.ts")).toContainText(
		"Generated file · 16 lines not shown",
	);
	await expect(stream(page).getByRole("heading", { name: "Collapsed · 2" })).toBeVisible();

	// The hub keeps no rows of a collapsed file: nothing to "show anyway".
	await expect(page.getByRole("button", { name: "Show anyway" })).toHaveCount(0);
	await page.goto(pageUrl(large, "?file=assets%2Flogo.png"));
	await expect(file(page, "assets/logo.png")).toContainText("Binary file");
	await expect(file(page, "config/local.env")).toContainText("Excluded by its author");
});

test("the full page has the file tree, collapsed files under their own heading, and a path to every file", async ({
	page,
}) => {
	await mockThread(page, thread(rootMessage(), 0, "2026-12-18T10:41:00Z"), [rootMessage()]);
	await page.goto(pageUrl(small));

	await expect(
		page.getByRole("heading", { level: 1, name: "Retry with capped backoff" }),
	).toBeVisible();
	await expect(page.getByRole("region", { name: "Diff" })).toContainText("acme/web-app");
	await expect(page.getByText("v2 of 2")).toBeVisible();
	await expect(tree(page).getByRole("heading", { name: "Files · 4" })).toBeVisible();
	await expect(tree(page).getByRole("heading", { name: "Collapsed · 2" })).toBeVisible();
	await expect(tree(page).getByRole("link")).toHaveCount(6);
	await expect(treeRow(page, /retry\.ts/)).toContainText("+12");
	await expect(page.locator("[data-diff-viewed]")).toHaveText("Viewed 0/6");

	// A tree row is a link to its file: the file is in the URL, the stream scrolls to it and the row says it is current.
	await treeRow(page, /retry\.ts/).click();
	await expect(page).toHaveURL(/\/diff\/art_fixture_small_2\?file=src%2Fjobs%2Fretry\.ts$/);
	await expect(treeRow(page, /retry\.ts/)).toHaveAttribute("aria-current", "true");
	await expect(header(page, "src/jobs/retry.ts")).toBeInViewport();
	// And back to its thread, one link away.
	await expect(page.getByRole("link", { name: "Thread" })).toHaveAttribute(
		"href",
		"/threads/msg_root",
	);
});

test("j and k move between files, n and p between changes, x marks viewed", async ({ page }) => {
	await page.goto(pageUrl(small));
	await expect(stream(page)).toBeVisible();

	await page.keyboard.press("j");
	await expect(page).toHaveURL(/file=src%2Fjobs%2Fexport-job\.test\.ts$/);
	await expect(current(page)).toHaveAttribute("data-diff-file", "src/jobs/export-job.test.ts");
	await page.keyboard.press("j");
	await page.keyboard.press("k");
	await expect(current(page)).toHaveAttribute("data-diff-file", "src/jobs/export-job.test.ts");
	await expect(header(page, "src/jobs/export-job.test.ts")).toBeInViewport();

	// Changes: `n` is the first change of the file the view is on, then the next.
	await page.keyboard.press("n");
	await expect(page).toHaveURL(/file=src%2Fjobs%2Fexport-job\.test\.ts&hunk=0$/);
	await expect(page.locator('[data-diff-hunk="current"]')).toHaveCount(1);
	await page.keyboard.press("n");
	await expect(page).toHaveURL(/file=src%2Fjobs%2Fexport-job\.ts&hunk=0$/);
	await page.keyboard.press("p");
	await expect(page).toHaveURL(/file=src%2Fjobs%2Fexport-job\.test\.ts&hunk=0$/);

	// Viewed: folded in the stream, ticked in the tree, counted in the bar; the same key takes it back.
	await page.keyboard.press("x");
	await expect(page.locator("[data-diff-viewed]")).toHaveText("Viewed 1/6");
	await expect(file(page, "src/jobs/export-job.test.ts").locator("table")).toHaveCount(0);
	await expect(
		treeRow(page, /export-job\.test\.ts/).getByRole("img", { name: "Viewed" }),
	).toBeVisible();
	await page.keyboard.press("x");
	await expect(page.locator("[data-diff-viewed]")).toHaveText("Viewed 0/6");
	await expect(file(page, "src/jobs/export-job.test.ts").locator("table")).toHaveCount(1);

	// Esc leaves for the thread.
	await expect(page.getByRole("link", { name: "Thread" })).toBeVisible();
});

test("the full page draws every file in one scroll with sticky headers, but only the rows near the viewport", async ({
	page,
}) => {
	await page.goto(pageUrl(large));
	await expect(tree(page).getByRole("heading", { name: "Files · 25" })).toBeVisible();
	await expect(tree(page).getByRole("heading", { name: "Collapsed · 5" })).toBeVisible();

	const regions = page.locator("[data-lazy-region]");
	const drawn = page.locator('[data-lazy-region="drawn"]');
	const total = await regions.count();
	expect(total).toBe(25);
	// Only what is near the top is drawn: a 25-file diff does not put every row on the page.
	await expect.poll(() => drawn.count()).toBeLessThan(total / 2);
	await expect(header(page, "src/billing/module-00.ts")).toBeVisible();

	// A deep link to a file far down: the stream scrolls there (the files above keep their height), draws it, and
	// lets the ones far above go; its header sticks to the top while its rows scroll.
	await page.goto(pageUrl(large, "?file=src%2Fexport%2Fmodule-13.ts"));
	await expect(header(page, "src/export/module-13.ts")).toBeInViewport();
	await expect(
		file(page, "src/export/module-13.ts").locator('[data-lazy-region="drawn"]'),
	).toHaveCount(1);
	await expect(
		file(page, "src/billing/module-00.ts").locator('[data-lazy-region="reserved"]'),
	).toHaveCount(1);
	const top = (await stream(page).boundingBox())?.y ?? 0;
	// The region is the scroll area's own viewport.
	await stream(page).evaluate((element) => element.scrollBy(0, 120));
	await expect
		.poll(async () =>
			Math.abs(((await header(page, "src/export/module-13.ts").boundingBox())?.y ?? 0) - top),
		)
		.toBeLessThan(40);
	await highlighted(page);
});

test("split is on the page and remembered in this browser; the panel and a phone draw unified and say so", async ({
	page,
}) => {
	await page.goto(pageUrl(small));
	await expect(stream(page)).toBeVisible();
	const modes = page.getByRole("group", { name: "Layout" });
	await expect(modes.getByRole("button", { name: "Unified" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);

	await page.keyboard.press("v");
	await expect(modes.getByRole("button", { name: "Split" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
	// Side by side: the removed line and the added one share a row, with a blank side where there is none.
	const row = file(page, "src/jobs/export-job.test.ts").locator("tr", {
		has: page.locator('[data-diff-line="removed"]'),
	});
	await expect(row.first().locator('[data-diff-line="added"]')).toHaveCount(1);
	await page.reload();
	await expect(modes.getByRole("button", { name: "Split" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);

	// The panel has no room for it: unified, and it says why.
	await openThread(page, "?panel=diff%3Aart_fixture_small_2");
	await expect(panel(page)).toContainText("Split needs the full width: showing unified.");
	await expect(panel(page).locator('[data-diff-line="added"]').first()).toBeVisible();

	// ?mode= decides when it is in the URL, and the toggle follows it.
	await page.goto(pageUrl(small, "?mode=unified"));
	await expect(modes.getByRole("button", { name: "Unified" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
	await page.keyboard.press("v");
	await expect(page).toHaveURL(/mode=split$/);
	await expect(modes.getByRole("button", { name: "Split" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
});

test("versions: v2 of 2 says where it is, and v1 is one link away", async ({ page }) => {
	await page.goto(pageUrl(small));
	const versions = page.getByRole("navigation", { name: "Versions" });
	await expect(versions).toContainText("v2 of 2");
	await versions.getByRole("link", { name: "v1", exact: true }).click();
	await expect(page).toHaveURL(/\/diff\/art_fixture_small_1$/);
	await expect(versions).toContainText("v1 of 2");
	await expect(stream(page).getByRole("heading", { level: 3 })).toHaveText([
		"src/jobs/export-job.ts",
		"src/jobs/retry.ts",
	]);
});

test("a new version arrives as an event: the chain grows, and the version label says where this one is", async ({
	page,
}) => {
	const hub = await mockDiffs(page);
	const live = await mockLiveEventStream(page);
	await page.goto(pageUrl(small));
	const versions = page.getByRole("navigation", { name: "Versions" });
	await expect(versions).toContainText("v2 of 2");

	// The author posts a third version while this one is open: no reload, no polling.
	hub.addSmallVersion();
	live.publish(
		hubEvent(1, "artifact.posted", "thread:msg_root", {
			artifact_id: "art_fixture_small_3",
			kind: "diff",
			thread_id: "msg_root",
			name: "Retry with capped backoff",
			media_type: "application/vnd.ai-hub.diff+json",
			size: 4096,
			sha256: "sha-art_fixture_small_3",
			supersedes: "art_fixture_small_2",
		}),
	);
	await expect(versions).toContainText("v2 of 3");
	await versions.getByRole("link", { name: "v3", exact: true }).click();
	await expect(page).toHaveURL(/\/diff\/art_fixture_small_3$/);
	await expect(versions).toContainText("v3 of 3");
	await expect(stream(page).locator("[data-diff-file]").first()).toBeVisible();
});

test("a diff the hub doesn't have, a withdrawn one and a design in its place say so in words", async ({
	page,
}) => {
	await page.goto(pageUrl("art_nope"));
	await expect(page.getByRole("alert")).toContainText("This diff isn't there");
	await page.goto(pageUrl("art_withdrawn"));
	await expect(page.getByRole("alert")).toContainText("Its author withdrew this diff.");
	await page.goto(pageUrl("art_design"));
	await expect(page.getByRole("alert")).toContainText("This isn't a diff.");
});

test("in the panel the keys work as on the page, f goes full width and Esc closes the panel", async ({
	page,
}) => {
	await openThread(page, "?panel=diff%3Aart_fixture_small_2");
	await expect(panel(page).locator("[data-diff-file]").first()).toBeVisible();

	await page.keyboard.press("j");
	await expect(page).toHaveURL(/file=src%2Fjobs%2Fexport-job\.test\.ts$/);
	await expect(panel(page).getByRole("link", { name: "export-job.test.ts" })).toHaveAttribute(
		"aria-current",
		"true",
	);
	await page.keyboard.press("Escape");
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root$/);
	await expect(panel(page)).toHaveCount(0);
	await expect(page.getByRole("complementary", { name: "Overview" })).toBeVisible();

	await openThread(page, "?panel=diff%3Aart_fixture_small_2&file=src%2Fjobs%2Fretry.ts");
	await expect(panel(page).locator("[data-diff-file]").first()).toBeVisible();
	await page.keyboard.press("f");
	await expect(page).toHaveURL(
		/\/threads\/msg_root\/diff\/art_fixture_small_2\?file=src%2Fjobs%2Fretry\.ts$/,
	);
});

test("the keyboard help lists the diff's keys", async ({ page }) => {
	await page.goto(pageUrl(small));
	await expect(stream(page)).toBeVisible();
	await page.keyboard.press("?");
	const help = page.getByRole("dialog");
	await expect(help).toContainText("Go to the next file");
	await expect(help).toContainText("Switch between unified and split");
	await expect(help).toContainText("Mark the file as viewed, or not");
});

for (const theme of themes) {
	test(`${theme}: the panel and the page, for the reviewer's eyes`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await openThread(page, "?panel=diff%3Aart_fixture_small_2");
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(panel(page)).toBeVisible();
		await highlighted(page);
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`diff-panel-${theme}.png`) });

		await page.goto(pageUrl(small, "?file=src%2Fjobs%2Fexport-job.ts&mode=split"));
		await expect(stream(page)).toBeVisible();
		await highlighted(page);
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`diff-page-split-${theme}.png`) });
		await page.goto(pageUrl(small, "?file=src%2Fjobs%2Fexport-job.ts"));
		await expect(stream(page)).toBeVisible();
		await highlighted(page);
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`diff-page-${theme}.png`) });
	});
}

test.describe("on a phone", () => {
	test.use({
		viewport: { width: 390, height: 844 },
		isMobile: true,
		hasTouch: true,
	});

	test("the card opens the full page: unified, a file switcher for the tree, code scrolling inside its block", async ({
		page,
	}) => {
		await openThread(page);
		await page.getByRole("button", { name: "Open diff" }).click();
		await expect(page).toHaveURL(/\/threads\/msg_root\/diff\/art_fixture_small_2$/);

		await expect(stream(page)).toBeVisible();
		await expect(tree(page)).toHaveCount(0);
		await expect(
			page
				.getByRole("navigation", { name: "Jump to a file" })
				.getByRole("link", { name: "retry.ts" }),
		).toBeVisible();
		await expect(page.getByRole("group", { name: "Layout" })).toHaveCount(0);
		await highlighted(page);
		await quietPeriod(page, 5);

		// The page never scrolls sideways; a block of code does.
		expect(
			await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
		).toBe(true);
		const code = file(page, "src/jobs/export-job.ts").locator("[data-scroll-viewport='x']");
		expect(await code.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(true);

		// A switcher chip is a link to its file.
		await page
			.getByRole("navigation", { name: "Jump to a file" })
			.getByRole("link", { name: "retry.ts" })
			.click();
		await expect(page).toHaveURL(/file=src%2Fjobs%2Fretry\.ts$/);
		await expect(header(page, "src/jobs/retry.ts")).toBeInViewport();
		await page.screenshot({ path: screenshotPath("diff-phone.png") });
	});

	test("a panel link opens the full page instead: a sheet is too small for code", async ({
		page,
	}) => {
		await openThread(page, "?panel=diff%3Aart_fixture_small_2");
		await expect(page).toHaveURL(/\/threads\/msg_root\/diff\/art_fixture_small_2$/);
		await expect(stream(page)).toBeVisible();
	});
});
