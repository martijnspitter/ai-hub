// The open thread fills the space (#159): a compact thread list beside it (`[` hides it), `Esc` closes it, and below
// `lg` the thread takes the whole screen with a back control.
import { expect, type Page, test } from "./fixtures";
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
	mockThreadOverview,
	overviewOf,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const dev = channel("dev", "Building the hub with the hub");
const root = message(
	"msg_root",
	"msg_root",
	annasAgent,
	"## Plan for #159\n\nThe open thread fills the rest of the width.",
	"2026-12-01T10:05:00Z",
	{ harness: "claude-code", label: "#159 thread layout" },
);
const followUp = message(
	"msg_follow",
	"msg_root",
	annasAgent,
	"And the list stays usable.",
	"2026-12-01T10:06:00Z",
	{ harness: "claude-code", label: "#159 thread layout" },
);
const reply = message("msg_reply", "msg_root", bob, "Looks good to me.", "2026-12-01T10:30:00Z");
const other = message("msg_other", "msg_other", bob, "Another thread.", "2026-12-01T09:00:00Z");

const pane = (page: Page) => page.getByRole("region", { name: "Thread" });
const list = (page: Page) => page.getByRole("navigation", { name: "Threads" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [
		thread(root, 2, reply.created_at),
		thread(other, 0, other.created_at),
	]);
	await mockThread(page, thread(root, 2, reply.created_at), [root, followUp, reply]);
	await mockThread(page, thread(other, 0, other.created_at), [other]);
	await mockThreadOverview(page, "msg_root", () =>
		overviewOf("msg_root", { participants: [annasAgent, bob] }),
	);
});

test("an open thread fills most of the width beside a compact thread list", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");

	await expect(pane(page).getByRole("heading", { level: 2 }).first()).toHaveText("Plan for #159");
	await expect(pane(page).getByRole("article")).toHaveText([
		/The open thread fills/,
		/the list stays usable/,
		/Looks good to me/,
	]);
	// The same author minutes apart: one header for both.
	await expect(pane(page).getByRole("article").nth(1).locator("header")).toHaveCount(0);
	await expect(pane(page).getByRole("article").nth(2).locator("header")).toHaveCount(1);

	const box = await pane(page).boundingBox();
	// What is left of 1440px after the sidebar (232), the thread list (288) and the side panel (288, #214).
	expect(box?.width ?? 0).toBeGreaterThanOrEqual(1440 - 232 - 288 - 288 - 24);

	await expect(list(page).getByRole("link", { name: /Plan for #159/ })).toHaveAttribute(
		"aria-current",
		"page",
	);
	await list(page)
		.getByRole("link", { name: /Another thread/ })
		.click();
	await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_other$/);
});

test("[ hides and shows the thread list, Esc closes the thread", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");
	await expect(list(page)).toBeVisible();

	await page.keyboard.press("[");
	await expect(list(page)).toHaveCount(0);
	await expect(pane(page).getByRole("button", { name: "Show threads" })).toBeVisible();
	await page.keyboard.press("[");
	await expect(list(page)).toBeVisible();
	await list(page).getByRole("button", { name: "Hide threads" }).click();
	await expect(list(page)).toHaveCount(0);

	// Typing in the composer never triggers a shortcut.
	const composer = pane(page).getByRole("combobox", { name: "Reply in thread" });
	await composer.fill("a [ bracket");
	await composer.press("Escape");
	await expect(page).toHaveURL(/\/threads\/msg_root$/);
	await composer.blur();

	await page.keyboard.press("Escape");
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
	await expect(pane(page)).toHaveCount(0);
});

test("below lg the thread takes the whole screen with a back control", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/channels/dev/threads/msg_root");

	await expect(pane(page).getByRole("article").first()).toContainText("The open thread fills");
	await expect(list(page)).toBeHidden();
	await expect(page.getByRole("navigation", { name: "Conversations" })).toBeHidden();
	const box = await pane(page).boundingBox();
	expect(box?.width).toBe(390);

	await pane(page).getByRole("link", { name: "Back to #dev" }).click();
	await expect(page).toHaveURL(/\/channels\/dev$/);
	await expect(page.getByRole("heading", { level: 1, name: "#dev" })).toBeVisible();
});

