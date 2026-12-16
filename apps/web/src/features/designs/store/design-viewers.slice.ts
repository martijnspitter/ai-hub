import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	type DesignViewerChange,
	type DesignViewerState,
	initialDesignViewer,
} from "../types/design.types";

type DesignViewersState = Readonly<Record<string, DesignViewerState>>;

const initialState: DesignViewersState = {};

// What is chosen in each full-size view, by the view scope that owns it (width preset, comparing); it goes when the view
// does. Local state: a `change_design_viewer` command.
const designViewersSlice = createSlice({
	name: "designViewers",
	initialState,
	reducers: {
		designViewerChanged(state, action: PayloadAction<DesignViewerChange>) {
			const { scope, change } = action.payload;
			state[scope] = { ...initialDesignViewer, ...state[scope], ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state[action.payload];
			});
	},
});

export const { designViewerChanged } = designViewersSlice.actions;
export const designViewersReducer = designViewersSlice.reducer;

export interface DesignViewersRootState {
	readonly designViewers: DesignViewersState;
}

export const selectDesignViewer = (
	state: DesignViewersRootState,
	scope: string,
): DesignViewerState => state.designViewers[scope] ?? initialDesignViewer;
