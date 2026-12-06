// An answer shows which question it answers (#387, web part of #341): a batch of answers in a thread reads as lines
// "↳ answer to <question>: <label>", each linking to its own card; the jump scrolls to it and highlights it. An
// answer by reply keeps the person's words under a small link; a deleted question has no link.
import { expect, type Page, test } from "@playwright/test";
import { mockAnswerThread } from "./answer-mocks";
import { screenshotPath } from "./screenshots";

const themes = ["light", "dark", "high-contrast"] as const;

const panel = (page: Page) => page.getByRole("region", { name: "Thread" });
const lines = (page: Page) => panel(page).getByTestId("answer-line");

test("each of three answers in a row links to its own question's card", async ({ page }) => {
	await mockAnswerThread(page);
	await page.goto("/channels/dev/threads/msg_root");

	await expect(lines(page)).toHaveCount(5);
	await expect(lines(page).nth(0)).toHaveText("↳ answer to Ask: may I start slice one?: not now");
	await expect(lines(page).nth(1)).toHaveText("↳ answer to Ask: may I start slice two?: not now");
	await expect(lines(page).nth(2)).toHaveText(
		"↳ answer to Ask: may I start slice three?: Approved",
	);
	// The text fallback is not shown next to the line.
	await expect(panel(page).getByText("(answer to ask_")).toHaveCount(0);

	for (const [index, name] of ["one", "two", "three"].entries()) {
		await page.goto("/channels/dev/threads/msg_root");
		await lines(page).nth(index).getByRole("link").click();
		await expect(page).toHaveURL(new RegExp(`message=msg_q_${name}$`));
		const target = panel(page).locator(`[data-focus-id="msg_q_${name}"]`);
		await expect(target).toHaveAttribute("data-focused", "true");
		await expect(target).toBeInViewport();
		await expect(panel(page).locator('[data-focused="true"]')).toHaveCount(1);
	}
});

test("an answer by reply keeps the words under a small link; a deleted question has none", async ({
	page,
}) => {
	await mockAnswerThread(page);
	await page.goto("/channels/dev/threads/msg_root");

	const reply = panel(page).locator('[data-focus-id="msg_a_reply"]');
	await expect(lines(page).nth(3)).toHaveText("↳ answers Ask: may I start slice three?");
	await expect(reply.getByText("After lunch, please.")).toBeVisible();
	await expect(lines(page).nth(3).getByRole("link")).toHaveCount(1);

	await expect(lines(page).nth(4)).toHaveText("↳ answer to a deleted question: B · Postgres");
	await expect(lines(page).nth(4).getByRole("link")).toHaveCount(0);
});

for (const theme of themes) {
	test(`answers in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockAnswerThread(page);
		await page.goto("/channels/dev/threads/msg_root");
		await expect(lines(page)).toHaveCount(5);
		await page.screenshot({ path: screenshotPath(`387-answers-${theme}.png`) });
	});
}
