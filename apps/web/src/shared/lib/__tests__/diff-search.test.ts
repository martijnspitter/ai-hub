import { describe, expect, it } from "vitest";
import { diffSearch, panelValue, parsePanel, withDiffSearch } from "../panel";

describe("a diff in the URL", () => {
	it("names the panel", () => {
		expect(panelValue.diff("art_1")).toBe("diff:art_1");
		expect(parsePanel("diff:art_1")).toEqual({ kind: "diff", diffId: "art_1" });
		expect(parsePanel("diff:")).toBeNull();
	});

	it("keeps a usable file, hunk and mode and drops the rest", () => {
		expect(diffSearch({ file: "src/a.ts", hunk: "2", mode: "split" })).toEqual({
			file: "src/a.ts",
			hunk: 2,
			mode: "split",
		});
		expect(diffSearch({ file: "", hunk: "-1", mode: "wide" })).toEqual({});
		expect(diffSearch({ hunk: 0 })).toEqual({ hunk: 0 });
		expect(diffSearch({ hunk: "x" })).toEqual({});
	});

	it("sets and clears the parameters, keeping the others", () => {
		expect(withDiffSearch("/t?panel=diff%3Aa", { file: "a b.ts", hunk: 1 })).toBe(
			"/t?panel=diff%3Aa&file=a+b.ts&hunk=1",
		);
		expect(withDiffSearch("/t?panel=diff%3Aa&file=x&hunk=3&mode=split", { mode: "unified" })).toBe(
			"/t?panel=diff%3Aa&mode=unified",
		);
		expect(withDiffSearch("/t?file=x", {})).toBe("/t");
	});
});
