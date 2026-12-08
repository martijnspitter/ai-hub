import { createAction, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "./session";

/** Below this width (px) the app uses the narrow shell (docs/design/04 §10a): one cut, the same as Tailwind's `md`. */
export const narrowBreakpoint = 768;

/** From this width (px) a side panel sits beside the page instead of over it: Tailwind's `xl`. */
export const wideBreakpoint = 1280;

/** The drawer (the sidebar on a narrow screen) was opened or closed. */
export const drawerChanged = createAction<boolean>("layout/drawerChanged");

export interface LayoutState {
	/** The viewport is below `narrowBreakpoint`. */
	readonly narrow: boolean;
	/** The viewport is at least `wideBreakpoint`: a side panel is beside the page, not a sheet over it. */
	readonly wide: boolean;
	/** The drawer is open. It only ever is while `narrow`. */
	readonly drawerOpen: boolean;
}

const initialState: LayoutState = { narrow: false, wide: false, drawerOpen: false };

const layoutSlice = createSlice({
	name: "layout",
	initialState,
	reducers: {
		/** The adapter's report: the viewport crossed (or started on one side of) the breakpoint. */
		panelWideChanged(state, action: PayloadAction<boolean>) {
			state.wide = action.payload;
		},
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

export const { panelWideChanged, viewportChanged } = layoutSlice.actions;
export const layoutReducer = layoutSlice.reducer;

export interface LayoutRootState {
	readonly layout: LayoutState;
}

export const selectLayout = (state: LayoutRootState): LayoutState => state.layout;
