// The model of a diff's code (#443): the lines of a hunk as the hub stores them, and the rows the view draws from them.

/** One line of a hunk: its kind, the line number on the old and the new side (a side it is not on has none) and its text. */
export interface DiffLine {
	readonly kind: " " | "+" | "-";
	readonly oldNumber: number | null;
	readonly newNumber: number | null;
	readonly text: string;
}

export interface DiffHunk {
	readonly oldStart: number;
	readonly oldLines: number;
	readonly newStart: number;
	readonly newLines: number;
	/** What follows `@@` in the hunk header: the function or section the hunk is in; may be empty. */
	readonly header: string;
	readonly lines: readonly DiffLine[];
}

/** `unified`: one column of lines. `split`: the old side beside the new. */
export type DiffMode = "unified" | "split";

/** A line of a file by the number it has on one side: what a comment is anchored to (#444). */
export interface DiffLineRef {
	readonly side: "old" | "new";
	readonly line: number;
}

/** One cell of a row: a line with its number, its sign and the index of its line in the hunk (where its tokens are). */
export interface DiffCellViewModel {
	readonly kind: "added" | "removed" | "context";
	readonly number: number | null;
	/** `+`, `−` (a real minus) or empty: the sign column, so a line is never told apart by colour alone. */
	readonly sign: "+" | "−" | "";
	readonly text: string;
	readonly lineIndex: number;
	/** The line a comment on this cell is about: its number on the side the cell shows (a removed line is on the old side). */
	readonly ref: DiffLineRef;
	/** The cell is in the selection (a line or range chosen to be commented on). */
	readonly selected: boolean;
}

/** A row of a hunk: unified shows one cell with both numbers; split shows the two sides (a missing side is blank). */
export type DiffRowViewModel =
	| {
			readonly layout: "unified";
			readonly key: string;
			readonly oldNumber: number | null;
			readonly cell: DiffCellViewModel;
	  }
	| {
			readonly layout: "split";
			readonly key: string;
			readonly left: DiffCellViewModel | null;
			readonly right: DiffCellViewModel | null;
	  };

export interface DiffHunkViewModel {
	readonly key: string;
	/** `@@ −14,9 +14,17 @@ export async function runExport(job)`. */
	readonly header: string;
	/** The hunk as an anchor names it: `-14,9+14,17`, the numbers of its header. */
	readonly id: string;
	/** The keyboard is on this hunk (`?hunk=`). */
	readonly current: boolean;
	/** The hunk header is the selection (a comment on the whole hunk). */
	readonly selected: boolean;
	readonly rows: readonly DiffRowViewModel[];
	/** The hunk's lines in order, for highlighting them as code. */
	readonly code: string;
}

/** A line of words and a link above a diff's stream: the offer of a newer version (#445) and the files a pull request has that aren't listed. */
export interface DiffBannerViewModel {
	readonly text: string;
	readonly linkLabel: string;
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
