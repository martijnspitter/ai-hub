/// <reference lib="dom" />

// Every user action is a command and an action (#220): a click on a link navigates through the `nav.open` action and
// the command bus (the e2e build records the type of every command that ran), a link is still a real `<a href>`, and
// the keys that move through a thread list run their actions.
import { expect, type Page, test } from "@playwright/test";
import {
	annasAgent,
	bob,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	starSpaces,
	thread,
} from "./hub-mocks";

const dev = channel("dev", "Building the hub with the hub");
const ops = channel("ops");
const root = message("msg_root", "msg_root", annasAgent, "Plan for #220", "2026-12-01T10:05:00Z");
const middle = message("msg_mid", "msg_mid", bob, "Middle thread", "2026-12-01T09:00:00Z");
const last = message("msg_last", "msg_last", bob, "Oldest thread", "2026-12-01T08:00:00Z");

const ran = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);
const list = (page: Page) => page.getByRole("navigation", { name: "Threads" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await starSpaces(page, ops.id);
	await mockChannels(page, [dev, ops]);
	await mockChannelThreads(page, dev, [
		thread(root, 0, root.created_at),
		thread(middle, 0, middle.created_at),
		thread(last, 0, last.created_at),
	]);
	await mockChannelThreads(page, ops, []);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	await mockThread(page, thread(middle, 0, middle.created_at), [middle]);
	await mockThread(page, thread(last, 0, last.created_at), [last]);
});

test("a click on a space, a thread and an author navigates through the nav.open action", async ({
	page,
}) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	await expect(page.getByRole("region", { name: "Thread" })).toBeVisible();
	expect(await ran(page)).not.toContain("navigate");

	// A space, from the sidebar. It is a real link: middle click, new tab and screen readers keep working.
	const space = page.getByRole("navigation", { name: /./ }).getByRole("link", { name: "#ops" });
	await expect(space).toHaveAttribute("href", "/channels/ops");
	await space.click();
	await expect(page).toHaveURL(/\/channels\/ops$/);
	expect(await ran(page)).toContain("navigate");

	// A thread, from the thread list.
	await page.goto("/channels/dev/threads/msg_root");
	const before = (await ran(page)).filter((type) => type === "navigate").length;
	const next = list(page).getByRole("link", { name: /Middle thread/ });
	await expect(next).toHaveAttribute("href", "/channels/dev/threads/msg_mid");
	await next.click();
	await expect(page).toHaveURL(/\/threads\/msg_mid$/);
	expect((await ran(page)).filter((type) => type === "navigate").length).toBe(before + 1);

	// An author, from a message.
	await page.goto("/channels/dev/threads/msg_root");
	const author = page
		.getByRole("region", { name: "Thread" })
		.getByRole("link", { name: "Your agent" });
	await expect(author).toHaveAttribute("href", "/agents/agt_anna");
});

test("a click with a modifier key is left to the browser", async ({ page }) => {
	await page.goto("/channels/dev");
	const link = page.getByRole("link", { name: "#ops" });
	const url = page.url();

	await link.click({ modifiers: ["ControlOrMeta"] });

	await expect(page).toHaveURL(url);
	expect(await ran(page)).not.toContain("navigate");
});

test("j and k, g g and G move through the thread list", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_mid");
	await expect(list(page)).toBeVisible();

	// The open thread tells the action system what it offers a moment after it shows: press until it does.
	await expect(async () => {
		await page.keyboard.press("j");
		await expect(page).toHaveURL(/\/threads\/msg_last$/, { timeout: 300 });
	}).toPass();
	await page.keyboard.press("k");
	await expect(page).toHaveURL(/\/threads\/msg_mid$/);
	await page.keyboard.press("g");
	await page.keyboard.press("g");
	await expect(page).toHaveURL(/\/threads\/msg_root$/);
	await page.keyboard.press("Shift+G");
	await expect(page).toHaveURL(/\/threads\/msg_last$/);
	// Past the end there is nowhere to go.
	await page.keyboard.press("j");
	await expect(page).toHaveURL(/\/threads\/msg_last$/);
});
