// The Overview's layout (#549, #652): a fixed head (one aligned row, tags, people, goal), and the folding sections
// Progress and Links that scroll inside, never off screen. At
// 1440×900 the panel sits beside the thread; at 1024×700 it is the sheet over it (`?panel=thread`). The phone's sheet is
// in narrow.spec.ts.
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	annasAgent,
	bob,
	channel,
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
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"## Plan for #549\n\nThe overview's layout.",
	"2026-12-01T10:05:00Z",
	{ harness: "claude-code", label: "#549 overview layout" },
);
const reply = message("msg_reply", "msg_root", bob, "Looks good to me.", "2026-12-01T10:30:00Z");
const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const themes = ["light", "dark", "high-contrast"] as const;
const sizes = [
	{ width: 1440, height: 900, url: "/channels/dev/threads/msg_root" },
	{ width: 1024, height: 700, url: "/channels/dev/threads/msg_root?panel=thread" },
] as const;

const topics = Array.from({ length: 60 }, (_, i) => ({
	kind: "step" as const,
	title: `Topic number ${i + 1}`,
	bucket: i < 20 ? ("done" as const) : i < 40 ? ("in_progress" as const) : ("not_started" as const),
	state: "open",
	who: [],
	id: `step_${i}`,
}));

const busy = overviewOf("msg_root", {
	topics: {
		items: topics,
		counts: { total: 60, done: 20, in_progress: 20, not_started: 20, stuck: 0, waiting: 0 },
	},
	overview: {
		version: 1,
		status: "running",
		agent_status: "running",
		goal: "A fixed head and folding sections",
		decisions: [],
		open_points: [],
		steps: [],
		updated_at: "2026-12-01T10:30:00Z",
		updated_by: annasAgent,
	},
	agents: [
		{ agent: annasAgent, state: "working", runner_offline: false, since: "2026-12-01T10:35:00Z" },
	],
	waiting_on: [
		{
			kind: "ask",
			id: "ask_1",
			title: "May I merge #12 now that CI is green?",
			state: "open",
			who: [anna],
			since: "2026-12-01T10:30:00Z",
		},
	],
	references: [
		{
			kind: "pull_request",
			repo: "acme/web-app",
			number: 12,
			url: "https://github.com/acme/web-app/pull/12",
			label: "acme/web-app#12",
			title: "Retry migration",
			state: "open",
		},
		{
			kind: "either",
			repo: "acme/web-app",
			number: 7,
			url: "https://github.com/acme/web-app/issues/7",
			label: "acme/web-app#7",
			state: "unknown",
		},
	],
	participants: [anna, annasAgent],
});

async function open(
	page: Page,
	size: (typeof sizes)[number],
	overview = busy,
	folded: string[] = [],
) {
	await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 1, reply.created_at)]);
	await mockThread(page, thread(root, 1, reply.created_at), [root, reply]);
	await mockThreadOverview(page, "msg_root", () => overview);
	await page.addInitScript(
		(list) => {
			if (localStorage.getItem("ai-hub:ui-prefs") === null) {
				localStorage.setItem(
					"ai-hub:ui-prefs",
					JSON.stringify({ starred: [], folded: list, unfolded: [] }),
				);
			}
		},
		folded.map((id) => `overview.${id}`),
	);
	await page.setViewportSize({ width: size.width, height: size.height });
	await page.goto(size.url);
	const panel = page.getByRole("complementary", { name: "Overview" });
	await expect(panel.locator('[data-section="summary"]')).toBeVisible();
	return panel;
}

const section = (panel: Locator, id: string) => panel.locator(`section[data-section="${id}"]`);
const headerOf = (panel: Locator, id: string) => section(panel, id).locator(":scope > h3");
const bodyOf = (panel: Locator, id: string) => panel.locator(`[data-fold-body="${id}"]`);
const allIds = ["progress", "references"];

/** Every header (and the head) is inside the panel's box, so nothing was pushed off screen. */
async function expectHeadersOnScreen(panel: Locator, page: Page) {
	const box = await panel.boundingBox();
	const viewport = page.viewportSize();
	if (!(box && viewport)) throw new Error("no box");
	for (const id of ["summary", ...allIds]) {
		const target =
			id === "summary" ? panel.locator('[data-section="summary"]') : headerOf(panel, id);
		await expect(target).toBeVisible();
		const b = await target.boundingBox();
		expect(b, id).not.toBeNull();
		expect((b?.y ?? -1) >= box.y - 1, `${id} top`).toBe(true);
		expect(
			(b?.y ?? 0) + (b?.height ?? 0) <= Math.min(box.y + box.height, viewport.height) + 1,
			`${id} bottom`,
		).toBe(true);
	}
}

