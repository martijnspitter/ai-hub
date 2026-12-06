// Renders the narrow-screens concept's screenshots (docs/design/concepts/narrow/<screen>-<theme>.png) at 390×844
// with the Chromium that Playwright already installed: no new dependency. Run it with `make concept-shots`.
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const dir = join(
	dirname(fileURLToPath(import.meta.url)),
	"..",
	"..",
	"..",
	"docs",
	"design",
	"concepts",
	"narrow",
);
const screens = ["inbox", "ask", "answered", "thread", "reply", "drawer", "sheet", "command"];
const themes = ["light", "dark", "hc"];

const browser = await chromium.launch();
try {
	for (const theme of themes) {
		const page = await browser.newPage({
			viewport: { width: 390, height: 844 },
			deviceScaleFactor: 1,
			hasTouch: true,
			isMobile: true,
		});
		for (const screen of screens) {
			if (theme === "hc" && !["inbox", "ask", "thread"].includes(screen)) continue;
			await page.goto(`file://${join(dir, "index.html")}#${screen}?theme=${theme}`);
			await page.reload();
			await page.waitForTimeout(400);
			await page.screenshot({ path: join(dir, `${screen}-${theme}.png`) });
		}
		await page.close();
	}
} finally {
	await browser.close();
}
