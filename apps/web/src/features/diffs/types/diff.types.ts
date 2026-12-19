// The diff view's model (#443, ADR-0036): a diff as the view draws it (the artifact's chain and the document of its
// content, `diff-code`), what a view keeps locally, and the view models.

import type {
	DiffBannerViewModel,
	DiffDocument,
	DiffHunkViewModel,
	DiffMode,
} from "@/features/diff-code";
import type { DiffSearch } from "@/shared/lib/panel";
/** A diff as the view draws it: its artifact (`get_artifact`) and its document (`get_artifact_content`). */
export interface DiffRecord {
	readonly id: string;
	/** Who posted it, as the artifact says: a person, their agent, or the hub itself for a diff fetched from GitHub (#445). */
	readonly author: string;
	readonly document: DiffDocument;
	/** The ids of its versions, oldest first, itself included. */
	readonly versions: readonly string[];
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
}

export const initialDiffView: DiffViewState = { viewed: [] };

/** The `change_diff_view` payload: one change to one diff's local state. */
type DiffViewChange = { readonly kind: "toggleViewed"; readonly path: string };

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
	/** Collapsed by rule: the note stands in for the hunks (the hub keeps none). */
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
	/** "Lock file · 800 lines not shown"; "Withheld: a secret was detected" (#445). */
	readonly text: string;
	/** A withheld file's note is a warning; every other is quiet. */
	readonly tone: "quiet" | "warning";
	/** The file on GitHub (a fetched diff's large file, #445): an external link; null for any other note. */
	readonly link: { readonly label: string; readonly href: string } | null;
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
	/** `acme/web-app`, and `#812` after it for a pull request (#445). */
	readonly repo: string;
	/** "Posted by Anna's agent", "Posted by Hub": the artifact's author. */
	readonly author: string;
	/** "worktree", "commit", "pull request"… */
	readonly source: string;
	/** "main@4e1c9d2 → agent/export-retry (uncommitted)". */
	readonly range: string;
	/** "6 files · +451 −392". */
	readonly stats: string;
	/** "v2 of 2"; empty without versions. */
	readonly versionLabel: string;
	readonly versions: readonly DiffLinkViewModel[];
	/** A version newer than the one on screen exists (a push, #445): its link, no polling; null on the newest. */
	readonly newer: DiffBannerViewModel | null;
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
	/** "20 more files are on GitHub" with its link: a pull request of over 500 files (#445); null when every file is listed. */
	readonly omitted: DiffBannerViewModel | null;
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
}
