// Where comments sit in a diff (#444): the keys of `DiffCommentsViewModel.at`, which the mapper writes and the view reads.

/** Where comments on a line sit: the file, the side and the line (a range sits under its last line). */
export function lineKey(path: string, side: "old" | "new", line: number): string {
	return `${path}|${side}|${line}`;
}

/** Where comments on a hunk sit: under its `@@` line. */
export function hunkKey(path: string, hunk: string): string {
	return `${path}|@${hunk}`;
}
