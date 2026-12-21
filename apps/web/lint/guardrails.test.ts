/// <reference types="vite/client" />
// Guardrails (#436) that need no dependency: import cycles, a size budget per feature, and one way to scroll (#754). Run by `pnpm lint` (so
// `make lint-web`, so CI) and by the normal test run. Dead files, exports and dependencies are knip's (knip.json).
import { readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const src = join(dirname(fileURLToPath(import.meta.url)), "..", "src");

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const isSource = (file: string) => /\.(ts|tsx)$/.test(file);
const isTest = (file: string) => /(^|\/)__tests__\//.test(file) || /\.test\.tsx?$/.test(file);
const sources = files(src)
	.map((path) => relative(src, path))
	.filter(isSource);

// --- Size budget per feature --------------------------------------------------------------------------------------

/** Lines of non-test source a feature (`src/features/<name>`) may hold. Generated files are never in a feature. */
const FEATURE_BUDGET = 2000;

/**
 * The ONE exception list for the budget: feature → its ceiling (its size when listed, so it can't grow), with a reason
 * and an issue. It only shrinks: split the feature (or move shared parts to `shared`) and delete the line. Adding a
 * line needs the owner's say-so.
 */
const FEATURE_EXCEPTIONS: Record<string, { max: number; reason: string }> = {
	chat: {
		max: 4977,
		reason:
			"channels, direct conversations, the sidebar, threads and message rendering in one feature; the composer moved out (#846), next split by concern (#854)",
	},
};

const lines = (file: string) => readFileSync(join(src, file), "utf8").split("\n").length - 1;

describe("size budget per feature", () => {
	const sizes = new Map<string, number>();
	for (const file of sources) {
		const m = /^features\/([^/]+)\//.exec(file);
		if (m?.[1] && !isTest(file)) sizes.set(m[1], (sizes.get(m[1]) ?? 0) + lines(file));
	}

	it(`no feature holds more than ${FEATURE_BUDGET} lines of source, unless it is listed with a ceiling`, () => {
		const over = [...sizes]
			.map(([name, size]) => ({ name, size, max: FEATURE_EXCEPTIONS[name]?.max ?? FEATURE_BUDGET }))
			.filter((f) => f.size > f.max)
			.map((f) => `features/${f.name}: ${f.size} lines (budget ${f.max})`);
		expect(over, "split the feature, or ask the owner to list it in FEATURE_EXCEPTIONS").toEqual(
			[],
		);
	});

	it("lists only features that still need an exception", () => {
		const stale = Object.keys(FEATURE_EXCEPTIONS).filter(
			(name) => (sizes.get(name) ?? 0) <= FEATURE_BUDGET,
		);
		expect(stale, "these fit the budget now: delete them from FEATURE_EXCEPTIONS").toEqual([]);
	});
});

// --- Import cycles ------------------------------------------------------------------------------------------------

const importRe = /(?:\bfrom|\bimport)\s*\(?\s*"([^"]+)"/g;

function resolveImport(from: string, spec: string): string | undefined {
	let base: string;
	if (spec.startsWith("@/")) base = spec.slice(2);
	else if (spec.startsWith(".")) base = relative(src, resolve(src, dirname(from), spec));
	else return undefined; // a package
	for (const candidate of [
		base,
		`${base}.ts`,
		`${base}.tsx`,
		`${base}/index.ts`,
		`${base}/index.tsx`,
	]) {
		if (sources.includes(candidate)) return candidate;
	}
	return undefined; // css, json, a generated path …
}

/** Every import (type-only ones included, as a cycle through a type still couples the files). */
const graph = new Map(
	sources.map((file) => {
		const text = readFileSync(join(src, file), "utf8");
		const deps = new Set<string>();
		for (const m of text.matchAll(importRe)) {
			const dep = resolveImport(file, m[1] ?? "");
			if (dep && dep !== file) deps.add(dep);
		}
		return [file, [...deps]] as const;
	}),
);

/** One cycle per strongly connected component of more than one file (Tarjan), named by its files. */
function cycles(): string[][] {
	let index = 0;
	const stack: string[] = [];
	const on = new Set<string>();
	const idx = new Map<string, number>();
	const low = new Map<string, number>();
	const found: string[][] = [];
	const visit = (v: string): void => {
		idx.set(v, index);
		low.set(v, index);
		index++;
		stack.push(v);
		on.add(v);
		for (const w of graph.get(v) ?? []) {
			if (!idx.has(w)) {
				visit(w);
				low.set(v, Math.min(low.get(v) ?? 0, low.get(w) ?? 0));
			} else if (on.has(w)) {
				low.set(v, Math.min(low.get(v) ?? 0, idx.get(w) ?? 0));
			}
		}
		if (low.get(v) === idx.get(v)) {
			const scc: string[] = [];
			let w: string | undefined;
			do {
				w = stack.pop();
				if (w === undefined) break;
				on.delete(w);
				scc.push(w);
			} while (w !== v);
			if (scc.length > 1) found.push(scc.sort());
		}
	};
	for (const v of graph.keys()) if (!idx.has(v)) visit(v);
	return found;
}

/**
 * The ONE exception list for import cycles: cycles that exist today, named by the features whose files form them (a cycle
 * made only of files of these features is tolerated, any other is new). Each has a reason and an issue. It only shrinks:
 * break the cycle (usually: the shared piece moves to `shared` or `core`) and delete the entry.
 */
const CYCLE_EXCEPTIONS: { features: string[]; reason: string }[] = [];

const featureOf = (file: string) => /^features\/([^/]+)\//.exec(file)?.[1];
const excepted = (cycle: string[]) =>
	CYCLE_EXCEPTIONS.findIndex((e) => cycle.every((f) => e.features.includes(featureOf(f) ?? "")));

