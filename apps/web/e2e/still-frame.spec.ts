// The frame never moves (#754): the sidebar, the panes and the side panel stay put and only the panes scroll, each a
// `ScrollArea` with its scroll bar hidden and a fade at an edge with more beyond it. The cause of the moving frame was the reference tags' hidden labels (`sr-only`, absolutely positioned with no positioned ancestor): inside a
// scrolling Overview they were laid out against the page itself, so the document grew taller than the screen, and a
// wheel over the panel or `scrollIntoView({ block: "center" })` on a message near the end scrolled the whole app up.
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	auditEvent,
	channel,
	message,
	mockAuditLog,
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
import { animationsDone } from "./settle";

const dev = channel("dev", "Building the hub with the hub");
const root = message("msg_root", "msg_root", annasAgent, "The plan", "2026-12-01T10:00:00Z");
const replies = Array.from({ length: 40 }, (_, index) =>
	message(
		`msg_r${index}`,
		"msg_root",
		anna,
		`Reply number ${index}, about https://github.com/acme/web-app/pull/${800 + index}. ${"A line of discussion. ".repeat(8)}`,
		`2026-12-01T10:${String(index + 1).padStart(2, "0")}:00Z`,
	),
);
const references = Array.from({ length: 40 }, (_, index) => ({
	kind: "pull_request" as const,
	repo: "acme/web-app",
	number: 800 + index,
	url: `https://github.com/acme/web-app/pull/${800 + index}`,
	label: `acme/web-app#${800 + index}`,
	title: "Retry the migration",
	state: "open",
}));
const overview = overviewOf("msg_root", {
	references,
	topics: {
		items: Array.from({ length: 30 }, (_, index) => ({
			kind: "step" as const,
			title: `Topic number ${index + 1}`,
			bucket: "done" as const,
			state: "open",
			who: [],
			id: `step_${index}`,
		})),
		counts: { total: 30, done: 30, in_progress: 0, not_started: 0, stuck: 0, waiting: 0 },
	},
});

async function openThread(page: Page, size: { width: number; height: number }, query: string) {
	await mockLiveEventStream(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 40, "2026-12-01T10:40:00Z")]);
	await mockThread(page, thread(root, 40, "2026-12-01T10:40:00Z"), [root, ...replies]);
	await mockThreadOverview(page, "msg_root", () => overview);
	await page.setViewportSize(size);
	await page.goto(`/channels/dev/threads/msg_root?${query}`);
	await expect(
		page.locator(`[data-focus-id="${new URLSearchParams(query).get("message")}"]`),
	).toBeInViewport();
}

/** How far the document and the shell's root are scrolled, and whether anything sticks out of the frame. */
function frame(page: Page) {
	return page.evaluate(() => {
		const doc = document.scrollingElement as HTMLElement;
		const shell = document.querySelector("main")?.parentElement as HTMLElement;
		return {
			document: doc.scrollTop,
			shell: shell.scrollTop,
			overflows: doc.scrollHeight > doc.clientHeight,
		};
	});
}

const still = { document: 0, shell: 0, overflows: false };

