import { describe, expect, it } from "vitest";
import type { Message, MessageAnchor } from "@/features/channels";
import type { DiffDocument } from "@/features/diff-code";
import { initialDiffComment } from "../../types/anchored-comments.types";
import { hunkKey, lineKey } from "../../types/place-keys";
import { type DiffCommentsInput, isUnchanged, toDiffCommentsViewModel } from "../comments.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const agent = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
} as const;

const lines = (texts: readonly string[], from = 8) =>
	texts.map((text, index) => ({
		kind: "+" as const,
		oldNumber: null,
		newNumber: from + index,
		text,
	}));

function document(texts: readonly string[], path = "src/retry.ts"): DiffDocument {
	return {
		title: "Retry",
		source: { kind: "worktree", repo: "acme/web-app", worktree: null, pr: null },
		base: { ref: "main", sha: null },
		head: { ref: "x", sha: null, dirty: true },
		stats: { files: 1, additions: texts.length, deletions: 0, collapsed: 0 },
		omitted: null,
		files: [
			{
				path,
				oldPath: null,
				status: "modified",
				additions: texts.length,
				deletions: 0,
				collapsed: null,
				hunks: [
					{
						oldStart: 8,
						oldLines: 0,
						newStart: 8,
						newLines: texts.length,
						header: "",
						lines: lines(texts),
					},
				],
			},
		],
	};
}

const v1 = document(["a", "b", "c"]);
// v2 added a line above `c`'s neighbour: line 9 is now "b2", line 10 still "c".
const v2 = document(["a", "b2", "c"]);

const hunkAnchor = (hunk: string): MessageAnchor => ({
	kind: "diff",
	diff_id: "art_2",
	path: "src/retry.ts",
	hunk,
});

const anchor = (over: Partial<MessageAnchor> = {}): MessageAnchor => ({
	kind: "diff",
	diff_id: "art_2",
	path: "src/retry.ts",
	side: "new",
	line: 9,
	end_line: 9,
	...over,
});

function message(id: string, a: MessageAnchor, over: Partial<Message> = {}): Message {
	return {
		id,
		threadId: "msg_root",
		channelId: "spc_dev",
		author: anna,
		body: `body ${id}`,
		via: null,
		createdAt: `2026-12-18T10:5${id.length}:00Z`,
		version: 1,
		anchor: a,
		quote: {
			path: a.path,
			lines: [{ t: "+", n: a.line ?? 0, s: a.line === 9 ? "b" : "c" }],
		},
		...over,
	};
}

const links: DiffCommentsInput["links"] = {
	versions: [
		{ id: "art_1", label: "v1" },
		{ id: "art_2", label: "v2" },
	],
	href: (diffId, file, line) => `/d/${diffId}?file=${file}&line=${line ?? ""}`,
};

const input = (over: Partial<DiffCommentsInput>): DiffCommentsInput => ({
	diffId: "art_2",
	document: v2,
	messages: [],
	links,
	state: initialDiffComment,
	...over,
});

