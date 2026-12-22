// "Add a note" on an ask (#587, web part of #406): a choice or approve ask takes a note with its answer, from its card
// and from its inbox item (`n` on the selected item); undo takes the note back with the answer; the answer line shows
// the note under the choice; a text, wake, handoff or scope ask offers no note. Once answered (#734) the toast says a
// note goes with the answer, the answered card shows the note until its answer message is deleted, and `a`/`d` on the
// selected inbox ask send the note typed so far.

import type { components } from "../src/shared/api/schema.gen";
import { mockAnswerThread } from "./answer-mocks";
import { mockGetAsk } from "./ask-context-mocks";
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
	channel,
	hubEvent,
	message,
	messageCardUpdated,
	messageDeleted,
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
import { editorIn, expectRich, mod } from "./markdown-field";
import { screenshotPath } from "./screenshots";

type Card = components["schemas"]["Card"];
type Ask = components["schemas"]["Ask"];
type InboxItem = components["schemas"]["InboxItem"];

const dev = channel("dev");
const note = "Approve, but keep the old endpoint for a week.";

function approval(kind: string, options: { answer: string }[]): Card {
	return {
		type: "approval",
		version: 1,
		data: {
			ask_id: "ask_1",
			kind,
			state: "open",
			consequence: "Deploys v2 to production.",
			asked_by: {
				id: annasAgent.id,
				handle: annasAgent.handle,
				display_name: annasAgent.display_name,
			},
			asked_for: [{ id: anna.id, handle: anna.handle, display_name: anna.display_name }],
			options,
		},
		text: "Approval · open",
	} as Card;
}

/** The card once `anna` answered `answer`: what the hub puts on the question message (`message.card_updated`). */
function answeredApproval(kind: string, options: { answer: string }[], answer: string): Card {
	const open = approval(kind, options);
	return {
		...open,
		data: {
			...(open.data as Record<string, unknown>),
			state: "answered",
			answer,
			answered_by: { id: anna.id, handle: anna.handle, display_name: anna.display_name },
			answered_at: "2026-12-01T10:40:00Z",
		},
		text: "Approval · answered",
	} as Card;
}

const askMessage = (cards: Card[]) => ({
	...message("msg_ask", "msg_ask", annasAgent, "May I deploy?", "2026-12-01T10:01:00Z"),
	cards,
});

/** The message `answer_ask` posts as Anna's reply in the ask's thread. */
const answerMessage = message(
	"msg_answer",
	"msg_ask",
	anna,
	"**Approve** (answer to ask_1)",
	"2026-12-01T10:40:00Z",
);

async function openCard(
	page: Page,
	kind = "approve",
	options = [{ answer: "approve" }, { answer: "deny" }],
	cards: Card[] = [approval(kind, options)],
) {
	// A fake clock: the 5 s undo window is moved past with `runFor`, never waited out.
	await page.clock.install();
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	const stream = await mockLiveEventStream(page);
	const answers = await mockAnswerAsk(page);
	const question = askMessage(cards);
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.goto("/channels/dev");
	const card = page.getByRole("region", { name: "Approval" });
	return {
		answers,
		card,
		stream,
		buttons: card.getByRole("group", { name: "Answer" }).getByRole("button"),
	};
}

/** What the hub sends once the answer with `withNote` is in: the ask answered, and its card updated. */
function publishAnswered(
	stream: Awaited<ReturnType<typeof openCard>>["stream"],
	withNote: string | null,
) {
	stream.publish(
		hubEvent(1, "ask.answered", "ask:ask_1", {
			ask_id: "ask_1",
			message_id: "msg_ask",
			answer: "approve",
			answered_by: anna.id,
			answer_message_id: answerMessage.id,
			...(withNote === null ? {} : { note: withNote }),
		}),
		messageCardUpdated(
			2,
			{
				...askMessage([
					answeredApproval("approve", [{ answer: "approve" }, { answer: "deny" }], "approve"),
				]),
				version: 2,
			},
			anna,
			"2026-12-01T10:40:00Z",
		),
	);
}

const toast = (page: Page) => page.getByRole("status").filter({ hasText: "Answered:" });

test("approve with a note from the card: the answer and the note go in one request", async ({
	page,
}) => {
	const { answers, card, buttons } = await openCard(page);

	await expect(card.getByRole("textbox", { name: "Note" })).toHaveCount(0);
	await card.getByRole("button", { name: "Add a note" }).click();
	const field = card.getByRole("textbox", { name: "Note" });
	await expect(field).toBeFocused();
	await field.fill(note);
	await buttons.filter({ hasText: "Approve" }).click();

	await expect(toast(page)).toContainText("Answered: Approve");
	expect(answers).toHaveLength(0);
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve", note });
});

