import {
	type DiffCommentChange,
	type DiffCommentState,
	type DiffSelection,
	initialDiffComment,
} from "../types/anchored-comments.types";

/** The selection after a line was picked: shift grows the range from where it started, but never across a hunk, a file or a side. */
function pick(
	selection: DiffSelection | null,
	change: Extract<DiffCommentChange, { kind: "select" }>,
): DiffSelection {
	const { path, hunk, ref, extend } = change;
	if (
		extend &&
		selection?.kind === "lines" &&
		selection.path === path &&
		selection.hunk === hunk &&
		selection.side === ref.side
	) {
		return { ...selection, to: ref.line };
	}
	return { kind: "lines", path, hunk, side: ref.side, from: ref.line, to: ref.line };
}

/**
 * One step towards a comment: pick a line, a range or a hunk (an open box and its words move with the pick), open the
 * box, write in it, or give it all up. A box that is sending can't be changed: its words are on their way.
 */
export function applyChange(state: DiffCommentState, change: DiffCommentChange): DiffCommentState {
	if (change.kind === "focus") {
		return state.boxFocused === change.focused ? state : { ...state, boxFocused: change.focused };
	}
	if (state.status === "sending") {
		return state;
	}
	const settled = { status: "idle", failure: null } as const;
	switch (change.kind) {
		case "select":
			return { ...state, ...settled, selection: pick(state.selection, change), boxFocused: false };
		case "selectHunk":
			return {
				...state,
				...settled,
				selection: { kind: "hunk", path: change.path, hunk: change.hunk },
				boxFocused: false,
			};
		case "open":
			return state.selection ? { ...state, ...settled, open: true } : state;
		case "edit":
			return { ...state, ...settled, draft: change.draft };
		case "cancel":
			return initialDiffComment;
	}
}