describe("import cycles", () => {
	it("the walk sees the import graph", () => {
		expect(graph.size).toBeGreaterThan(300);
		expect([...graph.values()].flat().length).toBeGreaterThan(1000);
	});

	it("there are none besides CYCLE_EXCEPTIONS", () => {
		const fresh = cycles().filter((c) => excepted(c) < 0);
		expect(
			fresh.map((c) => c.join(" ↔ ")),
			"break the cycle; the owner decides on an exception",
		).toEqual([]);
	});

	it("lists only cycles that still exist", () => {
		const used = new Set(cycles().map(excepted));
		const stale = CYCLE_EXCEPTIONS.filter((_, i) => !used.has(i)).map((e) => e.features.join(", "));
		expect(stale, "these cycles are gone: delete them from CYCLE_EXCEPTIONS").toEqual([]);
	});
});

// --- The Markdown editor's engine stays inside it (ADR-0040 decision 5) -----------------------------------------------

/** The only places that may import Milkdown or ProseMirror: the editor's folder and its lazy chunk's entry. */
const isEditorEngine = (file: string) =>
	file.startsWith("shared/ui/markdown-editor/") || file === "shared/ui/markdown-editor-rich.tsx";
const engineImport = /(?:\bfrom|\bimport)\s*\(?\s*["'](?:@milkdown\/|prosemirror-)[^"']*["']/;

describe("the Markdown editor's engine", () => {
	it("is imported by nothing outside the editor's folder and its chunk's entry", () => {
		const offenders = sources
			.filter((file) => !isEditorEngine(file))
			.filter((file) => engineImport.test(readFileSync(join(src, file), "utf8")));
		expect(
			offenders,
			"a caller uses `MarkdownEditor` (shared/ui/markdown-editor.tsx); Milkdown and ProseMirror stay behind it",
		).toEqual([]);
	});

	it("is loaded lazily: the frame imports the rich field only with import()", () => {
		const frame = readFileSync(join(src, "shared/ui/markdown-editor.tsx"), "utf8");
		expect(frame).not.toMatch(/^import[^;]*["']\.\/markdown-editor-rich["']/m);
		expect(frame).toMatch(/import\("\.\/markdown-editor-rich"\)/);
		const staticImporters = sources.filter(
			(file) =>
				!file.startsWith("shared/ui/markdown-editor") &&
				/^import[^;]*["'](?:@\/shared\/ui|\.\/|\.\.\/)markdown-editor-rich["']/m.test(
					readFileSync(join(src, file), "utf8"),
				),
		);
		expect(staticImporters).toEqual([]);
	});

	it("reads Markdown with the shared pipeline: only shared/lib/markdown-pipeline.ts lists remark-gfm", () => {
		const offenders = sources
			.filter((file) => file !== "shared/lib/markdown-pipeline.ts" && !isTest(file))
			.filter((file) => /["']remark-(?:gfm|parse)["']/.test(readFileSync(join(src, file), "utf8")));
		expect(
			offenders,
			"take the plugins from shared/lib/markdown-pipeline.ts (ADR-0040 decision 2)",
		).toEqual([]);
	});

	it("sees an engine import in every form it looks for", () => {
		for (const sample of [
			'import { Editor } from "@milkdown/kit/core";',
			'import("@milkdown/kit")',
			'import { Plugin } from "prosemirror-state";',
			"} from '@milkdown/kit/prose/model';",
		]) {
			expect(engineImport.test(sample), sample).toBe(true);
		}
		expect(engineImport.test('import { x } from "./markdown-editor";')).toBe(false);
	});
});

// --- One way to scroll (#754) -------------------------------------------------------------------------------------

/** The one file that may make an element scroll: `ScrollArea` (hidden scroll bar, fades) and its class for Base UI lists. */
const SCROLL_AREA = "shared/ui/scroll-area.tsx";

/** A class (`overflow-auto`, `overflow-y-scroll`, `md:overflow-x-auto`) or a style (`overflow-y: auto`, `overflowY: "auto"`). */
const rawScroll = [
	/\boverflow-(?:[xy]-)?(?:auto|scroll)\b/,
	/\boverflow(?:-[xy])?\s*:\s*(?:auto|scroll)\b/,
	/\boverflow[XY]?\s*:\s*["'](?:auto|scroll)["']/,
];

const styleSheets = files(src)
	.map((path) => relative(src, path))
	.filter((file) => file.endsWith(".css") && !file.endsWith(".generated.css"));

describe("one way to scroll", () => {
	it("nothing scrolls by hand: a pane that scrolls is a ScrollArea", () => {
		const raw = [...sources.filter((file) => !isTest(file)), ...styleSheets]
			.filter((file) => file !== SCROLL_AREA)
			.flatMap((file) =>
				readFileSync(join(src, file), "utf8")
					.split("\n")
					.flatMap((line, index) =>
						rawScroll.some((re) => re.test(line)) ? [`${file}:${index + 1}: ${line.trim()}`] : [],
					),
			);
		expect(
			raw,
			"use ScrollArea (shared/ui/scroll-area.tsx): it hides the scroll bar and shows the fades; a Base UI list takes scrollViewportClass and ScrollFades",
		).toEqual([]);
	});

	it("sees a raw scroll in every form it looks for", () => {
		for (const sample of [
			'className="min-h-0 overflow-y-auto"',
			'className="md:overflow-auto"',
			"overflow-x-scroll",
			"overflow-y: auto;",
			'style={{ overflowY: "auto" }}',
		]) {
			expect(
				rawScroll.some((re) => re.test(sample)),
				sample,
			).toBe(true);
		}
		expect(rawScroll.some((re) => re.test('className="overflow-hidden overflow-clip"'))).toBe(
			false,
		);
	});
});
