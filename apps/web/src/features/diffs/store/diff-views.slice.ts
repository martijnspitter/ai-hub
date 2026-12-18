import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import {
	type DiffViewChangePayload,
	type DiffViewState,
	initialDiffView,
} from "../types/diff.types";

type DiffViewsState = Readonly<Record<string, DiffViewState>>;

const initialState: DiffViewsState = {};

function without(list: readonly string[], path: string): string[] {
	return list.filter((item) => item !== path);
}

// What a person did to each diff in this browser (viewed marks, collapsed files shown), by
// diff id so the panel and the full page agree. Local until the hub keeps viewed marks (a later slice).
const diffViewsSlice = createSlice({
	name: "diffViews",
	initialState,
	reducers: {
		diffViewChanged(state, action: PayloadAction<DiffViewChangePayload>) {
			const { diffId, change } = action.payload;
			const view = { ...initialDiffView, ...state[diffId] };
			const next: DiffViewState =
				change.kind === "toggleViewed"
					? {
							...view,
							viewed: view.viewed.includes(change.path)
								? without(view.viewed, change.path)
								: [...view.viewed, change.path],
						}
					: { ...view, shown: [...without(view.shown, change.path), change.path] };
			return { ...state, [diffId]: next };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { diffViewChanged } = diffViewsSlice.actions;
export const diffViewsReducer = diffViewsSlice.reducer;

export interface DiffViewsRootState {
	readonly diffViews: DiffViewsState;
}

export const selectDiffView = (state: DiffViewsRootState, diffId: string): DiffViewState =>
	state.diffViews[diffId] ?? initialDiffView;
