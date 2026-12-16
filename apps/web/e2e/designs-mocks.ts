// The hub's side of designs (#786, ADR-0039): `GET /v1/artifacts/{id}` answers with the sample designs' metadata and their
// version chain (`mockArtifacts`), and `GET /v1/artifacts/{id}/content` with the design's HTML and exactly the headers the
// ADR lists, so the browser enforces what it will enforce for real (the CSP's `sandbox`, `default-src 'none'`,
// `form-action 'none'`). The HTML is the samples in `src/features/designs/adapters/samples`.
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import type { components } from "../src/shared/api/schema.gen";
import type { Page } from "./fixtures";
import { annasAgent } from "./hub-mocks";

type Artifact = components["schemas"]["Artifact"];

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
	art_sample_compact_3: "compact-2.html",
	art_sample_tabs: "tabs.html",
	art_sample_hostile: "hostile.html",
	art_sample_runaway: "runaway.html",
};

function artifact(id: string, name: string, rationale: string, extra: Partial<Artifact> = {}) {
	return {
		id,
		kind: "design",
		thread_id: "msg_root",
		author: annasAgent,
		name,
		rationale,
		media_type: "text/html",
		size: 1024,
		sha256: `sha-${id}`,
		withdrawn: false,
		created_at: "2026-12-16T09:41:00Z",
		...extra,
	} satisfies Artifact;
}

const samplesMeta: readonly Artifact[] = [
	artifact("art_sample_roomy", "A · Roomy", "Big rows, one action each: easy to hit on a phone."),
	artifact("art_sample_compact_1", "B · Compact", "Dense rows: twice as many uploads on screen."),
	artifact("art_sample_compact_2", "B · Compact", "Same, with a filter for failed uploads.", {
		supersedes: "art_sample_compact_1",
		created_at: "2026-12-16T10:05:00Z",
	}),
	artifact("art_sample_tabs", "C · Tabs", "Active and finished uploads in two tabs."),
	artifact("art_sample_withdrawn", "D · Withdrawn", "Withdrawn by its author.", {
		withdrawn: true,
		withdrawn_at: "2026-12-16T11:00:00Z",
	}),
	artifact(
		"art_sample_hostile",
		"Hostile",
		"Tries to reach the app, the network and the top page.",
	),
	artifact(
		"art_sample_runaway",
		"Runaway",
		"Navigates itself to another page as soon as it loads.",
	),
];

/** What a test can do to the hub's artifacts while the app is open. */
interface ArtifactsMock {
	/** The ids `get_artifact` was asked for, in order. */
	readonly asked: string[];
	/** The hub now has a third version of "B · Compact" (the metadata only: `artifact.posted` is the test's to publish). */
	addCompactVersion(): void;
}

/** Answers `GET /v1/artifacts/{id}` (get_artifact): the artifact with its chain, or a 404 for an id it doesn't know. */
export async function mockArtifacts(page: Page): Promise<ArtifactsMock> {
	const known = new Map(samplesMeta.map((a) => [a.id, a]));
	const chains: string[][] = [["art_sample_compact_1", "art_sample_compact_2"]];
	const asked: string[] = [];
	await page.route(
		(url) => /^\/v1\/artifacts\/[^/]+$/.test(url.pathname),
		(route) => {
			const id = decodeURIComponent(new URL(route.request().url()).pathname.split("/")[3] ?? "");
			asked.push(id);
			const found = known.get(id);
			if (!found) {
				return route.fulfill({
					status: 404,
					contentType: "application/problem+json",
					json: {
						type: "about:blank",
						title: "Design not found",
						status: 404,
						code: "artifact_not_found",
						hint: "Open the design from the message that carries it.",
					},
				});
			}
			const chain = chains.find((c) => c.includes(id)) ?? [id];
			return route.fulfill({
				json: {
					artifact: found,
					versions: chain.flatMap((member) => known.get(member) ?? []),
				},
			});
		},
	);
	return {
		asked,
		addCompactVersion() {
			known.set(
				"art_sample_compact_3",
				artifact("art_sample_compact_3", "B · Compact", "A third try: the filter is a toggle.", {
					supersedes: "art_sample_compact_2",
					created_at: "2026-12-16T12:00:00Z",
				}),
			);
			chains[0]?.push("art_sample_compact_3");
		},
	};
}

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
		if (id === "art_sample_withdrawn") {
			return route.fulfill({
				status: 410,
				contentType: "application/problem+json",
				json: { type: "about:blank", title: "Withdrawn", status: 410, code: "artifact_withdrawn" },
			});
		}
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
