// Themes (#214): light, dark and high contrast come from one generator; the choice is kept per browser and is a command
// (`set_theme`, `cycle_theme`) like every action. `system` follows the operating system.
import { expect, type Page, test } from "@playwright/test";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";

const themePicker = (page: Page) => page.getByRole("radiogroup", { name: "Theme" });
const canvas = (page: Page) => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
const commands = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
});

test("choosing a theme applies it, runs set_theme and survives a reload", async ({ page }) => {
	await page.goto("/settings/appearance");
	const picker = themePicker(page);
	await expect(picker.getByRole("radio", { name: "System" })).toBeChecked();
	const light = await canvas(page);

	await picker.getByRole("radio", { name: "Dark" }).click();
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
	await expect(picker.getByRole("radio", { name: "Dark" })).toBeChecked();
	expect(await canvas(page)).not.toBe(light);
	expect(await commands(page)).toContain("set_theme");

	await page.reload();
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
	await expect(themePicker(page).getByRole("radio", { name: "Dark" })).toBeChecked();

	await themePicker(page).getByRole("radio", { name: "System" }).click();
	await expect(page.locator("html")).not.toHaveAttribute("data-theme");
	expect(await canvas(page)).toBe(light);
});

test("g t cycles light, dark and high contrast through the cycle_theme command", async ({
	page,
}) => {
	await page.goto("/settings/appearance");
	await expect(page.getByRole("heading", { level: 1, name: "Appearance" })).toBeVisible();

	await page.keyboard.press("g");
	await page.keyboard.press("t");
	await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
	await page.keyboard.press("g");
	await page.keyboard.press("t");
	await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
	await page.keyboard.press("g");
	await page.keyboard.press("t");
	await expect(page.locator("html")).toHaveAttribute("data-theme", "high-contrast");
	await expect(themePicker(page).getByRole("radio", { name: "High contrast" })).toBeChecked();
	expect(await commands(page)).toContain("cycle_theme");
});

test("system follows the operating system's colour scheme", async ({ page }) => {
	await page.emulateMedia({ colorScheme: "dark" });
	await page.goto("/");
	await expect(page.locator("html")).not.toHaveAttribute("data-theme");
	const dark = await canvas(page);
	await page.emulateMedia({ colorScheme: "light" });
	expect(await canvas(page)).not.toBe(dark);
});

test("the fonts are served by the hub itself", async ({ page }) => {
	const requests: string[] = [];
	page.on("request", (request) => requests.push(request.url()));
	await page.goto("/");
	await page.evaluate(() => document.fonts.ready);
	expect(await page.evaluate(() => document.fonts.check('13px "Inter Variable"'))).toBe(true);
	const external = requests.filter((url) => !url.startsWith("http://localhost"));
	expect(external).toEqual([]);
	expect(requests.some((url) => url.endsWith(".woff2"))).toBe(true);
});
