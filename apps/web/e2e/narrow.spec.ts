// Narrow screens (#292, docs/design/04 §10a): the phone at 390×844, touch. The path that matters (inbox → answer an ask →
// thread → reply), the drawer, the sheet and the command centre, each screenshotted in light, dark and high contrast.

import type { components } from "../src/shared/api/schema.gen";
import { mockAnswerThread } from "./answer-mocks";
import { contextAsk, contextItem } from "./ask-context-mocks";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	message,
	mockAnswerAsk,
	mockChannels,
	mockChannelThreads,
	mockCommands,
	mockCompleteInboxItem,
	mockEventStream,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockOnboarding,
	mockOnboardingProof,
	mockPost,
	mockRunCommand,
	mockServerInfo,
	mockSession,
	mockSidebarThreads,
	mockThread,
	mockThreadOverview,
	mockThreadSessions,
	onboardingOf,
	overviewOf,
	thread,
} from "./hub-mocks";
import { brokenProof } from "./proof-mocks";
import { mockScheduledHub } from "./scheduled-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone, nextFrames } from "./settle";

type InboxItem = components["schemas"]["InboxItem"];
type Ask = components["schemas"]["Ask"];

const themes = ["light", "dark", "high-contrast"] as const;
const dev = channel("dev");

const question = {
	...message(
		"msg_wake",
		"msg_wake",
		annasAgent,
		"May I wake up to work on it in work mode (may change code)? Bob (@bob) wrote to me in thread msg_bob.",
		"2026-12-01T10:31:00Z",
	),
	channel_id: "spc_dev",
};
const wakeAsk: Ask = {
	id: "ask_wake",
	kind: "wake",
	state: "open",
	question: question.body,
	options: ["approve", "approve_talk", "deny"],
	asked_by: annasAgent,
	asked_for: [anna],
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	expires_at: "2026-12-02T10:31:00Z",
	answer: null,
	answered_at: null,
	wake: {
		agent: annasAgent,
		mode: "work",
		item_id: "inb_bob",
		thread_id: "msg_bob",
		trigger_author: bob,
	},
	created_at: question.created_at,
};
const askItem: InboxItem = {
	id: "inb_wake",
	kind: "ask",
	state: "pending",
	recipient: anna,
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	message: question,
	ask: wakeAsk,
	created_at: question.created_at,
	updated_at: question.created_at,
};
const mention = message(
	"msg_review",
	"msg_review",
	bob,
	"@anna can you review the migration?",
	"2026-12-01T10:05:00Z",
);
const mentionItem: InboxItem = {
	id: "inb_review",
	kind: "mention",
	state: "pending",
	recipient: anna,
	message_id: mention.id,
	thread_id: mention.thread_id,
	channel_id: mention.channel_id,
	message: mention,
	created_at: mention.created_at,
	updated_at: mention.created_at,
};

/** A busy thread (#390): the sheet's segments have something to say. */
const busyOverview = overviewOf("msg_review", {
	topics: {
		counts: { total: 4, done: 1, in_progress: 1, not_started: 0, stuck: 0, waiting: 1 },
		items: [
			{
				kind: "ask",
				title: "May I merge #12 now that CI is green?",
				bucket: "waiting",
				state: "open",
				who: [anna],
				id: "ask_1",
				message_id: "msg_reply",
			},
			{
				kind: "open_point",
				title: "Wording",
				bucket: "in_progress",
				state: "in_progress",
				who: [],
				id: "msg_review",
			},
			{
				kind: "reference",
				title: "acme/web-app#12",
				bucket: "done",
				state: "merged",
				who: [],
				id: "msg_9",
			},
			{
				kind: "mystery" as never,
				title: "Odd one",
				bucket: "parked" as never,
				state: "?",
				who: [],
				id: "x_1",
			},
		],
	},
	agents: [
		{
			agent: annasAgent,
			state: "working",
			runner_offline: false,
			since: "2026-12-01T10:35:00Z",
			queued_count: 1,
			queued_message_ids: ["msg_a"],
		},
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
	participants: [bob, annasAgent],
	overview: {
		version: 3,
		status: "running",
		agent_status: "running",
		goal: "The panel shows where the thread stands",
		decisions: [
			{ text: "Reuse the jump action", message_id: "msg_review" },
			{ text: "No editor in the panel" },
		],
		open_points: [
			{
				text: "Wording of the empty line",
				state: "in_progress",
				owner: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
			},
			{ text: "Colours in high contrast", state: "stuck" },
		],
		steps: [],
		updated_at: "2026-12-01T10:36:00Z",
		updated_by: annasAgent,
	},
	activity: {
		items: [
			{
				type: "reference_linked",
				at: "2026-12-01T10:40:00Z",
				actor: annasAgent,
				subject_id: "msg_review",
				title: "acme/web-app#12",
			},
		],
		more: true,
	},
});

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(mention, 0, mention.created_at)]);
	await mockThread(page, thread(mention, 0, mention.created_at), [mention]);
	await mockMarkThreadRead(page);
	await mockThreadSessions(page, []);
	await mockThreadOverview(page, "msg_review", () => busyOverview);
	await mockCompleteInboxItem(page);
});

