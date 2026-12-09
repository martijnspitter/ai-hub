// The Overview's layout (#549): a fixed Summary, and folding sections that scroll inside, never off screen. At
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
		goal: "A fixed Summary and folding sections",
		decisions: Array.from({ length: 12 }, (_, i) => ({ text: `Decision ${i + 1}` })),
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
	participants: [anna, annasAgent],
	activity: {
		items: Array.from({ length: 15 }, (_, i) => ({
			type: "ask_answered" as const,
			at: "2026-12-01T10:40:00Z",
			actor: anna,
			subject_id: `ask_${i}`,
			title: `Question ${i}`,
		})),
		more: false,
	},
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
const allIds = [
	"progress",
	"decisions",
	"agents",
	"waiting",
	"references",
	"participants",
	"activity",
];

/** Every header (and the Summary) is inside the panel's box, so nothing was pushed off screen. */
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

for (const size of sizes) {
	test.describe(`${size.width}×${size.height}`, () => {
		test("the Summary is fixed: it can't be folded, and says title, status, agents and goal", async ({
			page,
		}) => {
			const panel = await open(page, size);
			const summary = panel.locator('[data-section="summary"]');
			// Nothing folds it; the only control is the panel's own hide button (#605).
			await expect(summary.getByRole("button")).toHaveCount(1);
			await expect(summary.getByRole("button", { name: "Hide the Overview" })).toBeVisible();
			await expect(summary.locator('[data-item="title"]')).toHaveText(/Plan for #549/);
			await expect(summary.locator('[data-item="status"]')).toHaveText("Running");
			await expect(summary.locator('[data-item="status"] svg')).toBeVisible();
			await expect(summary.locator('[data-item="agents"]')).toHaveText("1 agent · 1 working");
			await expect(summary.locator('[data-item="goal"]')).toHaveText(
				"A fixed Summary and folding sections",
			);
			// Folding every section leaves it where it is.
			await page.keyboard.press("Shift+O");
			await expect(headerOf(panel, "progress").getByRole("button")).toHaveAttribute(
				"aria-expanded",
				"false",
			);
			await expect(summary).toBeVisible();
		});

		test("an empty thread says what is missing for each item of the Summary", async ({ page }) => {
			const panel = await open(page, size, overviewOf("msg_root"));
			const summary = panel.locator('[data-section="summary"]');
			await expect(summary.locator('[data-item="agents"]')).toHaveText("No agents yet");
			await expect(summary.locator('[data-item="goal"]')).toHaveText(
				"No goal yet: the agent sets it",
			);
			await expect(summary.locator('[data-item="status"]')).toHaveText("Idle");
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

		test("two expanded sections share the space, each with room to read", async ({ page }) => {
			const panel = await open(page, size, busy, [
				"agents",
				"waiting",
				"references",
				"participants",
			]);
			const progress = await bodyOf(panel, "progress").boundingBox();
			const activity = await bodyOf(panel, "activity").boundingBox();
			const decisions = await bodyOf(panel, "decisions").boundingBox();
			expect(progress?.height ?? 0).toBeGreaterThan(40);
			expect(activity?.height ?? 0).toBeGreaterThan(40);
			expect(decisions?.height ?? 0).toBeGreaterThan(40);
			await expectHeadersOnScreen(panel, page);
			// The long ones scroll, the panel doesn't.
			expect(
				await bodyOf(panel, "progress").evaluate((el) => el.scrollHeight > el.clientHeight),
			).toBe(true);
		});

		test("a long section takes the rest, short ones take only their content", async ({ page }) => {
			const panel = await open(page, size, busy, [
				"decisions",
				"references",
				"participants",
				"activity",
			]);
			const progress = bodyOf(panel, "progress");
			expect((await progress.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(120);
			expect(await progress.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
			for (const id of ["agents", "waiting"]) {
				const body = bodyOf(panel, id);
				await expect(body).toBeVisible();
				const { height, content } = await body.evaluate((el) => ({
					height: el.getBoundingClientRect().height,
					content: el.scrollHeight,
				}));
				expect(height, `${id} is no taller than its content`).toBeLessThanOrEqual(content + 1);
			}
			await expectHeadersOnScreen(panel, page);
		});

		test("every section open at once still keeps every header on screen", async ({ page }) => {
			const panel = await open(page, size);
			for (const id of allIds) {
				await expect(headerOf(panel, id).getByRole("button")).toHaveAttribute(
					"aria-expanded",
					"true",
				);
			}
			await expectHeadersOnScreen(panel, page);
		});

		test("folded Progress keeps its bar; the other folded sections are just their title", async ({
			page,
		}) => {
			const panel = await open(page, size, busy, allIds);
			const glance = panel.locator('[data-glance="progress"]');
			await expect(glance).toBeVisible();
			await expect(glance.locator("[data-bucket]")).toHaveCount(3);
			await expect(glance).toContainText("60 topics");
			await expect(section(panel, "progress").locator("[data-fold-body]")).toHaveCount(0);
			for (const [id, title] of [
				["decisions", "Decisions"],
				["agents", "Agents at work"],
				["waiting", "Waiting on"],
				["references", "Pull requests and issues"],
				["participants", "Participants"],
				["activity", "Activity"],
			] as const) {
				await expect(section(panel, id)).toHaveText(title);
			}
			await expectHeadersOnScreen(panel, page);
		});

		test("the fold state survives a reload", async ({ page }) => {
			const panel = await open(page, size);
			await headerOf(panel, "waiting").getByRole("button").click();
			await expect(headerOf(panel, "waiting").getByRole("button")).toHaveAttribute(
				"aria-expanded",
				"false",
			);
			await page.reload();
			await expect(
				headerOf(page.getByRole("complementary", { name: "Overview" }), "waiting").getByRole(
					"button",
				),
			).toHaveAttribute("aria-expanded", "false");
			await expect(
				headerOf(page.getByRole("complementary", { name: "Overview" }), "agents").getByRole(
					"button",
				),
			).toHaveAttribute("aria-expanded", "true");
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
		const panel = await open(page, sizes[0], busy, ["references", "participants"]);
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(panel.locator('[data-item="status"]')).toBeVisible();
		await page.screenshot({ path: screenshotPath(`549-overview-${theme}.png`) });
	});
}
