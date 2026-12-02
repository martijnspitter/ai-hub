// Architecture rules Biome can't express (ADR-0018). Import boundaries and the hooks a view, use case or service may
// import live in biome.json; these check file layout and what a file holds.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { basename, dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const src = join(dirname(fileURLToPath(import.meta.url)), "..", "src");

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const all = files(src).map((path) => relative(src, path));
const read = (file: string) => readFileSync(join(src, file), "utf8");
const importsOf = (file: string) =>
	[...read(file).matchAll(/from\s+"([^"]+)"/g)].map((m) => m[1] ?? "");

const featureFolders = new Set([
	"adapters",
	"commands",
	"repositories",
	"services",
	"store",
	"use-cases",
	"views",
	"types",
]);

/** The folder a file sits in, ignoring a `__tests__/` folder: `features/chat/services/x.ts` → `services`. */
const layerOf = (file: string) => basename(dirname(file));
const inTests = (file: string) => file.split("/").includes("__tests__");

/** Which file names a layer folder holds (anywhere in src: features and core alike). */
const layerFiles: Record<string, RegExp> = {
	"use-cases": /^use-[a-z0-9-]+\.use-case\.ts$/,
	views: /^[a-z0-9-]+\.view\.tsx$/,
	services: /^[a-z0-9-]+\.(service|mapper)\.ts$/,
};

/** A use case wires repositories, services and handlers: this many useEffect/useCallback/useMemo calls at most. */
const maxUseCaseHooks = 3;

describe("web architecture", () => {
	it("views import at most one use case", () => {
		const offenders = all
			.filter((file) => file.endsWith(".view.tsx"))
			.filter((file) => importsOf(file).filter((spec) => spec.endsWith(".use-case")).length > 1);
		expect(offenders).toEqual([]);
	});

	it("every command has a test in commands/__tests__ (it asserts the dispatch count)", () => {
		const missing = all
			.filter((file) => file.endsWith(".command.ts"))
			.filter(
				(file) =>
					!all.includes(
						join(dirname(file), "__tests__", basename(file).replace(/\.ts$/, ".test.ts")),
					),
			);
		expect(missing).toEqual([]);
	});

	it("tests live in a __tests__ folder directly inside the layer folder they test", () => {
		const misplaced = all
			.filter((file) => /\.test\.tsx?$/.test(file))
			.filter((file) => {
				const parts = file.split("/");
				return (
					parts.at(-2) !== "__tests__" ||
					parts.indexOf("__tests__") !== parts.length - 2 ||
					parts.length < 4
				);
			});
		expect(misplaced).toEqual([]);
	});

	it("__tests__ folders hold only tests", () => {
		const unexpected = all.filter((file) => inTests(file) && !/\.test\.tsx?$/.test(file));
		expect(unexpected).toEqual([]);
	});

	it("use-cases/ holds only use-*.use-case.ts, views/ only *.view.tsx, services/ only *.service.ts and *.mapper.ts", () => {
		const unexpected = all
			.filter((file) => !inTests(file))
			.filter((file) => {
				const pattern = layerFiles[layerOf(file)];
				return pattern !== undefined && !pattern.test(basename(file));
			});
		expect(unexpected).toEqual([]);
	});

	it("app/ holds the composition root, router, store and styles: no folders, use cases or views", () => {
		const unexpected = all
			.filter((file) => file.startsWith("app/"))
			.filter(
				(file) =>
					file.split("/").length > 2 || file.endsWith(".view.tsx") || file.endsWith(".use-case.ts"),
			);
		expect(unexpected).toEqual([]);
	});

	it("a use-case file defines one function, its hook (mapping goes to a services/*.mapper.ts)", () => {
		const topLevelFunction =
			/^(?:export\s+)?(?:async\s+)?function\s|^(?:export\s+)?const\s+\w+\s*(?::[^=]+)?=\s*(?:async\s*)?(?:\([^)]*\)|\w+)\s*(?::[^=]+)?=>/gm;
		const offenders = all
			.filter((file) => file.endsWith(".use-case.ts"))
			.filter((file) => (read(file).match(topLevelFunction) ?? []).length > 1);
		expect(offenders).toEqual([]);
	});

	it(`use cases hold no state and call useEffect/useCallback/useMemo at most ${maxUseCaseHooks} times`, () => {
		const stateful = /\b(?:React\.)?(?:useState|useReducer|useRef|useLayoutEffect)\s*[<(]/;
		const wiring = /\b(?:useEffect|useCallback|useMemo)\s*[<(]/g;
		const offenders = all
			.filter((file) => file.endsWith(".use-case.ts"))
			.filter((file) => {
				const source = read(file);
				return stateful.test(source) || (source.match(wiring) ?? []).length > maxUseCaseHooks;
			});
		expect(offenders).toEqual([]);
	});

	it("features only use the agreed folders, an index.ts and a <feature>.feature.ts", () => {
		const unexpected = all
			.filter((file) => file.startsWith("features/"))
			.filter((file) => {
				const [, feature = "", second = "", third] = file.split("/");
				if (third !== undefined) {
					return !featureFolders.has(second);
				}
				return second !== "index.ts" && second !== `${feature}.feature.ts`;
			});
		expect(unexpected).toEqual([]);
	});

	it("each feature has a public index.ts", () => {
		const features = new Set(
			all.filter((file) => file.startsWith("features/")).map((file) => file.split("/")[1]),
		);
		const missing = [...features].filter(
			(feature) => !all.includes(`features/${feature}/index.ts`),
		);
		expect(missing).toEqual([]);
	});
});