const middle = (b: { y: number; height: number }) => b.y + b.height / 2;

for (const size of sizes) {
	test.describe(`${size.width}×${size.height}`, () => {
		test("the head is one aligned row: Overview, the status and the hide button share their middle", async ({
			page,
		}) => {
			const panel = await open(page, size);
			const summary = panel.locator('[data-section="summary"]');
			const title = await summary.locator('[data-item="title"]').boundingBox();
			const status = await summary.locator('[data-item="status"]').boundingBox();
			const hide = await summary.getByRole("button", { name: "Hide the Overview" }).boundingBox();
			if (!(title && status && hide)) throw new Error("no boxes");

			await expect(summary.locator('[data-item="title"]')).toHaveText("Overview");
			// The row is the icon button's height; each item is centred in it.
			expect(Math.abs(title.y - hide.y), "title and icon share their top").toBeLessThanOrEqual(1);
			expect(Math.abs(middle(title) - middle(hide)), "title middle").toBeLessThanOrEqual(1);
			expect(Math.abs(middle(status) - middle(hide)), "status middle").toBeLessThanOrEqual(1);
			// Left to right: title, status, hide.
			expect(title.x + title.width).toBeLessThanOrEqual(status.x + 1);
			expect(status.x + status.width).toBeLessThanOrEqual(hide.x + 1);
		});

		test("the tags sit under the row, then the people, then the goal; no title of the thread", async ({
			page,
		}) => {
			const panel = await open(page, size);
			const summary = panel.locator('[data-section="summary"]');
			const row = await summary.locator('[data-item="row"]').boundingBox();
			const tags = await summary.locator('[data-item="tags"]').boundingBox();
			const people = await summary.getByRole("list", { name: "People" }).boundingBox();
			const goal = await summary.locator('[data-item="goal"]').boundingBox();
			if (!(row && tags && people && goal)) throw new Error("no boxes");
			expect(tags.y).toBeGreaterThanOrEqual(row.y + row.height - 1);
			expect(people.y).toBeGreaterThanOrEqual(tags.y + tags.height - 1);
			expect(goal.y).toBeGreaterThanOrEqual(people.y + people.height - 1);
			await expect(summary.getByText("Agents: 1")).toBeVisible();
			await expect(summary.getByText("Waiting on you: 1")).toBeVisible();
			await expect(summary.locator('[data-item="goal"]')).toHaveText(
				"A fixed head and folding sections",
			);
			await expect(panel.getByText("Plan for #549")).toHaveCount(0);
		});

		test("the head is fixed: nothing folds it, and the only buttons are the tags, avatars, Add someone and hide", async ({
			page,
		}) => {
			const panel = await open(page, size);
			const summary = panel.locator('[data-section="summary"]');
			await expect(summary.getByRole("button", { name: "Hide the Overview" })).toBeVisible();
			await expect(summary.locator('[data-item="status"]')).toHaveText("Running");
			await expect(summary.locator('[data-item="status"] svg')).toBeVisible();
			// Folding every section leaves it where it is.
			await page.keyboard.press("Shift+O");
			await expect(headerOf(panel, "progress").getByRole("button")).toHaveAttribute(
				"aria-expanded",
				"false",
			);
			await expect(summary).toBeVisible();
		});

		test("the agents tag opens a popover with the agent's line", async ({ page }) => {
			const panel = await open(page, size);
			await panel.getByRole("button", { name: "Agents: 1" }).click();
			await expect(page.getByText("Anna's agent is working…")).toBeVisible();
		});

		test("an empty thread has only the head and one line, and says what is missing", async ({
			page,
		}) => {
			const panel = await open(page, size, overviewOf("msg_root"));
			const summary = panel.locator('[data-section="summary"]');
			await expect(summary.getByText("Agents: 0")).toBeVisible();
			await expect(summary.locator('[data-item="goal"]')).toHaveText(
				"No goal yet: the agent sets it",
			);
			await expect(summary.locator('[data-item="status"]')).toHaveText("Idle");
			await expect(summary.locator('[data-item="nothing"]')).toHaveText(
				"Nothing to track yet: asks, handoffs, open points and links show up here.",
			);
			await expect(panel.locator("section[data-section]:not([data-section=summary])")).toHaveCount(
				0,
			);
		});

		test("a section with nothing is left out: only links, only Links", async ({ page }) => {
			const panel = await open(page, size, overviewOf("msg_root", { references: busy.references }));
			await expect(section(panel, "references")).toBeVisible();
			await expect(section(panel, "progress")).toHaveCount(0);
			await expect(panel.locator('[data-item="nothing"]')).toHaveCount(0);
		});

		test("Progress with 60 topics scrolls inside itself while every header stays on screen", async ({
			page,
		}) => {
			const panel = await open(page, size);
			await expectHeadersOnScreen(panel, page);
			const body = bodyOf(panel, "progress");
			await expect(body).toBeVisible();
			expect(await body.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
			// Scrolling it moves its content, not the panel.
			await body.evaluate((el) => el.scrollTo(0, el.scrollHeight));
			await expect(body.getByText("Topic number 60")).toBeVisible();
			await expectHeadersOnScreen(panel, page);
			expect(
				await panel.evaluate((el) => el.scrollHeight <= el.clientHeight + 1),
				"the panel itself doesn't scroll",
			).toBe(true);
		});

		test("both sections open share the space, each with room to read, and a short one takes only its content", async ({
			page,
		}) => {
			const panel = await open(page, size);
			const progress = await bodyOf(panel, "progress").boundingBox();
			expect(progress?.height ?? 0).toBeGreaterThanOrEqual(120);
			const links = bodyOf(panel, "references");
			await expect(links).toBeVisible();
			const { height, content } = await links.evaluate((el) => ({
				height: el.getBoundingClientRect().height,
				content: el.scrollHeight,
			}));
			expect(height, "Links is no taller than its content").toBeLessThanOrEqual(content + 1);
			await expectHeadersOnScreen(panel, page);
		});

		test("folded Progress shows its counts and bar under its title, full width", async ({
			page,
		}) => {
			const panel = await open(page, size, busy, ["progress"]);
			const glance = panel.locator('[data-glance="progress"]');
			await expect(glance).toBeVisible();
			await expect(glance.locator("[data-bucket]")).toHaveCount(3);
			await expect(glance).toContainText("60 topics");
			await expect(section(panel, "progress").locator("[data-fold-body]")).toHaveCount(0);

			// The header row is "Progress" alone; the glance sits below it.
			await expect(headerOf(panel, "progress")).toHaveText("Progress");
			const header = await headerOf(panel, "progress").boundingBox();
			const below = await glance.boundingBox();
			const column = await section(panel, "progress").boundingBox();
			if (!(header && below && column)) throw new Error("no boxes");
			expect(below.y).toBeGreaterThanOrEqual(header.y + header.height - 1);
			expect(below.width).toBeGreaterThan(column.width - 8);
			await expectHeadersOnScreen(panel, page);
		});

		test("a folded Links is just its title", async ({ page }) => {
			const panel = await open(page, size, busy, ["references"]);
			await expect(section(panel, "references")).toHaveText("Pull requests and issues");
		});

		test("folds remembered for the sections that are gone are ignored", async ({ page }) => {
			const panel = await open(page, size, busy, ["decisions", "agents", "waiting", "activity"]);
			for (const id of allIds) {
				await expect(headerOf(panel, id).getByRole("button")).toHaveAttribute(
					"aria-expanded",
					"true",
				);
			}
		});

		test("the fold state survives a reload", async ({ page }) => {
			const panel = await open(page, size);
			await headerOf(panel, "references").getByRole("button").click();
			await expect(headerOf(panel, "references").getByRole("button")).toHaveAttribute(
				"aria-expanded",
				"false",
			);
			await page.reload();
			const again = page.getByRole("complementary", { name: "Overview" });
			await expect(headerOf(again, "references").getByRole("button")).toHaveAttribute(
				"aria-expanded",
				"false",
			);
			await expect(headerOf(again, "progress").getByRole("button")).toHaveAttribute(
				"aria-expanded",
				"true",
			);
		});

		test("Shift+O folds every section, and opens them all again", async ({ page }) => {
			const panel = await open(page, size);
			await page.keyboard.press("Shift+O");
			for (const id of allIds) {
				await expect(headerOf(panel, id).getByRole("button")).toHaveAttribute(
					"aria-expanded",
					"false",
				);
			}
			await page.keyboard.press("Shift+O");
			for (const id of allIds) {
				await expect(headerOf(panel, id).getByRole("button")).toHaveAttribute(
					"aria-expanded",
					"true",
				);
			}
		});
	});
}

for (const theme of themes) {
	test(`the Overview's layout in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		const panel = await open(page, sizes[0], busy, ["references"]);
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(panel.locator('[data-item="status"]')).toBeVisible();
		await page.screenshot({ path: screenshotPath(`549-overview-${theme}.png`) });
	});
}
