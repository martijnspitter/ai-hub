// The Select and Combobox triggers follow the theme (#416): their background is the surface token in light, dark and high
// contrast, on load and right after the theme changes (a transition must not leave a light box behind in a screenshot).
import { expect, type Page, test } from "@playwright/test";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const themes = ["light", "dark", "high-contrast"] as const;

const surface = (page: Page) =>
	page.evaluate(() => {
		const probe = document.createElement("div");
		probe.className = "bg-surface";
		document.body.append(probe);
		const color = getComputedStyle(probe).backgroundColor;
		probe.remove();
		return color;
	});

test.beforeEach(async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 4000 });
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
});

for (const theme of themes) {
	test(`Select and Combobox follow the ${theme} theme the moment it changes`, async ({ page }) => {
		await page.goto("/workshop");
		await expect(page.getByRole("heading", { level: 1, name: "Component workshop" })).toBeVisible();
		await page.evaluate(
			(value) => document.documentElement.setAttribute("data-theme", value),
			theme,
		);
		const expected = await surface(page);
		const select = page.getByRole("combobox", { name: "Select" }).first();
		const combobox = page.getByRole("combobox", { name: "Combobox" }).first();
		for (const control of [select, combobox]) {
			await expect(control).toBeVisible();
			const background = await control.evaluate((el) => getComputedStyle(el).backgroundColor);
			expect(background).toBe(expected);
		}
		await page.screenshot({
			path: screenshotPath(`416-select-${theme}.png`),
			clip: { x: 0, y: 0, width: 1440, height: 1800 },
		});
	});
}
