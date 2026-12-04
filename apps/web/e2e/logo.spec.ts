// The logo (#247): the Seat mark in the sidebar, on the login page and in the workshop, in light, dark and high contrast
// (screenshots in docs/screenshots/247-*.png with DESIGN_SCREENSHOTS=1), and the favicon set the page links to.
import { mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { expect, type Locator, type Page, test } from "@playwright/test";
import {
	devLoginProvider,
	mockEventStream,
	mockLoginProviders,
	mockServerInfo,
	mockSession,
} from "./hub-mocks";

const themes = ["light", "dark", "high-contrast"] as const;
const docs = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..", "docs", "screenshots");

async function shoot(target: Locator, name: string) {
	if (process.env.DESIGN_SCREENSHOTS) {
		mkdirSync(docs, { recursive: true });
		await target.screenshot({ path: join(docs, name), animations: "disabled" });
	}
}

async function theme(page: Page, value: (typeof themes)[number]) {
	await page.addInitScript((v) => localStorage.setItem("ai-hub:theme", v), value);
	await mockServerInfo(page);
	await mockEventStream(page);
}

for (const value of themes) {
	test.describe(`logo in ${value}`, () => {
		test("is in the sidebar header, drawn from tokens", async ({ page }) => {
			await theme(page, value);
			await mockSession(page);
			await page.goto("/");
			const header = page.locator("aside header");
			const logo = header.locator('[data-logo="wordmark"]');
			await expect(logo).toContainText("AI Hub");
			// A ring in the accent and a dot in ink: the colours are the theme's, not fixed.
			const stroke = await logo.locator("path").evaluate((el) => getComputedStyle(el).stroke);
			const fill = await logo.locator("circle").evaluate((el) => getComputedStyle(el).fill);
			const accent = await page.evaluate(() => {
				const probe = document.createElement("i");
				probe.className = "text-accent";
				document.body.append(probe);
				const colour = getComputedStyle(probe).color;
				probe.remove();
				return colour;
			});
			expect(stroke).toBe(accent);
			expect(fill).not.toBe(stroke);
			await shoot(page.locator("aside"), `247-sidebar-${value}.png`);
		});

		test("is on the login page", async ({ page }) => {
			await theme(page, value);
			await mockSession(page, "signedOut");
			await mockLoginProviders(page, [devLoginProvider]);
			await page.goto("/");
			const card = page.getByRole("region", { name: "Sign in" });
			await expect(card.locator('[data-logo="wordmark"]')).toContainText("AI Hub");
			await shoot(card, `247-login-${value}.png`);
		});

		test("is in the workshop at 16, 32 and 72 px", async ({ page }) => {
			await theme(page, value);
			await mockSession(page);
			await page.setViewportSize({ width: 1440, height: 3000 });
			await page.goto("/workshop");
			const specimen = page.locator('[data-specimen="logo"]');
			await expect(specimen.getByRole("img", { name: "AI Hub" })).toHaveCount(3);
			const sizes = await specimen
				.getByRole("img", { name: "AI Hub" })
				.evaluateAll((els) => els.map((el) => Math.round(el.getBoundingClientRect().width)));
			expect(sizes).toEqual([16, 32, 72]);
			await shoot(specimen, `247-workshop-${value}.png`);
		});
	});
}

test("index.html links the icon set and the manifest, and they are served", async ({
	page,
	request,
}) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	await page.goto("/");
	const hrefs = await page.evaluate(() =>
		[...document.head.querySelectorAll("link[rel]")].map((l) => [
			l.getAttribute("rel"),
			l.getAttribute("href"),
		]),
	);
	expect(hrefs).toEqual(
		expect.arrayContaining([
			["icon", "/favicon.svg"],
			["icon", "/favicon.ico"],
			["apple-touch-icon", "/apple-touch-icon.png"],
			["manifest", "/site.webmanifest"],
		]),
	);
	for (const [, href] of hrefs) {
		if (href?.startsWith("/") && /\.(svg|ico|png|webmanifest)$/.test(href)) {
			const response = await request.get(href);
			expect(response.status(), href).toBe(200);
		}
	}
});
