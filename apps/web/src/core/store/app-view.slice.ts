import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

/** Out of view for this long, coming back counts as a long absence: things that can have changed are read again. */
export const longAbsenceMs = 10 * 60 * 1000;

/** Whether the person is looking at the app: the tab is visible and the window has focus. */
export interface AppViewState {
	readonly inView: boolean;
	/** When the app left view (ms since the epoch); null while in view. */
	readonly leftAt: number | null;
	/** How many times the person came back after a long absence (`longAbsenceMs`). */
	readonly longAbsences: number;
}

const initialState: AppViewState = { inView: true, leftAt: null, longAbsences: 0 };

const appViewSlice = createSlice({
	name: "appView",
	initialState,
	reducers: {
		/** `at` is the adapter's clock (ms since the epoch), so the reducer stays pure. */
		appViewChanged(state, action: PayloadAction<{ inView: boolean; at: number }>) {
			const { inView, at } = action.payload;
			if (!inView && state.inView) {
				state.leftAt = at;
			}
			if (inView && !state.inView && state.leftAt !== null && at - state.leftAt >= longAbsenceMs) {
				state.longAbsences += 1;
			}
			if (inView) {
				state.leftAt = null;
			}
			state.inView = inView;
		},
	},
});

export const { appViewChanged } = appViewSlice.actions;
export const appViewReducer = appViewSlice.reducer;

export interface AppViewRootState {
	readonly appView: AppViewState;
}

export const selectAppInView = (state: AppViewRootState) => state.appView.inView;
export const selectLongAbsences = (state: AppViewRootState) => state.appView.longAbsences;
