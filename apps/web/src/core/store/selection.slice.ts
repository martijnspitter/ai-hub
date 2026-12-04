import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { SelectionChange, SelectionMove } from "../types/selection.types";
import { viewScopeEnded } from "./view-scope";

type SelectionState = Readonly<Record<string, string>>;

const initialState: SelectionState = {};

/** The item a move leads to from `current` (null: nothing selected), or null when the list is empty. */
export function moveSelection(
	current: string | null,
	move: SelectionMove,
	ids: readonly string[],
	id?: string,
): string | null {
	if (move === "clear" || ids.length === 0) {
		return null;
	}
	const index = current === null ? -1 : ids.indexOf(current);
	switch (move) {
		case "set":
			return id !== undefined && ids.includes(id) ? id : current;
		case "first":
			return ids[0] ?? null;
		case "last":
			return ids[ids.length - 1] ?? null;
		case "next":
			return ids[Math.min(index + 1, ids.length - 1)] ?? null;
		case "previous":
			return ids[Math.max(index - 1, 0)] ?? null;
	}
}

// The selected item of each list on screen, by view scope: view state, so it lives exactly as long as the view
// (the same rule as a draft). A list with no entry has nothing selected.
const selectionSlice = createSlice({
	name: "selection",
	initialState,
	reducers: {
		selectionChanged(state, action: PayloadAction<SelectionChange>) {
			const { scope, move, ids, id } = action.payload;
			const next = moveSelection(state[scope] ?? null, move, ids, id);
			if (next === null) {
				if (!(scope in state)) {
					return state;
				}
				const { [scope]: _cleared, ...rest } = state;
				return rest;
			}
			return state[scope] === next ? state : { ...state, [scope]: next };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			if (!(action.payload in state)) {
				return state;
			}
			const { [action.payload]: _ended, ...rest } = state;
			return rest;
		});
	},
});

export const { selectionChanged } = selectionSlice.actions;
export const selectionReducer = selectionSlice.reducer;

export interface SelectionRootState {
	readonly selection: SelectionState;
}

export const selectSelectedId = (state: SelectionRootState, scope: string): string | null =>
	state.selection[scope] ?? null;