test("an answer without a note sends none", async ({ page }) => {
	const { answers, buttons } = await openCard(page);

	await buttons.filter({ hasText: "Deny" }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "deny" });
});

test("undo takes the note back with the answer: nothing is sent and the field starts empty", async ({
	page,
}) => {
	const { answers, card, buttons } = await openCard(page);

	await card.getByRole("button", { name: "Add a note" }).click();
	await card.getByRole("textbox", { name: "Note" }).fill(note);
	await buttons.filter({ hasText: "Approve" }).click();
	await expect(toast(page)).toHaveCount(1);
	await expect(card.getByRole("textbox", { name: "Note" })).toHaveCount(0);

	await toast(page).getByRole("button", { name: "Undo" }).click();
	await expect(toast(page)).toHaveCount(0);
	await expect(buttons).toHaveText(["Approve", "Deny"]);
	await page.clock.runFor(6000);
	expect(answers).toHaveLength(0);
	await expect(card.getByRole("textbox", { name: "Note" })).toHaveCount(0);
	await card.getByRole("button", { name: "Add a note" }).click();
	await expect(card.getByRole("textbox", { name: "Note" })).toHaveValue("");
});

test("a choice ask takes a note too", async ({ page }) => {
	const { answers, card, buttons } = await openCard(page, "choice", [
		{ answer: "Postgres" },
		{ answer: "SQLite" },
	]);

	await card.getByRole("button", { name: "Add a note" }).click();
	await card.getByRole("textbox", { name: "Note" }).fill("Only for the audit log.");
	await buttons.filter({ hasText: "SQLite" }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "SQLite", note: "Only for the audit log." });
});

test("a wake ask's card offers no note", async ({ page }) => {
	const { card, buttons } = await openCard(page, "wake", [
		{ answer: "approve" },
		{ answer: "approve_thread" },
		{ answer: "deny" },
	]);

	await expect(buttons).toHaveCount(3);
	await expect(card.getByRole("button", { name: "Add a note" })).toHaveCount(0);
});

// --- once answered (#734) ----------------------------------------------------------------------------------------

test("the toast says a note goes with the answer; without one it doesn't", async ({ page }) => {
	const { card, buttons } = await openCard(page);

	await card.getByRole("button", { name: "Add a note" }).click();
	await card.getByRole("textbox", { name: "Note" }).fill(note);
	await buttons.filter({ hasText: "Approve" }).click();
	await expect(toast(page)).toContainText("Answered: Approve, with a note");
	await toast(page).getByRole("button", { name: "Undo" }).click();
	await expect(toast(page)).toHaveCount(0);

	await buttons.filter({ hasText: "Approve" }).click();
	await expect(toast(page)).toContainText("Answered: Approve");
	await expect(toast(page)).not.toContainText("with a note");
});

