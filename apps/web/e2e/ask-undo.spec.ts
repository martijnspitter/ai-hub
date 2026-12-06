// Undo after answering an ask (#292): an answer that can be undone is sent only after a few seconds; the toast offers
// Undo (or mod+z), closing it sends at once, and an answer that can't be undone is confirmed and sent at once.
import { expect, type Page, test } from "@playwright/test";
import type { components } from "../src/shared/api/schema.gen";
import {
	anna,
	annasAgent,
	channel,
	message,
	mockAnswerAsk,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Card = components["schemas"]["Card"];

const dev = channel("dev");

function approval(irreversible: boolean): Card {
	return {
		type: "approval",
		version: 1,
		data: {
			ask_id: "ask_1",
			kind: "approve",
			state: "open",
			consequence: "Deploys v2 to production.",
			asked_by: {
				id: annasAgent.id,
				handle: annasAgent.handle,
				display_name: annasAgent.display_name,
			},
			asked_for: [{ id: anna.id, handle: anna.handle, display_name: anna.display_name }],
			options: [{ answer: "approve", confirm: irreversible }, { answer: "deny" }],
		},
		text: "Approval · open",
	} as Card;
}

async function open(page: Page, irreversible = false) {
	// A fake clock: the 5 s undo window is moved past with `runFor`, never waited out.
	await page.clock.install();
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockLiveEventStream(page);
	const answers = await mockAnswerAsk(page);
	const question = {
		...message("msg_ask", "msg_ask", annasAgent, "May I deploy?", "2026-12-01T10:01:00Z"),
		cards: [approval(irreversible)],
	};
	await mockChannelThreads(page, dev, [thread(question, 0, question.created_at)]);
	await page.goto("/channels/dev");
	const card = page.getByRole("region", { name: "Approval" }).first();
	return {
		answers,
		card,
		buttons: card.getByRole("group", { name: "Answer" }).getByRole("button"),
	};
}

const toast = (page: Page) => page.getByRole("status").filter({ hasText: "Answered:" });

test("Undo cancels the answer: the card is unanswered again and nothing is sent", async ({
	page,
}) => {
	const { answers, card, buttons } = await open(page);

	await buttons.nth(1).click();
	await expect(toast(page)).toContainText("Answered: Deny");
	await expect(card).toContainText("Answered “Deny” · not sent yet");
	await expect(buttons).toHaveCount(0);

	await toast(page).getByRole("button", { name: "Undo" }).click();
	await expect(toast(page)).toHaveCount(0);
	await expect(buttons).toHaveText(["Approve", "Deny"]);
	await page.clock.runFor(6000);
	expect(answers).toHaveLength(0);
});

test("mod+z undoes the answer given last", async ({ page }) => {
	const { answers, buttons } = await open(page);

	await buttons.nth(1).click();
	await expect(toast(page)).toHaveCount(1);
	await page.keyboard.press("ControlOrMeta+z");
	await expect(toast(page)).toHaveCount(0);
	await expect(buttons).toHaveCount(2);
	await page.clock.runFor(6000);
	expect(answers).toHaveLength(0);
});

test("without Undo the answer is sent once, after the delay, and the toast goes", async ({
	page,
}) => {
	const { answers, buttons } = await open(page);

	await buttons.nth(1).click();
	await expect(toast(page)).toHaveCount(1);
	expect(answers).toHaveLength(0);
	await page.clock.runFor(4900);
	expect(answers).toHaveLength(0);
	await page.clock.runFor(200);
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "deny" });
	await expect(toast(page)).toHaveCount(0);
	await page.clock.runFor(10_000);
	expect(answers).toHaveLength(1);
});

test("closing the toast sends the answer at once", async ({ page }) => {
	const { answers, buttons } = await open(page);

	await buttons.nth(1).click();
	await toast(page).getByRole("button", { name: "Send now" }).click();
	await expect.poll(() => answers.length).toBe(1);
	await expect(toast(page)).toHaveCount(0);
});

test("an answer that can't be undone is confirmed and sent at once", async ({ page }) => {
	const { answers, card, buttons } = await open(page, true);

	await buttons.first().click();
	await card.getByRole("button", { name: "Yes, answer" }).click();
	await expect.poll(() => answers.length).toBe(1);
	expect(answers[0]?.postDataJSON()).toEqual({ answer: "approve" });
	await expect(toast(page)).toHaveCount(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the Undo toast in the ${theme} theme`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("theme", value), theme);
		const { buttons } = await open(page);
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await buttons.nth(1).click();
		await expect(toast(page)).toHaveCount(1);
		await page.screenshot({ path: screenshotPath(`292-undo-toast-${theme}.png`) });
	});
}
