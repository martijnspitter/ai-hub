import { createAction, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "./session";

/** Below this width (px) the app uses the narrow shell (docs/design/04 §10a): one cut, the same as Tailwind's `md`. */
export const narrowBreakpoint = 768;

/** The drawer (the sidebar on a narrow screen) was opened or closed. */
export const drawerChanged = createAction<boolean>("layout/drawerChanged");

export interface LayoutState {
	/** The viewport is below `narrowBreakpoint`. */
	readonly narrow: boolean;
	/** The drawer is open. It only ever is while `narrow`. */
	readonly drawerOpen: boolean;
}

const initialState: LayoutState = { narrow: false, drawerOpen: false };

const layoutSlice = createSlice({
	name: "layout",
	initialState,
	reducers: {
		/** The adapter's report: the viewport crossed (or started on one side of) the breakpoint. */
		viewportChanged(state, action: PayloadAction<{ narrow: boolean }>) {
			state.narrow = action.payload.narrow;
			if (!action.payload.narrow) {
				state.drawerOpen = false;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(drawerChanged, (state, action) => {
				state.drawerOpen = state.narrow && action.payload;
			})
			.addCase(signedOut, (state) => {
				state.drawerOpen = false;
			});
	},
});

export const { viewportChanged } = layoutSlice.actions;
export const layoutReducer = layoutSlice.reducer;

export interface LayoutRootState {
	readonly layout: LayoutState;
}

export const selectLayout = (state: LayoutRootState): LayoutState => state.layout;