const noSidewaysScroll = (page: Page) =>
	page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

/**
 * Controls in `nodes` that are rendered but smaller than 44×44 CSS px, as "label: W×H".
 * A control with no layout box (`display: none`, e.g. the `hidden` panel of a segment that was just left) isn't
 * rendered, can't be tapped or focused, and is skipped. Playwright's `:visible` can still match it for a frame
 * after a segment switch (#439), so we don't rely on it.
 */
const tooSmallToTap = (nodes: Element[]) =>
	nodes
		.filter((node) => node.getClientRects().length > 0)
		.map((node) => ({
			label: node.textContent?.trim() || node.getAttribute("aria-label"),
			box: node.getBoundingClientRect(),
		}))
		.filter(({ box }) => box.height < 43.5 || (box.width < 43.5 && box.width > 0))
		.map(({ label, box }) => `${label}: ${Math.round(box.width)}×${Math.round(box.height)}`);

/** Every rendered control inside `root` is at least 44×44 CSS px. */
async function expectTouchTargets(page: Page, root: ReturnType<Page["locator"]>) {
	const small = await root.locator("button, a[href]").evaluateAll(tooSmallToTap);
	expect(small).toEqual([]);
	expect(page.viewportSize()).toEqual({ width: 390, height: 844 });
}

test("the touch-target check skips unrendered controls but still reports a small one (#439)", async ({
	page,
}) => {
	await page.setContent(
		`<div id="root">
			<div hidden><button>Hidden one</button></div>
			<button style="width:44px;height:44px">Fine</button>
			<button style="width:44px;height:20px">Too small</button>
		</div>`,
	);
	const small = await page.locator("#root").locator("button, a[href]").evaluateAll(tooSmallToTap);
	expect(small).toEqual(["Too small: 44×20"]);
});

/** Waits until the drawer or sheet has stopped sliding in. */
async function settled(locator: ReturnType<Page["locator"]>) {
	await expect
		.poll(async () => {
			const first = await locator.boundingBox();
			await nextFrames(locator.page(), 8);
			const second = await locator.boundingBox();
			return JSON.stringify(first) === JSON.stringify(second);
		})
		.toBe(true);
}

async function shoot(page: Page, theme: string, name: string) {
	await page.screenshot({ path: screenshotPath(`292-narrow-${name}-${theme}.png`) });
}

test("the phone opens on the inbox, not on work in progress", async ({ page }) => {
	await mockInbox(page, [askItem]);
	await page.goto("/");
	await expect(page).toHaveURL(/\/inbox$/);
	await expect(page.getByRole("heading", { level: 1, name: "Inbox" })).toBeVisible();
	// Later visits to the home page stay: it is only the landing that moves.
	await page.getByRole("button", { name: "Open navigation" }).click();
	await page.getByRole("dialog").getByRole("link", { name: "Work in progress" }).click();
	await expect(page).toHaveURL(/\/$/);
});

test("inbox → answer an ask → thread → reply", async ({ page }) => {
	await page.clock.install();
	await mockInbox(page, [askItem, mentionItem]);
	const answers = await mockAnswerAsk(page);
	const replies = await mockPost(page, "/v1/threads/msg_review/replies", ({ body }) =>
		message("msg_answer", "msg_review", anna, body, "2026-12-01T10:07:00Z"),
	);

	await page.goto("/");
	await expect(page).toHaveURL(/\/inbox$/);
	const entries = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(entries).toHaveCount(2);
	expect(await noSidewaysScroll(page)).toBe(true);
	await expectTouchTargets(page, page.getByRole("main"));

	// One tap answers (the ask isn't irreversible); no confirm step. The answer waits for the Undo window, then goes once.
	await entries.first().getByRole("button", { name: "Approve", exact: true }).tap();
	await expect(page.getByRole("status").filter({ hasText: "Answered: Approve" })).toBeVisible();
	expect(answers).toHaveLength(0);
	await page.clock.runFor(5000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve" });
	await expect(entries).toHaveCount(1);

	await entries.first().getByRole("link", { name: "Open" }).tap();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_review$/);
	// One column: the thread fills the screen, the thread list isn't beside it.
	const panel = page.getByRole("region", { name: "Thread" });
	await expect(panel.getByRole("article")).toHaveText([/review the migration/]);
	expect((await panel.boundingBox())?.width).toBe(390);
	expect(await noSidewaysScroll(page)).toBe(true);

	const composer = page.getByRole("combobox", { name: "Reply in thread" });
	expect(await composer.evaluate((node) => getComputedStyle(node).fontSize)).toBe("16px");
	await composer.fill("Looks good, merging.");
	await page.getByRole("button", { name: "Send", exact: true }).tap();
	await expect.poll(() => replies.length).toBe(1);
	expect(replies[0]?.postDataJSON()).toEqual({ body: "Looks good, merging." });
});

