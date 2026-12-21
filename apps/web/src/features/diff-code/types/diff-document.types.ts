// The content of a diff artifact (`DiffContentV1`, ADR-0036), as the app keeps it: what the author posted, never what
// the artifact's metadata says (its id, thread and chain are `get_artifact`'s).

import type { DiffHunk } from "./diff-code.types";

export type DiffFileStatus = "added" | "modified" | "deleted" | "renamed";

/**
 * Why a file's hunks are not shown by default (`other`: a reason a newer hub adds, which this one can't name).
 * `withheld`: the hub's secret guard found a secret in a file it fetched from GitHub (#445): path and counts stay.
 */
export type DiffCollapseReason =
	| "generated"
	| "lock"
	| "binary"
	| "large"
	| "excluded"
	| "withheld"
	| "other";

/** The collapse of one file: why, how many rows were left out when known, and the file on GitHub (a fetched diff's `large`). */
interface DiffCollapse {
	readonly reason: DiffCollapseReason;
	readonly lines: number | null;
	/** An `https://` link to the file on GitHub; null for a diff posted from a checkout, and always for `withheld`. */
	readonly url: string | null;
}

export interface DiffFile {
	readonly path: string;
	readonly oldPath: string | null;
	readonly status: DiffFileStatus;
	readonly additions: number;
	readonly deletions: number;
	/** Set when the file is collapsed by rule; its hunks are empty (the hub keeps none of a collapsed file). */
	readonly collapsed: DiffCollapse | null;
	readonly hunks: readonly DiffHunk[];
}

/** Where a diff was computed from (`compare`: what changed between two versions of another diff, #849; `other`: a kind a newer hub adds, which this one can't name). */
export type DiffSourceKind = "pr" | "commit" | "worktree" | "range" | "compare" | "other";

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
	/** Files the source has that `files` doesn't list (a pull request of over 500 files from GitHub, #445); null when all are. */
	readonly omitted: { readonly files: number; readonly url: string } | null;
}
