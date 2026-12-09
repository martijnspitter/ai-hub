// The expandable ask card (#621, #609): an agent's ask carries its context, an analysis per option and a recommendation.
// Folded the card shows the question, the options and the recommendation; "Show context" opens the rest, on the inbox item
// and on the approval card in the thread. (The phone's sheet is in narrow.spec.ts.)

import {
	contextAsk,
	contextCard,
	contextItem,
	contextQuestion,
	mockGetAsk,
} from "./ask-context-mocks";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	mockAnswerAsk,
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

const dev = channel("dev");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

const entry = (page: Page) => page.getByRole("list", { name: "Inbox" }).getByRole("listitem");

/** Opens the inbox with the agent's ask, folded. */
async function openInbox(page: Page, ask = contextAsk) {
	await mockLiveEventStream(page);
	await mockInbox(page, [contextItem(ask)]);
	await page.goto("/inbox");
	return entry(page);
}

test("a folded ask shows the question, the options, the recommendation and Show context", async ({
	page,
}) => {
	const item = await openInbox(page);

	await expect(item).toContainText("Which datastore for the new audit log?");
	await expect(item.getByRole("group", { name: "Answer" }).getByRole("button")).toHaveText([
		"Postgres",
		"SQLite",
	]);
	await expect(item.getByRole("region", { name: "Recommendation" })).toContainText(
		"Postgres: it is what we already operate",
	);
	const show = item.getByRole("button", { name: "Show context" });
	await expect(show).toHaveAttribute("aria-expanded", "false");
	// Nothing of the context yet.
	await expect(item).not.toContainText("2 GB a month");
	await expect(item.getByRole("article")).toHaveCount(0);
});

test("Show context opens the context, an analysis per option, a diagram and code; Hide folds it", async ({
	page,
}) => {
	const item = await openInbox(page);
	await item.getByRole("button", { name: "Show context" }).click();

	const hide = item.getByRole("button", { name: "Hide context" });
	await expect(hide).toHaveAttribute("aria-expanded", "true");
	const context = item.getByRole("region", { name: "Context" });
	await expect(context).toContainText("about 2 GB a month");
	await expect(context.locator('[data-visualization="mermaid"]')).toHaveAttribute(
		"data-state",
		"drawn",
	);
	await expect(context.locator("[data-code-block]")).toContainText("store.Append(ctx, entry)");
	const options = item.getByRole("region", { name: "What each option means" });
	await expect(options.getByRole("article", { name: "Postgres" })).toContainText(
		"nothing new to run",
	);
	await expect(options.getByRole("article", { name: "SQLite" })).toContainText("one file");
	// The recommendation is not cut once it is open, and the options stay answerable.
	await expect(item.getByRole("group", { name: "Answer" }).getByRole("button")).toHaveCount(2);

	await hide.click();
	await expect(item.getByRole("button", { name: "Show context" })).toBeVisible();
	await expect(item).not.toContainText("about 2 GB a month");
});

test("the options sit side by side on a wide screen", async ({ page }) => {
	const item = await openInbox(page);
	await item.getByRole("button", { name: "Show context" }).click();
	// The diagram changes the layout while it draws.
	await expect(item.locator('[data-visualization="mermaid"]')).toHaveAttribute(
		"data-state",
		"drawn",
	);
	const first = await item.getByRole("article", { name: "Postgres" }).boundingBox();
	const second = await item.getByRole("article", { name: "SQLite" }).boundingBox();
	expect(Math.abs((first?.y ?? 0) - (second?.y ?? 99))).toBeLessThan(2);
	expect(first?.x).toBeLessThan(second?.x ?? 0);
});

test("answering after reading the context works", async ({ page }) => {
	// A fake clock: the 5 s undo window of an answer is moved past with `runFor`, never waited out.
	await page.clock.install();
	const answers = await mockAnswerAsk(page);
	const item = await openInbox(page);
	await item.getByRole("button", { name: "Show context" }).click();
	await expect(item.getByRole("article", { name: "SQLite" })).toBeVisible();

	await item.getByRole("group", { name: "Answer" }).getByRole("button", { name: "SQLite" }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "SQLite" });
});

test("space on the selected item opens and folds its context", async ({ page }) => {
	const item = await openInbox(page);
	await expect(item).toContainText("Which datastore");

	// The selected item tells the action system what it offers a moment after it shows: press until it does.
	await expect(async () => {
		await page.keyboard.press("j");
		await page.keyboard.press("Space");
		await expect(item.getByRole("button", { name: "Hide context" })).toBeVisible({ timeout: 300 });
	}).toPass();
	await page.keyboard.press("Space");
	await expect(item.getByRole("button", { name: "Show context" })).toBeVisible();
});

