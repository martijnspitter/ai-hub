/// <reference types="vitest/config" />
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
	plugins: [react()],
	test: {
		// Pure logic only (ADR-0018): views and use cases are tested with Playwright.
		environment: "node",
		include: ["src/**/*.test.ts"],
		passWithNoTests: true,
	},
});
