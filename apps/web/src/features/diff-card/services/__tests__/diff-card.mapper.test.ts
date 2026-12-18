import { describe, expect, it } from "vitest";
import { toDiffCardData, toDiffCardViewModel, toDiffOpenHref } from "../diff-card.mapper";

// The spec's example of a `diff@1` card (`DiffCardV1`), as the hub's JSON has it.
const data = {
	artifact_id: "art_01jd7k6n9fexbr5q2w8y3zt4hc",
	title: "Retry with capped backoff",
	source: { kind: "worktree", repo: "acme/web-app" },
	base: { ref: "main", sha: "4e1c9d2" },
	head: { ref: "agent/export-retry", dirty: true },
	stats: { files: 6, additions: 458, deletions: 401, collapsed: 3 },
	files: [
		{ path: "src/jobs/export-job.ts", status: "M", additions: 3, deletions: 1 },
		{ path: "src/jobs/retry.ts", status: "A", additions: 3, deletions: 0 },
		{ path: "pnpm-lock.yaml", status: "M", additions: 412, deletions: 388, collapsed: "lock" },
	],
};

describe("toDiffCardData", () => {
	it("reads the summary of a diff", () => {
		expect(toDiffCardData(data)).toMatchObject({
			id: "art_01jd7k6n9fexbr5q2w8y3zt4hc",
			title: "Retry with capped backoff",
			source: "worktree",
			repo: "acme/web-app",
			base: { ref: "main", sha: "4e1c9d2" },
			stats: { files: 6, additions: 458, deletions: 401, collapsed: 3 },
		});
		expect(toDiffCardData(data)?.files.map((f) => [f.status, f.collapsed])).toEqual([
			["modified", null],
			["added", null],
			["modified", "lock"],
		]);
	});

	it("tolerates a kind of source or a reason a newer hub adds, and has no title without one", () => {
		const card = toDiffCardData({
			...data,
			title: undefined,
			source: { kind: "proposal" },
			files: [{ ...data.files[2], collapsed: "huge" }],
		});
		expect(card).toMatchObject({ title: "", source: "other" });
		expect(card?.files[0]?.collapsed).toBe("other");
	});

	it("refuses what it can't draw: no artifact, an unknown status, no files", () => {
		expect(toDiffCardData({ ...data, artifact_id: 3 })).toBeNull();
		expect(toDiffCardData({ ...data, files: [{ path: "a", status: "moved" }] })).toBeNull();
		expect(toDiffCardData({ ...data, files: undefined })).toBeNull();
		expect(toDiffCardData(null)).toBeNull();
	});
});

describe("toDiffOpenHref", () => {
	const where = { threadId: "thr_1", threadPath: "/channels/dev/threads/thr_1", narrow: false };

	it("opens the panel beside the thread", () => {
		expect(toDiffOpenHref({ id: "art_diff" }, where)).toBe(
			"/channels/dev/threads/thr_1?panel=diff%3Aart_diff",
		);
	});

	it("opens the full page on a phone, where a panel is too small for code", () => {
		expect(toDiffOpenHref({ id: "art_diff" }, { ...where, narrow: true })).toBe(
			"/threads/thr_1/diff/art_diff",
		);
	});
});

describe("toDiffCardViewModel", () => {
	it("lists the first files with their counts, what is more and the one-line summary", () => {
		const card = toDiffCardData(data);
		if (!card) {
			throw new Error("card");
		}
		const vm = toDiffCardViewModel(card, "/open");
		expect(vm.heading).toBe("Diff · worktree of acme/web-app");
		expect(vm.title).toBe("Retry with capped backoff");
		expect(vm.rows.map((r) => [r.status.letter, r.path, r.counts])).toEqual([
			["M", "src/jobs/export-job.ts", "+3 −1"],
			["A", "src/jobs/retry.ts", "+3 −0"],
			["M", "pnpm-lock.yaml", "collapsed"],
		]);
		expect(vm.more).toBe("+ 3 more files, 3 collapsed");
		expect(vm.summary).toBe("6 files · +458 −401 · base main@4e1c9d2");
		expect(vm.openHref).toBe("/open");
	});

	it("says nothing more when every file is listed and none collapsed", () => {
		const card = toDiffCardData({
			...data,
			stats: { files: 3, additions: 1, deletions: 1, collapsed: 0 },
		});
		if (!card) {
			throw new Error("card");
		}
		expect(toDiffCardViewModel(card, "/open").more).toBe("");
	});
});
