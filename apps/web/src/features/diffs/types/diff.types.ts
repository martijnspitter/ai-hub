// The diff view's model (#443, ADR-0036, docs/design/diff-view.md §4): the stored document an artifact of kind `diff`
// holds, what a view keeps locally, and the view models. The document is read as JSON from the artifact's content.

import type { DiffHunk, DiffHunkViewModel, DiffMode } from "@/features/diff-code";
import type { DiffSearch } from "@/shared/lib/panel";
export type DiffFileStatus = "added" | "modified" | "deleted" | "renamed";

/** Why a file's hunks are not shown by default. `withheld` (a secret was detected) can never be shown. */
export type DiffCollapseReason =
	| "generated"
	| "lockfile"
	| "binary"
	| "large"
	| "excluded"
	| "withheld";

export interface DiffFile {
	readonly path: string;
	readonly oldPath: string | null;
	readonly status: DiffFileStatus;
	readonly binary: boolean;
	/** The grammar's name as the author gave it (`typescript`); null when unknown. */
	readonly language: string | null;
	readonly additions: number;
	readonly deletions: number;
	/** Set when the file is collapsed by rule; its hunks may be empty (the content was not stored). */
	readonly collapsed: { readonly reason: DiffCollapseReason; readonly lines: number | null } | null;
	/** A binary file's size before and after, in bytes. */
	readonly size: { readonly old: number | null; readonly new: number | null } | null;
	readonly hunks: readonly DiffHunk[];
}

export type DiffSourceKind = "pr" | "commit" | "worktree" | "range" | "proposal";

