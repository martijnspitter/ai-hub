import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import type { DiffRecord } from "../../types/diff.types";
import { diffLoaded, diffReadFailed, diffsReducer } from "../diffs.slice";

const record = (id: string): DiffRecord => ({
	document: {
		id,
		threadId: "thr_1",
		supersedes: null,
		title: "A change",
		source: { kind: "worktree", repo: "acme/web-app", worktree: null, pr: null },
		base: { ref: "main", sha: null },
		head: { ref: "agent/x", sha: null, dirty: true },
		stats: { files: 0, additions: 0, deletions: 0, collapsed: 0 },
		files: [],
	},
	versions: [id],
	author: { id: "usr_1", displayName: "Anna's agent" },
	createdAt: "2026-12-18T10:00:00.000Z",
});

describe("diffs slice", () => {
	it("keeps what was read by id, and a later read clears an earlier failure", () => {
		const failed = diffsReducer(
			undefined,
			diffReadFailed({ id: "art_1", code: "artifact_not_found" }),
		);
		expect(failed.failures).toEqual({ art_1: "artifact_not_found" });

		const loaded = diffsReducer(failed, diffLoaded(record("art_1")));
		expect(Object.keys(loaded.byId)).toEqual(["art_1"]);
		expect(loaded.failures).toEqual({});
	});

	it("forgets everything on sign-out", () => {
		const loaded = diffsReducer(undefined, diffLoaded(record("art_1")));
		expect(diffsReducer(loaded, signedOut())).toEqual({ byId: {}, failures: {} });
	});
});
