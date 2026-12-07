// A new hub version is noticed without a button (#284): the page re-reads `get_server_info` when the event stream
// comes back (a restart always causes that), and offers Reload. It never reloads by itself, and a draft survives it.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockLiveEventStream,
	mockSearch,
	mockServerInfo,
	mockSession,
	mockThread,
	serverInfoExample,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { quietPeriod } from "./settle";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"## Plan\n\nShip it.",
	"2026-12-01T10:05:00Z",
);

const themes = ["light", "dark", "high-contrast"] as const;

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 0, root.created_at)]);
	await mockThread(page, thread(root, 0, root.created_at), [root]);
	// The live stream ends each response and the browser reconnects: the stand-in for a server restart.
	await mockLiveEventStream(page);
});

const toast = (page: Page) => page.getByRole("list", { name: "Notices" }).getByRole("status");

test("a newer hub version after a reconnect shows a quiet Reload toast, and Reload keeps the draft", async ({
	page,
}) => {
	// First read: the build this page loaded with. Every read after it: the hub was upgraded.
	await mockServerInfo(page, serverInfoExample, { ...serverInfoExample, version: "0.1.1" });
	await page.goto("/channels/dev/threads/msg_root");
	const composer = page.getByRole("combobox", { name: "Reply in thread" });
	await composer.fill("a half-written reply");

	await expect(toast(page)).toContainText("A new version of the hub is running");
	// It never reloads by itself: the draft is still there, and nothing is blocked.
	await expect(composer).toHaveValue("a half-written reply");
	await expect(page.getByRole("alertdialog")).toHaveCount(0);

	await toast(page).getByRole("button", { name: "Reload" }).click();

	await expect(page.getByRole("combobox", { name: "Reply in thread" })).toHaveValue(
		"a half-written reply",
	);
	await expect(page.getByRole("button", { name: "Refresh" })).toHaveCount(0);
});

test("the same version raises nothing", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);
	await page.goto("/channels/dev/threads/msg_root");
	await quietPeriod(page); // several reconnects

	await expect(toast(page)).toHaveCount(0);
});

test("Reload is in the command centre", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);
	await mockSearch(page, () => ({ data: [] })); // typing in the palette also searches messages, after a debounce
	await page.goto("/channels/dev/threads/msg_root");

	await expect(
		page.getByRole("navigation", { name: "Threads" }).getByRole("link", { name: "#dev" }),
	).toBeVisible();
	await page.keyboard.press("Control+k");
	const palette = page.getByRole("dialog", { name: "Command centre" });
	const search = palette.getByRole("combobox", { name: "Search actions, places and messages" });
	await expect(search).toBeFocused();
	await search.fill("reload");

	await expect(palette.getByRole("option", { name: /Reload the app/ })).toBeVisible();
});

test("an API outside the compatibility window blocks the page until it is reloaded", async ({
	page,
}) => {
	await mockServerInfo(page, serverInfoExample, {
		...serverInfoExample,
		version: "0.5.0",
		api_version: "0.5.0",
	});
	await page.goto("/channels/dev/threads/msg_root");

	const notice = page.getByRole("dialog", { name: "This page is out of date" });
	await expect(notice).toBeVisible();
	await expect(toast(page)).toHaveCount(0);
	await page.keyboard.press("Escape");
	await expect(notice).toBeVisible();
	await expect(notice.getByRole("button", { name: "Reload" })).toBeVisible();
});

for (const theme of themes) {
	test(`screenshots of the toast and the notice (${theme})`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockServerInfo(page, serverInfoExample, { ...serverInfoExample, version: "0.1.1" });
		await page.goto("/channels/dev/threads/msg_root");
		await expect(toast(page)).toBeVisible();
		await page.screenshot({ path: screenshotPath(`284-version-toast-${theme}.png`) });

		await page.unroute("**/v1/info");
		await mockServerInfo(page, {
			...serverInfoExample,
			version: "0.5.0",
			api_version: "0.5.0",
		});
		await expect(page.getByRole("dialog", { name: "This page is out of date" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`284-version-notice-${theme}.png`) });
	});
}
