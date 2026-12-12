// A theme switch is instant (#692, docs/design/04 §8): the active sidebar row reads `ink` on `selected` from the frame the
// theme changes in. Links and buttons fade their colour (`styles.css`), and a colour they inherit fades too, so without
// the theme-switch adapter the active row kept the old theme's ink for 160ms: grey on grey in a dark screenshot.
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	channel,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	serverInfoExample,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const themes = ["light", "dark", "high-contrast"] as const;
type Theme = (typeof themes)[number];
/** A theme other than `theme`, to start from: the switch is what's under test. */
const otherThan = (theme: Theme): Theme => (theme === "light" ? "dark" : "light");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);
	await mockLiveEventStream(page);
	await mockSession(page);
});

/** The text colour of the active row's link, its row's, and the `ink` token, all as the browser computes them now. */
function coloursOf(active: Locator) {
	return active.evaluate((link) => {
		const probe = document.createElement("span");
		probe.style.color = "var(--color-ink)";
		document.body.append(probe);
		const ink = getComputedStyle(probe).color;
		probe.remove();
		const row = link.closest("[data-nav-level]");
		return {
			link: getComputedStyle(link).color,
			row: row ? getComputedStyle(row).color : "",
			ink,
		};
	});
}

async function expectInk(active: Locator) {
	const { link, row, ink } = await coloursOf(active);
	expect(row).toBe(ink);
	expect(link).toBe(ink);
}

/** Sets the theme the way the screenshot specs do: straight on <html>, bypassing the picker. */
function setTheme(page: Page, theme: Theme) {
	return page.evaluate((value) => {
		document.documentElement.dataset.theme = value;
	}, theme);
}

for (const theme of themes) {
	test(`choosing ${theme} gives the active settings row ink at once`, async ({ page }) => {
		await page.addInitScript(
			(value) => localStorage.setItem("ai-hub:theme", value),
			otherThan(theme),
		);
		await page.setViewportSize({ width: 1280, height: 800 });
		await page.goto("/settings/appearance");
		const active = page
			.getByRole("navigation", { name: "Settings" })
			.getByRole("link", { name: "Appearance" });
		await expect(active).toHaveAttribute("aria-current", "page");

		await page
			.getByRole("radio", {
				name: { light: "Light", dark: "Dark", "high-contrast": "High contrast" }[theme],
			})
			.click();
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expectInk(active);
		await page.screenshot({ path: screenshotPath(`692-settings-active-${theme}.png`) });
	});

	test(`the active rows of Settings and the app's sidebar read ink right after a switch to ${theme}`, async ({
		page,
	}) => {
		const dev = channel("dev");
		await mockChannels(page, [dev]);
		await mockChannelThreads(page, dev, []);
		await mockInbox(page, []);
		await page.addInitScript(
			(value) => localStorage.setItem("ai-hub:theme", value),
			otherThan(theme),
		);
		await page.setViewportSize({ width: 1280, height: 800 });

		await page.goto("/settings/profile");
		const settingsRow = page
			.getByRole("navigation", { name: "Settings" })
			.getByRole("link", { name: "Profile" });
		await expect(settingsRow).toHaveAttribute("aria-current", "page");
		await setTheme(page, theme);
		await expectInk(settingsRow);
		await page
			.locator("aside")
			.screenshot({ path: screenshotPath(`692-settings-sidebar-${theme}.png`) });

		await page.goto("/channels/dev");
		const appRow = page.locator("aside").getByRole("link", { name: "#dev", exact: true });
		await expect(appRow).toHaveAttribute("aria-current", "page");
		await setTheme(page, theme);
		await expectInk(appRow);
		await page
			.locator("aside")
			.screenshot({ path: screenshotPath(`692-app-sidebar-${theme}.png`) });
	});
}