export interface DiffDocument {
	readonly id: string;
	readonly threadId: string;
	readonly supersedes: string | null;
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

/** A diff as the app keeps it: its document and where it stands in its chain of versions. */
export interface DiffRecord {
	readonly document: DiffDocument;
	/** The ids of its versions, oldest first, itself included. */
	readonly versions: readonly string[];
	readonly author: { readonly id: string; readonly displayName: string };
	readonly createdAt: string;
}

/** A read of a diff the hub refused, with the problem code it gave. */
export interface DiffReadFailure {
	readonly id: string;
	readonly code: string;
}

/** What a person did to one diff in this browser, by diff id (viewing marks are local until the hub keeps them). */
export interface DiffViewState {
	/** Paths marked viewed: folded in the stream, ticked in the tree. */
	readonly viewed: readonly string[];
	/** Collapsed files shown anyway. */
	readonly shown: readonly string[];
}

export const initialDiffView: DiffViewState = { viewed: [], shown: [] };

/** The `change_diff_view` payload: one change to one diff's local state. */
type DiffViewChange =
	| { readonly kind: "toggleViewed"; readonly path: string }
	| { readonly kind: "show"; readonly path: string };

export interface DiffViewChangePayload {
	readonly diffId: string;
	readonly change: DiffViewChange;
}

/** Where a diff is drawn: beside its thread (`?panel=diff:`) or full width on its own page. */
export type DiffSurface = "panel" | "page";

/** Which diff, where it is drawn and what the URL says about where the person is in it. */
export interface DiffInput {
	readonly surface: DiffSurface;
	readonly threadId: string;
	/** The thread's own path, where the panel opens; empty on the page. */
	readonly threadPath: string;
	readonly diffId: string;
	readonly search: DiffSearch;
}

// --- View models ---------------------------------------------------------------------------------------------------

/** A file in the stream. */
export interface DiffFileViewModel {
	readonly key: string;
	readonly path: string;
	/** `src/jobs/` and `export-job.ts`, so the name can be set apart from the folders. */
	readonly title: string;
	/** `A`, `M`, `D` or `R`, with its word for assistive technology. */
	readonly status: { readonly letter: string; readonly label: string };
	/** "renamed from old/path.ts"; empty unless renamed. */
	readonly renamedFrom: string;
	readonly additions: string;
	readonly deletions: string;
	readonly current: boolean;
	/** The stream scrolls here: the file the URL names. */
	readonly scrollTo: boolean;
	readonly viewed: boolean;
	readonly viewedLabel: string;
	/** The grammar to highlight with; null for plain text. */
	readonly language: string | null;
	/** Collapsed by rule (and not shown anyway): the note stands in for the hunks. */
	readonly note: DiffNoteViewModel | null;
	/** The hunks, drawn unless the file is viewed (folded) or collapsed. */
	readonly hunks: readonly DiffHunkViewModel[];
	/** The pixels the file's rows take: the stream reserves them until the rows are drawn (windowing by file). */
	readonly height: number;
	/** Drawn at once instead of when it scrolls near: the file the person is on, and the first. */
	readonly eager: boolean;
	readonly href: string;
}

export interface DiffNoteViewModel {
	/** "Lock file · 800 lines not shown". */
	readonly text: string;
	/** Whether "Show anyway" has anything to show. */
	readonly canShow: boolean;
}

export type DiffTreeRowViewModel =
	| { readonly kind: "dir"; readonly key: string; readonly name: string; readonly depth: number }
	| {
			readonly kind: "file";
			readonly key: string;
			readonly name: string;
			readonly depth: number;
			readonly status: { readonly letter: string; readonly label: string };
			readonly additions: string;
			readonly deletions: string;
			readonly current: boolean;
			readonly viewed: boolean;
			readonly href: string;
	  };

interface DiffLinkViewModel {
	readonly id: string;
	readonly label: string;
	readonly href: string;
	readonly current: boolean;
}

export interface DiffViewModel {
	readonly state: "loading" | "failed" | "ready";
	/** Why a `failed` view failed, in words; empty otherwise. */
	readonly failure: string;
	readonly title: string;
	readonly repo: string;
	/** "worktree", "commit", "pull request"… */
	readonly source: string;
	/** "main@4e1c9d2 → agent/export-retry (uncommitted)". */
	readonly range: string;
	/** "6 files · +451 −392". */
	readonly stats: string;
	/** "v2 of 2"; empty without versions. */
	readonly versionLabel: string;
	readonly versions: readonly DiffLinkViewModel[];
	/** "Viewed 2/6". */
	readonly viewedLabel: string;
	/** The mode drawn: what was asked for, unless the width forces unified. */
	readonly mode: DiffMode;
	/** Split was asked for and there is no room: says so, empty otherwise. */
	readonly modeNote: string;
	/** A phone: one column, the tree folded into the file switcher. */
	readonly narrow: boolean;
	/** Whether the Unified/Split choice is offered at all (the panel is too narrow for split). */
	readonly canSplit: boolean;
	readonly current: string | null;
	/** Where the thread is, for the back link of the full page; null in the panel. */
	readonly threadHref: string | null;
	/** The same diff at full width (from the panel); null on the full page. */
	readonly fullWidthHref: string | null;
	/** The thread without the panel; null on the full page. */
	readonly closeHref: string | null;
	readonly tree: readonly DiffTreeRowViewModel[];
	/** The tree's "Collapsed · 2" section: its rows (files that are collapsed by rule). */
	readonly collapsedTree: readonly DiffTreeRowViewModel[];
	readonly treeTitle: string;
	readonly collapsedTitle: string;
	readonly files: readonly DiffFileViewModel[];
	/** The files collapsed by rule, as notes after the stream. */
	readonly collapsedFiles: readonly DiffFileViewModel[];
	/** The file chips of the panel's switcher: the stream's files and the collapsed ones. */
	readonly switcher: readonly {
		readonly key: string;
		readonly label: string;
		readonly href: string;
		readonly current: boolean;
	}[];
}

/** What the view's controls call. */
export interface DiffViewHandlers {
	readonly onToggleMode: () => void;
	readonly onToggleViewed: (path: string) => void;
	readonly onShowAnyway: (path: string) => void;
}
