// Every route the app registers is a place in the information architecture (#234, docs/design/05-information-architecture.md).
// The IA doc keeps a machine-readable list between the `ia-routes` markers; a route in app/router.tsx that is missing from
// it fails here. The list may hold places not built yet (marked "new" or "later" in the doc); the reverse is the rule.
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const here = dirname(fileURLToPath(import.meta.url));
const iaDoc = join(here, "..", "..", "..", "docs", "design", "05-information-architecture.md");
const routerFile = join(here, "..", "src", "app", "router.tsx");

function routesOf(routerSource: string): string[] {
	return [...routerSource.matchAll(/\bpath:\s*"([^"]+)"/g)].map((m) => m[1] ?? "");
}

function listedPlaces(doc: string): string[] {
	const block = /<!-- ia-routes:start -->([\s\S]*?)<!-- ia-routes:end -->/.exec(doc)?.[1];
	if (block === undefined) {
		throw new Error(
			"docs/design/05-information-architecture.md has no list of places: add the `<!-- ia-routes:start -->` … `<!-- ia-routes:end -->` block (one route per line)",
		);
	}
	return block
		.split("\n")
		.map((line) => /^\s*-\s+`([^`]+)`/.exec(line)?.[1])
		.filter((route): route is string => route !== undefined);
}

function missingFromIa(routes: string[], listed: string[]): string[] {
	const known = new Set(listed);
	return routes.filter((route) => !known.has(route));
}

describe("information architecture list of places", () => {
	it("reads routes from the router and places from the marked list", () => {
		expect(routesOf(`createRoute({ path: "/a" }); createRoute({ path: "/b/$id" })`)).toEqual([
			"/a",
			"/b/$id",
		]);
		expect(
			listedPlaces(
				"x\n<!-- ia-routes:start -->\n- `/a` one\n  - `/b` two\nnot a place\n<!-- ia-routes:end -->",
			),
		).toEqual(["/a", "/b"]);
		expect(() => listedPlaces("no markers")).toThrow(/ia-routes:start/);
	});

	it("names a route that is missing from the list", () => {
		expect(missingFromIa(["/a", "/b"], ["/a"])).toEqual(["/b"]);
	});

	it("has every registered route in the IA doc", () => {
		const routes = routesOf(readFileSync(routerFile, "utf8"));
		expect(routes.length).toBeGreaterThan(0);
		const missing = missingFromIa(routes, listedPlaces(readFileSync(iaDoc, "utf8")));
		expect(
			missing,
			`route(s) ${missing.join(", ")} in apps/web/src/app/router.tsx are not in the list of places in docs/design/05-information-architecture.md: add each as a place (section 2 table, then the \`ia-routes\` list) before adding the route`,
		).toEqual([]);
	});
});
