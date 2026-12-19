import { describe, expect, it } from "vitest";
import type { DiffHunk, DiffLine } from "../../types/diff-code.types";
import {
	hunkHeader,
	hunkOfLine,
	hunksHeight,
	toHunkViewModel,
	toSplitRows,
	toUnifiedRows,
} from "../diff-rows.mapper";

const line = (
	kind: DiffLine["kind"],
	text: string,
	o: number | null,
	n: number | null,
): DiffLine => ({
	kind,
	oldNumber: o,
	newNumber: n,
	text,
});

/** One context line, two removed, three added, one context line. */
const hunk: DiffHunk = {
	oldStart: 14,
	oldLines: 4,
	newStart: 14,
	newLines: 5,
	header: "export function run()",
	lines: [
		line(" ", "a", 14, 14),
		line("-", "b", 15, null),
		line("-", "c", 16, null),
		line("+", "B", null, 15),
		line("+", "C", null, 16),
		line("+", "D", null, 17),
		line(" ", "e", 17, 18),
	],
};

describe("toUnifiedRows", () => {
	it("keeps the lines in order with both numbers and a sign that doesn't rely on colour", () => {
		const rows = toUnifiedRows(hunk, "f#0");
		expect(
			rows.map((r) => (r.layout === "unified" ? [r.cell.sign, r.oldNumber, r.cell.number] : [])),
		).toEqual([
			["", 14, 14],
			["−", 15, null],
			["−", 16, null],
			["+", null, 15],
			["+", null, 16],
			["+", null, 17],
			["", 17, 18],
		]);
	});
});

describe("toSplitRows", () => {
	it("puts a removed block beside the added one, blank where one side is longer, context on both", () => {
		const rows = toSplitRows(hunk, "f#0").map((r) =>
			r.layout === "split" ? [r.left?.text ?? null, r.right?.text ?? null] : [],
		);
		expect(rows).toEqual([
			["a", "a"],
			["b", "B"],
			["c", "C"],
			[null, "D"],
			["e", "e"],
		]);
	});

	it("points each cell at its line, so highlighting finds its tokens", () => {
		const [, second] = toSplitRows(hunk, "f#0");
		expect(second?.layout === "split" && [second.left?.lineIndex, second.right?.lineIndex]).toEqual(
			[1, 3],
		);
	});
});

describe("hunkHeader", () => {
	it("writes the ranges with real minus signs, and the section when there is one", () => {
		expect(hunkHeader(hunk)).toBe("@@ −14,4 +14,5 @@ export function run()");
		expect(hunkHeader({ ...hunk, header: "" })).toBe("@@ −14,4 +14,5 @@");
	});
});

describe("hunksHeight", () => {
	it("is the header plus a row of 20px per line, fewer rows in split", () => {
		expect(hunksHeight([hunk], "unified")).toBe(24 + 7 * 20);
		expect(hunksHeight([hunk], "split")).toBe(24 + 5 * 20);
		expect(hunksHeight([], "unified")).toBe(0);
	});
});

describe("toHunkViewModel", () => {
	it("carries the code for highlighting and whether the keyboard is on it", () => {
		const vm = toHunkViewModel(hunk, "f#0", "unified", true);
		expect(vm.current).toBe(true);
		expect(vm.code).toBe("a\nb\nc\nB\nC\nD\ne");
		expect(vm.rows).toHaveLength(7);
	});
});

describe("what is picked to comment on (#444)", () => {
	it("gives each line the side and number a comment on it is anchored to, a removed line in unified on the old side", () => {
		const rows = toUnifiedRows(hunk, "f#0");
		expect(
			rows.map((r) => (r.layout === "unified" ? [r.cell.ref.side, r.cell.ref.line] : [])),
		).toEqual([
			["new", 14],
			["old", 15],
			["old", 16],
			["new", 15],
			["new", 16],
			["new", 17],
			["new", 18],
		]);
	});

	it("gives split cells the number of their own side", () => {
		const [context, removed] = toSplitRows(hunk, "f#0");
		expect(context?.layout === "split" && [context.left?.ref, context.right?.ref]).toEqual([
			{ side: "old", line: 14 },
			{ side: "new", line: 14 },
		]);
		expect(removed?.layout === "split" && [removed.left?.ref, removed.right?.ref]).toEqual([
			{ side: "old", line: 15 },
			{ side: "new", line: 15 },
		]);
	});

	it("marks the lines and the hunk the selection says", () => {
		const view = toHunkViewModel(hunk, "f#0", "unified", false, {
			hunk: true,
			lines: (ref) => ref.side === "new" && ref.line >= 15 && ref.line <= 16,
		});
		expect(view.selected).toBe(true);
		expect(view.id).toBe("-14,4+14,5");
		expect(
			view.rows.flatMap((r) => (r.layout === "unified" && r.cell.selected ? [r.cell.text] : [])),
		).toEqual(["B", "C"]);
		expect(toHunkViewModel(hunk, "f#0", "unified", false).selected).toBe(false);
	});
});

describe("hunkOfLine", () => {
	const file = {
		path: "a.ts",
		oldPath: null,
		status: "modified",
		additions: 0,
		deletions: 0,
		collapsed: null,
		hunks: [hunk, { ...hunk, oldStart: 40, newStart: 41, lines: [line(" ", "z", 40, 41)] }],
	} as const;

	it("finds the hunk a line or a hunk id is in, and nothing for what the diff doesn't show", () => {
		expect(hunkOfLine(file, "R41")).toBe(1);
		expect(hunkOfLine(file, "L16")).toBe(0);
		expect(hunkOfLine(file, "@-14,4+14,5")).toBe(0);
		expect(hunkOfLine(file, "R999")).toBeUndefined();
		expect(hunkOfLine(file, undefined)).toBeUndefined();
		expect(hunkOfLine(undefined, "R1")).toBeUndefined();
	});
});