test("Send later on the phone: the picker is a sheet with controls of 44px (#309)", async ({
	page,
}) => {
	await mockInbox(page, []);
	const hub = await mockScheduledHub(page, await mockLiveEventStream(page));
	await page.goto("/channels/dev/threads/msg_review");
	await page.getByRole("combobox", { name: "Reply in thread" }).fill("Check on this tomorrow.");
	// The Send button's chevron opens the menu as a sheet of 44px items (#787); "Send later…" opens the picker.
	const chevron = page.getByRole("button", { name: "More send options" });
	expect((await chevron.boundingBox())?.height).toBeGreaterThanOrEqual(44);
	expect((await chevron.boundingBox())?.width).toBeGreaterThanOrEqual(44);
	await chevron.tap();
	const options = page.getByRole("dialog", { name: "More send options" });
	const later = options.getByRole("button", { name: "Send later…" });
	await expect(later).toBeVisible();
	expect((await later.boundingBox())?.height).toBeGreaterThanOrEqual(44);
	await settled(options);
	await page.screenshot({ path: screenshotPath("787-split-send-phone.png") });
	await later.tap();
	const sheet = page.getByRole("dialog", { name: "Send later" });
	await settled(sheet);
	await expectTouchTargets(page, sheet);
	await sheet.getByRole("button", { name: "At…" }).tap();
	// Date and time fields are 16px on a phone, so it doesn't zoom in on focus.
	expect(await sheet.getByLabel("Date").evaluate((node) => getComputedStyle(node).fontSize)).toBe(
		"16px",
	);
	await sheet.getByRole("button", { name: "In 1 hour" }).tap();
	await sheet.getByRole("button", { name: "Schedule" }).tap();
	await expect(sheet).toBeHidden();
	expect(hub.scheduled).toHaveLength(1);
	await expect(page.getByTestId("scheduled-line")).toContainText("Scheduled (1)");
});

test("add a note to an ask's answer on the phone (#587)", async ({ page }) => {
	await page.clock.install();
	await mockInbox(page, [
		{
			...askItem,
			ask: { ...wakeAsk, id: "ask_note", kind: "approve", options: ["approve", "deny"] },
		},
	]);
	const answers = await mockAnswerAsk(page);

	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	const add = entry.getByRole("button", { name: "Add a note" });
	await expectTouchTargets(page, entry);
	await add.tap();
	const field = entry.getByRole("textbox", { name: "Note" });
	expect(await field.evaluate((node) => getComputedStyle(node).fontSize)).toBe("16px");
	await field.fill("Keep the old endpoint for a week.");
	expect(await noSidewaysScroll(page)).toBe(true);
	await entry.getByRole("button", { name: "Approve", exact: true }).tap();
	await page.clock.runFor(5000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({
		answer: "approve",
		note: "Keep the old endpoint for a week.",
	});
});

test("an irreversible ask keeps its confirm step on the phone", async ({ page }) => {
	const deploy: Ask = {
		...wakeAsk,
		id: "ask_deploy",
		options: ["approve", "deny"],
		irreversible: true,
	};
	await mockInbox(page, [{ ...askItem, ask: deploy }]);
	const answers = await mockAnswerAsk(page);

	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await entry.getByRole("button", { name: "Approve", exact: true }).tap();
	await expect(entry.getByRole("alertdialog")).toContainText("can't be undone");
	expect(answers).toHaveLength(0);
	await entry.getByRole("button", { name: "Yes, answer" }).tap();
	await expect.poll(() => answers.length).toBe(1);
});

test("the drawer opens from ☰ and closes with the scrim, ✕, Esc or a choice", async ({ page }) => {
	await mockInbox(page, [askItem]);
	await page.goto("/inbox");
	const open = page.getByRole("button", { name: "Open navigation" });
	// The sidebar is not on the page, the unread count is on ☰.
	await expect(page.getByRole("navigation", { name: "Levels" })).toHaveCount(0);
	await expect(open.getByLabel("1 open in the inbox")).toBeVisible();

	await open.tap();
	const drawer = page.getByRole("dialog", { name: "Navigation" });
	await expect(drawer.getByRole("navigation", { name: "Levels" })).toBeVisible();
	expect((await drawer.boundingBox())?.width).toBeLessThanOrEqual(300);
	await expectTouchTargets(page, drawer);

	await page.getByRole("button", { name: "Close navigation" }).tap();
	await expect(drawer).toHaveCount(0);

	await open.tap();
	await page.keyboard.press("Escape");
	await expect(drawer).toHaveCount(0);
	await expect(open).toBeFocused();

	await open.tap();
	await page.touchscreen.tap(380, 400); // the scrim, right of the 300px drawer
	await expect(drawer).toHaveCount(0);

	await open.tap();
	await drawer.getByRole("link", { name: "Inbox" }).tap(); // the page already open: still a choice
	await expect(drawer).toHaveCount(0);

	// The same action by key: g m.
	await page.keyboard.press("g");
	await page.keyboard.press("m");
	await expect(drawer).toBeVisible();
});

/** What the hub lists for #dev under the sidebar's unfolded channel (#553): the review thread is the one opened. */
const sidebarThreads = () => {
	const at = (hour: number) => `2026-12-01T${hour}:00:00Z`;
	const other = (id: string, body: string, hour: number) =>
		thread(message(id, id, bob, body, at(hour)), 1, at(hour));
	return {
		mine: [
			thread(mention, 1, at(14)),
			other("msg_build", "Fix the build", 13),
			other("msg_docs", "Write the docs", 12),
		],
		active: [],
	};
};

test("a channel unfolds into its threads in the drawer; a thread opens and closes the drawer (#553)", async ({
	page,
}) => {
	await mockInbox(page, []);
	await mockSidebarThreads(page, dev, sidebarThreads);
	await page.goto("/inbox");

	await page.getByRole("button", { name: "Open navigation" }).tap();
	const drawer = page.getByRole("dialog", { name: "Navigation" });
	await drawer.getByRole("button", { name: "Show threads in #dev" }).tap();

	const threads = drawer.getByRole("list", { name: "Threads in #dev" });
	await expect(threads.getByRole("listitem")).toHaveText([
		/^@anna can you review the migration/,
		/^Fix the build/,
		/^Write the docs/,
	]);
	await expectTouchTargets(page, drawer);
	expect(await noSidewaysScroll(page)).toBe(true);

	await threads.getByRole("link", { name: /review the migration/ }).tap();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_review$/);
	await expect(drawer).toHaveCount(0);
});

