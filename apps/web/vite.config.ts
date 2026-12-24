/// <reference types="vitest/config" />
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// `make dev-web` proxies the API to a hub started with `make dev` (or HUB_SERVER), so the app runs same-origin.
const hubServer = process.env.HUB_SERVER ?? "http://127.0.0.1:8080";

export default defineConfig({
	plugins: [
		react(),
		tailwindcss(),
		// `vite preview` is only the e2e server (#876): it gzipped the 1.8 MB bundle again for every test, CPU the browsers
		// on CI's 4 vCPUs need. The connection is local, so ask for the files as they are.
		{
			name: "preview-uncompressed",
			configurePreviewServer(server) {
				server.middlewares.use((req, _res, next) => {
					delete req.headers["accept-encoding"];
					next();
				});
			},
		},
	],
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
