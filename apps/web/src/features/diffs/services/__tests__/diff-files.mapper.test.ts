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
	it("collapses a file the author collapsed, a lock, generated, large or binary one", () => {
		expect(isCollapsed(lockfile)).toBe(true);
		expect(isCollapsed(binary)).toBe(true);
		expect(isCollapsed(file("a.ts"))).toBe(false);
	});
});

describe("toNote", () => {
	it("says why and how much is hidden", () => {
		expect(toNote(lockfile)).toEqual({
			text: "Lock file · 800 lines not shown",
			tone: "quiet",
			link: null,
		});
		expect(toNote(binary)).toEqual({ text: "Binary file", tone: "quiet", link: null });
		expect(toNote(file("a.ts"))).toBeNull();
	});

	it("names a reason a newer hub adds as not shown", () => {
		const other = file("a.bin", {
			hunks: [],
			collapsed: { reason: "other", lines: null, url: null },
		});
		expect(toNote(other)).toEqual({ text: "Not shown", tone: "quiet", link: null });
	});

	it("says a withheld file held a secret, as a warning, with no rows and no link", () => {
		const withheld = file("config/prod.ts", {
			hunks: [],
			collapsed: { reason: "withheld", lines: null, url: null },
		});
		expect(toNote(withheld)).toEqual({
			text: "Withheld: a secret was detected",
			tone: "warning",
			link: null,
		});
	});

	it("links a large file fetched from GitHub to it", () => {
		const large = file("data/export.json", {
			hunks: [],
			collapsed: {
				reason: "large",
				lines: 4812,
				url: "https://github.com/acme/web-app/pull/842/files#diff-1a2b",
			},
		});
		expect(toNote(large)).toEqual({
			text: "Large file · 4812 lines not shown",
			tone: "quiet",
			link: {
				label: "View on GitHub",
				href: "https://github.com/acme/web-app/pull/842/files#diff-1a2b",
			},
		});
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