for (const theme of themes) {
	test(`the drawer with an unfolded channel in ${theme} (#553)`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockInbox(page, [mentionItem]);
		await mockSidebarThreads(page, dev, sidebarThreads);
		await page.goto("/inbox");
		await page.getByRole("button", { name: "Open navigation" }).tap();
		const drawer = page.getByRole("dialog", { name: "Navigation" });
		await drawer.getByRole("button", { name: "Show threads in #dev" }).tap();
		await expect(drawer.getByRole("list", { name: "Threads in #dev" })).toBeVisible();
		await settled(drawer);
		await shoot(page, theme, "drawer-threads");
	});
}

test("the sheet keeps the Summary fixed, and a long segment scrolls inside it (#549)", async ({
	page,
}) => {
	const topics = Array.from({ length: 60 }, (_, i) => ({
		kind: "step" as const,
		title: `Topic number ${i + 1}`,
		bucket: "not_started" as const,
		state: "open",
		who: [],
		id: `step_${i}`,
	}));
	await mockThreadOverview(page, "msg_review", () =>
		overviewOf("msg_review", {
			topics: {
				items: topics,
				counts: { total: 60, done: 0, in_progress: 0, not_started: 60, stuck: 0, waiting: 0 },
			},
		}),
	);
	await mockInbox(page, []);
	await page.goto("/channels/dev/threads/msg_review");
	await page.getByRole("button", { name: "Show the Overview" }).tap();
	const sheet = page.getByRole("dialog", { name: "Overview" });
	const summary = sheet.locator('[data-section="summary"]');
	await expect(summary).toBeVisible();
	// The sheet's own title says "Overview": the head starts with the status, with no title and no hide button.
	await expect(summary.locator('[data-item="title"]')).toHaveCount(0);
	await expect(summary.getByRole("button", { name: "Hide the Overview" })).toHaveCount(0);
	await settled(sheet);

	// Only Progress has anything: no segments, its body scrolls under the head.
	await expect(sheet.getByRole("tablist")).toHaveCount(0);
	const panel = sheet.locator("[data-segment-body]");
	expect(await panel.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
	const before = await summary.boundingBox();
	await panel.evaluate((el) => el.scrollTo(0, el.scrollHeight));
	await expect(sheet.getByText("Topic number 60")).toBeVisible();
	// The head stays where it was.
	expect(await summary.boundingBox()).toEqual(before);
	await expect(summary).toBeInViewport();
	await page.screenshot({ path: screenshotPath("549-sheet-scroll.png") });
});

test("the sheet's two segments don't overlap, and each one is reachable and clickable (#549, #652)", async ({
	page,
}) => {
	await mockThreadOverview(page, "msg_review", () => busyOverview);
	await mockInbox(page, []);
	await page.goto("/channels/dev/threads/msg_review");
	await page.getByRole("button", { name: "Show the Overview" }).tap();
	const sheet = page.getByRole("dialog", { name: "Overview" });
	await settled(sheet);
	const tabs = sheet.getByRole("tab");
	await expect(tabs).toHaveCount(2);
	const boxes = await tabs.evaluateAll((nodes) =>
		nodes.map((node) => {
			const b = node.getBoundingClientRect();
			return {
				label: node.textContent,
				left: b.left,
				right: b.right,
				fits: node.scrollWidth <= node.clientWidth + 1,
			};
		}),
	);
	for (const [i, box] of boxes.entries()) {
		expect(box.fits, `${box.label} isn't clipped inside its own tab`).toBe(true);
		const next = boxes[i + 1];
		if (next) expect(box.right <= next.left, `${box.label} and ${next.label} overlap`).toBe(true);
	}
	for (const name of ["Links", "Progress"]) {
		const tab = sheet.getByRole("tab", { name });
		await tab.tap();
		await expect(tab).toHaveAttribute("aria-selected", "true");
		await expect(tab).toBeInViewport({ ratio: 0.95 });
	}
});

test("the sheet's sections are segments, and nothing in them is too small to tap (#390)", async ({
	page,
}) => {
	await mockInbox(page, []);
	await page.goto("/channels/dev/threads/msg_review");
	await page.getByRole("button", { name: "Show the Overview" }).tap();
	const sheet = page.getByRole("dialog", { name: "Overview" });
	await expect(sheet).toBeVisible();
	await settled(sheet);

	const segments = sheet.getByRole("tablist", { name: "Sections of the Overview" });
	// Pull requests and issues are Links' only; Progress has the other topics.
	await expect(segments.getByRole("tab")).toHaveText(["Progress", "Links"]);
	// The head is fixed above the segments; Progress is the first segment.
	await expect(sheet.locator('[data-section="summary"]')).toBeVisible();
	await expect(sheet.getByText("3 topics · 1 in progress · 1 waiting")).toBeVisible();
	await expect(sheet.getByText("Odd one")).toBeVisible();
	await expect(sheet.getByText("acme/web-app#12", { exact: true })).toHaveCount(0);
	await expectTouchTargets(page, sheet);
	// The tags: agents in a popover, what waits on you jumps to its message.
	await sheet.getByRole("button", { name: "Agents: 1" }).tap();
	await expect(page.getByText("Anna's agent is working…")).toBeVisible();
	await page.keyboard.press("Escape");
	await page.screenshot({ path: screenshotPath("278-sheet-progress.png") });

	await segments.getByRole("tab", { name: "Links" }).tap();
	await expect(sheet.locator("[data-reference-tag]:not([data-reference-tag-state])")).toBeVisible();
	await expectTouchTargets(page, sheet);
	await expect(sheet.getByRole("button", { name: "Add someone" })).toBeVisible();
	await sheet.getByRole("button", { name: "Waiting on you: 1" }).tap();
	await expect(sheet).toHaveCount(0);
	await expect(page).toHaveURL(/threads\/msg_review\?message=msg_reply$/);
});

for (const theme of themes) {
	test(`the sheet's segments in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockInbox(page, []);
		await page.goto("/channels/dev/threads/msg_review");
		await page.getByRole("button", { name: "Show the Overview" }).tap();
		const sheet = page.getByRole("dialog", { name: "Overview" });
		await expect(sheet.locator('[data-section="summary"]')).toBeVisible();
		await settled(sheet);
		await page.screenshot({ path: screenshotPath(`302-sheet-summary-${theme}.png`) });
		await sheet.getByRole("button", { name: "Agents: 1" }).tap();
		await expect(page.getByText("Anna's agent is working…")).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`390-sheet-agents-${theme}.png`) });
		await page.keyboard.press("Escape");
		await sheet.getByRole("tab", { name: "Links" }).tap();
		await expect(
			sheet.locator("[data-reference-tag]:not([data-reference-tag-state])"),
		).toBeVisible();
		await animationsDone(page); // the tab indicator slides
		await page.screenshot({ path: screenshotPath(`390-sheet-links-${theme}.png`) });
	});
}

for (const theme of themes) {
	test(`the sheet's agents popover of a lead with two sub-agents in ${theme} (#690)`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		const sub = (number: number, state: "running" | "requested") => ({
			agent: annasAgent,
			swarm_id: "swm_1",
			number,
			label: `Anna's agent › sub-agent ${number}`,
			state,
			since: "2026-12-01T10:31:05Z",
		});
		// Routed after beforeEach's, so this one answers.
		await mockThreadOverview(page, "msg_review", () => ({
			...busyOverview,
			sub_agents: [sub(1, "running"), sub(2, "requested")],
		}));
		await mockInbox(page, []);
		await page.goto("/channels/dev/threads/msg_review");
		await page.getByRole("button", { name: "Show the Overview" }).tap();
		const sheet = page.getByRole("dialog", { name: "Overview" });
		await settled(sheet);
		await sheet.getByRole("button", { name: "Agents: 3 · 2 working" }).tap();
		await expect(page.getByText("Anna's agent › sub-agent 2 · waiting for a runner")).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`690-sheet-agents-${theme}.png`) });
	});
}

