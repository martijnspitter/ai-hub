// Screenshots and checks in light, dark and high contrast from one page load (#876): the themes are `data-theme` on <html>
// over the same DOM, so a page is opened once and looked at three times. A test per theme loaded the 1.8 MB app three times
// for the same thing. What a theme *does* on load or when it changes is `theme.spec.ts`'s and `theme-switch.spec.ts`'s.
import type { Page } from "./fixtures";
import { animationsDone } from "./settle";

export const themes = ["light", "dark", "high-contrast"] as const;
export type Theme = (typeof themes)[number];

/** Shows the page in `theme`, as the theme picker does, and waits until it is painted. */
export async function showTheme(page: Page, theme: Theme) {
	await page.evaluate((value) => {
		document.documentElement.dataset.theme = value;
	}, theme);
	// The app holds transitions while the theme changes (`data-theme-switching`, theme-switch.adapter.ts).
	await page.waitForFunction(() => !("themeSwitching" in document.documentElement.dataset));
	// A diagram or chart reads its colours when it is drawn, so a new theme draws it again.
	await page.waitForFunction(
		() => !document.querySelector('[data-visualization][data-state="drawing"]'),
	);
	await animationsDone(page);
}

/** Runs `look` in each theme, in that order, and leaves the page in light. */
export async function inEachTheme(page: Page, look: (theme: Theme) => Promise<unknown>) {
	for (const theme of themes) {
		await showTheme(page, theme);
		await look(theme);
	}
	await showTheme(page, "light");
}
