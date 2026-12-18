// The content of a diff artifact (`DiffContentV1`, ADR-0036), as the app keeps it: what the author posted, never what
// the artifact's metadata says (its id, thread and chain are `get_artifact`'s).

import type { DiffHunk } from "./diff-code.types";

export type DiffFileStatus = "added" | "modified" | "deleted" | "renamed";

/** Why a file's hunks are not shown by default (`other`: a reason a newer hub adds, which this one can't name). */
export type DiffCollapseReason = "generated" | "lock" | "binary" | "large" | "excluded" | "other";

export interface DiffFile {
	readonly path: string;
	readonly oldPath: string | null;
	readonly status: DiffFileStatus;
	readonly additions: number;
	readonly deletions: number;
	/** Set when the file is collapsed by rule; its hunks are empty (the hub keeps none of a collapsed file). */
	readonly collapsed: { readonly reason: DiffCollapseReason; readonly lines: number | null } | null;
	readonly hunks: readonly DiffHunk[];
}

/** Where a diff was computed from (`other`: a kind a newer hub adds, which this one can't name). */
export type DiffSourceKind = "pr" | "commit" | "worktree" | "range" | "other";

/** The content of a diff artifact: what the author posted, never what the artifact's metadata says. */
export interface DiffDocument {
	readonly title: string;
	readonly source: {
		readonly kind: DiffSourceKind;
		readonly repo: string;
		readonly worktree: string | null;
		readonly pr: number | null;
	};
	readonly base: { readonly ref: string; readonly sha: string | null };
	readonly head: {
		readonly ref: string;
		readonly sha: string | null;
		/** The head is the working tree, not a commit. */
		readonly dirty: boolean;
	};
	readonly stats: {
		readonly files: number;
		readonly additions: number;
		readonly deletions: number;
		readonly collapsed: number;
	};
	readonly files: readonly DiffFile[];
}
