// Browse, join or create channels as a view of the command centre (#448): `g c`, the root row and the sidebar's "+" open
// it, the accessory narrows, `↵` opens (joining first when you are not in), `⌘↵` joins and stays, and the empty state
// creates the channel the typed text names. Replaces the "+" picker dialog.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockCreateChannel,
	mockJoinChannel,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	otherChannel,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const ops = otherChannel("ops", "Running the hub", 4);
const design = otherChannel("design", "Pixels and tokens", 5);
const opening = message("msg_1", "msg_1", anna, "Deploy window is Friday.", "2026-12-01T10:00:00Z");

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const box = (page: Page) =>
	palette(page).getByRole("combobox", { name: "Search actions and places" });
const rows = (page: Page) => palette(page).getByRole("listbox").getByRole("option");
const breadcrumb = (page: Page) => palette(page).getByText("Channels", { exact: true });
const detail = (page: Page) => palette(page).getByRole("region", { name: "The channel" });
const nav = (page: Page) => page.getByRole("navigation", { name: "Conversations" });

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockChannels(page, [channel("dev", "Building the hub"), channel("random"), ops, design]);
	await mockChannelThreads(page, ops, [
		{ ...thread(opening, 0, opening.created_at), channel_id: ops.id },
	]);
	for (const quiet of [channel("dev"), channel("random"), design]) {
		await mockChannelThreads(page, quiet, []);
	}
});

async function openByKey(page: Page) {
	await page.goto("/me");
	await expect(nav(page)).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("c");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toBeFocused();
}

test("g c opens the view with every channel, the topic as the hint", async ({ page }) => {
	await openByKey(page);
	await expect(rows(page)).toHaveText([
		/#design\s*Pixels and tokens · Not joined/,
		/#dev\s*Building the hub/,
		/#ops\s*Running the hub · Not joined/,
		/#random\s*1 member/,
	]);
});

test("the root row and the sidebar's + open the same view", async ({ page }) => {
	await page.goto("/me");
	await expect(nav(page)).toBeVisible();
	await page.keyboard.press("Control+k");
	await expect(box(page)).toBeFocused();
	await page.keyboard.type("browse channels");
	await palette(page)
		.getByRole("option", { name: /Browse, join or create channels/ })
		.first()
		.click();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(rows(page)).toHaveCount(4);
	// Opened from the root, the view has the root under it (#687): Esc goes back, then closes.
	await page.keyboard.press("Escape");
	await expect(breadcrumb(page)).toBeHidden();
	await page.keyboard.press("Escape");
	await expect(palette(page)).toBeHidden();

	await nav(page).getByRole("button", { name: "Browse, join or create channels" }).click();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(rows(page)).toHaveCount(4);
});

test("the accessory narrows to the channels you are in, or not", async ({ page }) => {
	await openByKey(page);
	await expect(rows(page)).toHaveCount(4);
	const where = palette(page).getByRole("combobox", { name: "Show" });
	await where.click();
	await page.getByRole("option", { name: "Not joined", exact: true }).click();
	await expect(rows(page)).toHaveText([/#design/, /#ops/]);
	await where.click();
	await page.getByRole("option", { name: "Joined", exact: true }).click();
	await expect(rows(page)).toHaveText([/#dev/, /#random/]);
});

test("the detail pane shows the topic and the latest threads", async ({ page }) => {
	await openByKey(page);
	await page.keyboard.type("ops");
	await expect(rows(page).first()).toContainText("#ops");
	await expect(detail(page)).toContainText("Running the hub");
	await expect(detail(page)).toContainText("Deploy window is Friday.");
});

test("↵ opens a channel you are in", async ({ page }) => {
	await openByKey(page);
	await page.keyboard.type("dev");
	await expect(rows(page).first()).toContainText("#dev");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(palette(page)).toBeHidden();
});

test("↵ joins a channel you are not in, then opens it", async ({ page }) => {
	const joins = await mockJoinChannel(page, ops);
	await openByKey(page);
	await page.keyboard.type("ops");
	await expect(rows(page).first()).toContainText("#ops");
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/ops$/);
	expect(joins).toHaveLength(1);
});

test("⌘↵ joins and the command centre stays open", async ({ page }) => {
	const joins = await mockJoinChannel(page, ops);
	await openByKey(page);
	await page.keyboard.type("ops");
	await expect(rows(page).first()).toContainText("#ops");
	await page.keyboard.press("ControlOrMeta+Enter");
	await expect.poll(() => joins.length).toBe(1);
	await expect(palette(page)).toBeVisible();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(page).toHaveURL(/\/me$/);
});

test("with no match the only row creates the typed channel and opens it", async ({ page }) => {
	const created = channel("release-notes");
	const posts = await mockCreateChannel(page, created);
	await mockChannelThreads(page, created, []);
	await openByKey(page);
	await page.keyboard.type("Release Notes");
	await expect(rows(page)).toHaveText([/Create #release-notes/]);
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/channels\/release-notes$/);
	expect(posts[0]?.postDataJSON()).toEqual({ name: "release-notes" });
});

test("a phone has the list without the detail pane", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/me");
	await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("c");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(rows(page)).toHaveCount(4);
	await expect(detail(page)).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("448-channels-view-narrow.png") });
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the view reads in ${theme}`, async ({ page }) => {
		await openByKey(page);
		await page.keyboard.type("ops");
		await expect(detail(page)).toContainText("Deploy window is Friday.");
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await page.screenshot({ path: screenshotPath(`448-channels-view-${theme}.png`) });
	});
}
