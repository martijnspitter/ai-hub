import { describe, expect, it } from "vitest";
import { hunkKey, lineKey } from "../../types/place-keys";
import {
	isHunkSelected,
	isLineSelected,
	lineParamOf,
	placeLabel,
	selectionKey,
	selectionLabel,
} from "../anchor.mapper";

const range = {
	kind: "lines",
	path: "a.ts",
	hunk: "-1,5+1,6",
	side: "new",
	from: 12,
	to: 9,
} as const;

describe("anchor mapper", () => {
	it("places a range under its last line and a hunk under its @@ line", () => {
		expect(selectionKey(range)).toBe(lineKey("a.ts", "new", 12));
		expect(selectionKey({ kind: "hunk", path: "a.ts", hunk: "-1,5+1,6" })).toBe(
			hunkKey("a.ts", "-1,5+1,6"),
		);
	});

	it("knows which lines and hunk are picked, on their side of their file only", () => {
		expect(isLineSelected(range, "a.ts", { side: "new", line: 10 })).toBe(true);
		expect(isLineSelected(range, "a.ts", { side: "new", line: 13 })).toBe(false);
		expect(isLineSelected(range, "a.ts", { side: "old", line: 10 })).toBe(false);
		expect(isLineSelected(range, "b.ts", { side: "new", line: 10 })).toBe(false);
		expect(isLineSelected(null, "a.ts", { side: "new", line: 10 })).toBe(false);
		const hunk = { kind: "hunk", path: "a.ts", hunk: "-1,5+1,6" } as const;
		expect(isHunkSelected(hunk, "a.ts", "-1,5+1,6")).toBe(true);
		expect(isHunkSelected(hunk, "a.ts", "-9,5+9,6")).toBe(false);
		expect(isHunkSelected(range, "a.ts", "-1,5+1,6")).toBe(false);
	});

	it("says in words what is picked", () => {
		expect(selectionLabel(range)).toBe("Lines 9–12");
		expect(selectionLabel({ ...range, from: 9, to: 9 })).toBe("Line 9");
		expect(selectionLabel({ ...range, side: "old" })).toBe("Lines 9–12 (before)");
		expect(placeLabel({ hunk: "-14,9+14,17" })).toBe("Hunk −14,9 +14,17");
		expect(placeLabel({ side: "new", line: 9, end_line: 9 })).toBe("Line 9");
	});

	it("gives the text form `?line=` takes", () => {
		expect(lineParamOf({ side: "new", line: 9 })).toBe("R9");
		expect(lineParamOf({ side: "old", line: 9 })).toBe("L9");
		expect(lineParamOf({ hunk: "-14,9+14,17" })).toBe("@-14,9+14,17");
		expect(lineParamOf({})).toBeUndefined();
	});
});
