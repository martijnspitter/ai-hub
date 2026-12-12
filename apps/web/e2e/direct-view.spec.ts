// "Start a direct conversation" as a view of the command centre (#447): `g d` and the root row open it, the people and
// agents you can talk to are filtered as you type, the accessory narrows them, the detail pane shows the conversation
// so far, `↵` opens the conversation, `Esc` closes. Replaces the "New" picker dialog.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	bob,
	channel,
	directConversation,
	message,
	mockChannels,
	mockConversations,
	mockConversationThreads,
	mockCreateConversation,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockUsers,
	thread,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const carla = { type: "user" as const, id: "usr_carla", handle: "carla", display_name: "Carla" };
const withBob = directConversation("spc_bob", [anna, bob], "2026-12-01T11:00:00Z");
const earlier = message("msg_1", "msg_1", bob, "Can you review my branch?", "2026-12-01T10:00:00Z");
const later = message("msg_2", "msg_2", anna, "Looking at it now.", "2026-12-01T11:00:00Z");

const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
const box = (page: Page) =>
	palette(page).getByRole("combobox", { name: "Search actions and places" });
const rows = (page: Page) => palette(page).getByRole("listbox").getByRole("option");
const breadcrumb = (page: Page) => palette(page).getByText("New conversation", { exact: true });
const detail = (page: Page) =>
	palette(page).getByRole("region", { name: "The conversation so far" });

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 900 });
	await mockServerInfo(page);
	await mockSession(page);
	await mockLiveEventStream(page);
	await mockChannels(page, [channel("dev")]);
	await mockUsers(page, [user(anna), user(bob), user(carla)]);
	await mockConversations(page, [withBob]);
	await mockConversationThreads(page, "spc_bob", [
		{ ...thread(earlier, 0, earlier.created_at), channel_id: "spc_bob" },
		{ ...thread(later, 0, later.created_at), channel_id: "spc_bob" },
	]);
	await mockCreateConversation(page, withBob);
});

async function openByKey(page: Page) {
	await page.goto("/me");
	await expect(page.getByRole("navigation", { name: "Conversations" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("d");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(box(page)).toBeFocused();
}

test("a view with a detail pane is wider than tall too (#666)", async ({ page }) => {
	await openByKey(page);
	await expect(detail(page)).toBeVisible();
	const size = await palette(page).boundingBox();
	expect((size?.width ?? 0) / (size?.height ?? 1)).toBeGreaterThanOrEqual(1.5);
});

test("g d opens the view with everyone you can talk to, you left out", async ({ page }) => {
	await openByKey(page);
	await expect(rows(page)).toHaveText([
		/Anna's agent@anna\/agent/,
		/Bob@bob/,
		/Bob's agent@bob\/agent · Agent of Bob/,
		/Carla@carla/,
		/Carla's agent@carla\/agent/,
	]);
});

test("the root row opens the same view", async ({ page }) => {
	await page.goto("/me");
	await expect(page.getByRole("navigation", { name: "Conversations" })).toBeVisible();
	await page.keyboard.press("Control+k");
	await expect(
		palette(page).getByRole("combobox", { name: "Search actions and places" }),
	).toBeFocused();
	await page.keyboard.type("direct conversation");
	await palette(page)
		.getByRole("option", { name: /Start a direct conversation/ })
		.first()
		.click();
	await expect(breadcrumb(page)).toBeVisible();
	await expect(rows(page)).toHaveCount(5);
});

test("typing filters, and the accessory narrows to people or agents", async ({ page }) => {
	await openByKey(page);
	await page.keyboard.type("carl");
	await expect(rows(page)).toHaveText([/Carla@carla/, /Carla's agent/]);

	await box(page).fill("");
	await expect(rows(page)).toHaveCount(5);
	const where = palette(page).getByRole("combobox", { name: "Show" });
	await where.click();
	await page.getByRole("option", { name: "Agents" }).click();
	await expect(rows(page)).toHaveText([/Anna's agent/, /Bob's agent/, /Carla's agent/]);
	await where.click();
	await page.getByRole("option", { name: "People" }).click();
	await expect(rows(page)).toHaveText([/Bob@bob/, /Carla@carla/]);
});

test("the detail pane shows the last messages of a conversation you have, or that you have none", async ({
	page,
}) => {
	await openByKey(page);
	await page.keyboard.type("bob");
	await expect(rows(page).first()).toContainText("Bob");
	await expect(detail(page)).toContainText("Can you review my branch?");
	await expect(detail(page)).toContainText("Looking at it now.");

	await box(page).fill("carla");
	await expect(detail(page)).toContainText("No conversation yet");
});

test("↵ starts the conversation and opens it", async ({ page }) => {
	await openByKey(page);
	await page.keyboard.type("bob");
	await expect(rows(page).first()).toContainText("Bob");
	const posted = page.waitForRequest(
		(request) => request.url().endsWith("/v1/conversations") && request.method() === "POST",
	);
	await page.keyboard.press("Enter");
	expect((await posted).postDataJSON()).toEqual({ participants: ["bob"] });
	await expect(page).toHaveURL(/\/direct\/spc_bob$/);
	await expect(palette(page)).toBeHidden();
});

test("Esc goes back to the root under the view, then closes (#687)", async ({ page }) => {
	await openByKey(page);
	await page.keyboard.type("bob");
	await expect(rows(page).first()).toContainText("Bob");
	await page.keyboard.press("Escape");
	await expect(breadcrumb(page)).toBeHidden();
	await expect(box(page)).toHaveValue("");
	await page.keyboard.press("Escape");
	await expect(palette(page)).toBeHidden();
});

test("g d then Backspace deletes the text, and in an empty box goes back to the root (#687)", async ({
	page,
}) => {
	await openByKey(page);
	await page.keyboard.type("b");
	await page.keyboard.press("Backspace");
	await expect(box(page)).toHaveValue("");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(palette(page).getByRole("button", { name: "Back" })).toBeVisible();

	await page.keyboard.press("Backspace");
	await expect(breadcrumb(page)).toBeHidden();
	await expect(palette(page).getByRole("button", { name: "Back" })).toHaveCount(0);
	await expect(box(page)).toBeFocused();
});

test("a phone has the list without the detail pane", async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await page.goto("/me");
	await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("d");
	await expect(breadcrumb(page)).toBeVisible();
	await expect(rows(page)).toHaveCount(5);
	await expect(detail(page)).toHaveCount(0);
	await page.screenshot({ path: screenshotPath("447-direct-view-narrow.png") });
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`the view reads in ${theme}`, async ({ page }) => {
		await openByKey(page);
		await page.keyboard.type("bob");
		await expect(detail(page)).toContainText("Looking at it now.");
		await page.evaluate((value) => {
			document.documentElement.dataset.theme = value;
		}, theme);
		await page.screenshot({ path: screenshotPath(`447-direct-view-${theme}.png`) });
	});
}