describe("toDiffCommentsViewModel", () => {
	it("puts the comments on this version under their line, a question and its answer in one thread, in order", () => {
		const view = toDiffCommentsViewModel(
			input({
				messages: [
					message("m1", anchor({ line: 10, end_line: 10 })),
					message("m2", anchor({ line: 10, end_line: 10 }), {
						author: agent,
						createdAt: "2026-12-18T10:59:00Z",
					}),
				],
			}),
		);
		const place = view.at[lineKey("src/retry.ts", "new", 10)];
		expect(place?.threads).toHaveLength(1);
		expect(place?.threads[0]?.label).toBe("Line 10");
		expect(place?.threads[0]?.comments.map((c) => [c.author, c.agent, c.body])).toEqual([
			["Anna", false, "body m1"],
			["Anna's agent", true, "body m2"],
		]);
	});

	it("puts a range under its last line and a hunk under its @@", () => {
		const view = toDiffCommentsViewModel(
			input({
				messages: [
					message("m1", anchor({ line: 8, end_line: 10 })),
					message("m2", hunkAnchor("-8,0+8,3")),
				],
			}),
		);
		expect(view.at[lineKey("src/retry.ts", "new", 10)]?.threads[0]?.label).toBe("Lines 8–10");
		expect(view.at[hunkKey("src/retry.ts", "-8,0+8,3")]?.threads[0]?.label).toBe("Hunk −8,0 +8,3");
	});

	it("shows a comment made on v1 as '1 comment on v1' where the line's text is the same, and lists it as outdated where it is not", () => {
		const view = toDiffCommentsViewModel(
			input({
				messages: [
					message("m1", anchor({ diff_id: "art_1", line: 10, end_line: 10 })),
					message("m2", anchor({ diff_id: "art_1", line: 9, end_line: 9 })),
				],
			}),
		);
		const same = view.at[lineKey("src/retry.ts", "new", 10)];
		expect(same?.threads).toEqual([]);
		expect(same?.older).toEqual([
			expect.objectContaining({
				text: "1 comment on v1",
				href: "/d/art_1?file=src/retry.ts&line=R10",
			}),
		]);
		expect(view.at[lineKey("src/retry.ts", "new", 9)]).toBeUndefined();
		expect(view.outdatedTitle).toBe("Outdated · 1");
		expect(view.outdated).toEqual([
			expect.objectContaining({
				where: "src/retry.ts · v1",
				href: "/d/art_1?file=src/retry.ts&line=R9",
			}),
		]);
	});

	it("counts several comments on an older version's line", () => {
		const view = toDiffCommentsViewModel(
			input({
				messages: [
					message("m1", anchor({ diff_id: "art_1", line: 10, end_line: 10 })),
					message("m22", anchor({ diff_id: "art_1", line: 10, end_line: 10 })),
				],
			}),
		);
		expect(view.at[lineKey("src/retry.ts", "new", 10)]?.older[0]?.text).toBe("2 comments on v1");
	});

	it("leaves out a deleted message, a comment on a diff outside the chain and an anchor of another kind", () => {
		const view = toDiffCommentsViewModel(
			input({
				messages: [
					message("m1", anchor({ line: 10, end_line: 10 }), { deleted: { at: "x", by: anna } }),
					message("m2", anchor({ diff_id: "art_other", line: 10, end_line: 10 })),
					message("m3", { ...anchor(), kind: "other" } as unknown as MessageAnchor),
				],
			}),
		);
		expect(view.at).toEqual({});
		expect(view.outdated).toEqual([]);
	});

	it("opens the box under the last picked line, with the words and what the hub refused", () => {
		const view = toDiffCommentsViewModel(
			input({
				state: {
					selection: {
						kind: "lines",
						path: "src/retry.ts",
						hunk: "-8,0+8,3",
						side: "new",
						from: 8,
						to: 10,
					},
					open: true,
					draft: "Why?",
					boxFocused: false,
					status: "failed",
					failure: {
						code: "anchor_line_not_in_diff",
						title: "Nope",
						hint: "Anchor a line the diff shows.",
					},
				},
			}),
		);
		const box = view.at[lineKey("src/retry.ts", "new", 10)]?.box;
		expect(box).toMatchObject({
			title: "Lines 8–10 of src/retry.ts",
			draft: "Why?",
			sending: false,
			canComment: true,
			error: "The diff doesn't show that line. Anchor a line the diff shows.",
		});
	});

	it("draws no box while it is closed", () => {
		const view = toDiffCommentsViewModel(
			input({
				state: {
					...initialDiffComment,
					selection: { kind: "hunk", path: "src/retry.ts", hunk: "-8,0+8,3" },
				},
			}),
		);
		expect(view.at).toEqual({});
	});
});

describe("isUnchanged", () => {
	const quote = (rows: { n: number; s?: string }[]) => ({
		path: "src/retry.ts",
		lines: rows.map((row) => ({ t: "+" as const, ...row })),
	});

	it("needs the same text at the same line of the same file, on the side the anchor is on", () => {
		expect(isUnchanged(anchor({ line: 10 }), quote([{ n: 10, s: "c" }]), v2)).toBe(true);
		expect(isUnchanged(anchor({ line: 9 }), quote([{ n: 9, s: "b" }]), v2)).toBe(false);
		expect(
			isUnchanged(
				anchor({ line: 10 }),
				quote([{ n: 10, s: "c" }]),
				document(["a", "b", "c"], "other.ts"),
			),
		).toBe(false);
		expect(isUnchanged(anchor({ side: "old", line: 10 }), quote([{ n: 10, s: "c" }]), v2)).toBe(
			false,
		);
	});

	it("never matches a row the hub withheld", () => {
		expect(isUnchanged(anchor({ line: 10 }), quote([{ n: 10 }]), v2)).toBe(false);
	});

	it("matches a hunk that still has the quoted rows first", () => {
		const hunk = hunkAnchor("-8,0+8,3");
		const rows = [
			{ n: 8, s: "a" },
			{ n: 9, s: "b2" },
		];
		expect(isUnchanged(hunk, quote(rows), v2)).toBe(true);
		expect(isUnchanged(hunk, quote([{ n: 9, s: "b" }]), v2)).toBe(false);
		expect(isUnchanged({ ...hunk, hunk: "-1,1+1,1" }, quote(rows), v2)).toBe(false);
	});

	it("is not the same when the file is gone from the new version", () => {
		expect(
			isUnchanged(anchor({ line: 10 }), quote([{ n: 10, s: "c" }]), { ...v2, files: [] }),
		).toBe(false);
	});
});

// v1 stays a fixture of the older version's own text.
void v1;
