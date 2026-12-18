import type { DiffDocument, DiffFile, DiffRecord } from "./diff.types";

/** Sample files for the tests: a modified file with one hunk of `lines` context lines and one change at its end. */
export function file(path: string, extra: Partial<DiffFile> = {}, lines = 6): DiffFile {
	const line = (kind: " " | "+" | "-", o: number | null, n: number | null, text: string) => ({
		kind,
		oldNumber: o,
		newNumber: n,
		text,
	});
	const context = Array.from({ length: lines }, (_, i) => line(" ", i + 1, i + 1, `line ${i + 1}`));
	const hunk = {
		oldStart: 1,
		oldLines: lines + 1,
		newStart: 1,
		newLines: lines + 1,
		header: "",
		lines: [...context, line("-", lines + 1, null, "old"), line("+", null, lines + 1, "new")],
	};
	return {
		path,
		oldPath: null,
		status: "modified",
		binary: false,
		language: "typescript",
		additions: 1,
		deletions: 1,
		collapsed: null,
		size: null,
		hunks: [hunk],
		...extra,
	};
}

export function record(
	files: readonly DiffFile[],
	versions: readonly string[] = ["art_2"],
): DiffRecord {
	const document: DiffDocument = {
		id: versions.at(-1) ?? "art_2",
		threadId: "thr_1",
		supersedes: null,
		title: "Retry with capped backoff",
		source: { kind: "worktree", repo: "acme/web-app", worktree: "agent/x", pr: null },
		base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
		head: { ref: "agent/x", sha: null, dirty: true },
		stats: { files: files.length, additions: 12, deletions: 3, collapsed: 0 },
		files,
	};
	return {
		document,
		versions,
		author: { id: "usr_1", displayName: "Anna's agent" },
		createdAt: "2026-12-18T10:41:00Z",
	};
}

export const lockfile = file("pnpm-lock.yaml", { collapsed: { reason: "lockfile", lines: 800 } });
export const binary = file("assets/logo.png", {
	binary: true,
	hunks: [],
	collapsed: { reason: "binary", lines: null },
	size: { old: 4096, new: 5120 },
});
