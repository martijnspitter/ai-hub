import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import type { DiffDocument } from "@/features/diff-code";
import { diffLoaded, diffReadFailed, diffsReducer } from "../diffs.slice";

const document: DiffDocument = {
	title: "A change",
	source: { kind: "worktree", repo: "acme/web-app", worktree: null, pr: null },
	base: { ref: "main", sha: null },
	head: { ref: "agent/x", sha: null, dirty: true },
	stats: { files: 0, additions: 0, deletions: 0, collapsed: 0 },
	files: [],
	omitted: null,
};

describe("diffs slice", () => {
	it("keeps the documents read by artifact id, and a later read clears an earlier failure", () => {
		const failed = diffsReducer(
			undefined,
			diffReadFailed({ id: "art_1", code: "artifact_not_found" }),
		);
		expect(failed.failures).toEqual({ art_1: "artifact_not_found" });

		const loaded = diffsReducer(failed, diffLoaded({ id: "art_1", document }));
		expect(loaded.byId).toEqual({ art_1: document });
		expect(loaded.failures).toEqual({});
	});

	it("forgets everything on sign-out", () => {
		const loaded = diffsReducer(undefined, diffLoaded({ id: "art_1", document }));
		expect(diffsReducer(loaded, signedOut())).toEqual({ byId: {}, failures: {} });
	});
});