test("why there is no code shows as a quiet line", async ({ page }) => {
	const item = await openInbox(page, {
		...contextAsk,
		context: "A naming decision for the UI copy.",
		no_code_reason: "a naming decision",
	});
	await item.getByRole("button", { name: "Show context" }).click();
	await expect(item).toContainText("No diagram or code: a naming decision");
});

test("an ask from a person has no Show context", async ({ page }) => {
	const item = await openInbox(page, {
		...contextAsk,
		context: null,
		analyses: [],
		recommendation: null,
	});
	await expect(item.getByRole("group", { name: "Answer" }).getByRole("button")).toHaveCount(2);
	await expect(item.getByRole("button", { name: "Show context" })).toHaveCount(0);
	await expect(item.getByRole("region", { name: "Recommendation" })).toHaveCount(0);
});

test("the approval card in the thread folds and opens the same way", async ({ page }) => {
	await page.clock.install();
	await mockLiveEventStream(page);
	await mockInbox(page, [contextItem()]);
	const answers = await mockAnswerAsk(page);
	const question = { ...contextQuestion, cards: [contextCard] };
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.goto("/channels/dev");

	const card = page
		.getByRole("list", { name: "Messages" })
		.getByRole("region", { name: "Approval" });
	await expect(card).toContainText(`${annasAgent.display_name} asks Anna`);
	await expect(card.getByRole("region", { name: "Recommendation" })).toContainText(
		"Postgres: it is",
	);
	await expect(card.getByRole("article")).toHaveCount(0);

	await card.getByRole("button", { name: "Show context" }).click();
	await expect(card.getByRole("region", { name: "Context" })).toContainText("about 2 GB a month");
	await expect(card.getByRole("article", { name: "Postgres" })).toContainText("nothing new to run");
	await expect(card.getByRole("article", { name: "SQLite" })).toContainText("one file");

	await card
		.getByRole("group", { name: "Answer" })
		.getByRole("button", { name: "Postgres" })
		.click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "Postgres" });
});

// The inbox is where an ask card finds its context; where it isn't (a deep link before the inbox loaded, an answered ask,
// an ask you may see without being asked), the card reads the ask by id once.
test.describe("an approval card whose ask is not in the inbox", () => {
	const question = { ...contextQuestion, cards: [contextCard] };
	const openThread = async (page: Page) => {
		await mockLiveEventStream(page);
		await mockInbox(page, []);
		await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
		await mockThread(page, thread(question, 0, question.created_at), [question]);
		await page.goto(`/channels/dev/threads/${question.id}`);
		return page.getByRole("list", { name: "Messages" }).getByRole("region", { name: "Approval" });
	};

	test("reads the ask by id: Show context opens the context", async ({ page }) => {
		const reads = await mockGetAsk(page, contextAsk);
		const card = await openThread(page);

		await card.getByRole("button", { name: "Show context" }).click();
		await expect(card.getByRole("region", { name: "Context" })).toContainText("about 2 GB a month");
		await expect(card.getByRole("article", { name: "SQLite" })).toContainText("one file");
		// Once, not on every render.
		expect(reads).toHaveLength(1);
	});

	test("an answered ask still shows its context", async ({ page }) => {
		await mockGetAsk(page, {
			...contextAsk,
			state: "answered",
			answer: "Postgres",
			answered_at: "2026-12-01T10:40:00Z",
		});
		const answered = {
			...contextCard,
			data: { ...contextCard.data, state: "answered", answer: "Postgres", options: [] },
		} as typeof contextCard;
		const done = { ...contextQuestion, cards: [answered] };
		await mockLiveEventStream(page);
		await mockInbox(page, []);
		await mockChannelThreads(page, dev, [thread(done, 0, done.created_at)]);
		await mockThread(page, thread(done, 0, done.created_at), [done]);
		await page.goto(`/channels/dev/threads/${done.id}`);

		const card = page
			.getByRole("list", { name: "Messages" })
			.getByRole("region", { name: "Approval" });
		await card.getByRole("button", { name: "Show context" }).click();
		await expect(card.getByRole("region", { name: "Context" })).toContainText("about 2 GB a month");
	});

	test("an ask that can't be read has no Show context", async ({ page }) => {
		const reads = await mockGetAsk(page, "not_found");
		const card = await openThread(page);

		await expect(card).toContainText(`${annasAgent.display_name} asks Anna`);
		await expect.poll(() => reads.length).toBe(1);
		await expect(card.getByRole("button", { name: "Show context" })).toHaveCount(0);
		await expect(card.getByRole("button", { name: "Postgres" })).toBeVisible();
	});
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the open ask card in the ${theme} theme`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("theme", value), theme);
		const item = await openInbox(page);
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await item.getByRole("button", { name: "Show context" }).click();
		const diagram = item.locator('[data-visualization="mermaid"]');
		await expect(diagram).toHaveAttribute("data-state", "drawn");
		await item.screenshot({ path: screenshotPath(`621-ask-context-${theme}.png`) });
	});
}
