/// <reference types="vitest/config" />
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// `make dev-web` proxies the API to a hub started with `make dev` (or HUB_SERVER), so the app runs same-origin.
const hubServer = process.env.HUB_SERVER ?? "http://127.0.0.1:8080";

export default defineConfig({
	plugins: [react(), tailwindcss()],
	resolve: {
		alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
	},
	server: {
		proxy: { "/v1": hubServer },
	},
	// Previews (and so Playwright) stay hermetic: tests mock every /v1 request themselves.
	preview: {
		proxy: {},
	},
	test: {
		// Pure logic only (ADR-0018): views and use cases are tested with Playwright.
		environment: "node",
		include: ["src/**/*.test.ts", "lint/**/*.test.ts"],
		passWithNoTests: true,
		setupFiles: ["./src/test-setup.ts"],
	},
});
