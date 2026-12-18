import { describe, expect, it } from "vitest";
import { toDiffCardData, toDiffCardViewModel, toDiffOpenHref } from "../diff-card.mapper";

const data = {
	id: "art_diff",
	title: "Retry with capped backoff",
	source: { kind: "worktree", repo: "acme/web-app", worktree: "agent/export-retry" },
	version_number: 1,
	base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
	stats: { files: 6, additions: 451, deletions: 392, collapsed: 2 },
	files: [
		{ path: "src/jobs/export-job.ts", status: "modified", additions: 11, deletions: 3 },
		{ path: "src/jobs/retry.ts", status: "added", additions: 18, deletions: 0 },
		{
			path: "pnpm-lock.yaml",
			status: "modified",
			additions: 412,
			deletions: 388,
			collapsed: "lockfile",
		},
	],
};

describe("toDiffCardData", () => {
	it("reads the summary of a diff", () => {
		expect(toDiffCardData(data)).toMatchObject({
			id: "art_diff",
			source: "worktree",
			repo: "acme/web-app",
			version: 1,
			stats: { files: 6, additions: 451, deletions: 392, collapsed: 2 },
		});
		expect(toDiffCardData(data)?.files.map((f) => f.collapsed)).toEqual([null, null, "lockfile"]);
	});

	it("refuses what it doesn't know: no id, an unknown source or status, no files", () => {
		expect(toDiffCardData({ ...data, id: 3 })).toBeNull();
		expect(toDiffCardData({ ...data, source: { kind: "ftp" } })).toBeNull();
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
		expect(vm.version).toBe("v1");
		expect(vm.rows.map((r) => [r.status.letter, r.path, r.counts])).toEqual([
			["M", "src/jobs/export-job.ts", "+11 −3"],
			["A", "src/jobs/retry.ts", "+18 −0"],
			["M", "pnpm-lock.yaml", "collapsed"],
		]);
		expect(vm.more).toBe("+ 3 more files, 2 collapsed");
		expect(vm.summary).toBe("6 files · +451 −392 · base main@4e1c9d2");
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