test("the answered card shows the note under its status, until the answer message is deleted", async ({
	page,
}) => {
	const { answers, card, buttons, stream } = await openCard(page);

	await card.getByRole("button", { name: "Add a note" }).click();
	await card
		.getByRole("textbox", { name: "Note" })
		.fill("Approve, but keep the old endpoint **a week**.");
	await buttons.filter({ hasText: "Approve" }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	publishAnswered(stream, "Approve, but keep the old endpoint **a week**.");

	await expect(card).toContainText("Approved by Anna");
	const shown = card.getByRole("blockquote", { name: "Note with the answer" });
	await expect(shown).toHaveText("Approve, but keep the old endpoint a week.");
	await expect(shown.locator("strong")).toHaveText("a week");

	// Deleting the answer message removes the note everywhere (#406), from the card too.
	stream.publish(messageDeleted(3, answerMessage, anna, "2026-12-01T10:45:00Z"));
	await expect(shown).toHaveCount(0);
	await expect(card).toContainText("Approved by Anna");
});

test("an answer without a note leaves the card as it was", async ({ page }) => {
	const { answers, card, buttons, stream } = await openCard(page);

	await buttons.filter({ hasText: "Approve" }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	publishAnswered(stream, null);

	await expect(card).toContainText("Approved by Anna");
	await expect(card.getByRole("blockquote")).toHaveCount(0);
});

test("a card answered before the page loaded shows its note, read with its ask", async ({
	page,
}) => {
	const answered = answeredApproval("choice", [{ answer: "A" }, { answer: "B" }], "B");
	await mockGetAsk(page, {
		...askOf("choice", ["A", "B"]),
		id: "ask_1",
		state: "answered",
		answer: "B",
		answer_note: "but then also I want to add a couple more commands",
		answered_by: anna,
		answered_at: "2026-12-01T10:40:00Z",
		thread_id: "msg_ask",
	});
	const { card } = await openCard(page, "choice", [{ answer: "A" }, { answer: "B" }], [answered]);

	await expect(card).toContainText("Answered “B” by Anna");
	await expect(card.getByRole("blockquote", { name: "Note with the answer" })).toHaveText(
		"but then also I want to add a couple more commands",
	);
});

// --- the inbox item ---------------------------------------------------------------------------------------------

const question = {
	...message("msg_q", "msg_q", annasAgent, "May I deploy v2?", "2026-12-01T10:31:00Z"),
	channel_id: "spc_dev",
};
const askOf = (kind: Ask["kind"], options: string[]): Ask => ({
	id: "ask_inbox",
	kind,
	state: "open",
	question: question.body,
	options,
	asked_by: annasAgent,
	asked_for: [anna],
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	expires_at: "2026-12-02T10:31:00Z",
	answer: null,
	answered_at: null,
	created_at: question.created_at,
});
const itemOf = (ask: Ask): InboxItem => ({
	id: "inb_ask",
	kind: "ask",
	state: "pending",
	recipient: anna,
	message_id: question.id,
	thread_id: question.thread_id,
	channel_id: question.channel_id,
	message: question,
	ask,
	created_at: question.created_at,
	updated_at: question.created_at,
});

async function openInbox(page: Page, ask: Ask) {
	await page.clock.install();
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockLiveEventStream(page);
	await mockInbox(page, [itemOf(ask)]);
	const answers = await mockAnswerAsk(page);
	await page.goto("/inbox");
	const entry = page.getByRole("list", { name: "Inbox" }).getByRole("listitem");
	await expect(entry).toContainText("May I deploy v2?");
	return { answers, entry };
}

test("n opens the note of the selected inbox ask; the answer goes with it", async ({ page }) => {
	const { answers, entry } = await openInbox(page, askOf("approve", ["approve", "deny"]));

	await expect(entry.getByRole("textbox", { name: "Note" })).toHaveCount(0);
	// The selected item tells the action system what it offers a moment after it shows: press until it does.
	await expect(async () => {
		await page.keyboard.press("j");
		await page.keyboard.press("n");
		await expect(entry.getByRole("textbox", { name: "Note" })).toBeVisible({ timeout: 300 });
	}).toPass();
	const field = entry.getByRole("textbox", { name: "Note" });
	await expect(field).toBeFocused();
	await expect(field).toHaveValue("");
	await field.fill(note);
	await entry.getByRole("button", { name: "Approve", exact: true }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve", note });
});

for (const [key, answer] of [
	["a", "approve"],
	["d", "deny"],
] as const) {
	test(`${key} sends the note typed so far, as the buttons do`, async ({ page }) => {
		const { answers, entry } = await openInbox(page, askOf("approve", ["approve", "deny"]));

		await entry.getByRole("button", { name: "Add a note" }).click();
		const field = entry.getByRole("textbox", { name: "Note" });
		await field.fill(note);
		// Leave the field: keys are actions again, and the selected ask is still the one the note is for.
		await field.blur();
		await expect(async () => {
			await page.keyboard.press(key);
			await expect(toast(page)).toContainText(", with a note", { timeout: 300 });
		}).toPass();
		await page.clock.runFor(6000);
		await expect.poll(() => answers.length).toBe(1);
		expect(answers[0]?.postDataJSON()).toEqual({ answer, note });
	});
}

test("an irreversible ask keeps its note through the confirmation", async ({ page }) => {
	const { answers, entry } = await openInbox(page, {
		...askOf("approve", ["approve", "deny"]),
		irreversible: true,
	});

	await entry.getByRole("button", { name: "Add a note" }).click();
	await entry.getByRole("textbox", { name: "Note" }).fill(note);
	await entry.getByRole("button", { name: "Approve", exact: true }).click();
	await expect(entry.getByRole("alertdialog")).toContainText("can't be undone");
	expect(answers).toHaveLength(0);
	await entry.getByRole("button", { name: "Yes, answer" }).click();
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve", note });
});

test("a text ask offers no note: no button, and n does nothing", async ({ page }) => {
	const { entry } = await openInbox(page, askOf("text", []));

	await expect(entry).toContainText("Answer in words with");
	await page.keyboard.press("j");
	await page.keyboard.press("n");
	await expect(entry.getByRole("button", { name: "Add a note" })).toHaveCount(0);
	await expect(entry.getByRole("textbox", { name: "Note" })).toHaveCount(0);
});

// --- the answer line --------------------------------------------------------------------------------------------

test("the answer line shows the note under the choice, as Markdown", async ({ page }) => {
	const root = message("msg_root", "msg_root", annasAgent, "A question.", "2026-12-06T10:00:00Z");
	const q = message("msg_q1", "msg_root", annasAgent, "Ask: which flag?", "2026-12-06T10:01:00Z");
	const answer = {
		...message("msg_a1", "msg_root", bob, "**B** (answer to ask_1)", "2026-12-06T10:02:00Z"),
		answers: {
			ask_id: "ask_1",
			question_message_id: "msg_q1",
			question: "Ask: which flag?",
			kind: "choice",
			answer: "b",
			answer_label: "B · cache_backend",
			note: "Rename the flag to `cache_backend` <b>now</b>.",
		},
	} satisfies components["schemas"]["Message"];
	const messages = [root, q, answer];
	await mockAnswerThread(page);
	const open = thread(root, messages.length - 1, "2026-12-06T10:02:00Z");
	await mockChannelThreads(page, dev, [open]);
	await mockThread(page, open, messages);
	await page.goto("/channels/dev/threads/msg_root");

	const panel = page.getByRole("region", { name: "Thread" });
	await expect(panel.getByTestId("answer-line")).toHaveText(
		"↳ answer to Ask: which flag?: B · cache_backend",
	);
	const shown = panel.getByTestId("answer-note");
	await expect(shown).toContainText("Rename the flag to cache_backend");
	await expect(shown.locator("code")).toHaveText("cache_backend");
	// Sanitised: the HTML is text, never an element.
	await expect(shown.locator("b")).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the answered card with its note, and the toast, in the ${theme} theme`, async ({
		page,
	}) => {
		await page.addInitScript((value) => localStorage.setItem("theme", value), theme);
		const { answers, card, buttons, stream } = await openCard(page);
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await card.getByRole("button", { name: "Add a note" }).click();
		await card.getByRole("textbox", { name: "Note" }).fill(note);
		await buttons.filter({ hasText: "Approve" }).click();
		await expect(toast(page)).toContainText("with a note");
		await page.screenshot({ path: screenshotPath(`734-answer-toast-${theme}.png`) });
		await page.clock.runFor(6000);
		await expect.poll(() => answers.length).toBe(1);
		publishAnswered(stream, note);
		await expect(card.getByRole("blockquote", { name: "Note with the answer" })).toHaveText(note);
		await card.screenshot({ path: screenshotPath(`734-answered-card-${theme}.png`) });
	});

	test(`the note field on a card in the ${theme} theme`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("theme", value), theme);
		const { card } = await openCard(page);
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await card.getByRole("button", { name: "Add a note" }).click();
		await card.getByRole("textbox", { name: "Note" }).fill(note);
		await expect(card.getByRole("textbox", { name: "Note" })).toHaveValue(note);
		await page.screenshot({ path: screenshotPath(`587-ask-note-${theme}.png`) });
	});
}

// --- the note is the Markdown editor (ADR-0040, #820) ------------------------------------------------------------------
// A line or two on a card: no toolbar, the keys and the typed syntax do the formatting; `↵` is a line and `⌘↵` does nothing
// (the answer is an option's button). On the rich field and on the textarea it draws first.

const noteField = (scope: Locator) => scope.getByRole("textbox", { name: "Note" });
const richNote = "Run:\n\n```\ngo test ./...\n```\n\n[see the docs](https://example.com/docs)";

test("the note: `↵` is a line and `⌘↵` sends nothing, the field takes the focus when it opens (the textarea)", async ({
	page,
}) => {
	const { answers, card, buttons } = await openCard(page);

	await card.getByRole("button", { name: "Add a note" }).click();
	await expect(editorIn(card)).toHaveAttribute("data-implementation", "textarea");
	await expect(noteField(card)).toBeFocused();
	await page.keyboard.type("one");
	await page.keyboard.press("Enter");
	await page.keyboard.type("two");
	await page.keyboard.press(`${mod}+Enter`);
	await expect(noteField(card)).toHaveValue("one\ntwo");
	await expect(card.getByRole("toolbar")).toHaveCount(0);
	expect(answers).toHaveLength(0);
	await buttons.filter({ hasText: "Approve" }).click();
	await page.clock.runFor(6000);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve", note: "one\ntwo" });
});

test.describe("on the rich field", () => {
	test.use({ richEditor: true });

	test("from the card: bold, a code block and a link by key and typed syntax go with the answer as Markdown", async ({
		page,
	}) => {
		const { answers, card, buttons } = await openCard(page);

		await card.getByRole("button", { name: "Add a note" }).click();
		await expectRich(card);
		await expect(noteField(card)).toBeFocused();
		await expect(card.getByRole("toolbar")).toHaveCount(0);
		await page.keyboard.type("Run:");
		await page.keyboard.press("Enter");
		await page.keyboard.type("```");
		await page.keyboard.press("Enter");
		await page.keyboard.type("go test ./...");
		await page.keyboard.press("Shift+Enter");
		await page.keyboard.type("see the docs");
		for (let i = 0; i < "see the docs".length; i++) await page.keyboard.press("Shift+ArrowLeft");
		await page.keyboard.press(`${mod}+Shift+k`);
		const bar = card.getByRole("textbox", { name: "Link address" });
		await bar.fill("https://example.com/docs");
		await bar.press("Enter");
		await expect(noteField(card).locator("pre")).toHaveText("go test ./...");
		await expect(noteField(card).locator("a")).toHaveAttribute("href", "https://example.com/docs");
		await page.keyboard.press(`${mod}+Enter`);
		expect(answers).toHaveLength(0);

		await buttons.filter({ hasText: "Approve" }).click();
		await page.clock.runFor(6000);
		await expect.poll(() => answers.length).toBe(1);
		expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve", note: richNote });
	});

	test("a list typed as `- `, bold by `⌘B`; undo takes the note back and the field starts empty; the limit holds", async ({
		page,
	}) => {
		const { answers, card, buttons } = await openCard(page);

		await card.getByRole("button", { name: "Add a note" }).click();
		await expectRich(card);
		await page.keyboard.type("- keep ");
		await page.keyboard.press(`${mod}+b`);
		await page.keyboard.type("the old endpoint");
		await expect(noteField(card).locator("ul > li strong")).toHaveText("the old endpoint");

		await page.keyboard.press(`${mod}+a`);
		await page.keyboard.press("Backspace");
		await page.keyboard.insertText("a".repeat(4000));
		await page.keyboard.type("b");
		await expect(noteField(card)).toHaveText("a".repeat(4000));

		await buttons.filter({ hasText: "Approve" }).click();
		await page
			.getByRole("status")
			.filter({ hasText: "Answered:" })
			.getByRole("button", { name: "Undo" })
			.click();
		await page.clock.runFor(6000);
		expect(answers).toHaveLength(0);
		await expect(card.getByRole("textbox", { name: "Note" })).toHaveCount(0);
		await card.getByRole("button", { name: "Add a note" }).click();
		await expectRich(card);
		await expect(noteField(card)).toHaveText("");
	});

	test("in the inbox: `n` opens the note with the focus in it, and `a` sends the note typed so far", async ({
		page,
	}) => {
		const { answers, entry } = await openInbox(page, askOf("approve", ["approve", "deny"]));

		await expect(async () => {
			await page.keyboard.press("j");
			await page.keyboard.press("n");
			await expect(noteField(entry)).toBeVisible({ timeout: 300 });
		}).toPass();
		await expectRich(entry);
		await expect(noteField(entry)).toBeFocused();
		await page.keyboard.type("only **for now**");
		await noteField(entry).blur();
		await expect(async () => {
			await page.keyboard.press("a");
			await expect(toast(page)).toContainText(", with a note", { timeout: 300 });
		}).toPass();
		await page.clock.runFor(6000);
		await expect.poll(() => answers.length).toBe(1);
		expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve", note: "only **for now**" });
	});

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the rich note field in ${theme}`, async ({ page }) => {
			await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
			const { card } = await openCard(page);
			await card.getByRole("button", { name: "Add a note" }).click();
			await expectRich(card);
			await page.keyboard.type("Approve, but keep the old endpoint **a week**.");
			await page.screenshot({ path: screenshotPath(`820-ask-note-rich-${theme}.png`) });
		});
	}
});
