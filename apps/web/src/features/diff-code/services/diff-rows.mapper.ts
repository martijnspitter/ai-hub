import type {
	DiffCellViewModel,
	DiffHunk,
	DiffHunkViewModel,
	DiffLine,
	DiffMode,
	DiffRowViewModel,
} from "../types/diff-code.types";

function cell(line: DiffLine, lineIndex: number, side: "old" | "new"): DiffCellViewModel {
	return {
		kind: line.kind === "+" ? "added" : line.kind === "-" ? "removed" : "context",
		number: side === "old" ? line.oldNumber : line.newNumber,
		sign: line.kind === "+" ? "+" : line.kind === "-" ? "−" : "",
		text: line.text,
		lineIndex,
	};
}

/** A hunk's lines one under the other: the old number, then the new one in the cell. */
export function toUnifiedRows(hunk: DiffHunk, key: string): readonly DiffRowViewModel[] {
	return hunk.lines.map((line, index) => ({
		layout: "unified",
		key: `${key}:${index}`,
		oldNumber: line.oldNumber,
		cell: cell(line, index, "new"),
	}));
}

/** A hunk's lines in two columns: context on both sides, a block of removed lines beside the block of added ones. */
export function toSplitRows(hunk: DiffHunk, key: string): readonly DiffRowViewModel[] {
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
				left: left === undefined ? null : cell(hunk.lines[left] as DiffLine, left, "old"),
				right: right === undefined ? null : cell(hunk.lines[right] as DiffLine, right, "new"),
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
				left: cell(line, index, "old"),
				right: cell(line, index, "new"),
			});
		}
	});
	flush();
	return rows;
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
): DiffHunkViewModel {
	return {
		key,
		header: hunkHeader(hunk),
		current,
		rows: mode === "split" ? toSplitRows(hunk, key) : toUnifiedRows(hunk, key),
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
