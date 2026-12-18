import { describe, expect, it } from "vitest";
import { binary, file, lockfile } from "../../types/diff-samples";
import {
	isCollapsed,
	signed,
	sortedFiles,
	toNote,
	toStatus,
	toTreeRows,
} from "../diff-files.mapper";

describe("sortedFiles", () => {
	it("lists folders before the files of the folder above, each by name", () => {
		const paths = sortedFiles(
			["README.md", "src/jobs/retry.ts", "docs/jobs.md", "src/jobs/export.ts", "src/index.ts"].map(
				(path) => file(path),
			),
		).map((f) => f.path);
		expect(paths).toEqual([
			"docs/jobs.md",
			"src/jobs/export.ts",
			"src/jobs/retry.ts",
			"src/index.ts",
			"README.md",
		]);
	});
});

describe("isCollapsed", () => {
	it("collapses a lock, generated or large file until it is shown anyway", () => {
		expect(isCollapsed(lockfile, [])).toBe(true);
		expect(isCollapsed(lockfile, ["pnpm-lock.yaml"])).toBe(false);
		expect(isCollapsed(file("a.ts"), [])).toBe(false);
	});

	it("keeps a file without stored content collapsed even when asked for", () => {
		expect(isCollapsed(binary, ["assets/logo.png"])).toBe(true);
	});

	it("never shows a withheld file", () => {
		const withheld = file("secret.env", { collapsed: { reason: "withheld", lines: null } });
		expect(isCollapsed(withheld, ["secret.env"])).toBe(true);
	});
});

describe("toNote", () => {
	it("says why and how much is hidden, and offers the content only when it is stored", () => {
		expect(toNote(lockfile)).toEqual({ text: "Lock file · 800 lines not shown", canShow: true });
		expect(toNote(binary)).toEqual({ text: "Binary file · 4 KB → 5 KB", canShow: false });
		expect(toNote(file("a.ts"))).toBeNull();
	});

	it("never offers a withheld file", () => {
		const withheld = file("secret.env", { collapsed: { reason: "withheld", lines: null } });
		expect(toNote(withheld)).toEqual({ text: "Withheld: a secret was detected", canShow: false });
	});
});

describe("toStatus and signed", () => {
	it("gives each status its letter and word, and counts a real minus", () => {
		expect(toStatus("renamed")).toEqual({ letter: "R", label: "Renamed" });
		expect(signed("+", 11)).toBe("+11");
		expect(signed("−", 0)).toBe("−0");
	});
});

describe("toTreeRows", () => {
	it("puts a folder row before its files and none for the top level", () => {
		const rows = toTreeRows(
			[file("README.md"), file("src/jobs/a.ts"), file("src/jobs/b.ts")],
			() => ({
				status: { letter: "M", label: "Modified" },
				additions: "+1",
				deletions: "−1",
				current: false,
				viewed: false,
				href: "",
			}),
		);
		expect(rows.map((row) => `${row.kind}:${row.name}:${row.depth}`)).toEqual([
			"file:README.md:0",
			"dir:src/jobs/:0",
			"file:a.ts:1",
			"file:b.ts:1",
		]);
	});
});