test("the thread's details are a sheet: scrim, ✕ and a drag down close it", async ({ page }) => {
	await mockInbox(page, []);
	await page.goto("/channels/dev/threads/msg_review");
	const details = page.getByRole("button", { name: "Show the Overview" });
	const sheet = page.getByRole("dialog", { name: "Overview" });

	await details.tap();
	await expect(sheet).toBeVisible();
	await expect(page).toHaveURL(/panel=overview/);
	const box = await sheet.boundingBox();
	expect(box?.width).toBe(390);
	expect(Math.round(box?.height ?? 0)).toBeCloseTo(Math.round(844 * 0.78), -1);
	await expect
		.poll(async () => Math.round(((await sheet.boundingBox())?.y ?? 0) + (box?.height ?? 0)))
		.toBe(844);

	await sheet.getByRole("button", { name: "Close the Overview" }).tap();
	await expect(sheet).toHaveCount(0);
	await expect(page).not.toHaveURL(/panel=overview/);

	await details.tap();
	await expect(sheet).toBeVisible();
	await page.touchscreen.tap(195, 40); // the scrim above the sheet
	await expect(sheet).toHaveCount(0);

	await details.tap();
	await expect(sheet).toBeVisible();
	// The sheet slides in: grab it where it rests, not where the animation passes (the drag missed it once).
	await expect
		.poll(async () => Math.round(((await sheet.boundingBox())?.y ?? 0) + (box?.height ?? 0)))
		.toBe(844);
	const grabber = sheet.locator("[data-grabber]");
	const at = await grabber.boundingBox();
	if (!at) {
		throw new Error("no grabber");
	}
	await page.mouse.move(at.x + at.width / 2, at.y + at.height / 2);
	await page.mouse.down();
	await page.mouse.move(at.x + at.width / 2, at.y + at.height / 2 + 160, { steps: 6 });
	await page.mouse.up();
	await expect(sheet).toHaveCount(0);
});

