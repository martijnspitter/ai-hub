// Messages use the whole thread column (#398): running text and cards are not capped at a reading width.
import { expect, test } from "@playwright/test";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	mockThreadActivity,
	mockThreadSessions,
	mockWorkStatus,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const long = `${"Running text that goes on and on across the thread column. ".repeat(20)}`;
const root = {
	...message(
		"msg_root",
		"msg_root",
		annasAgent,
		`${long}\n\n- ${long}\n\n> ${long}`,
		"2026-12-01T10:05:00Z",
	),
	cards: [
		{
			type: "link" as const,
			version: 1,
			data: {
				kind: "pull_request" as const,
				title: "agent CLI",
				url: "https://github.com/acme/web-app/pull/42",
				state: "open" as const,
				repo: "acme/web-app",
				number: 42,
			},
			text: "Pull request acme/web-app#42: agent CLI (open)",
		},
	],
};
const open = thread(root, 0, root.created_at);

test("running text and cards fill the thread column on a wide window", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockWorkStatus(page, () => []);
	await mockThreadSessions(page, []);
	await mockThreadActivity(page, "msg_root");
	await mockLiveEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [open]);
	await mockThread(page, open, [root]);
	await page.goto("/channels/dev/threads/msg_root");
	const article = page.getByRole("region", { name: "Thread" }).getByRole("article");
	await expect(article).toBeVisible();
	// The thread list steps aside so the column is wider than the old 75ch cap.
	await page.keyboard.press("[");
	await expect(page.getByRole("navigation", { name: "Threads" })).toHaveCount(0);
	const outer = (await article.boundingBox())?.width ?? 0;
	const paragraph = (await article.locator("p").first().boundingBox())?.width ?? 0;
	// 75ch is about 600px at 13px; the paragraph must reach well past it, to the article's padding.
	expect(paragraph).toBeGreaterThan(outer - 40);
	expect(paragraph).toBeGreaterThan(700);
	const card = (await article.getByRole("region", { name: "Link" }).boundingBox())?.width ?? 0;
	expect(card).toBeGreaterThan(outer - 40);
	for (const theme of ["light", "dark", "high-contrast"]) {
		await page.evaluate((v) => document.documentElement.setAttribute("data-theme", v), theme);
		await page.screenshot({ path: screenshotPath(`398-full-width-${theme}.png`) });
	}
});
