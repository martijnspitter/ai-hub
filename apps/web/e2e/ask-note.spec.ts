// "Add a note" on an ask (#587, web part of #406): a choice or approve ask takes a note with its answer, from its card
// and from its inbox item (`n` on the selected item); undo takes the note back with the answer; the answer line shows
// the note under the choice; a text, wake, handoff or scope ask offers no note.

import type { components } from "../src/shared/api/schema.gen";
import { mockAnswerThread } from "./answer-mocks";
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
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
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

async function openCard(
	page: Page,
	kind = "approve",
	options = [{ answer: "approve" }, { answer: "deny" }],
) {
	// A fake clock: the 5 s undo window is moved past with `runFor`, never waited out.
	await page.clock.install();
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockLiveEventStream(page);
	const answers = await mockAnswerAsk(page);
	const question = {
		...message("msg_ask", "msg_ask", annasAgent, "May I deploy?", "2026-12-01T10:01:00Z"),
		cards: [approval(kind, options)],
	};
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.goto("/channels/dev");
	const card = page.getByRole("region", { name: "Approval" });
	return {
		answers,
		card,
		buttons: card.getByRole("group", { name: "Answer" }).getByRole("button"),
	};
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
