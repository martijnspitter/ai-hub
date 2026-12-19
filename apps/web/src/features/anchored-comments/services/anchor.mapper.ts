import { translate } from "@/core/i18n/translate";
import type { DiffLineRef } from "@/features/diff-code";
import type { DiffSelection } from "../types/anchored-comments.types";
import { hunkKey, lineKey } from "../types/place-keys";

/** The first and the last line of a selection of lines. */
export function selectionRange(selection: Extract<DiffSelection, { kind: "lines" }>): {
	readonly first: number;
	readonly last: number;
} {
	return {
		first: Math.min(selection.from, selection.to),
		last: Math.max(selection.from, selection.to),
	};
}

/** Where the box for a selection sits. */
export function selectionKey(selection: DiffSelection): string {
	if (selection.kind === "hunk") {
		return hunkKey(selection.path, selection.hunk);
	}
	return lineKey(selection.path, selection.side, selectionRange(selection).last);
}

/** Whether `ref` of `path` is in the selection. */
export function isLineSelected(
	selection: DiffSelection | null,
	path: string,
	ref: DiffLineRef,
): boolean {
	if (selection?.kind !== "lines" || selection.path !== path || selection.side !== ref.side) {
		return false;
	}
	const { first, last } = selectionRange(selection);
	return ref.line >= first && ref.line <= last;
}

export function isHunkSelected(
	selection: DiffSelection | null,
	path: string,
	hunk: string,
): boolean {
	return selection?.kind === "hunk" && selection.path === path && selection.hunk === hunk;
}

/** "Hunk −14,9 +14,17": the hunk's numbers with real minus signs, as its `@@` line shows them. */
function hunkLabel(hunk: string): string {
	return translate("anchored.hunk", { hunk: hunk.replace("-", "−").replace("+", " +") });
}

/** "Line 9", "Lines 9–12"; the old side says so. */
function linesLabel(side: "old" | "new", first: number, last: number): string {
	const label =
		first === last
			? translate("anchored.line", { line: String(first) })
			: translate("anchored.lines", { first: String(first), last: String(last) });
	return side === "old" ? translate("anchored.oldSide", { label }) : label;
}

/** What an anchor points at, in words, without the file. */
export function placeLabel(place: {
	readonly side?: "old" | "new" | undefined;
	readonly line?: number | undefined;
	readonly end_line?: number | undefined;
	readonly hunk?: string | undefined;
}): string {
	if (place.hunk !== undefined) {
		return hunkLabel(place.hunk);
	}
	const first = place.line ?? 0;
	return linesLabel(place.side ?? "new", first, place.end_line ?? first);
}

/** What a selection points at, in words, without the file. */
export function selectionLabel(selection: DiffSelection): string {
	if (selection.kind === "hunk") {
		return hunkLabel(selection.hunk);
	}
	const { first, last } = selectionRange(selection);
	return linesLabel(selection.side, first, last);
}

/** The text form of where an anchor starts, as `?line=` carries it: `R9`, `L9`, or `@-14,9+14,17` for a hunk. */
export function lineParamOf(place: {
	readonly side?: "old" | "new" | undefined;
	readonly line?: number | undefined;
	readonly hunk?: string | undefined;
}): string | undefined {
	if (place.hunk !== undefined) {
		return `@${place.hunk}`;
	}
	return place.line === undefined ? undefined : `${place.side === "old" ? "L" : "R"}${place.line}`;
}

/** What of a hunk of `path` is picked, as the hunk's view model takes it. */
export function toHunkSelection(selection: DiffSelection | null, path: string, hunk: string) {
	return {
		hunk: isHunkSelected(selection, path, hunk),
		lines: (ref: DiffLineRef) => isLineSelected(selection, path, ref),
	};
}
