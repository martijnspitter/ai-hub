import type { DiffDocument, DiffFile } from "@/features/diff-code";
import type { DiffRecord } from "./diff.types";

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
		additions: 1,
		deletions: 1,
		collapsed: null,
		hunks: [hunk],
		...extra,
	};
}

export function record(
	files: readonly DiffFile[],
	versions: readonly string[] = ["art_2"],
): DiffRecord {
	const document: DiffDocument = {
		title: "Retry with capped backoff",
		source: { kind: "worktree", repo: "acme/web-app", worktree: "agent/x", pr: null },
		base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
		head: { ref: "agent/x", sha: null, dirty: true },
		stats: { files: files.length, additions: 12, deletions: 3, collapsed: 0 },
		files,
		omitted: null,
	};
	return { id: versions.at(-1) ?? "art_2", author: "Anna's agent", document, versions };
}

export const lockfile = file("pnpm-lock.yaml", {
	collapsed: { reason: "lock", lines: 800, url: null },
});
export const binary = file("assets/logo.png", {
	hunks: [],
	collapsed: { reason: "binary", lines: null, url: null },
});