test("desktop: opening at the last message, wheeling over the Overview and tabbing leave the frame where it is", async ({
	page,
}) => {
	await openThread(page, { width: 1440, height: 600 }, "message=msg_r39");
	const panel = page.getByRole("complementary", { name: "Overview" });
	await expect(panel.getByRole("link", { name: /acme\/web-app#813/ })).toHaveCount(1);
	expect(await frame(page)).toEqual(still);

	const box = await panel.boundingBox();
	if (!box) throw new Error("no Overview");
	await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
	for (let step = 0; step < 4; step++) await page.mouse.wheel(0, 800);
	await expect.poll(() => frame(page)).toEqual(still);

	await page.mouse.move(700, 300);
	for (let step = 0; step < 4; step++) await page.mouse.wheel(0, 800);
	for (let step = 0; step < 20; step++) await page.keyboard.press("Tab");
	await expect.poll(() => frame(page)).toEqual(still);
});

test.describe("phone", () => {
	test.use({
		isMobile: true,
		hasTouch: true,
		deviceScaleFactor: 3,
		viewport: { width: 390, height: 844 },
	});
	test("narrow: the thread and the Overview's sheet leave the frame where it is", async ({
		page,
	}) => {
		await openThread(page, { width: 390, height: 700 }, "message=msg_r20&panel=overview");
		const sheet = page.getByRole("dialog", { name: "Overview" });
		await expect(sheet).toBeVisible();
		expect(await frame(page)).toEqual(still);
		for (let step = 0; step < 20; step++) await page.keyboard.press("Tab");
		await page.keyboard.press("Escape");
		await expect(sheet).toBeHidden();
		await page.mouse.move(195, 350);
		for (let step = 0; step < 4; step++) await page.mouse.wheel(0, 800);
		for (let step = 0; step < 20; step++) await page.keyboard.press("Tab");
		await expect.poll(() => frame(page)).toEqual(still);
	});
});

const fade = (area: Locator, edge: "start" | "end") =>
	area.locator(`xpath=../*[@data-scroll-fade="${edge}"]`);

async function expectFades(area: Locator, start: boolean, end: boolean) {
	for (const [edge, shown] of [
		["start", start],
		["end", end],
	] as const) {
		const target = expect(fade(area, edge), edge);
		await (shown ? target.toHaveAttribute("data-shown") : target.not.toHaveAttribute("data-shown"));
	}
}

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the Overview's Progress fades below at the top, at both edges in the middle, above at the end (${theme})`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await openThread(page, { width: 1440, height: 900 }, "message=msg_r39");
		const panel = page.getByRole("complementary", { name: "Overview" });
		const progress = panel.locator('[data-fold-body="progress"]');
		await expect(progress.getByText("Topic number 30")).toHaveCount(1);
		// No scroll bar takes the panel's width.
		expect(await progress.evaluate((element) => getComputedStyle(element).scrollbarWidth)).toBe(
			"none",
		);
		await expectFades(progress, false, true);

		await progress.hover();
		await page.mouse.wheel(0, 120);
		await expectFades(progress, true, true);
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`754-overview-fades-${theme}.png`) });

		await page.mouse.wheel(0, 20_000);
		await expectFades(progress, true, false);
		await page.mouse.wheel(0, -20_000);
		await expectFades(progress, false, true);
		expect(await frame(page)).toEqual(still);
	});
}

/** Where a pane rests once its (smooth) keyboard scroll has stopped: two reads in a row agree. */
async function restingTop(pane: Locator) {
	let last = Number.NaN;
	await expect
		.poll(async () => {
			const now = await pane.evaluate((element) => element.scrollTop);
			const resting = now === last;
			last = now;
			return resting;
		})
		.toBe(true);
	return last;
}

test("the keys still scroll a pane: PageUp, PageDown and the arrows in the thread and in a page", async ({
	page,
}) => {
	await openThread(page, { width: 1440, height: 900 }, "message=msg_r39");
	const messages = page
		.getByRole("list", { name: "Messages" })
		.locator('xpath=ancestor::*[@data-scroll-viewport="y"][1]');
	await page.getByText("Reply number 38,").click();
	const end = await restingTop(messages);
	await page.keyboard.press("PageUp");
	const up = await restingTop(messages);
	expect(up).toBeLessThan(end - 200);
	await page.keyboard.press("ArrowDown");
	const down = await restingTop(messages);
	expect(down).toBeGreaterThan(up);
	await page.keyboard.press("PageDown");
	expect(await restingTop(messages)).toBeGreaterThan(down);

	// A page (not a thread) scrolls in the shell's own scroll area.
	// One that renders fast (the workshop's 169 specimens took over 30 s under CI's four workers, #869): a long audit log.
	await mockAuditLog(
		page,
		Array.from({ length: 40 }, (_, index) =>
			auditEvent(index + 1, "user.role_changed", { user_id: "usr_bob", role: "admin" }),
		),
		{ pageSize: 40 },
	);
	await page.goto("/settings/audit");
	const main = page.getByRole("main").locator(":scope > div > [data-scroll-viewport]");
	await expect(page.getByTestId("audit-entry")).toHaveCount(40);
	await page.getByRole("heading", { level: 1, name: "Audit log" }).click();
	await page.keyboard.press("PageDown");
	const paged = await restingTop(main);
	expect(paged).toBeGreaterThan(200);
	await page.keyboard.press("ArrowUp");
	expect(await restingTop(main)).toBeLessThan(paged);
	await page.keyboard.press("PageUp");
	expect(await restingTop(main)).toBe(0);
	expect(await frame(page)).toEqual(still);
});
