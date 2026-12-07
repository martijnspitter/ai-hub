// The e2e `test` and `expect`: every spec imports them from here, never from "@playwright/test" (e2e/fixtures.test.ts
// enforces it). Under `vite preview` an API call nobody mocked would answer `200 text/html` (the SPA fallback), so a spec
// could depend on a request it never mocked and still pass. The catch-all below records every `/v1` request no spec
// route handled, answers 501 problem+json, and fails the test at the end, listing them.
import { test as base, expect } from "@playwright/test";
import { mockQuietReads } from "./hub-mocks";

export type { Locator, Page, Request, Route, TestInfo } from "@playwright/test";
export { expect };

export const test = base.extend<{ unmockedApiGuard: undefined }>({
	unmockedApiGuard: [
		async ({ page }, use) => {
			const unmocked: string[] = [];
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
			await use(undefined);
			// Calls made right after the test body (a delayed mark-read, a view still loading) must count the same on a slow
			// machine as on a fast one, so give them a fixed moment to arrive. Not `networkidle`: the live event stream
			// mocks hold a connection open, so the page is never idle.
			await page.waitForTimeout(300);
			expect(unmocked, "requests to /v1 that no mock handled").toEqual([]);
		},
		{ auto: true },
	],
});
