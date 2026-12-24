import { defineConfig, devices } from "@playwright/test";

// E2E_PORT lets parallel worktrees run `make e2e` side by side without reusing each other's preview server.
const port = Number(process.env.E2E_PORT ?? 4173);

export default defineConfig({
	testDir: "e2e",
	// Every test of a file may run on any worker (#827): the biggest file (the workshop's ~100 shots) no longer holds one worker
	// while the other waits. Each test has its own page and mocks, none relies on another's state.
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	// A missing baseline fails under CI instead of being written and passing (#477).
	updateSnapshots: process.env.CI ? "none" : "missing",
	retries: process.env.CI ? 1 : 0,
	// Playwright's default is half the logical CPUs: 2 on the 4 vCPUs of a GitHub runner, which left them idle (#869). On the
	// runner 4 workers took the suite (1229 tests) from 535 s to 422 s, no flaky test; the same suite took 535 to 725 s
	// with 2, from one runner to the next, so 2 had no headroom under the step's 12 minutes. Beyond the vCPUs a worker only
	// waits for a core. Locally Playwright's default is kept: a laptop has more cores and other work to do.
	workers: process.env.CI ? 4 : "50%",
	// CI also writes the JSON report that scripts/flaky-report.mjs (`make e2e-flaky`) reads: a test that passed on retry
	// is otherwise a green run (#473).
	reporter: process.env.CI
		? [["github"], ["json", { outputFile: "test-results/results.json" }]]
		: "list",
	use: {
		baseURL: `http://localhost:${port}`,
		trace: "on-first-retry",
	},
	projects: [
		{
			name: "chromium",
			testIgnore: /narrow\.spec\.ts/,
			use: { ...devices["Desktop Chrome"] },
		},
		// The phone (#292, docs/design/04 §10a): 390×844 with touch, for the specs that walk the narrow shell.
		{
			name: "phone",
			testMatch: /narrow\.spec\.ts/,
			use: {
				...devices["Desktop Chrome"],
				viewport: { width: 390, height: 844 },
				isMobile: true,
				hasTouch: true,
				deviceScaleFactor: 3,
			},
		},
	],
	webServer: {
		// No typecheck here (`pnpm build` has one): `make lint` and CI's lint-web do it, and it was ~6 s before the first
		// test (#876). vite is on PATH (node_modules/.bin), under `pnpm e2e` and in scripts/e2e-image.sh.
		command: `VITE_COMMAND_SPY=1 VITE_WORKSHOP=1 vite build && vite preview --port ${port} --strictPort`,
		port,
		reuseExistingServer: !process.env.CI,
	},
});
