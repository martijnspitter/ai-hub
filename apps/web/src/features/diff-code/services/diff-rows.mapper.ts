import type {
	DiffCellViewModel,
	DiffHunk,
	DiffHunkViewModel,
	DiffLine,
	DiffLineRef,
	DiffMode,
	DiffRowViewModel,
} from "../types/diff-code.types";
import type { DiffFile as DiffDocumentFile } from "../types/diff-document.types";

/** What of a hunk is selected: the whole hunk (its header), or the lines `lines` says. Nothing by default. */
export interface DiffHunkSelection {
	readonly hunk: boolean;
	readonly lines: (ref: DiffLineRef) => boolean;
}

const nothingSelected: DiffHunkSelection = { hunk: false, lines: () => false };

/**
 * One cell. `side` is the side whose number it shows; `anchorSide` the side a comment on it is anchored to: in unified a
 * removed line shows no new number but is a line of the old file.
 */
function cell(
	line: DiffLine,
	lineIndex: number,
	side: "old" | "new",
	selection: DiffHunkSelection,
	anchorSide: "old" | "new" = side,
): DiffCellViewModel {
	const ref: DiffLineRef = {
		side: anchorSide,
		line: (anchorSide === "old" ? line.oldNumber : line.newNumber) ?? 0,
	};
	return {
		kind: line.kind === "+" ? "added" : line.kind === "-" ? "removed" : "context",
		number: side === "old" ? line.oldNumber : line.newNumber,
		sign: line.kind === "+" ? "+" : line.kind === "-" ? "−" : "",
		text: line.text,
		lineIndex,
		ref,
		selected: selection.lines(ref),
	};
}

/** A hunk's lines one under the other: the old number, then the new one in the cell. */
export function toUnifiedRows(
	hunk: DiffHunk,
	key: string,
	selection: DiffHunkSelection = nothingSelected,
): readonly DiffRowViewModel[] {
	return hunk.lines.map((line, index) => ({
		layout: "unified",
		key: `${key}:${index}`,
		oldNumber: line.oldNumber,
		cell: cell(line, index, "new", selection, line.kind === "-" ? "old" : "new"),
	}));
}

/** A hunk's lines in two columns: context on both sides, a block of removed lines beside the block of added ones. */
export function toSplitRows(
	hunk: DiffHunk,
	key: string,
	selection: DiffHunkSelection = nothingSelected,
): readonly DiffRowViewModel[] {
	const rows: DiffRowViewModel[] = [];
	let removed: number[] = [];
	let added: number[] = [];
	const flush = () => {
		for (let i = 0; i < Math.max(removed.length, added.length); i++) {
			const left = removed[i];
			const right = added[i];
			rows.push({
				layout: "split",
				key: `${key}:${rows.length}`,
				left:
					left === undefined ? null : cell(hunk.lines[left] as DiffLine, left, "old", selection),
				right:
					right === undefined ? null : cell(hunk.lines[right] as DiffLine, right, "new", selection),
			});
		}
		removed = [];
		added = [];
	};
	hunk.lines.forEach((line, index) => {
		if (line.kind === "-") {
			if (added.length > 0) {
				flush();
			}
			removed.push(index);
		} else if (line.kind === "+") {
			added.push(index);
		} else {
			flush();
			rows.push({
				layout: "split",
				key: `${key}:${rows.length}`,
				left: cell(line, index, "old", selection),
				right: cell(line, index, "new", selection),
			});
		}
	});
	flush();
	return rows;
}

/** The hunk as an anchor names it (`DiffAnchor.hunk`): `-14,9+14,17`, the numbers of its header. */
export function hunkId(hunk: DiffHunk): string {
	return `-${hunk.oldStart},${hunk.oldLines}+${hunk.newStart},${hunk.newLines}`;
}

/** `@@ −14,9 +14,17 @@ export async function runExport(job)`, with real minus signs. */
export function hunkHeader(hunk: DiffHunk): string {
	const range = `−${hunk.oldStart},${hunk.oldLines} +${hunk.newStart},${hunk.newLines}`;
	return hunk.header === "" ? `@@ ${range} @@` : `@@ ${range} @@ ${hunk.header}`;
}

export function toHunkViewModel(
	hunk: DiffHunk,
	key: string,
	mode: DiffMode,
	current: boolean,
	selection: DiffHunkSelection = nothingSelected,
): DiffHunkViewModel {
	return {
		key,
		header: hunkHeader(hunk),
		id: hunkId(hunk),
		current,
		selected: selection.hunk,
		rows:
			mode === "split" ? toSplitRows(hunk, key, selection) : toUnifiedRows(hunk, key, selection),
		code: hunk.lines.map((line) => line.text).join("\n"),
	};
}

/** One row of code takes this many pixels (`h-5`); rows never wrap, so a file's height is known before it is drawn. */
const rowHeight = 20;
/** The `@@` line above each hunk (`h-6`). */
const hunkHeaderHeight = 24;

/** The pixels a file's hunks take, so the stream can reserve them before the rows are drawn. */
export function hunksHeight(hunks: readonly DiffHunk[], mode: DiffMode): number {
	return hunks.reduce(
		(sum, hunk) =>
			sum +
			hunkHeaderHeight +
			(mode === "split" ? toSplitRows(hunk, "").length : hunk.lines.length) * rowHeight,
		0,
	);
}

/** The hunk of `file` a `?line=` names (`R9`, `L9`, `@-14,9+14,17`): the one the keyboard is put on. */
export function hunkOfLine(
	file: DiffDocumentFile | undefined,
	line: string | undefined,
): number | undefined {
	if (!file || line === undefined) {
		return undefined;
	}
	const index = line.startsWith("@")
		? file.hunks.findIndex((hunk) => hunkId(hunk) === line.slice(1))
		: file.hunks.findIndex((hunk) =>
				hunk.lines.some(
					(row) => (line.startsWith("L") ? row.oldNumber : row.newNumber) === Number(line.slice(1)),
				),
			);
	return index < 0 ? undefined : index;
}
