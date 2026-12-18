import { describe, expect, it } from "vitest";
import { fixtureDiffs } from "../../adapters/diff-fixtures";
import { toDiffDocument } from "../diff-document.mapper";

const wire = (over: Record<string, unknown> = {}) => ({
	type: "diff",
	version: 1,
	id: "art_1",
	thread_id: "thr_1",
	title: "A change",
	supersedes: null,
	source: {
		kind: "worktree",
		repo: "acme/web-app",
		worktree: "agent/x",
		pr: null,
		proposal: false,
	},
	base: { ref: "main", sha: "4e1c9d2" },
	head: { ref: "agent/x", sha: null, dirty: true },
	stats: { files: 1, additions: 1, deletions: 1, collapsed: 0 },
	files: [
		{
			path: "a.ts",
			old_path: null,
			status: "modified",
			binary: false,
			language: "typescript",
			additions: 1,
			deletions: 1,
			collapsed: null,
			hunks: [
				{
					old_start: 1,
					old_lines: 2,
					new_start: 1,
					new_lines: 2,
					header: "f()",
					lines: [
						{ t: " ", o: 1, n: 1, s: "x" },
						{ t: "-", o: 2, s: "old" },
						{ t: "+", n: 2, s: "new" },
					],
				},
			],
		},
	],
	...over,
});

describe("toDiffDocument", () => {
	it("reads the stored shape: short line keys, snake_case, a head that is the working tree", () => {
		const doc = toDiffDocument(wire());
		expect(doc).toMatchObject({
			id: "art_1",
			threadId: "thr_1",
			head: { ref: "agent/x", sha: null, dirty: true },
			stats: { files: 1, additions: 1, deletions: 1, collapsed: 0 },
		});
		expect(doc?.files[0]?.hunks[0]?.lines).toEqual([
			{ kind: " ", oldNumber: 1, newNumber: 1, text: "x" },
			{ kind: "-", oldNumber: 2, newNumber: null, text: "old" },
			{ kind: "+", oldNumber: null, newNumber: 2, text: "new" },
		]);
	});

	it("reads a collapsed binary file without hunks", () => {
		const file = {
			path: "logo.png",
			status: "modified",
			binary: true,
			collapsed: { reason: "binary" },
			size: { old: 4096, new: 5120 },
			hunks: [],
		};
		const doc = toDiffDocument(wire({ files: [file] }));
		expect(doc?.files[0]).toMatchObject({
			binary: true,
			collapsed: { reason: "binary", lines: null },
			size: { old: 4096, new: 5120 },
			hunks: [],
		});
	});

	it("refuses a shape it doesn't know rather than drawing it wrongly", () => {
		expect(toDiffDocument({ ...wire(), version: 2 })).toBeNull();
		expect(toDiffDocument(wire({ source: { kind: "carrier-pigeon" } }))).toBeNull();
		const unknownLine = wire();
		unknownLine.files[0]?.hunks[0]?.lines.push({ t: "~", s: "?" } as never);
		expect(toDiffDocument(unknownLine)).toBeNull();
		expect(toDiffDocument("diff")).toBeNull();
	});
});

describe("the stand-in's fixtures", () => {
	it("are all valid documents, and the large one has 30 files with collapsed ones, a rename and a binary", () => {
		for (const { wire: fixture } of fixtureDiffs) {
			expect(toDiffDocument(fixture), String(fixture.id)).not.toBeNull();
		}
		const large = fixtureDiffs
			.map((f) => toDiffDocument(f.wire))
			.find((d) => d?.files.length === 30);
		expect(large?.files.some((f) => f.status === "renamed")).toBe(true);
		expect(large?.files.some((f) => f.binary)).toBe(true);
		expect(
			large?.files
				.filter((f) => f.collapsed)
				.map((f) => f.collapsed?.reason)
				.sort(),
		).toEqual(["binary", "excluded", "generated", "large", "lockfile"]);
	});
});