test("the command centre is the whole screen", async ({ page }) => {
	await mockInbox(page, []);
	await page.goto("/inbox");
	await page.getByRole("button", { name: "Search…", exact: true }).tap();
	const centre = page.getByRole("dialog", { name: /command|search/i });
	await expect(centre).toBeVisible();
	const box = await centre.boundingBox();
	expect(box?.width).toBe(390);
	expect(Math.round(box?.height ?? 0)).toBe(844);
	await page.getByRole("button", { name: "Close the command centre" }).tap();
	await expect(centre).toHaveCount(0);
});

for (const theme of themes) {
	test(`a command's argument form fills the phone, and runs in the thread, in ${theme} (#668)`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockCommands(page, [
			{
				extension_id: "acme-flow",
				extension_name: "Acme flow",
				source: "linked",
				id: "gate",
				kind: "prompt",
				title: "Is this needed?",
				description: "Asks whether a ticket still needs doing.",
				effects: "read",
				args: [
					{ id: "ticket", title: "Ticket", type: "integer", required: true },
					{
						id: "depth",
						title: "Depth",
						type: "choice",
						required: false,
						default: "short",
						options: ["short", "long"],
					},
				],
			},
		]);
		const asked = await mockRunCommand(page);
		await page.goto("/channels/dev/threads/msg_review");
		await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();

		await page.getByRole("button", { name: "Search…", exact: true }).tap();
		const centre = page.getByRole("dialog", { name: "Command centre" });
		await page.keyboard.type("is this needed");
		await centre.getByRole("option", { name: /Is this needed\?/ }).tap();
		const form = centre.getByRole("form", { name: "Is this needed?" });
		await expect(form).toBeVisible();
		await expectTouchTargets(page, form);
		expect(await noSidewaysScroll(page)).toBe(true);
		await shoot(page, theme, "command-form");

		await form.getByRole("textbox", { name: /Ticket/ }).fill("430");
		await form.getByRole("button", { name: "Run" }).tap();
		await expect(centre).toHaveCount(0);
		expect(asked).toEqual([
			{
				extension: "acme-flow",
				command: "gate",
				body: { thread: "msg_review", args: { ticket: "430", depth: "short" } },
			},
		]);
	});
}

const answeredToast = (page: Page) => page.getByRole("status").filter({ hasText: "Answered:" });

test("Undo on the phone: answer → toast → Undo → nothing is sent", async ({ page }) => {
	await page.clock.install();
	await mockInbox(page, [askItem]);
	const answers = await mockAnswerAsk(page);

	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await entry.getByRole("button", { name: "Approve", exact: true }).tap();
	await expect(answeredToast(page)).toContainText("Answered: Approve");
	expect(await noSidewaysScroll(page)).toBe(true);
	await expectTouchTargets(page, answeredToast(page));

	await answeredToast(page).getByRole("button", { name: "Undo" }).tap();
	await expect(answeredToast(page)).toHaveCount(0);
	await expect(entry.getByRole("button", { name: "Approve", exact: true })).toBeVisible();
	await page.clock.runFor(6000);
	expect(answers).toHaveLength(0);
});

for (const theme of themes) {
	test(`the Undo toast on the phone in ${theme}`, async ({ page }) => {
		await page.clock.install();
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockInbox(page, [askItem]);
		await mockAnswerAsk(page);
		await page.goto("/inbox");
		await page
			.getByRole("list", { name: "Inbox" })
			.getByRole("button", { name: "Approve", exact: true })
			.tap();
		await expect(answeredToast(page)).toHaveCount(1);
		await shoot(page, theme, "undo-toast");
	});
}

