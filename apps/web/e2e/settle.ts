// Waits on state instead of `page.waitForTimeout` (#473; lint/e2e-fixtures.test.ts forbids it in specs).
import type { Page } from "./fixtures";

/** Resolves when the page has painted `frames` more frames. */
export function nextFrames(page: Page, frames = 2) {
	return page.evaluate(async (count) => {
		for (let i = 0; i < count; i++) await new Promise((resolve) => requestAnimationFrame(resolve));
	}, frames);
}

/** Waits until every finite CSS animation and transition on the page has finished (a dialog fading in, a tab indicator sliding). */
export async function animationsDone(page: Page) {
	await nextFrames(page);
	await page.evaluate(async () => {
		const running = () =>
			document
				.getAnimations()
				.filter(
					(animation) => animation.effect?.getComputedTiming().endTime !== Number.POSITIVE_INFINITY,
				);
		// An animation that finishes may start the next one: look again until none is left.
		for (let pending = running(); pending.length > 0; pending = running()) {
			await Promise.all(pending.map((animation) => animation.finished.catch(() => undefined)));
		}
	});
}

/** After a resize or other layout change: React has rendered and the animations it started are over. */
export async function renderSettled(page: Page) {
	await animationsDone(page);
}

/**
 * The window for "nothing more happens" assertions (no further read, no toast): a negative can't be awaited, so this is
 * the one bounded wait, measured in painted frames (~60 per second) rather than a sleep, and it is here so it stays in one place.
 */
export async function quietPeriod(page: Page, frames = 30) {
	await nextFrames(page, frames);
}

/**
 * Every read a view started has been answered and stored: the command spy (`VITE_COMMAND_SPY`, the e2e build) holds a
 * `settle_request` for each `start_request`. A list that is already on screen can still have a read in flight (the page's
 * own read behind the sidebar's), and its answer replaces the list: one that arrives after a key press undid the press.
 * Wait for it before a key press that changes the list.
 */
export function readsSettled(page: Page) {
	return page.waitForFunction(() => {
		const ran = (window as unknown as { __hubCommands?: string[] }).__hubCommands ?? [];
		const count = (type: string) => ran.filter((entry) => entry === type).length;
		return count("start_request") === count("settle_request");
	});
}
