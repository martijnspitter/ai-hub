// The e2e `test` and `expect`: every spec imports them from here, never from "@playwright/test" (e2e/fixtures.test.ts
// enforces it). Under `vite preview` an API call nobody mocked would answer `200 text/html` (the SPA fallback), so a spec
// could depend on a request it never mocked and still pass. The catch-all below records every `/v1` request no spec
// route handled, answers 501 problem+json, and fails the test at the end, listing them.
import { test as base, expect, type Page } from "@playwright/test";
import { mockQuietReads } from "./hub-mocks";

export type { Locator, Page, Request, Route, TestInfo } from "@playwright/test";
export { expect };

/**
 * How long a test's end waits for what the page still has coming (a delayed mark-read, a view still loading): at most this
 * long, and only while a short timer is pending or a read is in flight, so most tests end at once (#827).
 */
const lateCallsWindowMs = 300;

/** In the page: remembers the timers due within the window (the delay of a debounce, a mark-read) until they fire or are cleared. */
function trackShortTimers(windowMs: number) {
	const pending = new Set<unknown>();
	const nativeSet = window.setTimeout.bind(window);
	const nativeClear = window.clearTimeout.bind(window);
	window.setTimeout = ((handler: TimerHandler, delay?: number, ...args: unknown[]) => {
		if (typeof handler !== "function" || !((Number(delay) || 0) <= windowMs)) {
			return nativeSet(handler, delay, ...args);
		}
		const id = nativeSet(
			(...rest: unknown[]) => {
				pending.delete(id);
				return handler(...rest);
			},
			delay,
			...args,
		);
		pending.add(id);
		return id;
	}) as typeof window.setTimeout;
	window.clearTimeout = ((id?: number) => {
		pending.delete(id);
		nativeClear(id);
	}) as typeof window.clearTimeout;
	(window as unknown as { __e2eShortTimers: Set<unknown> }).__e2eShortTimers = pending;
}

/** The test is over: wait (bounded) until no short timer is pending and every read the views started is answered. */
function lateCallsDone(page: Page, windowMs: number) {
	return (
		page
			.evaluate(
				(limit) =>
					new Promise<void>((resolve) => {
						const started = performance.now();
						const quiet = () => {
							const w = window as unknown as {
								__e2eShortTimers?: Set<unknown>;
								__hubCommands?: string[];
							};
							const ran = w.__hubCommands ?? [];
							const count = (type: string) => ran.filter((entry) => entry === type).length;
							return (
								(w.__e2eShortTimers?.size ?? 0) === 0 &&
								count("start_request") === count("settle_request")
							);
						};
						// Two frames of quiet in a row: what a settled read or a fired timer started has started by then.
						let calm = 0;
						const look = () => {
							calm = quiet() ? calm + 1 : 0;
							if (calm >= 2 || performance.now() - started > limit) resolve();
							else requestAnimationFrame(look);
						};
						look();
					}),
				windowMs,
			)
			// A page that is gone or navigating has nothing left to call.
			.catch(() => undefined)
	);
}

/**
 * The Markdown editor's rich field is its own chunk, swapped in for the textarea once it has loaded, and only while the
 * field is empty or out of focus (ADR-0040): a spec that types straight after the page loads would meet either one, by
 * chance. So a spec runs on the textarea (the chunk is refused, as if it failed to load) unless it says
 * `test.use({ richEditor: true })` and waits for `data-implementation="rich"` (`e2e/markdown-editor.spec.ts`,
 * `e2e/composer-editor.spec.ts`).
 */
export const test = base.extend<{ unmockedApiGuard: undefined; richEditor: boolean }>({
	richEditor: [false, { option: true }],
	unmockedApiGuard: [
		async ({ page, richEditor }, use) => {
			const unmocked: string[] = [];
			if (!richEditor) {
				await page.route("**/assets/markdown-editor-rich-*.js", (route) => route.abort());
			}
			// Registered first, so every route a spec adds later takes precedence (Playwright runs the latest route first).
			await page.route("**/v1/**", (route) => {
				const request = route.request();
				unmocked.push(`${request.method()} ${request.url()}`);
				return route.fulfill({
					status: 501,
					contentType: "application/problem+json",
					json: {
						type: "about:blank",
						title: "Not mocked",
						status: 501,
						code: "e2e_unmocked_request",
						detail: `No e2e mock handles ${request.method()} ${request.url()}.`,
						hint: "Add a mock in e2e/hub-mocks.ts (or the spec) for this request.",
					},
				});
			});
			await mockQuietReads(page);
			await page.addInitScript(trackShortTimers, lateCallsWindowMs);
			await use(undefined);
			// Calls made right after the test body (a delayed mark-read, a view still loading) must count the same on a slow
			// machine as on a fast one, so give them the moment to arrive: until the page has no timer due within 300 ms and
			// no read in flight, at most 300 ms (a fixed sleep cost every one of ~1000 tests 300 ms, #827). Not
			// `networkidle`: the live event stream mocks hold a connection open, so the page is never idle.
			await lateCallsDone(page, lateCallsWindowMs);
			expect(unmocked, "requests to /v1 that no mock handled").toEqual([]);
		},
		{ auto: true },
	],
});
