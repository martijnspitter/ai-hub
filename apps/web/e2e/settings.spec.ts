// Settings are their own place with their own sidebar (#283): the profile menu opens them, every section is a route with a
// chord, Back (and Esc) returns to where you were, and a member never sees the Hub group.
import { expect, type Page, test } from "./fixtures";
import {
	bootstrapExample,
	mockEventStream,
	mockServerInfo,
	mockSession,
	serverInfoExample,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

const commands = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);
const settingsNav = (page: Page) => page.getByRole("navigation", { name: "Settings" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);
	await mockEventStream(page);
});

test("the profile menu opens Settings, swaps the sidebar, and Back returns to the same place", async ({
	page,
}) => {
	await mockSession(page);
	await page.goto("/inbox");
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();
	// The footer no longer holds theme, notifications or the version.
	await expect(page.getByRole("radiogroup", { name: "Theme" })).toHaveCount(0);
	await expect(page.getByRole("region", { name: "This hub" })).toHaveCount(0);

	await page.getByRole("button", { name: "Account menu" }).click();
	await expect(page.getByRole("menuitem", { name: "Sign out" })).toBeVisible();
	await page.getByRole("menuitem", { name: "Settings" }).click();

	await expect(page).toHaveURL(/\/settings\/profile$/);
	await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
	await expect(page.getByRole("navigation", { name: "Levels" })).toHaveCount(0);
	expect(await commands(page)).toContain("open_settings");

	for (const [name, heading, path] of [
		["Appearance", "Appearance", /\/settings\/appearance$/],
		["Notifications", "Notifications", /\/settings\/notifications$/],
		["Agent", "Agent", /\/settings\/agent$/],
		["About", "About", /\/settings\/about$/],
	] as const) {
		await settingsNav(page).getByRole("link", { name }).click();
		await expect(page).toHaveURL(path);
		await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
	}
	await expect(page.getByRole("region", { name: "This hub" })).toContainText("dev mode");

	await page.getByRole("button", { name: /Back to app/ }).click();
	await expect(page).toHaveURL(/\/inbox$/);
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();
});

test("⌘, opens Settings, g chords open sections and Esc goes back", async ({ page }) => {
	await mockSession(page);
	await page.goto("/inbox");
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();

	await page.keyboard.press("ControlOrMeta+,");
	await expect(page).toHaveURL(/\/settings\/profile$/);

	await page.keyboard.press("g");
	await page.keyboard.press("l");
	await expect(page).toHaveURL(/\/settings\/appearance$/);
	await page.getByRole("radio", { name: "Dark" }).click();
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");

	await page.keyboard.press("g");
	await page.keyboard.press("n");
	await expect(page).toHaveURL(/\/settings\/notifications$/);

	await page.keyboard.press("Escape");
	await expect(page).toHaveURL(/\/inbox$/);
});

test("Esc does nothing while a field is focused", async ({ page }) => {
	await mockSession(page);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: { model: "", sub_agent_model: "", max_sub_agents: 0, hub_max_sub_agents: 4 },
		}),
	);
	await page.goto("/inbox");
	await expect(page.getByRole("navigation", { name: "Levels" })).toBeVisible();
	await page.keyboard.press("g");
	await page.keyboard.press("e");
	await expect(page).toHaveURL(/\/settings\/agent$/);
	await page.getByLabel("Model for your agent's own turns").focus();
	await page.keyboard.press("Escape");
	await expect(page).toHaveURL(/\/settings\/agent$/);
});

test("a deep link works, /settings and /agent/settings lead to their sections", async ({
	page,
}) => {
	await mockSession(page);
	await page.goto("/settings");
	await expect(page).toHaveURL(/\/settings\/profile$/);
	await expect(page.getByRole("region", { name: "Profile" })).toContainText("anna");
	await page.goto("/agent/settings");
	await expect(page).toHaveURL(/\/settings\/agent$/);
	// Nothing to go back to after a reload: the app's home.
	await page.keyboard.press("Escape");
	await expect(page).toHaveURL(/\/$/);
	await page.goto("/settings/nonsense");
	await expect(page.getByRole("heading", { level: 1, name: "No such setting" })).toBeVisible();
});

test("a member sees only Repos of the Hub group, and none of its admin contents", async ({
	page,
}) => {
	await mockSession(page, member);
	await page.goto("/settings/profile");
	await expect(settingsNav(page).getByRole("link", { name: "Appearance" })).toBeVisible();
	await expect(settingsNav(page).getByRole("heading", { name: "Hub" })).toBeVisible();
	await expect(settingsNav(page).getByRole("link", { name: "Repos" })).toBeVisible();
	await expect(settingsNav(page).getByRole("link", { name: "About" })).toHaveCount(0);
	await expect(settingsNav(page).getByRole("link", { name: "Audit log" })).toHaveCount(0);

	await page.goto("/settings/about");
	await expect(page.getByText("Only admins of this hub can see this.")).toBeVisible();
	await expect(page.getByRole("region", { name: "This hub" })).toHaveCount(0);
});

test("an admin sees the whole Hub group", async ({ page }) => {
	await mockSession(page);
	await page.goto("/settings/profile");
	await expect(settingsNav(page).getByRole("heading", { name: "Hub" })).toBeVisible();
	await expect(settingsNav(page).getByRole("link", { name: "Repos" })).toBeVisible();
	await expect(settingsNav(page).getByRole("link", { name: "About" })).toBeVisible();
});

test("a failing hub info read shows an error on About", async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page, "unreachable");
	await page.goto("/settings/about");
	await expect(page.getByRole("region", { name: "This hub" })).toContainText(
		"Couldn't load the hub's info.",
	);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`screenshot: settings in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockSession(page);
		await page.setViewportSize({ width: 1280, height: 800 });
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`283-settings-profile-${theme}.png`) });
		await page.goto("/settings/appearance");
		await expect(page.getByRole("heading", { level: 1, name: "Appearance" })).toBeVisible();
		await page.screenshot({ path: screenshotPath(`283-settings-appearance-${theme}.png`) });
	});
}