test("the side panel says where the thread stands, and what is missing (#214, #390)", async ({
	page,
}) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/channels/dev/threads/msg_root");

	const panel = page.getByRole("complementary", { name: "Thread details" });
	await expect(panel).toBeVisible();
	await expect(panel.getByRole("button", { name: "Fold or open Participants" })).toBeVisible();
	await expect(panel.getByRole("listitem").filter({ hasText: "Anna's agent" })).toHaveCount(1);
	await expect(panel.getByRole("listitem").filter({ hasText: "Bob" })).toHaveCount(1);
	await expect(panel.getByText("No agent is working on this thread.")).toBeVisible();
	await expect(panel.getByText("No pull requests or issues yet.")).toBeVisible();
	await expect(panel.getByText("Nothing has happened here yet.")).toBeVisible();

	// Below xl the thread keeps the room.
	await page.setViewportSize({ width: 1100, height: 900 });
	await expect(panel).toBeHidden();
});

test.describe("the details panel is in the URL (#232)", () => {
	const details = (page: Page) => page.getByRole("complementary", { name: "Thread details" });
	const toggle = (page: Page) => pane(page).getByRole("button", { name: /^(Show|Hide) details$/ });

	test.beforeEach(async ({ page }) => {
		await page.setViewportSize({ width: 1000, height: 900 });
	});

	test("below xl it is a sheet: the link, ] and the command centre open it, Esc closes it before the thread", async ({
		page,
	}) => {
		await page.goto("/channels/dev/threads/msg_root");
		await expect(details(page)).toBeHidden();

		// Mouse: the panel button in the thread's header, and the sheet's own close link.
		await toggle(page).click();
		await expect(page).toHaveURL(/\/channels\/dev\/threads\/msg_root\?panel=thread$/);
		await expect(details(page)).toBeVisible();
		await expect(details(page)).toContainText("Add someone");
		await page.screenshot({ path: screenshotPath("232-thread-panel-sheet.png") });
		await details(page).getByRole("link", { name: "Close details" }).click();
		await expect(page).toHaveURL(/\/threads\/msg_root$/);
		await expect(details(page)).toBeHidden();

		// Key: ] toggles.
		await page.keyboard.press("]");
		await expect(page).toHaveURL(/\?panel=thread$/);
		await expect(details(page)).toBeVisible();

		// A reload keeps it; Esc closes the panel first, a second Esc the thread.
		await page.reload();
		await expect(details(page)).toBeVisible();
		await page.keyboard.press("Escape");
		await expect(page).toHaveURL(/\/threads\/msg_root$/);
		await expect(details(page)).toBeHidden();
		await page.keyboard.press("Escape");
		await expect(page).toHaveURL(/\/channels\/dev$/);

		// Command centre.
		await page.goto("/channels/dev/threads/msg_root");
		await expect(pane(page)).toBeVisible();
		await page.keyboard.press("Control+k");
		const palette = page.getByRole("dialog", { name: "Command centre" });
		await expect(
			palette.getByRole("combobox", { name: "Search actions, places and messages" }),
		).toBeFocused();
		await page.keyboard.type("thread details");
		await palette.getByRole("option", { name: /Show or hide the thread details/ }).click();
		await expect(page).toHaveURL(/\?panel=thread$/);
		await expect(details(page)).toBeVisible();
	});

	test("an unknown ?panel= is ignored; from xl up the panel is beside the thread either way", async ({
		page,
	}) => {
		await page.goto("/channels/dev/threads/msg_root?panel=nope");
		await expect(pane(page)).toBeVisible();
		await expect(details(page)).toBeHidden();

		await page.setViewportSize({ width: 1440, height: 900 });
		await expect(details(page)).toBeVisible();
		await expect(toggle(page)).toHaveAccessibleName("Hide details");
	});
});