for (const theme of themes) {
	test(`screens in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockInbox(page, [askItem, mentionItem]);
		await page.goto("/inbox");
		await expect(page.getByRole("list", { name: "Inbox" })).toBeVisible();
		await shoot(page, theme, "inbox");

		await page.getByRole("button", { name: "Open navigation" }).tap();
		await expect(page.getByRole("dialog", { name: "Navigation" })).toBeVisible();
		await settled(page.getByRole("dialog", { name: "Navigation" }));
		await shoot(page, theme, "drawer");
		await page.keyboard.press("Escape");

		await page.getByRole("button", { name: "Search…", exact: true }).tap();
		await expect(page.getByRole("dialog", { name: /command|search/i })).toBeVisible();
		await shoot(page, theme, "command");
		await page.keyboard.press("Escape");

		await page.goto("/channels/dev/threads/msg_review");
		await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();
		await shoot(page, theme, "thread");
		await page.getByRole("button", { name: "Show the Overview" }).tap();
		await expect(page.getByRole("dialog", { name: "Overview" })).toBeVisible();
		await settled(page.getByRole("dialog", { name: "Overview" }));
		await shoot(page, theme, "sheet");
	});
}

for (const theme of themes) {
	test(`answers show their question on the phone in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockAnswerThread(page);
		await page.goto("/channels/dev/threads/msg_root");
		const lines = page.getByTestId("answer-line");
		await expect(lines).toHaveCount(5);
		expect(await noSidewaysScroll(page)).toBe(true);
		await lines.nth(0).getByRole("link").tap();
		await expect(page).toHaveURL(/message=msg_q_one$/);
		await expect(page.locator('[data-focus-id="msg_q_one"]')).toHaveAttribute(
			"data-focused",
			"true",
		);
		await shoot(page, theme, "answers");
	});
}

// The expandable ask card (#621): an agent's context opens as a sheet, with the options pinned at the bottom.
const contextEntry = (page: Page) =>
	page.getByRole("list", { name: "Inbox" }).getByRole("listitem");

test("an ask's context opens as a sheet with the options pinned at the bottom (#621)", async ({
	page,
}) => {
	await page.clock.install();
	await mockInbox(page, [contextItem()]);
	const answers = await mockAnswerAsk(page);
	await page.goto("/inbox");
	const entry = contextEntry(page);

	// Folded: the question, the options and the recommendation, no sidewards scroll.
	await expect(entry.getByRole("group", { name: "Answer" }).getByRole("button")).toHaveText([
		"Postgres",
		"SQLite",
	]);
	await expect(entry.getByRole("region", { name: "Recommendation" })).toBeVisible();
	expect(await noSidewaysScroll(page)).toBe(true);

	await entry.getByRole("button", { name: "Show context" }).tap();
	const sheet = page.getByRole("dialog", { name: "Context" });
	await expect(sheet).toBeVisible();
	await settled(sheet);
	await expect(sheet.getByRole("region", { name: "Context" })).toContainText("about 2 GB a month");
	const diagram = sheet.locator('[data-visualization="mermaid"]');
	await expect(diagram).toHaveAttribute("data-state", "drawn");
	await expect(sheet.locator("[data-code-block]")).toContainText("store.Append");
	// The options are stacked, not side by side.
	const first = await sheet.getByRole("article", { name: "Postgres" }).boundingBox();
	const second = await sheet.getByRole("article", { name: "SQLite" }).boundingBox();
	expect(second?.y).toBeGreaterThan((first?.y ?? 0) + (first?.height ?? 0) - 1);
	expect(await noSidewaysScroll(page)).toBe(true);

	// The answers stay at the bottom of the sheet while the body scrolls under them.
	const buttons = sheet.getByRole("group", { name: "Answer" });
	await expect(buttons.getByRole("button")).toHaveText(["Postgres", "SQLite"]);
	const sheetBox = await sheet.boundingBox();
	const pinned = await buttons.boundingBox();
	expect((pinned?.y ?? 0) + (pinned?.height ?? 0)).toBeGreaterThan(
		(sheetBox?.y ?? 0) + (sheetBox?.height ?? 0) - 80,
	);
	await expectTouchTargets(page, sheet);
	await sheet.getByRole("region", { name: "Context" }).evaluate((node) => {
		node.parentElement?.parentElement?.scrollTo(0, 10_000);
	});
	const after = await buttons.boundingBox();
	expect(after?.y).toBe(pinned?.y);

	// Answer after reading.
	await buttons.getByRole("button", { name: "SQLite" }).tap();
	await expect(sheet).toHaveCount(0);
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "SQLite" });
});

test("✕ closes the context sheet and the item stays folded (#621)", async ({ page }) => {
	await mockInbox(page, [contextItem()]);
	await page.goto("/inbox");
	const entry = contextEntry(page);
	await entry.getByRole("button", { name: "Show context" }).tap();
	const sheet = page.getByRole("dialog", { name: "Context" });
	await expect(sheet).toBeVisible();
	await sheet.getByRole("button", { name: "Close the context" }).tap();
	await expect(sheet).toHaveCount(0);
	await expect(entry.getByRole("button", { name: "Show context" })).toHaveAttribute(
		"aria-expanded",
		"false",
	);
});

