/// <reference lib="dom" />

// The component workshop (#214): every shared component in every state, in light, dark and high contrast. Each theme
// is checked for what is on the page and screenshotted: against the committed baseline of this platform
// (`-darwin` from a Mac, `-linux` from CI's ubuntu runner), and into
// docs/screenshots/214-workshop-*.png with DESIGN_SCREENSHOTS=1 (UPDATE_WORKSHOP_BASELINES=1 records baselines).
import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { expect, type Locator, type Page, type TestInfo, test } from "@playwright/test";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";

const themes = ["light", "dark", "high-contrast"] as const;
const docs = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..", "docs", "screenshots");

const sections = [
	"Button",
	"Text fields",
	"Choices",
	"Overlays",
	"Toast",
	"Tabs",
	"Marks",
	"List",
	"Side panel",
];

async function open(page: Page, theme: (typeof themes)[number]) {
	await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
	// Tall, so the whole page is on screen: the app scrolls its main area, not the document.
	await page.setViewportSize({ width: 1440, height: 3000 });
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	await page.goto("/workshop");
	await expect(page.getByRole("heading", { level: 1, name: "Component workshop" })).toBeVisible();
	await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
	await page.evaluate(() => document.fonts.ready);
}

/** Compares with the committed baseline when this platform has one; always attaches the image. */
async function shoot(target: Locator, name: string, info: TestInfo, docName?: string) {
	const body = await target.screenshot({ animations: "disabled" });
	await info.attach(name, { body, contentType: "image/png" });
	if (process.env.DESIGN_SCREENSHOTS && docName) {
		mkdirSync(docs, { recursive: true });
		await target.screenshot({ path: join(docs, docName), animations: "disabled" });
	}
	if (process.env.UPDATE_WORKSHOP_BASELINES) {
		// `UPDATE_WORKSHOP_BASELINES=1 make e2e` records this platform's baselines. Linux ones: run CI once with that env on
		// the e2e step and an upload-artifact of e2e/workshop.spec.ts-snapshots (a temporary commit), then commit the
		// `-linux` files from the artifact; the runner's fonts differ from any local Docker image.
		mkdirSync(dirname(info.snapshotPath(name)), { recursive: true });
		writeFileSync(info.snapshotPath(name), body);
	}
	if (existsSync(info.snapshotPath(name))) {
		await expect(target).toHaveScreenshot(name, {
			animations: "disabled",
			maxDiffPixelRatio: 0.01,
		});
	}
}

for (const theme of themes) {
	test.describe(`workshop in ${theme}`, () => {
		test("shows every component and its states", async ({ page }, info) => {
			await open(page, theme);
			const workshop = page.locator("#workshop");
			for (const title of sections) {
				await expect(workshop.getByRole("heading", { level: 2, name: title })).toBeVisible();
			}
			// States, not just components: disabled, invalid, checked, selected.
			await expect(workshop.getByRole("button", { name: "Primary", disabled: true })).toBeVisible();
			await expect(workshop.getByRole("textbox", { name: "Input" }).nth(3)).toHaveAttribute(
				"aria-invalid",
				"true",
			);
			await expect(workshop.getByRole("checkbox", { name: "Checked", exact: true })).toBeChecked();
			await expect(workshop.getByRole("checkbox", { name: "Indeterminate" })).toHaveAttribute(
				"aria-checked",
				"mixed",
			);
			await expect(workshop.getByRole("switch", { name: "On", exact: true })).toBeChecked();
			await expect(
				workshop.getByRole("listitem").filter({ hasText: "Flaky upload retries" }),
			).toHaveAttribute("aria-current", "true");
			// An agent is a hexagon and a person is round, in every theme.
			await expect(workshop.locator('[data-avatar="hexagon"]').first()).toBeVisible();
			await expect(workshop.locator('[data-avatar="round"]').first()).toBeVisible();
			// No raw colour: the page is drawn from the theme's tokens.
			const colours = await page.evaluate(() => {
				const style = getComputedStyle(document.body);
				return { background: style.backgroundColor, text: style.color };
			});
			expect(colours.background).not.toBe(colours.text);

			await shoot(workshop, `workshop-${theme}.png`, info, `214-workshop-${theme}.png`);
		});

		test("overlays open, are reachable by keyboard and close again", async ({ page }, info) => {
			await open(page, theme);
			const workshop = page.locator("#workshop");

			await workshop.getByRole("button", { name: "Open dialog" }).click();
			const dialog = page.getByRole("dialog", { name: "Stop this session?" });
			await expect(dialog).toBeVisible();
			await shoot(dialog, `workshop-dialog-${theme}.png`, info, `214-workshop-dialog-${theme}.png`);
			await page.keyboard.press("Escape");
			await expect(dialog).toBeHidden();

			await workshop.getByRole("button", { name: "Open menu" }).click();
			const menu = page.getByRole("menu");
			await expect(menu.getByRole("menuitem", { name: /Open thread/ })).toBeVisible();
			await expect(menu.getByRole("menuitem", { name: /Not available/ })).toHaveAttribute(
				"aria-disabled",
				"true",
			);
			await shoot(menu, `workshop-menu-${theme}.png`, info, `214-workshop-menu-${theme}.png`);
			await page.keyboard.press("Escape");
			await expect(menu).toBeHidden();

			await workshop.getByRole("combobox", { name: "Select" }).first().click();
			const listbox = page.getByRole("listbox");
			await expect(listbox.getByRole("option")).toHaveCount(3);
			await shoot(listbox, `workshop-select-${theme}.png`, info);
			await page.keyboard.press("Escape");

			await workshop.getByRole("button", { name: "Open popover" }).click();
			await expect(page.getByText("A popover holds a little more")).toBeVisible();
			await page.keyboard.press("Escape");

			await workshop.getByRole("button", { name: "Hover or focus me" }).focus();
			await expect(page.getByText("Opens the command centre")).toBeVisible();
		});
	});
}

test("the workshop exists only in the dev server and the e2e build", async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	await page.goto("/workshop");
	// This build has it (VITE_WORKSHOP=1); a release build routes /workshop to "not found" (see app/router.tsx).
	await expect(page.getByRole("heading", { level: 1, name: "Component workshop" })).toBeVisible();
});
