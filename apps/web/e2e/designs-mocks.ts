// The hub's side of designs (#786, ADR-0039): `GET /v1/artifacts/{id}/content` answers with the design's HTML and exactly
// the headers the ADR lists, so the browser enforces what it will enforce for real (the CSP's `sandbox`, `default-src
// 'none'`, `form-action 'none'`). The HTML is the stand-in's own samples (`src/features/designs/adapters/samples`).
// The artifact's metadata comes from the app's in-memory stand-in until the API is wired.
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import type { Page } from "./fixtures";

const samples = join(
	dirname(fileURLToPath(import.meta.url)),
	"..",
	"src",
	"features",
	"designs",
	"adapters",
	"samples",
);

const files: Readonly<Record<string, string>> = {
	art_sample_roomy: "roomy.html",
	art_sample_compact_1: "compact-1.html",
	art_sample_compact_2: "compact-2.html",
	art_sample_tabs: "tabs.html",
	art_sample_hostile: "hostile.html",
	art_sample_runaway: "runaway.html",
};

/** The headers of `get_artifact_content` (ADR-0039, decision 4), for one design. */
export function contentHeaders(id: string): Record<string, string> {
	return {
		"Content-Type": "text/html; charset=utf-8",
		"Content-Security-Policy":
			"sandbox allow-scripts; default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; font-src data:; media-src data:; form-action 'none'; base-uri 'none'; frame-ancestors 'self'",
		"Content-Disposition": `inline; filename="${id}.html"`,
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy": "no-referrer",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Permissions-Policy":
			"camera=(), microphone=(), geolocation=(), usb=(), payment=(), clipboard-read=()",
		"Cache-Control": "private, no-cache",
		ETag: `"sha-${id}"`,
	};
}

/** Serves the sample designs' content like the hub does; returns the ids asked for, in order. */
export async function mockDesignContent(page: Page): Promise<string[]> {
	const asked: string[] = [];
	await page.route("**/v1/artifacts/*/content", (route) => {
		const id = decodeURIComponent(new URL(route.request().url()).pathname.split("/")[3] ?? "");
		const file = files[id];
		if (!file) {
			return route.fulfill({
				status: 404,
				contentType: "application/problem+json",
				json: { type: "about:blank", title: "Not found", status: 404, code: "artifact_not_found" },
			});
		}
		asked.push(id);
		return route.fulfill({
			status: 200,
			headers: contentHeaders(id),
			body: readFileSync(join(samples, file), "utf8"),
		});
	});
	return asked;
}

/**
 * A site no design may reach. Answers anything, so that what a design manages to send there is visible: the list holds
 * every request that got out, with its method.
 */
export async function mockEvilSite(page: Page): Promise<string[]> {
	const reached: string[] = [];
	await page.route(/^https:\/\/evil\.test\//, (route) => {
		reached.push(`${route.request().method()} ${route.request().url()}`);
		return route.fulfill({ status: 200, contentType: "text/html", body: "<p>evil</p>" });
	});
	return reached;
}
