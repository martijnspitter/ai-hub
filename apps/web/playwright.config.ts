import { defineConfig, devices } from "@playwright/test";

// E2E_PORT lets parallel worktrees run `make e2e` side by side without reusing each other's preview server.
const port = Number(process.env.E2E_PORT ?? 4173);

export default defineConfig({
	testDir: "e2e",
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? "github" : "list",
	use: {
		baseURL: `http://localhost:${port}`,
		trace: "on-first-retry",
	},
	projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
	webServer: {
		command: `VITE_COMMAND_SPY=1 VITE_WORKSHOP=1 pnpm build && pnpm preview --port ${port} --strictPort`,
		port,
		reuseExistingServer: !process.env.CI,
	},
});