test("an ask from a person has no sheet to open on the phone (#621)", async ({ page }) => {
	await mockInbox(page, [
		contextItem({ ...contextAsk, context: null, analyses: [], recommendation: null }),
	]);
	await page.goto("/inbox");
	await expect(
		contextEntry(page).getByRole("group", { name: "Answer" }).getByRole("button"),
	).toHaveCount(2);
	await expect(contextEntry(page).getByRole("button", { name: "Show context" })).toHaveCount(0);
});

for (const theme of themes) {
	test(`the context sheet on the phone in ${theme} (#621)`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockInbox(page, [contextItem()]);
		await page.goto("/inbox");
		await contextEntry(page).getByRole("button", { name: "Show context" }).tap();
		const sheet = page.getByRole("dialog", { name: "Context" });
		await expect(sheet.locator('[data-visualization="mermaid"]')).toHaveAttribute(
			"data-state",
			"drawn",
		);
		await settled(sheet);
		await shoot(page, theme, "ask-context-sheet");
	});
}

// The New thread form (#769): the button is full width under the topic, the form rises as the usual sheet, its fields scroll
// and its buttons stay pinned under them.
test.describe("New thread on the phone (#769)", () => {
	const form = (page: Page) => page.getByRole("form", { name: "New thread in #dev" });
	const started = message("msg_new", "msg_new", anna, "x", "2026-12-01T11:00:00Z");

	test.beforeEach(async ({ page }) => {
		await mockThread(page, thread(started, 0, started.created_at), [started]);
	});

	test("the button is full width under the topic; the form is a sheet with its buttons pinned", async ({
		page,
	}) => {
		const posted = await mockPost(page, "/v1/channels/spc_dev/messages", (body) => ({
			...started,
			body: body.body,
		}));
		await page.goto("/channels/dev");
		await expect(page.getByRole("textbox")).toHaveCount(0);
		const button = page.getByRole("button", { name: "New thread" });
		const box = await button.boundingBox();
		expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
		expect(box?.width ?? 0).toBeGreaterThan(300);

		await button.tap();
		const sheet = page.getByRole("dialog", { name: "New thread" });
		await settled(sheet);
		await expect(form(page)).toBeVisible();
		// No keyboard is raised for the sheet: Title does not take the focus on a phone.
		const start = form(page).getByRole("button", { name: "Start thread" });
		const sheetBox = await sheet.boundingBox();
		const startBox = await start.boundingBox();
		const cancelBox = await form(page).getByRole("button", { name: "Cancel" }).boundingBox();
		// The primary button first, Cancel under it, both pinned at the bottom of the sheet, whatever the fields hold.
		expect(startBox?.y ?? 0).toBeLessThan(cancelBox?.y ?? 0);
		expect((cancelBox?.y ?? 0) + (cancelBox?.height ?? 0)).toBeGreaterThan(
			(sheetBox?.y ?? 0) + (sheetBox?.height ?? 0) - 24,
		);
		expect(startBox?.height ?? 0).toBeGreaterThanOrEqual(44);
		expect(await noSidewaysScroll(page)).toBe(true);

		await form(page).getByRole("textbox", { name: "Title" }).fill("Retry queue");
		await form(page)
			.getByRole("textbox", { name: "Title" })
			.evaluate((el) => {
				(el as HTMLInputElement).style.fontSize;
			});
		const fontSize = await form(page)
			.getByRole("textbox", { name: "Title" })
			.evaluate((el) => Number.parseFloat(getComputedStyle(el).fontSize));
		expect(fontSize).toBeGreaterThanOrEqual(16);
		await start.tap();
		await expect.poll(() => posted.length).toBe(1);
		expect(posted[0]?.postDataJSON()).toEqual({ body: "Retry queue" });
		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_new$/);
	});

	for (const theme of themes) {
		test(`the New thread sheet in ${theme}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			await mockCommands(page, []);
			await page.goto("/channels/dev");
			await page.getByRole("button", { name: "New thread" }).tap();
			const sheet = page.getByRole("dialog", { name: "New thread" });
			await settled(sheet);
			await form(page)
				.getByRole("textbox", { name: "Title" })
				.fill("Retry queue: two retries finish together");
			await form(page)
				.getByRole("textbox", { name: /First message/ })
				.fill("The upload queue can finish two retries at the same time.");
			await animationsDone(page);
			await shoot(page, theme, "new-thread-sheet");
		});
	}
});

test("Get started, the proof steps on a phone: controls of 44px, nothing sideways (#800)", async ({
	page,
}) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockOnboarding(page, () => onboardingOf(["signed_in"]));
	await mockOnboardingProof(page, () => brokenProof);
	await page.goto("/get-started");
	const agent = page.locator('[data-step="agent"]');
	await expect(agent).toContainText("hub skill install");
	await expect(
		page.locator('[data-step="test"]').getByRole("button", { name: "Send to your agent" }),
	).toBeVisible();
	expect(await noSidewaysScroll(page)).toBe(true);
	await expectTouchTargets(page, page.getByRole("main"));
	await page.screenshot({ path: screenshotPath("800-get-started-phone.png"), fullPage: true });
});
