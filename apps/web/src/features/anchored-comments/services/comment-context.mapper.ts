import type { DiffCommentState, DiffSelection } from "../types/anchored-comments.types";
import { selectionRange } from "./anchor.mapper";

/** The selection as strings, which is all an action's context holds. */
function selectionData(selection: DiffSelection): Record<string, string> {
	if (selection.kind === "hunk") {
		return { commentPath: selection.path, commentHunk: selection.hunk };
	}
	const { first, last } = selectionRange(selection);
	return {
		commentPath: selection.path,
		commentSide: selection.side,
		commentLine: String(first),
		commentEndLine: String(last),
	};
}

/**
 * What the comment actions read of a diff: the context `diff` publishes (#444) while a place is picked: whether a box
 * is open, whether the focus is in it, the words in it, and the place (`commentPath` with `commentSide`, `commentLine` and `commentEndLine`, or
 * `commentHunk`), so `c`, `⌘↵` and `Esc` need nothing else. Empty while nothing is picked.
 */
export function toCommentContext(
	diffId: string,
	threadId: string,
	state: DiffCommentState,
): Record<string, string> {
	if (!state.selection) {
		return {};
	}
	return {
		diffId,
		commentSelected: "true",
		commentOpen: String(state.open),
		commentFocused: String(state.boxFocused),
		commentSending: String(state.status === "sending"),
		commentBody: state.draft,
		commentThreadId: threadId,
		...selectionData(state.selection),
	};
}
