// Every route the app registers is a place in the information architecture (#234, docs/design/05-information-architecture.md),
// and a person can get there (#405). The IA doc keeps a machine-readable list between the `ia-routes` markers: one route per
// line, then its entry point (`sidebar`, `settings`, `command-centre`, `link from <place>`, `redirect <target>`, `dev`, or
// `placeholder` for a place not built yet). A route in app/router.tsx fails here when it is missing from the list, has no entry
// point, is a `placeholder`, or is a `redirect` the router doesn't make. The list may hold places not built yet; the reverse is the rule.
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

const entryKinds = [
	"sidebar",
	"settings",
	"command-centre",
	"link",
	"redirect",
	"dev",
	"placeholder",
] as const;

interface Place {
	route: string;
	/** The word after the route; "" when the line names none. */
	entry: string;
	/** What follows the entry word: the place a `link` is from, the target of a `redirect`. */
	detail: string;
}

function listedPlaces(doc: string): Place[] {
	const block = /<!-- ia-routes:start -->([\s\S]*?)<!-- ia-routes:end -->/.exec(doc)?.[1];
	if (block === undefined) {
		throw new Error(
			"docs/design/05-information-architecture.md has no list of places: add the `<!-- ia-routes:start -->` … `<!-- ia-routes:end -->` block (one route per line)",
		);
	}
	const places: Place[] = [];
	for (const line of block.split("\n")) {
		const match = /^\s*-\s+`([^`]+)`\s*(\S*)\s*(.*)$/.exec(line);
		if (match) {
			places.push({
				route: match[1] ?? "",
				entry: match[2] ?? "",
				detail: (match[3] ?? "").trim(),
			});
		}
	}
	return places;
}

/** The redirect each route makes (`redirect({ href })` or `redirect({ to })`), by route path. */
function redirectsOf(routerSource: string): Map<string, string> {
	const redirects = new Map<string, string>();
	for (const chunk of routerSource.split("createRoute(").slice(1)) {
		const path = /\bpath:\s*"([^"]+)"/.exec(chunk)?.[1];
		const target = /\bredirect\(\{\s*(?:href|to):\s*"([^"]+)"/.exec(chunk)?.[1];
		if (path !== undefined && target !== undefined) {
			redirects.set(path, target);
		}
	}
	return redirects;
}

function missingFromIa(routes: string[], listed: Place[]): string[] {
	const known = new Set(listed.map((place) => place.route));
	return routes.filter((route) => !known.has(route));
}

/** What is wrong with how registered routes are reached; one sentence per problem. */
function entryPointProblems(
	routes: string[],
	listed: Place[],
	redirects: Map<string, string>,
): string[] {
	const problems: string[] = [];
	for (const route of routes) {
		const place = listed.find((candidate) => candidate.route === route);
		if (place === undefined) {
			continue; // missingFromIa names it
		}
		const kind = entryKinds.find((candidate) => candidate === place.entry);
		if (kind === undefined) {
			problems.push(
				`${route} has no entry point: say how a person gets there (${entryKinds.filter((k) => k !== "placeholder").join(", ")})`,
			);
		} else if (kind === "placeholder") {
			problems.push(`${route} is a placeholder: remove the route until the place is built`);
		} else if (kind === "redirect") {
			const made = redirects.get(route);
			if (made === undefined) {
				problems.push(`${route} is listed as a redirect but router.tsx doesn't redirect it`);
			} else if (made !== (place.detail.split(/\s+/)[0] ?? "").replace(/`/g, "")) {
				problems.push(
					`${route} redirects to ${made} in router.tsx but the list says ${place.detail}`,
				);
			}
		} else if (kind === "link" && !/^from\s+\S/.test(place.detail)) {
			problems.push(`${route} is a link: name the place it is reached from (\`link from …\`)`);
		}
	}
	return problems;
}

describe("information architecture list of places", () => {
	it("reads routes from the router and places from the marked list", () => {
		expect(routesOf(`createRoute({ path: "/a" }); createRoute({ path: "/b/$id" })`)).toEqual([
			"/a",
			"/b/$id",
		]);
		expect(
			listedPlaces(
				"x\n<!-- ia-routes:start -->\n- `/a` sidebar\n  - `/b` link from the a page\n- `/c`\nnot a place\n<!-- ia-routes:end -->",
			),
		).toEqual([
			{ route: "/a", entry: "sidebar", detail: "" },
			{ route: "/b", entry: "link", detail: "from the a page" },
			{ route: "/c", entry: "", detail: "" },
		]);
		expect(() => listedPlaces("no markers")).toThrow(/ia-routes:start/);
	});

	it("reads the redirects of the router", () => {
		expect([
			...redirectsOf(
				`createRoute({ path: "/old", beforeLoad: () => { throw redirect({ href: "/new", replace: true }); } });
				 createRoute({ path: "/page", component: Page })`,
			),
		]).toEqual([["/old", "/new"]]);
	});

	it("names a route that is missing from the list", () => {
		expect(missingFromIa(["/a", "/b"], [{ route: "/a", entry: "sidebar", detail: "" }])).toEqual([
			"/b",
		]);
	});

	it("fails a route without an entry point", () => {
		const problems = entryPointProblems(
			["/lost"],
			[{ route: "/lost", entry: "", detail: "" }],
			new Map(),
		);
		expect(problems).toHaveLength(1);
		expect(problems[0]).toMatch(/\/lost has no entry point/);
	});

	it("fails a route marked as a placeholder", () => {
		const problems = entryPointProblems(
			["/later"],
			[{ route: "/later", entry: "placeholder", detail: "" }],
			new Map(),
		);
		expect(problems[0]).toMatch(/\/later is a placeholder/);
	});

	it("fails a redirect that the router doesn't make, or makes elsewhere", () => {
		const listed = [{ route: "/old", entry: "redirect", detail: "`/new`" }];
		expect(entryPointProblems(["/old"], listed, new Map())[0]).toMatch(/doesn't redirect/);
		expect(entryPointProblems(["/old"], listed, new Map([["/old", "/other"]]))[0]).toMatch(
			/redirects to \/other/,
		);
		expect(entryPointProblems(["/old"], listed, new Map([["/old", "/new"]]))).toEqual([]);
	});

	it("fails a link that names no place", () => {
		const problems = entryPointProblems(
			["/x"],
			[{ route: "/x", entry: "link", detail: "" }],
			new Map(),
		);
		expect(problems[0]).toMatch(/name the place/);
	});

	it("passes a route with an entry point", () => {
		for (const entry of ["sidebar", "settings", "command-centre", "dev"]) {
			expect(entryPointProblems(["/a"], [{ route: "/a", entry, detail: "" }], new Map())).toEqual(
				[],
			);
		}
	});

	it("has every registered route in the IA doc, each with an entry point", () => {
		const source = readFileSync(routerFile, "utf8");
		const routes = routesOf(source);
		expect(routes.length).toBeGreaterThan(0);
		const listed = listedPlaces(readFileSync(iaDoc, "utf8"));
		const missing = missingFromIa(routes, listed);
		expect(
			missing,
			`route(s) ${missing.join(", ")} in apps/web/src/app/router.tsx are not in the list of places in docs/design/05-information-architecture.md: add each as a place (section 2 table, then the \`ia-routes\` list, with its entry point) before adding the route`,
		).toEqual([]);
		expect(
			entryPointProblems(routes, listed, redirectsOf(source)),
			"every route needs an entry point in the `ia-routes` list of docs/design/05-information-architecture.md",
		).toEqual([]);
	});
});
