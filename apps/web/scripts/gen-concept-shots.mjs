// Renders the concepts' screenshots (docs/design/concepts/<concept>/<screen>-<theme>.png) with the Chromium that
// Playwright already installed: no new dependency. Run it with `make concept-shots`.
//   narrow:    390×844, the phone prototype (issue #292)
//   diff-view: 1440×900, the diff view (issue #401); high contrast only for three screens
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const root = join(
	dirname(fileURLToPath(import.meta.url)),
	"..",
	"..",
	"..",
	"docs",
	"design",
	"concepts",
);
const concepts = [
	{
		dir: "narrow",
		viewport: { width: 390, height: 844 },
		phone: true,
		screens: ["inbox", "ask", "answered", "thread", "reply", "drawer", "sheet", "command"],
		hc: ["inbox", "ask", "thread"],
	},
	{
		dir: "diff-view",
		viewport: { width: 1440, height: 900 },
		phone: false,
		screens: ["panel", "review", "split", "comment", "proposal"],
		hc: ["panel", "review", "comment"],
	},
];
const themes = ["light", "dark", "hc"];

const browser = await chromium.launch();
try {
	for (const c of concepts) {
		const dir = join(root, c.dir);
		for (const theme of themes) {
			const page = await browser.newPage({
				viewport: c.viewport,
				deviceScaleFactor: 1,
				...(c.phone ? { hasTouch: true, isMobile: true } : {}),
			});
			for (const screen of c.screens) {
				if (theme === "hc" && !c.hc.includes(screen)) continue;
				await page.goto(`file://${join(dir, "index.html")}#${screen}?theme=${theme}`);
				await page.reload();
				await page.waitForTimeout(400);
				await page.screenshot({ path: join(dir, `${screen}-${theme}.png`) });
			}
			await page.close();
		}
	}
} finally {
	await browser.close();
}
