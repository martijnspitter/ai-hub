import type {
	DiffCollapseReason,
	DiffDocument,
	DiffFileStatus,
	DiffSourceKind,
} from "@/features/diffs";

/** The `diff@1` card (docs/design/diff-view.md §4): a summary of the diff, and the way in. */
export interface DiffCardData {
	readonly id: string;
	readonly title: string;
	readonly source: DiffSourceKind;
	readonly repo: string;
	/** Its number in the chain of versions (v2 of 2: 2). */
	readonly version: number;
	readonly base: { readonly ref: string; readonly sha: string | null };
	readonly stats: DiffDocument["stats"];
	readonly files: readonly {
		readonly path: string;
		readonly status: DiffFileStatus;
		readonly additions: number;
		readonly deletions: number;
		readonly collapsed: DiffCollapseReason | null;
	}[];
}

export interface DiffCardViewModel {
	readonly id: string;
	/** "Diff · worktree of acme/web-app". */
	readonly heading: string;
	/** "v1". */
	readonly version: string;
	readonly rows: readonly {
		readonly key: string;
		readonly status: { readonly letter: string; readonly label: string };
		readonly path: string;
		readonly counts: string;
	}[];
	/** "+ 3 more files, 2 collapsed (generated)"; empty when every file is listed. */
	readonly more: string;
	/** "6 files · +451 −392 · base main@4e1c9d2". */
	readonly summary: string;
	/** The panel beside the thread, or the full page on a phone. */
	readonly openHref: string;
	readonly openLabel: string;
}
