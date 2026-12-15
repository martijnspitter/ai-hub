import { describe, expect, it } from "vitest";
import type { ResultFinding } from "../../types/command-result.types";
import { diffCounts, toDiffRows, withFindings } from "../diff-rows.mapper";

const hunk = `diff --git a/x.ts b/x.ts
--- a/x.ts
+++ b/x.ts
@@ -10,3 +10,4 @@ function f() {
 keep
-old
+new
+more
 end`;

const finding = (line: number, path = "x.ts"): ResultFinding => ({
	key: `f${line}`,
	severity: "low",
	severityLabel: "Low",
	severityTone: "neutral",
	location: `${path}:${line}`,
	path,
	line,
	title: "t",
	note: "n",
	excerpt: null,
	quote: "",
});

const numbers = (rows: ReturnType<typeof toDiffRows>) =>
	rows.map((row) => [row.kind, row.oldLine, row.newLine, row.text]);

describe("toDiffRows", () => {
	it("numbers each line on the old and the new side from the hunk header, and skips the file headers", () => {
		expect(numbers(toDiffRows(hunk))).toEqual([
			["hunk", null, null, "@@ -10,3 +10,4 @@ function f() {"],
			["context", 10, 10, "keep"],
			["removed", 11, null, "old"],
			["added", null, 11, "new"],
			["added", null, 12, "more"],
			["context", 12, 13, "end"],
		]);
	});

	it("starts again at each hunk", () => {
		const rows = toDiffRows("@@ -1 +1 @@\n a\n@@ -40,2 +41,2 @@\n b");
		expect(numbers(rows).filter(([kind]) => kind === "context")).toEqual([
			["context", 1, 1, "a"],
			["context", 40, 41, "b"],
		]);
	});

	it("counts the lines it adds and removes", () => {
		expect(diffCounts(toDiffRows(hunk))).toEqual({ added: 2, removed: 1 });
	});
});

describe("withFindings", () => {
	it("puts a finding of the file under its line on the new side, never on a removed line", () => {
		const rows = withFindings(toDiffRows(hunk), "x.ts", [
			finding(11),
			finding(11, "y.ts"),
			finding(99),
		]);
		expect(rows.map((row) => [row.text, row.findings.map((f) => f.key)])).toEqual([
			["@@ -10,3 +10,4 @@ function f() {", []],
			["keep", []],
			["old", []],
			["new", ["f11"]],
			["more", []],
			["end", []],
		]);
	});
});
